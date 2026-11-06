# Arquitetura

O backend usa Ports and Adapters (arquitetura hexagonal) com composição manual de dependências.

## Direção das dependências

```text
cmd/api
  └── httpapi (adapter de entrada)
        └── application (casos de uso e ports)
              └── domain (vocabulário e dados de negócio)

postgres, objectstore e memory ──implementam──▶ ports da application
```

- `internal/domain`: entidades, filtros e erros reconhecidos pelo negócio. Não conhece HTTP, SQL, JWT ou S3.
- `internal/application`: casos de uso, validações e interfaces que a aplicação consome.
- `internal/httpapi`: tradução entre HTTP/JSON e casos de uso; não contém SQL nem regras de aprovação.
- `internal/adapters/postgres`: persistência de produção.
- `internal/adapters/objectstore`: integração S3 compatível, usada por R2 e MinIO.
- `internal/adapters/memory`: adapters usados pelos testes.
- `cmd/api`: composition root; cria implementações concretas e injeta dependências.

## Módulos

- Categorias são um módulo próprio (`application.Categories`) e usam um port dedicado (`CategoryRepository`).
- Entregas, clientes e revisões ficam no módulo editorial porque compartilham o mesmo agregado e transações.
- As regras e autorizações de mídia ficam em `application/media.go`; armazenamento permanece atrás de `BlobStore`.
- Identidade é um módulo separado e fornece sessão e assinatura dos comprovantes de upload.

Interfaces existem apenas onde há variação real: Postgres/R2 em produção e memória/MinIO em testes e desenvolvimento. A injeção é explícita, sem container ou reflexão.
