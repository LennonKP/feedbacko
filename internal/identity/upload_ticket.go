package identity

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"feedbacko/internal/application"
)

type uploadTicketClaims struct {
	TenantID     string `json:"tenant"`
	TemporaryKey string `json:"key"`
	ContentType  string `json:"contentType"`
	Size         int64  `json:"size"`
	Expires      int64  `json:"exp"`
}

func (m *Module) IssueUploadTicket(grant application.UploadGrant) (string, error) {
	payload, err := json.Marshal(uploadTicketClaims{
		TenantID:     grant.TenantID,
		TemporaryKey: grant.TemporaryKey,
		ContentType:  grant.ContentType,
		Size:         grant.Size,
		Expires:      grant.ExpiresAt.Unix(),
	})
	if err != nil {
		return "", err
	}
	unsigned := "upload." + base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(unsigned))
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func (m *Module) VerifyUploadTicket(ticket string) (application.UploadGrant, error) {
	parts := strings.Split(ticket, ".")
	if len(parts) != 3 || parts[0] != "upload" {
		return application.UploadGrant{}, errors.New("comprovante de upload inválido")
	}
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, mac.Sum(nil)) {
		return application.UploadGrant{}, errors.New("assinatura de upload inválida")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return application.UploadGrant{}, errors.New("comprovante de upload inválido")
	}
	var claims uploadTicketClaims
	if json.Unmarshal(payload, &claims) != nil || claims.Expires < time.Now().Unix() {
		return application.UploadGrant{}, errors.New("comprovante de upload expirado")
	}
	return application.UploadGrant{
		TenantID:     claims.TenantID,
		TemporaryKey: claims.TemporaryKey,
		ContentType:  claims.ContentType,
		Size:         claims.Size,
		ExpiresAt:    time.Unix(claims.Expires, 0),
	}, nil
}
