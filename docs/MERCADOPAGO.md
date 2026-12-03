# Assinatura Mercado Pago

Decisão inicial: um plano **Feedbacko de R$ 50 por mês**, em reais, com renovação mensal. Times, participantes e entregas sem cotas comerciais; convidados continuam gratuitos. Os planos Individual e Estúdio antigos permanecem apenas para concessões administrativas existentes.

## Comportamento

- Uma conta pode contratar uma assinatura e sustentar vários times. O servidor determina usuário, preço e recorrência; o navegador não informa o valor.
- O botão em **Meus times → Seu plano** cria uma assinatura pendente e abre o checkout hospedado no Mercado Pago. Dados de cartão não passam pelo Feedbacko.
- O retorno `/times?checkout=return` não ativa o plano. A pessoa pode usar **Atualizar pagamento** enquanto aguarda a notificação.
- Autorização da recorrência também não libera acesso: é preciso uma fatura com pagamento `approved`, R$ 50, moeda BRL, sem estorno. Pagamentos pendentes ou recusados não concedem acesso.
- Cada fatura cobre um mês de calendário a partir de `debit_date`, com ajuste para o último dia do mês. A data final é exclusiva. Reentregar um evento não soma outro mês.
- Cancelar interrompe as próximas cobranças e preserva o período já pago. Não é um pedido de reembolso. Plano vencido mantém consulta e histórico; alterações ficam bloqueadas, inclusive para colaboradores dos times sustentados pelo assinante.
- Uma nova contratação só é permitida depois do fim do período pago e do cancelamento da assinatura anterior. Assinatura pausada deve ser cancelada antes de contratar novamente.
- Estorno, chargeback, reembolso parcial ou divergência de valor impedem que a fatura sustente acesso. Outros períodos pagos válidos são preservados.
- A intenção de cancelar é persistida antes da chamada externa. Se houver timeout, a rotina de reconciliação tenta novamente.

## Configuração de produção

Esta implementação não criou uma aplicação nem fez cobranças na conta do Mercado Pago. É necessário concluir a configuração com as credenciais do titular.

1. Aplicar `00013_mercadopago.sql` antes de iniciar a nova API. A migration é aditiva e preserva concessões administrativas.
2. Criar/selecionar a aplicação em **Mercado Pago Developers → Suas integrações** e configurar o produto Assinaturas.
3. Configurar estes segredos **somente no servidor**, por Secret Manager ou variáveis de ambiente:

   ```dotenv
   MERCADOPAGO_ACCESS_TOKEN=credencial-da-aplicacao
   MERCADOPAGO_WEBHOOK_SECRET=assinatura-secreta-dos-webhooks
   WEB_ORIGIN=https://seu-dominio
   ```

   O Terraform já declara os secrets `${app_name}-mercadopago-access-token` e `${app_name}-mercadopago-webhook-secret`, sem versões ou valores no estado. A configuração padrão `enable_billing=false` mantém cobrança desabilitada. Prepare esses recursos com um apply revisado, insira os valores pelo Secret Manager e só então habilite `enable_billing=true` com uma imagem que contenha `/app/reconcile-billing`. Isso injeta os secrets na API e cria o Job, a conta de serviço de invocação e o Cloud Scheduler a cada cinco minutos. Nenhum apply foi executado durante a implementação.

   Não usar prefixo `VITE_`, nem colocar tokens no frontend, Git ou prints do terminal. Não é necessária uma chave pública para o checkout hospedado.
4. Em Webhooks, cadastrar `https://seu-dominio/api/billing/webhook`. Ativar `subscription_preapproval`, `subscription_authorized_payment` e `payment`. A rota também pode ser publicada diretamente no domínio da API; ela usa a assinatura HMAC e dispensa o segredo do proxy. As demais rotas continuam exigindo o proxy configurado.
5. Primeiro validar com credenciais, comprador e meios de pagamento de teste compatíveis com Assinaturas, conforme o painel e a documentação vigente. Não usar cartões reais para simular cenários de teste.
6. Garantir execução periódica: a API reconcilia a cada cinco minutos quando dispõe de CPU. No Cloud Run com CPU suspensa fora das requisições ou escala a zero, agendar um **Cloud Run Job a cada cinco minutos**, com a mesma imagem, conexão e segredos, usando o comando `/app/reconcile-billing`. A configuração Terraform incluída faz esse agendamento quando `enable_billing=true`. O Job falha em caso de erro para permitir alerta/reexecução pelo agendador. Não depender somente de uma goroutine em instâncias suspensas.
7. Validar uma contratação completa no ambiente do provedor, renovação, recusa, cancelamento e notificação assinada antes de liberar ao público.

