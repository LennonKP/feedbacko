// seed-demo only accepts a loopback database named feedbacko_demo.
package main

import (
	"context"
	"feedbacko/internal/adapters/postgres"
	"feedbacko/internal/collaboration"
	"feedbacko/internal/domain"
	"feedbacko/internal/identity"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"log"
	"os"
	"path/filepath"
	"time"
)

const demoSecret = "feedbacko-local-demo-secret-with-32-characters"
const password = "FeedbackoDemo2026!"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	raw := os.Getenv("DEMO_DATABASE_URL")
	if !demoDatabaseAllowed(raw) {
		return fmt.Errorf("DEMO_DATABASE_URL deve apontar para feedbacko_demo em loopback")
	}

	ctx := context.Background()
	pool, err := postgres.Open(ctx, raw)
	if err != nil {
		return err
	}
	defer pool.Close()
	if _, err = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS demo_seed_runs(version integer PRIMARY KEY,completed_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	var complete bool
	if err = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM demo_seed_runs WHERE version=1)`).Scan(&complete); err != nil {
		return err
	}
	if complete {
		log.Print("Cenários já existem; suas alterações foram preservadas.")
		return nil
	}
	var exists bool
	if err = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email='marina@feedbacko.test')`).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("a carga anterior não foi concluída; execute make demo-reset para recriar somente os dados fictícios")
	}

	store, err := minio.New("127.0.0.1:19000", &minio.Options{Creds: credentials.NewStaticV4("feedbacko", "feedbacko-demo-only", ""), Region: "us-east-1"})
	if err != nil {
		return err
	}
	found, err := store.BucketExists(ctx, "feedbacko-demo")
	if err != nil {
		return err
	}
	if !found {
		if err = store.MakeBucket(ctx, "feedbacko-demo", minio.MakeBucketOptions{}); err != nil {
			return err
		}
	}
	hash, err := identity.HashPassword(password)
	if err != nil {
		return err
	}
	users := map[string]string{}
	for _, u := range []struct{ key, name string }{{"marina", "Marina Costa"}, {"pedro", "Pedro Lima"}, {"ana", "Ana Martins"}, {"lucas", "Lucas Ferreira"}, {"bia", "Beatriz Rocha"}, {"convidado", "Conta sem time"}, {"expirado", "Rafael — plano vencido"}} {
		id := uuid.NewString()
		if _, err = pool.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,$2,$3,$4)`, id, u.name, u.key+"@feedbacko.test", hash); err != nil {
			return err
		}
		users[u.key] = id
	}
	for _, u := range []string{"marina", "bia", "expirado"} {
		if _, err = pool.Exec(ctx, `INSERT INTO subscriptions(user_id,plan_code) VALUES($1,'individual')`, users[u]); err != nil {
			return err
		}
	}
	repo := postgres.NewCollaborationRepository(pool)
	service := collaboration.New(repo, demoSecret, "http://localhost:5173")
	editorial := postgres.NewEditorialRepository(pool)
	team := func(owner, name string, people map[string]string) (collaboration.Team, error) {
		t, e := repo.CreateTeam(ctx, users[owner], name)
		if e != nil {
			return t, e
		}
		for person, role := range people {
			if _, e = pool.Exec(ctx, `INSERT INTO tenant_members(tenant_id,user_id,role) VALUES($1,$2,$3)`, t.ID, users[person], role); e != nil {
				return t, e
			}
		}
		return t, nil
	}
	cafe, err := team("marina", "Café Horizonte", map[string]string{"ana": "reviewer"})
	if err != nil {
		return err
	}
	lume, err := team("marina", "Lume · Equipe de marketing", map[string]string{"pedro": "creator", "ana": "reviewer", "lucas": "reviewer"})
	if err != nil {
		return err
	}
	aurora, err := team("bia", "Ateliê Aurora", map[string]string{})
	if err != nil {
		return err
	}
	expired, err := team("expirado", "Arquivo · Plano vencido", map[string]string{})
	if err != nil {
		return err
	}
	create := func(t collaboration.Team, title, asset string, day int) (domain.Post, error) {
		var client, category string
		if e := pool.QueryRow(ctx, `SELECT id::text FROM clients WHERE tenant_id=$1 LIMIT 1`, t.ID).Scan(&client); e != nil {
			return domain.Post{}, e
		}
		if e := pool.QueryRow(ctx, `SELECT id::text FROM categories WHERE tenant_id=$1 LIMIT 1`, t.ID).Scan(&category); e != nil {
			return domain.Post{}, e
		}
		key := "media--" + t.ID + "--" + uuid.NewString() + ".png"
		if _, e := store.FPutObject(ctx, "feedbacko-demo", key, filepath.Join("demo/assets", asset), minio.PutObjectOptions{ContentType: "image/png"}); e != nil {
			return domain.Post{}, e
		}
		now := time.Now().UTC()
		p := domain.Post{ID: uuid.NewString(), TenantID: t.ID, ClientID: client, CategoryID: category, CategoryName: "Geral", ClientName: t.Name, Title: title, Description: "Material fictício para explorar revisão, comentários e aprovação no Feedbacko.", Status: "draft", CreatedAt: now, UpdatedAt: now, DeliveryAt: now.AddDate(0, 0, day), Pieces: []domain.Piece{{ID: uuid.NewString(), Position: 1, ObjectKey: key, MediaPath: "/api/media/" + key, MediaType: "image/png", Description: "Direção de arte para avaliação. Todos os nomes e materiais são fictícios.", Decision: "pending", Comments: []domain.Comment{}}}}
		return p, editorial.SavePost(ctx, p)
	}
	start := func(owner string, t collaboration.Team, p domain.Post, reviewers []string, visibility string) (collaboration.Round, error) {
		ids := []string{}
		for _, r := range reviewers {
			ids = append(ids, users[r])
		}
		return repo.StartRound(ctx, users[owner], t.ID, p.ID, collaboration.RoundInput{Policy: "specific", Approvers: ids, Visibility: visibility})
	}
	if _, err = create(cafe, "Rascunho · Card de fim de semana", "cafe.png", 3); err != nil {
		return err
	}
	p, err := create(cafe, "Em revisão · Uma pausa para o café", "cafe.png", 1)
	if err != nil {
		return err
	}
	round, err := start("marina", cafe, p, []string{"ana"}, "team")
	if err != nil {
		return err
	}
	if err = repo.AddRoundComment(ctx, users["ana"], cafe.ID, round.ID, p.Pieces[0].ID, "Gostei das cores! Podemos dar mais destaque à chamada?"); err != nil {
		return err
	}
	p, err = create(cafe, "Histórico · Da primeira ideia à aprovação", "cafe.png", -1)
	if err != nil {
		return err
	}
	r1, err := start("marina", cafe, p, []string{"ana"}, "team")
	if err != nil {
		return err
	}
	for _, d := range []struct{ value, reason string }{{"approved", "A composição funciona bem."}, {"changes_requested", "Vamos trocar a chamada para algo mais pessoal."}} {
		if err = repo.Decide(ctx, users["ana"], cafe.ID, r1.ID, d.value, d.reason); err != nil {
			return err
		}
	}
	if err = repo.SetCycle(ctx, users["marina"], cafe.ID, p.ID, "draft"); err != nil {
		return err
	}
	replacement, err := create(cafe, "Auxiliar temporário", "cafe-v2.png", 1)
	if err != nil {
		return err
	}
	p.Pieces = replacement.Pieces
	for i := range p.Pieces {
		p.Pieces[i].ID = uuid.NewString()
	}
	p.UpdatedAt = time.Now().UTC()
	if err = editorial.SaveDraft(ctx, p); err != nil {
		return err
	}
	if _, err = pool.Exec(ctx, `DELETE FROM posts WHERE tenant_id=$1 AND id=$2`, cafe.ID, replacement.ID); err != nil {
		return err
	}
	r2, err := start("marina", cafe, p, []string{"ana"}, "team")
	if err != nil {
		return err
	}
	if err = repo.Decide(ctx, users["ana"], cafe.ID, r2.ID, "approved", "Agora sim! Mensagem aprovada para publicação."); err != nil {
		return err
	}
	p, err = create(lume, "Campanha · Aprovação de Ana e Lucas", "lume.png", 2)
	if err != nil {
		return err
	}
	r, err := start("marina", lume, p, []string{"ana", "lucas"}, "team")
	if err != nil {
		return err
	}
	if err = repo.Decide(ctx, users["ana"], lume.ID, r.ID, "approved", "A identidade da marca está correta."); err != nil {
		return err
	}
	if err = repo.AddRoundComment(ctx, users["pedro"], lume.ID, r.ID, p.Pieces[0].ID, "Lucas, falta sua avaliação da mensagem antes de fecharmos."); err != nil {
		return err
	}
	p, err = create(lume, "Restrita · Direção de arte confidencial", "aurora.png", 4)
	if err != nil {
		return err
	}
	if _, err = start("marina", lume, p, []string{"lucas"}, "specific"); err != nil {
		return err
	}
	p, err = create(lume, "Encerrada · Identidade aprovada", "aurora.png", -3)
	if err != nil {
		return err
	}
	r, err = start("marina", lume, p, []string{"ana", "lucas"}, "team")
	if err != nil {
		return err
	}
	for _, u := range []string{"ana", "lucas"} {
		if err = repo.Decide(ctx, users[u], lume.ID, r.ID, "approved", "Aprovado para entrega final."); err != nil {
			return err
		}
	}
	if err = repo.SetCycle(ctx, users["marina"], lume.ID, p.ID, "closed"); err != nil {
		return err
	}
	if _, err = create(aurora, "Projeto de outro estúdio · Não deve aparecer para Marina", "aurora.png", 5); err != nil {
		return err
	}
	p, err = create(expired, "Consulta · Conteúdo preservado após vencimento", "cafe.png", -5)
	if err != nil {
		return err
	}
	if _, err = start("expirado", expired, p, []string{"expirado"}, "team"); err != nil {
		return err
	}
	if _, err = pool.Exec(ctx, `UPDATE subscriptions SET starts_at=now()-interval '2 days',ends_at=now()-interval '1 day' WHERE user_id=$1`, users["expirado"]); err != nil {
		return err
	}
	for _, email := range []string{"novo@feedbacko.test", "convidado@feedbacko.test"} {
		if _, err = service.Invite(ctx, users["marina"], lume.ID, email, "reviewer"); err != nil {
			return err
		}
	}
	if _, err = pool.Exec(ctx, `INSERT INTO demo_seed_runs(version) VALUES(1)`); err != nil {
		return err
	}
	log.Print("Demonstração criada: 4 times, 8 entregas, contas com papéis diferentes e dois convites na fila. Senha das contas fictícias: " + password)
	return nil
}

func demoDatabaseAllowed(raw string) bool {
	if raw == "" {
		return false
	}
	config, err := pgxpool.ParseConfig(raw)
	if err != nil {
		return false
	}
	local := func(host string) bool { return host == "localhost" || host == "127.0.0.1" }
	if config.ConnConfig.Database != "feedbacko_demo" || !local(config.ConnConfig.Host) {
		return false
	}
	for _, fallback := range config.ConnConfig.Fallbacks {
		if !local(fallback.Host) {
			return false
		}
	}
	return true
}
