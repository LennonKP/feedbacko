# Times, convites, planos e revisões

## Funcionalidades implementadas

- `/times`: listar e selecionar times, criar time com plano ativo, ver membros e acompanhar revisões.
- Dono convida criadores e revisores por e-mail e pode revogar convites/remover membros.
- `/convite#TOKEN`: prévia, cadastro com nome e senha para pessoa nova, login para conta existente e aceite explícito. Participar não exige plano nem pagamento.
- Conta global, participações independentes e papel conferido na sessão a cada requisição.
- Plano pessoal que permite criar times sem cotas comerciais. Participar dos times de outras pessoas continua gratuito.
- Rodadas com conteúdo preservado, aprovadores e visibilidade definidos no envio.
- Aprovação derivada da decisão mais recente de cada aprovador; decisões anteriores, comentários e mídias permanecem na rodada.
- Fechar, reabrir e voltar ao rascunho são ações distintas de aprovar. Voltar ao rascunho encerra a rodada; reenviar cria outra.

## Configuração local

Use as migrations normais (`make migrate`) no banco local. Antes de aplicar em produção, valide a migration `00011_teams_and_reviews.sql` em uma cópia isolada dos dados reais. Ela preserva os espaços e clientes existentes, escolhe um dono por espaço e concede plano Estúdio aos donos existentes. Não converte clientes em times nem transforma autores anônimos em usuários verificados.

A migration `00012_unlimited_plans.sql` remove a antiga coluna de limite de times. Em um rollout gradual, publique primeiro a API desta versão (que não consulta a coluna), retire as instâncias antigas e só então aplique essa migration. O código novo também funciona com o schema anterior enquanto a coluna ainda existir.

Crie a conta administrativa com `make create-user`. O comando preserva as participações existentes e não transfere um time que já tenha outro dono.

Conceda um plano explicitamente a contas novas, com `DATABASE_URL` do ambiente desejado:

```bash
ACCOUNT_EMAIL=designer@example.com PLAN_CODE=individual go run ./cmd/set-plan
```

`PLAN_CODE` aceita `individual`, `studio` e `none`. `PLAN_ENDS_AT`, opcional, aceita data futura RFC3339. Nenhum comando efetua cobrança. Nesta fase, os planos não impõem cotas comerciais de times, participantes, entregas ou armazenamento. Individual e Estúdio permanecem como identificadores provisórios, sem diferença de capacidade; nomes e preços ainda precisam ser definidos. O catálogo está na tabela `plans`. Os limites técnicos de upload e os controles operacionais de convites permanecem.

Assinatura ausente/expirada bloqueia criação e mutações nos times sustentados por ela, mantendo consulta. A remoção administrativa do plano não apaga arquivos ou membros. Não há carência comercial automatizada. O checkout mensal de R$ 50 e a operação do Mercado Pago estão descritos em [MERCADOPAGO.md](MERCADOPAGO.md).

### Caixa de e-mail de teste

```bash
docker compose --profile mail up -d mailpit
```

Configure em `.env` (o Makefile exporta essas variáveis):

```dotenv
SMTP_ADDR=127.0.0.1:1025
SMTP_FROM=Feedbacko <convites@feedbacko.local>
SMTP_USER=
SMTP_PASSWORD=
```

Abra `http://localhost:8025` para ler os convites locais. O e-mail contém versões HTML e texto simples; o link leva ao frontend definido em `WEB_ORIGIN`. Não use o endereço fictício de remetente em produção.

### SMTP em produção

Configure `SMTP_ADDR` como `host:porta` com suporte a STARTTLS, `SMTP_FROM`, `SMTP_USER` e `SMTP_PASSWORD` como variáveis/segredos do runtime. O adapter recusa SMTP remoto sem TLS. O remetente deve estar autorizado no serviço de e-mail escolhido. As credenciais não pertencem ao repositório.

O convite e a intenção de envio são persistidos na mesma transação. O token é armazenado por hash; o conteúdo do e-mail na fila é criptografado com uma chave derivada de `JWT_SECRET`, e removido da fila após confirmação de envio. Não rotacione esse segredo sem reenviar os convites pendentes. O token vai no fragmento da URL, não na query string, e é enviado ao backend somente no corpo de um POST.

A API tenta entregar no pedido de convite e repete enquanto o processo está ativo. Falhas de envio mantêm a mensagem para nova tentativa; o e-mail pode ser entregue mais de uma vez se o processo falhar após o SMTP confirmar. O aceite permanece idempotente.

Em ambientes com CPU suspensa ou scale-to-zero, agende também um job de drenagem da fila com as mesmas variáveis de banco, SMTP e `JWT_SECRET`:

```bash
go run ./cmd/send-mail
```

A imagem Docker inclui `/app/send-mail` e `/app/set-plan`; use esses executáveis como comando do job, pois o runtime não contém Go.

O comando processa até cinco mensagens disponíveis por execução, com prazo total de 45 segundos. Configure monitoramento dos erros do job. Não basta depender de uma goroutine após a resposta HTTP nesses ambientes. Esta branch não modifica recursos de produção ou o Terraform para criar esse agendamento.

