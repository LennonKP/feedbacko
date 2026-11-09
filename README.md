# Feedbacko

Planejamento e aprovação criativa com times, convites por e-mail e revisão colaborativa. Designers criam entregas com imagens ou vídeos, escolhem quem precisa aprovar e acompanham decisões sem perder o histórico. Clientes convidados criam conta gratuitamente com nome e senha; não precisam contratar plano.

Em `/times`, cada pessoa acessa os times de que participa. Quem possui plano pode criar times próprios e convidar criadores ou revisores. Planos estão disponíveis por concessão administrativa, sem cotas comerciais de times, participantes, entregas ou armazenamento; cobrança automática ainda não está integrada.

Veja [configuração, regras de acesso, APIs e limitações](docs/TEAMS_OPERATIONS.md). A carteira e o painel editorial existentes continuam disponíveis aos criadores. Áreas públicas antigas continuam atendendo apenas entregas que ainda não passaram para rodadas autenticadas.

## Explorar com cenários prontos

Execute `make demo` e abra [localhost:5173](http://localhost:5173). A demonstração usa dados fictícios e infraestrutura separada. Contas, senha, caixa de e-mail e roteiro de avaliação estão em [docs/DEMO.md](docs/DEMO.md).

## Rodar localmente

Requisitos: Go 1.25+, Node.js 22+, pnpm 12+, Docker com Compose e `make`.

```bash
make install
make dev
```

O comando inicia PostgreSQL em `localhost:5432`, MinIO em `localhost:9000`
(console em `localhost:9001`), a API em `localhost:8080` e o frontend em
`localhost:5173`. Use `make help` para listar os comandos, `make test` para
validar o projeto e `make infra-down` para encerrar os containers preservando os
volumes.

As configurações locais estão documentadas em `.env.example`. O PostgreSQL recebe
a migration inicial apenas ao criar seu volume, e o MinIO recebe automaticamente
o bucket `feedbacko`.

Antes do primeiro acesso, crie uma conta local em outro terminal. O comando
pergunta nome, e-mail, senha e estúdio sem exibir a senha:

```bash
make create-user
```

Contas administrativas e rotações de senha passam por `cmd/create-user`. Pessoas convidadas criam sua conta pelo convite. Conceda direitos de plano às contas novas com `cmd/set-plan`, conforme a documentação de operação.

## Organização

- `cmd/api`: composition root que constrói e injeta as implementações.
- `internal/domain`: entidades, valores e erros do domínio editorial.
- `internal/application`: casos de uso e portas de entrada e persistência.
- `internal/adapters/postgres`: adapter PostgreSQL usado pela aplicação.
- `internal/adapters/objectstore`: adapter MinIO/S3 usado para as imagens.
- `internal/adapters/memory`: adapter rápido usado exclusivamente pelos testes.
- `internal/identity`: autenticação, sessão e assinatura/verificação do JWT.
- `internal/httpapi`: adapter de entrada HTTP com handlers por recurso.
- `web/src/app`: composição tipada das rotas com TanStack Router.
- `web/src/features`: módulos de autenticação, painel editorial e revisão.
- `web/src/shared`: contratos, schemas Zod, cliente HTTP e elementos visuais.
- `web/src/components/ui`: componentes Shadcn usados pela aplicação.
- `web/src/design-system`: tokens semânticos de cor, tipografia, tamanho, raio e
  sombra, compatíveis com Tailwind 4 e as variáveis CSS do Shadcn.
- `web/src/globals.css`: imports do Tailwind, fontes locais, tokens e reset base.
- `db/migrations`: schema e evoluções da persistência PostgreSQL multi-tenant.

A API usa PostgreSQL para clientes, posts, revisões, peças, links, comentários,
respostas e resoluções. `make migrate` aplica somente migrations ainda não registradas, e
`make dev` executa esse passo automaticamente após iniciar a infraestrutura. O
MinIO armazena as imagens anexadas às peças. Em produção, o navegador
envia cada arquivo diretamente ao R2 por uma URL `PUT` pré-assinada; a API valida
o comprovante assinado e os metadados dos objetos, promovendo-os de temporários
para peças somente ao criar o post.

O contrato canônico HTTP/JSON usa nomes em inglês e estados `draft`, `in_review`,
`changes_requested` e `approved`. A colaboração nova usa convites e sessões por time. A área do cliente com token continua apenas para entregas legadas; depois da primeira rodada autenticada, ela deixa de expor a entrega. O filtro semântico
do painel e o fluxo de retirada da revisão estão documentados em
[`docs/API_CONTRACT.md`](docs/API_CONTRACT.md).

### Arquitetura do backend

O domínio não importa transporte ou infraestrutura. Os casos de uso recebem as
portas `EditorialRepository`, `BlobStore` e `identity.Repository` por injeção de dependência; em execução
elas são satisfeitas pelos adapters PostgreSQL e MinIO, enquanto os adapters em
memória são usados somente pelos testes. O adapter HTTP conhece apenas a porta `UseCases`, e
`cmd/api/main.go` é o único lugar que monta o grafo de dependências.

## Hospedagem

A infraestrutura atual e o procedimento enxuto de deploy estão em
[`docs/DEPLOY_GCP.md`](docs/DEPLOY_GCP.md).

## Segurança já aplicada

- JWT assinado com HMAC-SHA-256 dentro de cookie `HttpOnly` e `SameSite=Lax`.
- Cookie `Secure` automaticamente em origem HTTPS ou atrás de proxy HTTPS.
- Senhas persistidas no PostgreSQL como PBKDF2-SHA-256 com salt aleatório.
- Contas criadas por convite validado ou pelo comando administrativo; não há cadastro público aberto.
- Rotas administrativas filtradas pelo tenant do JWT.
- Links públicos não são aceitos como credenciais administrativas.
- Corpos JSON e uploads limitados e mensagens de erro públicas em pt-BR.
- Respostas usam a identidade da sessão e somente designers autenticados do
  mesmo tenant podem resolver comentários.

Em produção, defina um `JWT_SECRET` aleatório e substitua o token recuperável
usado para compartilhamento por uma
estratégia com criptografia ou rotação. A migration já mantém também seu hash
SHA-256 para validação futura.

O vocabulário canônico do produto está em `CONTEXT.md`. As entregas existentes preservam sua associação a clientes; novos times recebem um cliente inicial para permitir o uso imediato do editor.

Os formulários de login, cliente, post e comentário usam TanStack Form com
validação Zod. O cadastro aceita um rascunho sem imagens ou até 10 imagens de
15 MB e não pede formato ou quantidade separadamente. O compartilhamento legado mantém um link estável para a área do cliente; rascunhos e entregas com rodadas autenticadas não aparecem nela. Em dispositivos
compatíveis, o compartilhamento abre o menu nativo
(incluindo WhatsApp instalado); nos demais, copia a URL pública e confirma com
um toast Shadcn/Sonner.

## Verificação

```bash
make test
make build
```

A assinatura inicial custa R$ 50/mês, com convidados gratuitos e sem cotas comerciais de times, participantes ou entregas. Consulte [configuração e testes do Mercado Pago](docs/MERCADOPAGO.md).
