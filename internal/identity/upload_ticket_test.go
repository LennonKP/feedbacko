package identity_test

import (
	"strings"
	"testing"
	"time"

	"feedbacko/internal/adapters/memory"
	"feedbacko/internal/application"
	"feedbacko/internal/identity"
)

func TestUploadTicketIsSignedAndExpires(t *testing.T) {
	module := identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())
	grant := application.UploadGrant{
		TenantID:     "tenant-1",
		TemporaryKey: "upload--tenant-1--imagem.png",
		ContentType:  "image/png",
		Size:         123,
		ExpiresAt:    time.Now().Add(time.Minute),
	}
	ticket, err := module.IssueUploadTicket(grant)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := module.VerifyUploadTicket(ticket)
	if err != nil || verified.TenantID != grant.TenantID || verified.TemporaryKey != grant.TemporaryKey || verified.Size != grant.Size {
		t.Fatalf("comprovante válido não foi verificado: %#v %v", verified, err)
	}

	parts := strings.Split(ticket, ".")
	first := parts[2][:1]
	replacement := "A"
	if first == replacement {
		replacement = "B"
	}
	parts[2] = replacement + parts[2][1:]
	if _, err := module.VerifyUploadTicket(strings.Join(parts, ".")); err == nil {
		t.Fatal("comprovante adulterado foi aceito")
	}
	if _, err := module.Verify(ticket); err == nil {
		t.Fatal("comprovante de upload foi aceito como sessão")
	}

	expired, err := module.IssueUploadTicket(application.UploadGrant{ExpiresAt: time.Now().Add(-time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := module.VerifyUploadTicket(expired); err == nil {
		t.Fatal("comprovante expirado foi aceito")
	}
}

func TestLoginUsesInjectedAccountRepository(t *testing.T) {
	module := identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())
	if _, _, err := module.Login(t.Context(), memory.TestDesignerEmail, memory.TestDesignerPassword); err != nil {
		t.Fatalf("credenciais persistidas foram recusadas: %v", err)
	}
	if _, _, err := module.Login(t.Context(), "conta-inexistente@teste.local", "senha-inexistente"); err == nil {
		t.Fatal("conta inexistente foi aceita")
	}
}
