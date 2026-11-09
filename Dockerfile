FROM golang:1.25-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
    && CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
    && CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/send-mail ./cmd/send-mail \
    && CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/set-plan ./cmd/set-plan \
    && CGO_ENABLED=0 GOOS=linux go build -buildvcs=false -trimpath -ldflags="-s -w" -o /out/reconcile-billing ./cmd/reconcile-billing

FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=build /out/api /app/api
COPY --from=build /out/migrate /app/migrate
COPY --from=build /out/send-mail /app/send-mail
COPY --from=build /out/set-plan /app/set-plan
COPY --from=build /out/reconcile-billing /app/reconcile-billing
COPY db/migrations /app/db/migrations

ENV ADDR=:8080
ENV MIGRATIONS_DIR=/app/db/migrations
EXPOSE 8080
ENTRYPOINT ["/app/api"]
