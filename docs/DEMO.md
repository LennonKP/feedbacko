# Explorar a demonstração do Feedbacko

Aplicação: **http://localhost:5173**

Caixa de e-mail fictícia: **http://localhost:18025**

Todos os dados são fictícios e ficam no projeto Docker `feedbacko-demo`, separado da infraestrutura normal. Os volumes persistem quando a demonstração é reiniciada. Os e-mails são capturados pelo Mailpit e não enviados para a internet.

## Contas

A senha de todas as contas abaixo é **`FeedbackoDemo2026!`**.

| E-mail | Papel e objetivo |
|---|---|
| `marina@feedbacko.test` | Dona com plano ativo; cria times e administra Café Horizonte e Lume |
| `pedro@feedbacko.test` | Criador no time Lume; sem assinatura própria |
| `ana@feedbacko.test` | Cliente/revisora em Café Horizonte e Lume |
| `lucas@feedbacko.test` | Segundo revisor da empresa Lume; também acessa a entrega restrita |
| `bia@feedbacko.test` | Dona de outro estúdio, Ateliê Aurora, isolado dos times de Marina |
| `convidado@feedbacko.test` | Conta existente, sem plano e sem time; tem convite aguardando aceite |
| `expirado@feedbacko.test` | Dono com plano vencido; dados disponíveis para consulta |

## Roteiro de exploração

1. Entre como **Marina** e abra **Meus times** pelo cabeçalho. Alterne entre Café Horizonte e Lume. O Ateliê Aurora pertence a outra pessoa e não deve aparecer.
2. Em **Café Horizonte**, abra **Gerenciar entregas**. Há um rascunho, uma revisão em andamento e uma entrega aprovada. Experimente as filas do painel.
3. Abra **Histórico · Da primeira ideia à aprovação**. A rodada 1 tem aprovação seguida de pedido de alterações; a rodada 2 preserva outra arte e foi aprovada. Alterne as rodadas para comparar conteúdo e decisões.
4. Entre como **Ana**. Ela pode revisar, comentar e mudar de opinião, mas não criar times próprios ou editar rascunhos. Abra **Em revisão · Uma pausa para o café** para experimentar livremente.
5. Em **Lume**, a campanha depende de **Ana e Lucas**. Ana já aprovou; falta Lucas. Entre como Lucas e aprove ou peça alterações para observar o resultado derivado.
6. A entrega **Restrita · Direção de arte confidencial** aparece para Marina e Lucas. Ela não deve aparecer para Ana ou Pedro, mesmo sendo membros do time.
7. **Encerrada · Identidade aprovada** permite consultar a revisão e o histórico. A dona pode reabrir a última rodada ou voltar ao rascunho para iniciar outra versão.
8. Entre como **Pedro** para criar uma entrega, enviar arquivos e iniciar uma rodada como colaborador. Sua conta não precisa ter assinatura própria para trabalhar no time de Marina.
9. Abra a **caixa de e-mail local**. O convite para `novo@feedbacko.test` permite criar uma conta com nome e senha. O convite para `convidado@feedbacko.test` permite entrar com uma conta existente e aceitar. Use outra sessão do navegador ou saia da conta atual antes de aceitar.
10. Entre como **expirado** e compare a experiência de consulta com a conta de Marina. Entre como **bia** para verificar o isolamento entre estúdios.

É esperado que suas ações mudem os resultados: aprovações, comentários, nomes e membros não são restaurados automaticamente.

## Executar novamente

```bash
make demo
```

O comando sobe PostgreSQL, MinIO e Mailpit isolados, aplica migrations, cria os cenários quando ainda não existem e inicia API/frontend. Os PNGs de exemplo já estão no repositório; não é necessário instalar Pillow para usar a demonstração.

Use Ctrl+C no terminal para encerrar API e frontend. Para parar os containers preservando os cenários:

```bash
make demo-stop
```

Para apagar **somente os dados fictícios da demonstração** e recriar os cenários iniciais:

```bash
make demo-reset
make demo
```

A carga aceita apenas um banco chamado `feedbacko_demo` em loopback e nunca usa `.env.deploy`. Uma carga parcial é identificada; o comando não anuncia sucesso nem descarta dados silenciosamente.

## Testes reproduzíveis

Com `make demo` rodando em outro terminal:

```bash
pnpm --dir web exec playwright install chromium
pnpm --dir web test:e2e
```

A suíte cobre desktop e celular, registra screenshots e conserva traces em caso de falha. As entregas criadas pelos testes são excluídas ao terminar. Os convites de teste aparecem na caixa local com destinatários `teste-...@feedbacko.test`; esses membros são removidos após a verificação. Os cenários de referência são preservados.

Relatório navegável:

```bash
pnpm --dir web exec playwright show-report
```

Para os testes de backend e TypeScript:

```bash
make test
```

Integrações com PostgreSQL, em schemas isolados dos cenários:

```bash
TEST_DATABASE_URL='postgres://feedbacko:feedbacko-demo-only@127.0.0.1:55432/feedbacko_demo?sslmode=disable' \
  go test -race ./internal/adapters/postgres ./internal/httpapi -count=1
```