Sem ambos os segredos, a API mantém a consulta do plano, mas desabilita checkout e alterações de cobrança. A demonstração `make demo` sempre limpa as credenciais Mercado Pago herdadas do ambiente; não cobra ninguém.

## API e operação

Rotas de conta autenticadas (identidade sempre obtida da sessão):

| Método | Rota | Ação |
| --- | --- | --- |
| GET | `/api/billing` | Preço, configuração disponível, assinatura e período pago |
| POST | `/api/billing/checkout` | Cria ou recupera checkout pendente |
| POST | `/api/billing/sync` | Consulta o estado atual no provedor |
| POST | `/api/billing/cancel` | Solicita cancelamento da renovação |
| POST | `/api/billing/webhook` | Recebe notificação assinada sem sessão |

O webhook valida `x-signature` (HMAC-SHA256) com `data.id` da query e `x-request-id`, verifica correspondência com o ID no corpo, e grava uma tarefa antes de confirmar HTTP 200. Não usa o status do corpo para liberar acesso. Campos adicionais enviados pelo provedor são aceitos. Não há janela de expiração da assinatura: replays apenas provocam nova consulta autenticada ao estado atual.

A fila persiste em PostgreSQL. Uma tarefa recebe lease de cinco minutos, é removida após sucesso e volta a ficar elegível após falha. Várias instâncias usam `SKIP LOCKED`; operações por assinante são serializadas com advisory lock. O extrato de faturas é reconciliado, incluindo pagamentos já conhecidos, para recuperar webhooks perdidos e detectar estornos. Logs de falha não incluem tokens, respostas financeiras completas ou dados do pagador.

A referência local da contratação é persistida antes do POST no Mercado Pago. Se a resposta se perder, novas tentativas procuram a assinatura pela mesma `external_reference`, em vez de criar outra cobrança. **Se nenhuma assinatura for localizada depois de uma falha ambígua**, o checkout permanece em preparação. O operador deve conferir essa referência no provedor; só depois de confirmar que não existe assinatura remota, pode encerrar a tentativa local (`status='cancelled'`, condicionando a `provider_id IS NULL`) para permitir uma nova. Não apagar tentativas nem repetir o POST sem verificar o provedor. Rejeições definitivas do POST (HTTP 400/401/403/422) encerram a tentativa local sem criar assinatura e permitem tentar novamente depois de corrigir a configuração.

Concessões administrativas (`cmd/set-plan`) permanecem separadas dos direitos de cobrança. Dar um plano administrativo não cancela uma assinatura remota existente; cancelar no Mercado Pago/Feedbacko primeiro se essa for a intenção. A reconciliação não sobrescreve uma concessão administrativa ainda ativa.

## Validação automatizada

```bash
make test
# Apenas banco descartável/local: os testes criam e removem schemas exclusivos.
TEST_DATABASE_URL='postgres://…/banco_de_testes' go test -race ./internal/billing ./internal/httpapi ./internal/adapters/postgres -count=1
# Com make demo rodando:
pnpm --dir web test:e2e
```

Testes Go exercitam o protocolo HTTP com um Mercado Pago simulado e PostgreSQL real: preço/recorrência, pagamento recusado/pendente, valor/moeda incorretos, reembolso parcial, aprovação, renovação, expiração, estorno, cancelamento, resposta perdida, concorrência e eventos repetidos. Testes HTTP verificam assinatura, query/corpo divergentes, autenticação, origem e persistência da fila.

Playwright cobre desktop e celular: preço, redirecionamento a checkout simulado, retorno sem liberação indevida, espera por confirmação, atualização, cancelamento, nova contratação após vencimento e serviço indisponível. A suíte não substitui homologação na conta do Mercado Pago. Nenhum teste faz pagamento real.

## Referências oficiais

- [Assinatura pendente e checkout hospedado](https://www.mercadopago.com.br/developers/pt/docs/subscriptions/integration-configuration/subscription-no-associated-plan/pending-payments)
- [Webhooks de Assinaturas](https://www.mercadopago.com.br/developers/pt/docs/subscriptions/additional-content/your-integrations/notifications/webhooks)
- [Consulta de faturas](https://www.mercadopago.com.br/developers/pt/reference/online-payments/subscriptions/authorized-payment-search/get)
- [Agendamento de Cloud Run Jobs](https://docs.cloud.google.com/run/docs/execute/jobs-on-schedule)
- [Atualização/cancelamento de assinatura](https://www.mercadopago.com.br/developers/pt/reference/online-payments/subscriptions/update-preapproval/put)

Para acessar a interface por `http://localhost:5173` enquanto `WEB_ORIGIN` aponta para um túnel HTTPS, configure `ADDITIONAL_WEB_ORIGIN=http://localhost:5173` apenas no processo de desenvolvimento. A permissão usa correspondência exata de origem. Não é necessário habilitá-la em produção.
