# API contract

The HTTP and JSON contract uses English names. User-facing labels and error
messages remain in pt-BR. The only shareable URL is the client-area URL;
delivery reviews are scoped to that area and a post id.

## Dashboard views

`GET /api/posts` accepts the optional `view` and `clientId` parameters:

| View | Rule |
| --- | --- |
| `all` | Every delivery in the tenant |
| `needs_action` | `draft` or `changes_requested` |
| `waiting_client` | `in_review` |
| `upcoming` | Delivery date from today through the next seven days, excluding `approved` |
| `overdue` | Delivery date before today, excluding `approved` |
| `approved` | `approved` |

Results are ordered by `deliveryAt ASC, createdAt DESC`. Category remains a
classification field and is not a dashboard queue.

## Workflow states

Persisted workflow values are `draft`, `in_review`, `changes_requested`, and
`approved`. Decisions are `pending`, `changes_requested`, and `approved`.
Approval is final: an approved delivery is read-only, cannot receive new
comments or decisions, and cannot be reopened.

`POST /api/posts/{postId}/withdraw-review` returns a non-approved delivery to
`draft` so the designer can edit it again. The stable client-area link is not
revoked; the draft simply disappears from that area until it is submitted
again. Client review access is always scoped by the client-area token and post
id. There is no individual post-sharing link.

## Direct media upload

`POST /api/uploads` receives only file metadata and returns a short-lived,
tenant-bound `PUT` URL plus a signed ticket. The browser uploads bytes directly
to the S3-compatible object store. `POST /api/posts` later verifies the ticket,
object metadata, tenant, expiration, and object existence before promoting the
temporary object to its final key.

The configured object-store CORS policy allows only the configured web origins.
The API never transports media bytes.

Canonical route examples include `/api/auth/*`, `/api/clients`,
`/api/categories`, `/api/client-areas`,
`/api/client-areas/{token}/posts/{postId}`, and `/api/media/{key}`.
The API contract uses English route and JSON names.
