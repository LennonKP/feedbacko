package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"feedbacko/internal/adapters/memory"
	"feedbacko/internal/application"
	"feedbacko/internal/domain"
	"feedbacko/internal/identity"
)

func testHandler() *Handler {
	repository := memory.NewEditorialRepository()
	identityModule := identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())
	media := application.NewMedia(memory.NewBlobStore(), identityModule)
	return New(identityModule, application.NewEditorial(repository, repository, media), application.NewCategories(repository), media, "http://localhost:5173", "")
}

func testHandlerWithProxySecret(secret string) *Handler {
	repository := memory.NewEditorialRepository()
	identityModule := identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())
	media := application.NewMedia(memory.NewBlobStore(), identityModule)
	return New(identityModule, application.NewEditorial(repository, repository, media), application.NewCategories(repository), media, "https://feedbacko.pages.dev", secret)
}

func login(t *testing.T, handler http.Handler) *http.Cookie {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"email":"designer@teste.local","password":"senha-segura-de-teste"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || len(response.Result().Cookies()) == 0 {
		t.Fatalf("login canônico falhou: %d %s", response.Code, response.Body.String())
	}
	return response.Result().Cookies()[0]
}

func shareClient(t *testing.T, handler http.Handler, cookie *http.Cookie, clientID string) string {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/clients/"+clientID+"/share", nil)
	request.AddCookie(cookie)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("compartilhamento da área falhou: %d %s", response.Code, response.Body.String())
	}
	var body struct {
		Link string `json:"link"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(body.Link, "/client/")
}

func TestProductionAPIRequiresProxySecretExceptForHealthCheck(t *testing.T) {
	handler := testHandlerWithProxySecret("segredo-do-proxy").Routes()

	directRequest := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	directResponse := httptest.NewRecorder()
	handler.ServeHTTP(directResponse, directRequest)
	if directResponse.Code != http.StatusOK {
		t.Fatalf("health check canônico bloqueado: %d %s", directResponse.Code, directResponse.Body.String())
	}

	unauthorized := httptest.NewRequest(http.MethodGet, "/api/posts", nil)
	unauthorizedResponse := httptest.NewRecorder()
	handler.ServeHTTP(unauthorizedResponse, unauthorized)
	if unauthorizedResponse.Code != http.StatusForbidden {
		t.Fatalf("API sem proxy deveria ser bloqueada: %d %s", unauthorizedResponse.Code, unauthorizedResponse.Body.String())
	}

	authorized := httptest.NewRequest(http.MethodGet, "/api/posts", nil)
	authorized.Header.Set("X-Feedbacko-Proxy", "segredo-do-proxy")
	authorizedResponse := httptest.NewRecorder()
	handler.ServeHTTP(authorizedResponse, authorized)
	if authorizedResponse.Code != http.StatusUnauthorized {
		t.Fatalf("proxy autorizado deveria chegar à autenticação: %d %s", authorizedResponse.Code, authorizedResponse.Body.String())
	}
}

func TestPortugueseAPIRoutesAreNotPartOfTheContract(t *testing.T) {
	handler := testHandler().Routes()
	for _, path := range []string{"/api/autenticacao/entrar", "/api/clientes/cli_cafe", "/api/revisoes/revisao-teste-cafe", "/api/areas-clientes/area-teste"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Fatalf("rota portuguesa ainda exposta: %s (%d)", path, response.Code)
		}
	}
}

func TestCanonicalEnglishPostsContractSupportsSemanticViews(t *testing.T) {
	handler := testHandler().Routes()
	cookie := login(t, handler)
	request := httptest.NewRequest(http.MethodGet, "/api/posts?view=needs_action&clientId=cli_casa", nil)
	request.AddCookie(cookie)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"clientName":"Casa Nativa"`) || !strings.Contains(response.Body.String(), `"status":"changes_requested"`) {
		t.Fatalf("contrato canônico inesperado: %d %s", response.Code, response.Body.String())
	}
}

