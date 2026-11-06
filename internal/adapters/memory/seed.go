package memory

import (
	"fmt"
	"time"

	"feedbacko/internal/domain"
)

func (r *EditorialRepository) seed() {
	tenantID, now := "00000000-0000-4000-8000-000000000001", time.Now().UTC()
	clients := []domain.Client{
		{ID: "cli_cafe", TenantID: tenantID, Name: "Café Aurora", Contact: "Carla", CreatedAt: now.AddDate(0, -5, 0)},
		{ID: "cli_casa", TenantID: tenantID, Name: "Casa Nativa", Contact: "Renata", CreatedAt: now.AddDate(0, -3, 0)},
		{ID: "cli_orbe", TenantID: tenantID, Name: "Orbe Studio", Contact: "Caio", CreatedAt: now.AddDate(0, -2, 0)},
	}
	for _, client := range clients {
		r.clients[client.ID] = client
	}
	categories := []domain.Category{
		{ID: "cat_carrossel", TenantID: tenantID, Name: "Carrossel", CreatedAt: now},
		{ID: "cat_estatico", TenantID: tenantID, Name: "Post estático", CreatedAt: now},
		{ID: "cat_reels", TenantID: tenantID, Name: "Reels", CreatedAt: now},
	}
	for _, category := range categories {
		r.categories[category.ID] = category
	}
	posts := []domain.Post{
		seedPost("pos_01", tenantID, clients[0], categories[0], "Manifesto de primavera", "em_revisao", "revisao-teste-cafe", now.Add(-28*time.Minute), now.AddDate(0, 0, 2), 3),
		seedPost("pos_02", tenantID, clients[1], categories[1], "Semana do design brasileiro", "ajustes", "revisao-teste-casa", now.Add(-72*time.Hour), now.AddDate(0, 0, -1), 1),
		seedPost("pos_03", tenantID, clients[2], categories[2], "Coleção movimento", "aprovado", "revisao-teste-orbe", now.Add(-7*24*time.Hour), now.AddDate(0, 0, 5), 2),
	}
	for _, post := range posts {
		if post.Status == "aprovado" {
			for index := range post.Pieces {
				post.Pieces[index].Decision = "aprovado"
			}
		}
		r.posts[post.ID] = post
	}
}

func seedPost(id, tenantID string, client domain.Client, category domain.Category, title, status, token string, createdAt, deliveryAt time.Time, pieceCount int) domain.Post {
	pieces := make([]domain.Piece, pieceCount)
	for index := range pieces {
		pieces[index] = domain.Piece{ID: fmt.Sprintf("%s_peca_%d", id, index+1), Position: index + 1, ObjectKey: fmt.Sprintf("%s-%d.webp", id, index+1), MediaPath: fmt.Sprintf("/api/arquivos/%s-%d.webp", id, index+1), MediaType: "image/webp", Decision: "pendente", Comments: []domain.Comment{}}
	}
	return domain.Post{ID: id, TenantID: tenantID, ClientID: client.ID, ClientName: client.Name, CategoryID: category.ID, CategoryName: category.Name, Title: title, Status: status, ReviewToken: token, ReviewPath: "/revisao/" + token, CreatedAt: createdAt, DeliveryAt: deliveryAt, UpdatedAt: createdAt, Pieces: pieces}
}