## Regras de acesso

- Dono administra o time e vê todas as entregas. Apenas o dono pode excluir um cliente inteiro, que pode conter entregas restritas.
- Criador prepara entregas e rodadas; visibilidade específica também é aplicada às suas consultas e URLs diretas.
- Revisor não acessa os endpoints de edição nem rascunhos. Pode comentar e, se designado, decidir na rodada aberta.
- Os aprovadores, o remetente da rodada e o dono sempre têm acesso; observadores adicionais não precisam aprovar.
- Política “todos” fixa as pessoas do momento do envio. Novos membros não se tornam aprovadores retroativamente.
- Uma solicitação de alterações vigente de qualquer aprovador obrigatório prevalece; caso contrário, todos precisam aprovar. Quem ainda não decidiu fica pendente.
- Remover um aprovador não apaga seu histórico nem satisfaz uma aprovação pendente automaticamente. Para substituir aprovadores, envie outra rodada.
- Tokens de sessão conferem a participação atual, não apenas uma autorização antiga no JWT. A troca de time em outra aba é detectada nas requisições da interface.
- Acesso à mídia depende de participação/visibilidade ou do token legado de área, quando ainda aplicável. URLs temporárias já emitidas permanecem válidas até expirar (cinco minutos).
- Uma entrega que recebeu rodada autenticada sai da área pública legada. Convide os clientes antes de enviar a primeira rodada nessa transição.
- Arquivos usados em rodadas anteriores são preservados mesmo quando removidos/substituídos no rascunho. Excluir definitivamente a entrega/cliente também exclui seu histórico e agenda a limpeza dos arquivos pelo fluxo existente; não é uma função de arquivamento.

## APIs adicionadas

Todas usam JSON em inglês, cookie de sessão e os controles de origem/proxy existentes.

| Endpoint | Finalidade |
|---|---|
| `GET/POST /api/teams` | Listar/criar times |
| `POST /api/teams/{teamID}/select` | Selecionar um time de que participa |
| `GET /api/account/plan` | Plano vigente e consumo de times |
| `GET /api/teams/{teamID}/members` | Pessoas do time |
| `DELETE /api/teams/{teamID}/members/{userID}` | Remover pessoa, exceto dono |
| `GET/POST /api/teams/{teamID}/invitations` | Acompanhar/criar convite |
| `DELETE /api/teams/{teamID}/invitations/{invitationID}` | Revogar convite |
| `POST /api/invitations/preview` | Conferir convite sem aceitá-lo |
| `POST /api/invitations/accept` | Criar conta se necessário e aceitar |
| `GET /api/team-posts` | Entregas visíveis para a pessoa |
| `GET/POST /api/team-posts/{postID}/rounds` | Histórico/enviar rodada |
| `PUT /api/team-posts/{postID}/cycle` | `draft`, `closed` ou `sent` (reabrir) |
| `POST /api/rounds/{roundID}/decisions` | Decidir ou mudar de opinião |
| `POST /api/rounds/{roundID}/comments` | Comentar uma peça da rodada |

Para contas existentes, `accept` exige autenticação no e-mail convidado. Para contas novas, exige `token`, `name` e `password` com pelo menos 12 caracteres. Não é permitido escolher outro e-mail durante o aceite.

`POST rounds` recebe `policy` (`all`/`specific`), `approvers` (IDs), `visibility` (`team`/`specific`) e `viewers` (IDs). Cada resposta de rodada inclui conteúdo preservado, participantes, comentários, decisões ordenadas por sequência do servidor e resultado derivado. O campo `status` de entregas continua como projeção de compatibilidade para o painel; `cycle` e `approvalStatus` expõem os conceitos separados. O banco usa uma view, não um status de aprovação gravado na entrega.

## Validação

```bash
make test
make build
TEST_DATABASE_URL='postgres://usuario:senha@localhost:55432/banco_descartavel?sslmode=disable' \
  go test ./internal/adapters/postgres ./internal/httpapi -count=1
```

Use um PostgreSQL local descartável já inicializado com as migrations. Cada novo teste de integração cria e remove seu próprio schema, incluindo a fila de e-mail. Eles cobrem cadastro por convite, conta existente, sessão sem time, papel de revisor, time de outra pessoa, remoção de membro, criação concorrente sem cota de times, snapshots e resultado derivado. Testes existentes de PostgreSQL/MinIO continuam com seus flags específicos.

Também foi exercitado manualmente no navegador: criar time, receber convite no Mailpit, cadastro gratuito, login do revisor, upload direto no MinIO, rodada com aprovadora específica, aprovação seguida de pedido de alterações, comentário e preservação da imagem anterior após remoção do rascunho. Conferência de tela de celular sem overflow horizontal.

## Próximas decisões comerciais

Preços, cobrança automática, cotas de armazenamento, retenção, carência, transferência de dono e autenticação por código/link de uso único não estão implementados. A entrada simplificada entregue usa nome e senha, mantendo compatibilidade com o login existente. Não há cadastro público desvinculado de convite. Esses pontos estão separados dos direitos de plano e da colaboração já disponíveis.