func TestClientAreaIsTheOnlyPublicPostEntryPoint(t *testing.T) {
	handler := testHandler().Routes()
	cookie := login(t, handler)
	areaToken := shareClient(t, handler, cookie, "cli_cafe")

	areaRequest := httptest.NewRequest(http.MethodGet, "/api/client-areas/"+areaToken, nil)
	areaResponse := httptest.NewRecorder()
	handler.ServeHTTP(areaResponse, areaRequest)
	if areaResponse.Code != http.StatusOK || !strings.Contains(areaResponse.Body.String(), `"clientName":"Café Aurora"`) || strings.Contains(areaResponse.Body.String(), "reviewPath") {
		t.Fatalf("área pública inesperada: %d %s", areaResponse.Code, areaResponse.Body.String())
	}

	reviewRequest := httptest.NewRequest(http.MethodGet, "/api/client-areas/"+areaToken+"/posts/pos_01", nil)
	reviewResponse := httptest.NewRecorder()
	handler.ServeHTTP(reviewResponse, reviewRequest)
	if reviewResponse.Code != http.StatusOK || !strings.Contains(reviewResponse.Body.String(), `"title":"Manifesto de primavera"`) {
		t.Fatalf("revisão dentro da área falhou: %d %s", reviewResponse.Code, reviewResponse.Body.String())
	}

	individual := httptest.NewRequest(http.MethodGet, "/api/reviews/revisao-teste-cafe", nil)
	individualResponse := httptest.NewRecorder()
	handler.ServeHTTP(individualResponse, individual)
	if individualResponse.Code != http.StatusNotFound {
		t.Fatalf("rota de post individual ainda está pública: %d %s", individualResponse.Code, individualResponse.Body.String())
	}
}

func TestClientAreaReviewAcceptsCommentsAndFinalApprovalIsReadOnly(t *testing.T) {
	handler := testHandler().Routes()
	cookie := login(t, handler)
	areaToken := shareClient(t, handler, cookie, "cli_cafe")
	base := "/api/client-areas/" + areaToken + "/posts/pos_01/pieces/pos_01_peca_1"

	comment := httptest.NewRequest(http.MethodPost, base+"/comments", strings.NewReader(`{"author":"Cliente","text":"Aprovado."}`))
	comment.Header.Set("Content-Type", "application/json")
	commentResponse := httptest.NewRecorder()
	handler.ServeHTTP(commentResponse, comment)
	if commentResponse.Code != http.StatusCreated || !strings.Contains(commentResponse.Body.String(), `"authorRole":"client"`) {
		t.Fatalf("comentário da área falhou: %d %s", commentResponse.Code, commentResponse.Body.String())
	}

	decision := httptest.NewRequest(http.MethodPut, base+"/decision", strings.NewReader(`{"decision":"approved"}`))
	decision.Header.Set("Content-Type", "application/json")
	decisionResponse := httptest.NewRecorder()
	handler.ServeHTTP(decisionResponse, decision)
	if decisionResponse.Code != http.StatusOK || !strings.Contains(decisionResponse.Body.String(), `"status":"approved"`) {
		t.Fatalf("aprovação canônica falhou: %d %s", decisionResponse.Code, decisionResponse.Body.String())
	}

	commentAfterApproval := httptest.NewRequest(http.MethodPost, base+"/comments", strings.NewReader(`{"author":"Cliente","text":"Outro comentário"}`))
	commentAfterApproval.Header.Set("Content-Type", "application/json")
	commentAfterApprovalResponse := httptest.NewRecorder()
	handler.ServeHTTP(commentAfterApprovalResponse, commentAfterApproval)
	if commentAfterApprovalResponse.Code != http.StatusForbidden {
		t.Fatalf("comentário após aprovação foi aceito: %d %s", commentAfterApprovalResponse.Code, commentAfterApprovalResponse.Body.String())
	}
}

