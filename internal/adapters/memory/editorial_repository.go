package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"feedbacko/internal/application"
	"feedbacko/internal/domain"
)

var _ application.EditorialRepository = (*EditorialRepository)(nil)
var _ application.CategoryRepository = (*EditorialRepository)(nil)

// EditorialRepository is the in-memory output adapter used by tests.
type EditorialRepository struct {
	mu         sync.RWMutex
	clients    map[string]domain.Client
	categories map[string]domain.Category
	posts      map[string]domain.Post
	shares     map[string]string
}

func NewEditorialRepository() *EditorialRepository {
	repository := &EditorialRepository{clients: map[string]domain.Client{}, categories: map[string]domain.Category{}, posts: map[string]domain.Post{}, shares: map[string]string{}}
	repository.seed()
	return repository
}

func (r *EditorialRepository) Categories(_ context.Context, tenantID string) ([]domain.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := []domain.Category{}
	for _, category := range r.categories {
		if category.TenantID == tenantID {
			result = append(result, category)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

func (r *EditorialRepository) Category(_ context.Context, tenantID, categoryID string) (domain.Category, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	category, ok := r.categories[categoryID]
	if !ok || category.TenantID != tenantID {
		return domain.Category{}, domain.ErrNotFound
	}
	return category, nil
}

func (r *EditorialRepository) SaveCategory(_ context.Context, category domain.Category) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.categories {
		if existing.TenantID == category.TenantID && strings.EqualFold(existing.Name, category.Name) {
			return domain.ErrConflict
		}
	}
	r.categories[category.ID] = category
	return nil
}

func (r *EditorialRepository) EnsureClientShare(_ context.Context, tenantID, clientID, token string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	client, ok := r.clients[clientID]
	if !ok || client.TenantID != tenantID {
		return "", domain.ErrNotFound
	}
	if existing := r.shares[clientID]; existing != "" {
		return existing, nil
	}
	r.shares[clientID] = token
	return token, nil
}

func (r *EditorialRepository) ClientArea(_ context.Context, token string) (domain.ClientArea, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	clientID := ""
	for id, storedToken := range r.shares {
		if storedToken == token {
			clientID = id
			break
		}
	}
	client, ok := r.clients[clientID]
	if !ok {
		return domain.ClientArea{}, domain.ErrNotFound
	}
	visible := []domain.Post{}
	for _, post := range r.posts {
		if post.ClientID != clientID || (post.Status == "rascunho" || post.Status == "draft") {
			continue
		}
		visible = append(visible, post)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if visible[i].DeliveryAt.Equal(visible[j].DeliveryAt) {
			return visible[i].CreatedAt.After(visible[j].CreatedAt)
		}
		return visible[i].DeliveryAt.Before(visible[j].DeliveryAt)
	})
	area := domain.ClientArea{ClientName: client.Name, Posts: []domain.ClientAreaPost{}}
	for _, post := range visible {
		area.Posts = append(area.Posts, toClientAreaPost(post))
	}
	return area, nil
}

func (r *EditorialRepository) Clients(_ context.Context, tenantID string) ([]domain.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	clients := []domain.Client{}
	for _, client := range r.clients {
		if client.TenantID == tenantID {
			client.PostCount = r.postCount(client.ID)
			clients = append(clients, client)
		}
	}
	sort.Slice(clients, func(i, j int) bool { return clients[i].Name < clients[j].Name })
	return clients, nil
}

func (r *EditorialRepository) Client(_ context.Context, tenantID, clientID string) (domain.Client, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	client, ok := r.clients[clientID]
	if !ok || client.TenantID != tenantID {
		return domain.Client{}, domain.ErrNotFound
	}
	client.PostCount = r.postCount(client.ID)
	return client, nil
}

func (r *EditorialRepository) SaveClient(_ context.Context, client domain.Client) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clients[client.ID] = client
	return nil
}

func (r *EditorialRepository) UpdateClient(_ context.Context, client domain.Client) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.clients[client.ID]
	if !ok || stored.TenantID != client.TenantID {
		return domain.ErrNotFound
	}
	r.clients[client.ID] = client
	for id, post := range r.posts {
		if post.TenantID == client.TenantID && post.ClientID == client.ID {
			post.ClientName = client.Name
			r.posts[id] = post
		}
	}
	return nil
}

