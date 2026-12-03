// reconcile-billing is suitable for a Cloud Run Job / scheduler without background CPU.
package main

import (
	"context"
	"feedbacko/internal/adapters/postgres"
	"feedbacko/internal/billing"
	"log"
	"os"
)

func main() {
	ctx := context.Background()
	s := &billing.Service{Provider: &billing.Provider{Token: os.Getenv("MERCADOPAGO_ACCESS_TOKEN")}, Secret: os.Getenv("MERCADOPAGO_WEBHOOK_SECRET"), WebOrigin: os.Getenv("WEB_ORIGIN")}
	if !s.Enabled() || os.Getenv("DATABASE_URL") == "" {
		log.Fatal("DATABASE_URL e credenciais Mercado Pago são obrigatórios")
	}
	pool, e := postgres.Open(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	defer pool.Close()
	s.Pool = pool
	if e = s.Reconcile(ctx); e != nil {
		log.Fatal(e)
	}
	for n := 0; n < 1000; n++ {
		ok, e := s.DeliverOne(ctx)
		if e != nil {
			log.Fatal(e)
		}
		if !ok {
			break
		}
	}
	log.Print("Assinaturas e pagamentos reconciliados")
}