func TestWithdrawKeepsClientAreaShareAndHidesDraft(t *testing.T) {
	handler := testHandler().Routes()
	cookie := login(t, handler)
	areaToken := shareClient(t, handler, cookie, "cli_cafe")

	withdraw := httptest.NewRequest(http.MethodPost, "/api/posts/pos_01/withdraw-review", nil)
	withdraw.AddCookie(cookie)
	withdrawResponse := httptest.NewRecorder()
	handler.ServeHTTP(withdrawResponse, withdraw)
	if withdrawResponse.Code != http.StatusOK || !strings.Contains(withdrawResponse.Body.String(), `"status":"draft"`) {
		t.Fatalf("retirada canônica falhou: %d %s", withdrawResponse.Code, withdrawResponse.Body.String())
	}

	area := httptest.NewRequest(http.MethodGet, "/api/client-areas/"+areaToken, nil)
	areaResponse := httptest.NewRecorder()
	handler.ServeHTTP(areaResponse, area)
	if areaResponse.Code != http.StatusOK || strings.Contains(areaResponse.Body.String(), "Manifesto de primavera") {
		t.Fatalf("rascunho retirado continuou visível na área: %d %s", areaResponse.Code, areaResponse.Body.String())
	}

	resubmit := httptest.NewRequest(http.MethodPost, "/api/posts/pos_01/submit-review", nil)
	resubmit.AddCookie(cookie)
	resubmitResponse := httptest.NewRecorder()
	handler.ServeHTTP(resubmitResponse, resubmit)
	if resubmitResponse.Code != http.StatusOK || !strings.Contains(resubmitResponse.Body.String(), `"status":"in_review"`) {
		t.Fatalf("reenvio canônico falhou: %d %s", resubmitResponse.Code, resubmitResponse.Body.String())
	}

	review := httptest.NewRequest(http.MethodGet, "/api/client-areas/"+areaToken+"/posts/pos_01", nil)
	reviewResponse := httptest.NewRecorder()
	handler.ServeHTTP(reviewResponse, review)
	if reviewResponse.Code != http.StatusOK {
		t.Fatalf("área compartilhada não voltou a enxergar o post: %d %s", reviewResponse.Code, reviewResponse.Body.String())
	}
}

func TestCanonicalDirectUploadUsesEnglishMetadata(t *testing.T) {
	handler := testHandler().Routes()
	cookie := login(t, handler)
	request := httptest.NewRequest(http.MethodPost, "/api/uploads", strings.NewReader(`{"files":[{"contentType":"image/png","size":123}]}`))
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(cookie)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"temporaryKey":"`) || !strings.Contains(response.Body.String(), `"ticket":"`) || strings.Contains(response.Body.String(), "chaveTemporaria") {
		t.Fatalf("resposta de upload canônica inesperada: %d %s", response.Code, response.Body.String())
	}
}

func TestCanonicalClientRoutesRequireAuthentication(t *testing.T) {
	handler := testHandler().Routes()
	for _, path := range []string{"/api/clients/cli_cafe", "/api/posts/pos_01"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("%s deveria exigir autenticação: %d %s", path, response.Code, response.Body.String())
		}
	}
}

func TestClientAreaReviewDoesNotExposeTenant(t *testing.T) {
	handler := testHandler().Routes()
	cookie := login(t, handler)
	areaToken := shareClient(t, handler, cookie, "cli_cafe")
	request := httptest.NewRequest(http.MethodGet, "/api/client-areas/"+areaToken+"/posts/pos_01", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("esperava revisão pública: %d %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "ten_estudio_mare") {
		t.Fatal("revisão pública expôs tenant")
	}
}

func TestDeletedClientRevokesItsClientArea(t *testing.T) {
	handler := testHandler().Routes()
	cookie := login(t, handler)
	areaToken := shareClient(t, handler, cookie, "cli_cafe")
	request := httptest.NewRequest(http.MethodDelete, "/api/clients/cli_cafe", nil)
	request.AddCookie(cookie)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("exclusão inesperada: %d %s", response.Code, response.Body.String())
	}
	area := httptest.NewRequest(http.MethodGet, "/api/client-areas/"+areaToken, nil)
	areaResponse := httptest.NewRecorder()
	handler.ServeHTTP(areaResponse, area)
	if areaResponse.Code != http.StatusNotFound {
		t.Fatalf("área continuou pública após exclusão: %d %s", areaResponse.Code, areaResponse.Body.String())
	}
}

func TestDraftCannotBeReadThroughClientArea(t *testing.T) {
	repository := memory.NewEditorialRepository()
	identityModule := identity.New("uma-chave-de-teste-com-mais-de-32-caracteres", memory.NewIdentityRepository())
	media := application.NewMedia(memory.NewBlobStore(), identityModule)
	if err := repository.SavePost(context.Background(), domain.Post{ID: "draft-private", TenantID: "00000000-0000-4000-8000-000000000001", ClientID: "cli_cafe", ClientName: "Café Aurora", Title: "Rascunho privado", CategoryID: "cat_carrossel", Status: "draft"}); err != nil {
		t.Fatal(err)
	}
	handler := New(identityModule, application.NewEditorial(repository, repository, media), application.NewCategories(repository), media, "http://localhost:5173", "").Routes()
	cookie := login(t, handler)
	areaToken := shareClient(t, handler, cookie, "cli_cafe")
	request := httptest.NewRequest(http.MethodGet, "/api/client-areas/"+areaToken+"/posts/draft-private", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("rascunho foi exposto: %d %s", response.Code, response.Body.String())
	}
}
