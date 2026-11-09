# Verificação da demonstração — 08/11/2026

## Resultado

- `make test`: testes Go e checagem TypeScript passaram.
- `make build`: backend e frontend de produção compilados.
- Integrações PostgreSQL/HTTP com `-race`: passaram em schemas isolados.
- `pnpm --dir web test:e2e`: **14 de 14 passaram**, sete cenários em desktop e celular (Chromium, perfil Pixel 7).
- Screenshots de desktop e celular inspecionados visualmente; imagens carregadas, sem overflow horizontal nos cenários exercitados.

Aplicação mantida em `http://localhost:5173`, e-mails em `http://localhost:18025` e relatório Playwright em `http://localhost:9323` enquanto os respectivos processos estiverem rodando.

## Cenários verificados no navegador

| Cenário | Resultado |
|---|---|
| Dona alterna times e usa o filtro de aprovadas | Passou em desktop e celular |
| Revisora não vê rascunhos ou entrega restrita a outra pessoa; edição recusada pelo servidor | Passou em desktop e celular |
| Rodada anterior mantém imagem, decisões e pedido de alteração; rodada atual aprovada | Passou em desktop e celular |
| Criador sem assinatura própria cria rascunho, faz upload e envia para duas pessoas; mudança de decisão recalcula resultado | Passou em desktop e celular |
| Conta sem time e dono com plano vencido | Passou em desktop e celular |
| E-mail de convite recebido no Mailpit, cadastro simplificado e participação sem plano | Passou em desktop e celular |
| Cadastro, edição e exclusão de cliente pela interface | Passou em desktop e celular |

Os testes também falham se houver erro JavaScript, resposta HTTP 5xx, imagem que não carrega ou largura da página maior que a viewport. Estados 401/403 esperados de autenticação e autorização não são tratados como falhas visuais.

## Ajuste encontrado e corrigido

A conta dona de times com plano vencido era apresentada como convidada e ainda via controles de edição que seriam recusados no backend. Foi adicionado à sessão o estado de escrita do time, calculado a partir da assinatura do dono. A interface agora explica o modo de consulta, esconde o envio de convites e desabilita/omite edição, upload e decisões quando o plano está inativo. Um teste de regressão reproduziu o problema antes da correção e passou depois dela.

Dois seletores da primeira versão dos testes foram corrigidos: “Aprovadas” possui papel de aba, e o rótulo da peça usa capitalização normal. Nesses casos, o problema estava no teste, não na aplicação.

## Ambiente e preservação

- Dados e arquivos ficam nos volumes do projeto Docker `feedbacko-demo`.
- A carga usa somente o banco local `feedbacko_demo` e não lê configurações de produção.
- Reiniciar a demonstração preserva as alterações que você fizer.
- As entregas temporárias dos testes foram removidas. E-mails de testes permanecem identificados por destinatários `teste-...@feedbacko.test`; seus membros foram removidos.
- Os testes de banco criam schemas próprios, preservando os cenários de exploração.

## Alcance desta verificação

A verificação cobre os fluxos acima em Chromium desktop e emulação de celular. Não inclui cobrança Mercado Pago, serviço de e-mail externo, outros motores de navegador ou ensaio de carga. Vídeos, limites máximos de upload e todas as combinações de falha de rede não foram exercitados nesta suíte visual. O fluxo de envio testado usa SMTP real para a caixa local, sem mensagens para destinatários externos.

O roteiro de uso e as contas estão em [DEMO.md](DEMO.md). O relatório HTML e os screenshots são gerados em `web/playwright-report` e `web/test-results`, ignorados pelo Git.

## Cobrança mensal

A suíte foi ampliada para 24 cenários aprovados (12 por projeto: Chromium desktop e emulação Pixel 7). Os dez novos casos verificam preço de R$ 50/mês, checkout hospedado simulado, retorno sem ativação indevida, espera por pagamento, atualização manual, cancelamento com período pago preservado, nova contratação após vencimento e indisponibilidade sem credenciais. As respostas de cobrança são simuladas no Playwright; os testes Go usam protocolo HTTP simulado e PostgreSQL real em schemas temporários. Não foi realizado pagamento na conta do Mercado Pago. Veja [operação e testes de cobrança](MERCADOPAGO.md).
