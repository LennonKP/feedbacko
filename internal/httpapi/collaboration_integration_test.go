package httpapi_test

import (
	"context"
	"encoding/json"
	"feedbacko/internal/adapters/memory"
	"feedbacko/internal/adapters/postgres"
	"feedbacko/internal/application"
	"feedbacko/internal/collaboration"
	"feedbacko/internal/domain"
	"feedbacko/internal/httpapi"
	"feedbacko/internal/identity"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestTeamHTTPFlowEnforcesRoleVisibilityAndSessionSwitch(t *testing.T) {
	ctx := context.Background()
	pool := isolatedDatabase(t)
	var err error
	owner := uuid.NewString()
	email := owner + "@example.com"
	hash, _ := identity.HashPassword("a-test-password-123")
	if _, err = pool.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,'Dona',$2,$3)`, owner, email, hash); err != nil {
		t.Fatal(err)
	}
	pool.Exec(ctx, `INSERT INTO subscriptions(user_id,plan_code) VALUES($1,'individual')`, owner)
	repo := postgres.NewCollaborationRepository(pool)
	service := collaboration.New(repo, "http-test-secret", "https://example.com")
	team, err := repo.CreateTeam(ctx, owner, "Primeiro time")
	if err != nil {
		t.Fatal(err)
	}
	second, err := repo.CreateTeam(ctx, owner, "Segundo time")
	if err != nil {
		t.Fatal(err)
	}
	var invited string
	defer func() {
		pool.Exec(ctx, `DELETE FROM tenants WHERE owner_id=$1`, owner)
		pool.Exec(ctx, `DELETE FROM subscriptions WHERE user_id=$1`, owner)
		pool.Exec(ctx, `DELETE FROM users WHERE id=$1 OR id=NULLIF($2,'')::uuid`, owner, invited)
	}()
	auth := identity.New("http-test-secret", postgres.NewIdentityRepository(pool))
	media := application.NewMedia(memory.NewBlobStore(), auth)
	media.RetainBlob = repo.RetainBlob
	editorial := postgres.NewEditorialRepository(pool)
	cats := postgres.NewCategoryRepository(pool)
	handler := httpapi.New(auth, application.NewEditorial(editorial, cats, media), application.NewCategories(cats), media, "https://example.com", "").WithCollaboration(service).Routes()
	call := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if cookie != nil {
			r.AddCookie(cookie)
		}
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	w := call("POST", "/api/auth/login", `{"email":"`+email+`","password":"a-test-password-123"}`, nil)
	if w.Code != 200 {
		t.Fatalf("login: %d %s", w.Code, w.Body)
	}
	cookie := w.Result().Cookies()[0]
	w = call("POST", "/api/teams/"+team.ID+"/select", `{}`, cookie)
	if w.Code != 200 {
		t.Fatalf("select: %d %s", w.Code, w.Body)
	}
	cookie = w.Result().Cookies()[0]
	w = call("GET", "/api/teams", "", cookie)
	if w.Code != 200 || !strings.Contains(w.Body.String(), second.ID) {
		t.Fatalf("teams: %d %s", w.Code, w.Body)
	}
	guestEmail := uuid.NewString() + "@example.com"
	token := "http-test-invitation-bearer-token"
	token = strings.Repeat("x", 43)
	i, err := repo.SaveInvitation(ctx, owner, team.ID, guestEmail, "reviewer", collaboration.TokenHash(token), []byte("unused-for-this-http-test"))
	if err != nil {
		t.Fatal(err)
	}
	_ = i
	w = call("POST", "/api/invitations/accept", `{"token":"`+token+`","name":"Cliente","password":"a-client-password-123"}`, nil)
	if w.Code != 200 {
		t.Fatalf("signup: %d %s", w.Code, w.Body)
	}
	guestCookie := w.Result().Cookies()[0]
	var session struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
		Workspace struct {
			Role string `json:"role"`
		} `json:"workspace"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	invited = session.User.ID
	if session.Workspace.Role != "reviewer" {
		t.Fatalf("role missing: %s", w.Body)
	}
	w = call("POST", "/api/clients", `{"name":"Forbidden"}`, guestCookie)
	if w.Code != 403 {
		t.Fatalf("reviewer created client: %d %s", w.Code, w.Body)
	}
	w = call("POST", "/api/teams/"+second.ID+"/select", `{}`, guestCookie)
	if w.Code != 404 {
		t.Fatalf("foreign team: %d %s", w.Code, w.Body)
	}
	var client, category string
	pool.QueryRow(ctx, `SELECT id::text FROM clients WHERE tenant_id=$1`, team.ID).Scan(&client)
	pool.QueryRow(ctx, `SELECT id::text FROM categories WHERE tenant_id=$1`, team.ID).Scan(&category)
	p := domain.Post{ID: uuid.NewString(), TenantID: team.ID, ClientID: client, CategoryID: category, Title: "Criativo", Status: "draft", CreatedAt: time.Now(), UpdatedAt: time.Now(), DeliveryAt: time.Now(), Pieces: []domain.Piece{{ID: uuid.NewString(), Position: 1, ObjectKey: "http-test.png", MediaType: "image/png"}}}
	if err = editorial.SavePost(ctx, p); err != nil {
		t.Fatal(err)
	}
	w = call("GET", "/api/team-posts", "", guestCookie)
	if w.Code != 200 || strings.Contains(w.Body.String(), p.ID) {
		t.Fatalf("draft visible to reviewer: %d %s", w.Code, w.Body)
	}
	w = call("POST", "/api/team-posts/"+p.ID+"/rounds", `{"policy":"specific","approvers":["`+invited+`"],"visibility":"specific","viewers":[]}`, cookie)
	if w.Code != 201 {
		t.Fatalf("start: %d %s", w.Code, w.Body)
	}
	var round struct {
		ID string `json:"id"`
	}
	json.Unmarshal(w.Body.Bytes(), &round)
	for _, decision := range []string{"approved", "changes_requested"} {
		w = call("POST", "/api/rounds/"+round.ID+"/decisions", `{"decision":"`+decision+`","reason":"Parecer"}`, guestCookie)
		if w.Code != 204 {
			t.Fatalf("decision: %d %s", w.Code, w.Body)
		}
		w = call("GET", "/api/team-posts", "", guestCookie)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"`+decision+`"`) {
			t.Fatalf("projection: %d %s", w.Code, w.Body)
		}
	}
	w = call("POST", "/api/rounds/"+round.ID+"/decisions", `{"decision":"approved"}`, cookie)
	if w.Code != 403 {
		t.Fatalf("owner voted without designation: %d %s", w.Code, w.Body)
	}
	// Revocation is checked against the current membership, even with a still-valid JWT.
	if err = repo.RemoveMember(ctx, owner, team.ID, invited); err != nil {
		t.Fatal(err)
	}
	w = call("GET", "/api/team-posts", "", guestCookie)
	if w.Code != 401 {
		t.Fatalf("removed member session: %d %s", w.Code, w.Body)
	}
}

// Each integration test owns a schema, including its mail queue and migration history.
func isolatedDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable TEST_DATABASE_URL")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec(ctx, `CREATE SCHEMA `+schema); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(); admin.Exec(ctx, `DROP SCHEMA `+schema+` CASCADE`); admin.Close() })
	files, err := os.ReadDir("../../db/migrations")
	if err != nil {
		files, err = os.ReadDir("../../../db/migrations")
	}
	if err != nil {
		t.Fatal(err)
	}
	directory := "../../db/migrations"
	if _, err = os.Stat(directory); err != nil {
		directory = "../../../db/migrations"
	}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}
		sql, err := os.ReadFile(directory + "/" + file.Name())
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("migration %s: %v", file.Name(), err)
		}
	}
	return pool
}