func (r *EditorialRepository) DeleteClient(_ context.Context, tenantID, clientID string) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	client, ok := r.clients[clientID]
	if !ok || client.TenantID != tenantID {
		return nil, domain.ErrNotFound
	}
	keys := []string{}
	for id, post := range r.posts {
		if post.TenantID != tenantID || post.ClientID != clientID {
			continue
		}
		for _, piece := range post.Pieces {
			keys = append(keys, piece.ObjectKey)
		}
		delete(r.posts, id)
	}
	delete(r.shares, clientID)
	delete(r.clients, clientID)
	return keys, nil
}

func (r *EditorialRepository) Posts(_ context.Context, tenantID string, filter domain.PostFilter) ([]domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	posts := []domain.Post{}
	for _, post := range r.posts {
		wrongClient := filter.ClientID != "" && post.ClientID != filter.ClientID
		wrongStatus := filter.Status != "" && !sameStatus(post.Status, filter.Status)
		wrongCategory := filter.CategoryID != "" && post.CategoryID != filter.CategoryID
		if post.TenantID != tenantID || wrongClient || wrongStatus || wrongCategory || !matchesView(post, filter.View, time.Now().UTC()) || !inside(post.CreatedAt, filter.CreatedFrom, filter.CreatedTo) || !inside(post.DeliveryAt, filter.DeliveryFrom, filter.DeliveryTo) {
			continue
		}
		posts = append(posts, clonePost(post))
	}
	sort.SliceStable(posts, func(i, j int) bool {
		if posts[i].DeliveryAt.Equal(posts[j].DeliveryAt) {
			return posts[i].CreatedAt.After(posts[j].CreatedAt)
		}
		return posts[i].DeliveryAt.Before(posts[j].DeliveryAt)
	})
	return posts, nil
}

func (r *EditorialRepository) SavePost(_ context.Context, post domain.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.posts[post.ID] = clonePost(post)
	return nil
}

func (r *EditorialRepository) DeletePost(_ context.Context, tenantID, postID string) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	post, ok := r.posts[postID]
	if !ok || post.TenantID != tenantID {
		return nil, domain.ErrNotFound
	}
	keys := make([]string, 0, len(post.Pieces))
	for _, piece := range post.Pieces {
		keys = append(keys, piece.ObjectKey)
	}
	delete(r.posts, postID)
	return keys, nil
}

func (r *EditorialRepository) Post(_ context.Context, tenantID, postID string) (domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	post, ok := r.posts[postID]
	if !ok || post.TenantID != tenantID {
		return domain.Post{}, domain.ErrNotFound
	}
	return clonePost(post), nil
}

func (r *EditorialRepository) SaveDraft(_ context.Context, post domain.Post) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.posts[post.ID]
	if !ok || stored.TenantID != post.TenantID {
		return domain.ErrNotFound
	}
	if !isDraftStatus(stored.Status) || !isDraftStatus(post.Status) {
		return domain.ErrForbidden
	}
	r.posts[post.ID] = clonePost(post)
	return nil
}

func (r *EditorialRepository) PublishReview(_ context.Context, tenantID, postID string, updatedAt time.Time) (domain.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	post, ok := r.posts[postID]
	if !ok || post.TenantID != tenantID {
		return domain.Post{}, domain.ErrNotFound
	}
	if post.Status != "rascunho" && post.Status != "draft" && post.Status != "ajustes" && post.Status != "changes_requested" {
		return domain.Post{}, domain.ErrForbidden
	}
	if len(post.Pieces) == 0 {
		return domain.Post{}, domain.ErrInvalid
	}
	if post.Status == "draft" || post.Status == "changes_requested" {
		post.Status = "in_review"
	} else {
		post.Status = "em_revisao"
	}
	post.ReviewToken = ""
	post.ReviewPath = ""
	post.UpdatedAt = updatedAt
	r.posts[postID] = clonePost(post)
	return clonePost(post), nil
}

func (r *EditorialRepository) WithdrawReview(_ context.Context, tenantID, postID string, updatedAt time.Time) (domain.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	post, ok := r.posts[postID]
	if !ok || post.TenantID != tenantID {
		return domain.Post{}, domain.ErrNotFound
	}
	if post.Status == "aprovado" || post.Status == "approved" {
		return domain.Post{}, domain.ErrForbidden
	}
	if post.Status != "em_revisao" && post.Status != "in_review" && post.Status != "ajustes" && post.Status != "changes_requested" {
		return domain.Post{}, domain.ErrForbidden
	}
	if post.Status == "in_review" || post.Status == "changes_requested" {
		post.Status = "draft"
	} else {
		post.Status = "rascunho"
	}
	post.ReviewToken = ""
	post.ReviewPath = ""
	post.UpdatedAt = updatedAt
	r.posts[postID] = clonePost(post)
	return clonePost(post), nil
}

func (r *EditorialRepository) ReviewPost(_ context.Context, token string) (domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, post := range r.posts {
		if post.ReviewToken == token && !isDraftStatus(post.Status) {
			return clonePost(post), nil
		}
	}
	return domain.Post{}, domain.ErrNotFound
}

func (r *EditorialRepository) ReviewPostInClientArea(_ context.Context, areaToken, postID string) (domain.Post, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	clientID := clientIDForArea(r.shares, areaToken)
	post, ok := r.posts[postID]
	if clientID == "" || !ok || post.ClientID != clientID || isDraftStatus(post.Status) {
		return domain.Post{}, domain.ErrNotFound
	}
	return clonePost(post), nil
}

func (r *EditorialRepository) UpdateReview(_ context.Context, token string, change func(*domain.Post) error) (domain.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, stored := range r.posts {
		if stored.ReviewToken != token {
			continue
		}
		post := clonePost(stored)
		if err := change(&post); err != nil {
			return domain.Post{}, err
		}
		r.posts[id] = clonePost(post)
		return post, nil
	}
	return domain.Post{}, domain.ErrNotFound
}

func (r *EditorialRepository) UpdateReviewInClientArea(_ context.Context, areaToken, postID string, change func(*domain.Post) error) (domain.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	clientID := clientIDForArea(r.shares, areaToken)
	stored, ok := r.posts[postID]
	if clientID == "" || !ok || stored.ClientID != clientID || isDraftStatus(stored.Status) {
		return domain.Post{}, domain.ErrNotFound
	}
	post := clonePost(stored)
	if err := change(&post); err != nil {
		return domain.Post{}, err
	}
	r.posts[postID] = clonePost(post)
	return post, nil
}

func (r *EditorialRepository) postCount(clientID string) int {
	count := 0
	for _, post := range r.posts {
		if post.ClientID == clientID {
			count++
		}
	}
	return count
}

func clientIDForArea(shares map[string]string, token string) string {
	for clientID, storedToken := range shares {
		if storedToken == token {
			return clientID
		}
	}
	return ""
}

func inside(value time.Time, from, to *time.Time) bool {
	if from != nil && value.Before(*from) {
		return false
	}
	return to == nil || !value.After(to.Add(24*time.Hour-time.Nanosecond))
}

func clonePost(post domain.Post) domain.Post {
	post.Pieces = append([]domain.Piece(nil), post.Pieces...)
	for index := range post.Pieces {
		post.Pieces[index].Comments = append([]domain.Comment(nil), post.Pieces[index].Comments...)
	}
	return post
}

func toClientAreaPost(post domain.Post) domain.ClientAreaPost {
	cover := ""
	if len(post.Pieces) > 0 {
		cover = post.Pieces[0].MediaPath
	}
	coverType := ""
	if len(post.Pieces) > 0 {
		coverType = post.Pieces[0].MediaType
	}
	return domain.ClientAreaPost{ID: post.ID, Title: post.Title, Description: post.Description, CategoryName: post.CategoryName, Status: post.Status, ReviewPath: post.ReviewPath, CoverMedia: cover, CoverType: coverType, PieceCount: len(post.Pieces), DeliveryAt: post.DeliveryAt, UpdatedAt: post.UpdatedAt}
}

func sameStatus(actual, expected string) bool {
	return actual == expected || (actual == "rascunho" && expected == "draft") || (actual == "draft" && expected == "rascunho") ||
		(actual == "em_revisao" && expected == "in_review") || (actual == "in_review" && expected == "em_revisao") ||
		(actual == "ajustes" && expected == "changes_requested") || (actual == "changes_requested" && expected == "ajustes") ||
		(actual == "aprovado" && expected == "approved") || (actual == "approved" && expected == "aprovado")
}

func isDraftStatus(status string) bool { return status == "rascunho" || status == "draft" }

func matchesView(post domain.Post, view string, now time.Time) bool {
	if view == "" || view == "all" {
		return true
	}
	approved := post.Status == "aprovado" || post.Status == "approved"
	switch view {
	case "needs_action":
		return post.Status == "rascunho" || post.Status == "draft" || post.Status == "ajustes" || post.Status == "changes_requested"
	case "waiting_client":
		return post.Status == "em_revisao" || post.Status == "in_review"
	case "upcoming":
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		end := start.AddDate(0, 0, 8)
		return !approved && !post.DeliveryAt.Before(start) && post.DeliveryAt.Before(end)
	case "overdue":
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		return !approved && post.DeliveryAt.Before(start)
	case "approved":
		return approved
	default:
		return false
	}
}
