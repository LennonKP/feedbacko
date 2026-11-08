package httpapi

import (
	"encoding/json"
	"net/http"

	"feedbacko/internal/domain"
	"feedbacko/internal/identity"
)

// The English contract is the only public HTTP contract. User-facing text is
// still localized in pt-BR at the handler boundary.
type englishResponseWriter struct{ http.ResponseWriter }

func english(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(englishResponseWriter{ResponseWriter: w}, r)
	})
}

func isEnglishContract(w http.ResponseWriter) bool {
	_, ok := w.(englishResponseWriter)
	return ok
}

func writeCanonical(w http.ResponseWriter, status int, value any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(canonicalValue(value))
}

func canonicalValue(value any) any {
	switch item := value.(type) {
	case map[string]string:
		converted := make(map[string]any, len(item))
		for key, value := range item {
			converted[key] = value
		}
		return canonicalMap(converted)
	case domain.Client:
		return map[string]any{"id": item.ID, "name": item.Name, "contact": item.Contact, "postCount": item.PostCount, "createdAt": item.CreatedAt}
	case identity.Session:
		return map[string]any{"user": map[string]any{"id": item.User.ID, "name": item.User.Name, "email": item.User.Email}, "workspace": map[string]any{"id": item.Tenant.ID, "name": item.Tenant.Name, "role": item.Tenant.Role, "canWrite": item.Tenant.CanWrite}}
	case []domain.Client:
		result := make([]any, len(item))
		for i := range item {
			result[i] = canonicalValue(item[i])
		}
		return result
	case domain.Category:
		return map[string]any{"id": item.ID, "name": item.Name, "createdAt": item.CreatedAt}
	case []domain.Category:
		result := make([]any, len(item))
		for i := range item {
			result[i] = canonicalValue(item[i])
		}
		return result
	case domain.Post:
		return canonicalPost(item)
	case []domain.Post:
		result := make([]any, len(item))
		for i := range item {
			result[i] = canonicalPost(item[i])
		}
		return result
	case domain.Review:
		return canonicalReview(item)
	case domain.ClientArea:
		return canonicalArea(item)
	case map[string]any:
		return canonicalMap(item)
	default:
		return value
	}
}

func canonicalMap(input map[string]any) map[string]any {
	output := make(map[string]any, len(input))
	for key, value := range input {
		switch key {
		case "posts":
			if posts, ok := value.([]domain.Post); ok {
				output["posts"] = canonicalValue(posts)
				continue
			}
		case "clientes":
			if clients, ok := value.([]domain.Client); ok {
				output["clients"] = canonicalValue(clients)
				continue
			}
		case "categorias":
			if categories, ok := value.([]domain.Category); ok {
				output["categories"] = canonicalValue(categories)
				continue
			}
		case "uploads":
			if uploads, ok := value.([]map[string]any); ok {
				converted := make([]map[string]any, len(uploads))
				for i, upload := range uploads {
					converted[i] = canonicalUpload(upload)
				}
				output[key] = converted
				continue
			}
		case "link":
			if path, ok := value.(string); ok {
				output["link"] = englishPath(path)
			} else {
				output["link"] = value
			}
			continue
		case "erro":
			output["error"] = value
			continue
		case "codigo":
			output["code"] = value
			continue
		}
		output[key] = canonicalValue(value)
	}
	return output
}

func canonicalPost(post domain.Post) map[string]any {
	status := englishStatus(post.Status)
	if status != "draft" && post.ApprovalStatus != "" {
		switch post.ApprovalStatus {
		case "approved", "changes_requested":
			status = post.ApprovalStatus
		default:
			status = "in_review"
		}
	}

	pieces := make([]any, len(post.Pieces))
	for i := range post.Pieces {
		pieces[i] = canonicalPiece(post.Pieces[i])
	}
	return map[string]any{
		"id": post.ID, "clientId": post.ClientID, "clientName": post.ClientName,
		"title": post.Title, "description": post.Description, "categoryId": post.CategoryID, "categoryName": post.CategoryName,
		"status": status, "cycle": post.ReviewCycle, "approvalStatus": post.ApprovalStatus, "createdAt": post.CreatedAt,
		"deliveryAt": post.DeliveryAt, "updatedAt": post.UpdatedAt, "pieces": pieces,
	}
}

func canonicalReview(review domain.Review) map[string]any {
	pieces := make([]any, len(review.Pieces))
	for i := range review.Pieces {
		pieces[i] = canonicalPiece(review.Pieces[i])
	}
	return map[string]any{"id": review.PostID, "clientName": review.ClientName, "title": review.Title, "description": review.Description, "categoryName": review.CategoryName, "status": englishStatus(review.Status), "updatedAt": review.UpdatedAt, "pieces": pieces}
}

func canonicalPiece(piece domain.Piece) map[string]any {
	comments := make([]any, len(piece.Comments))
	for i, comment := range piece.Comments {
		comments[i] = map[string]any{"id": comment.ID, "author": comment.Author, "authorRole": englishRole(comment.AuthorRole), "parentId": comment.ParentID, "text": comment.Text, "resolved": comment.Resolved, "createdAt": comment.CreatedAt}
	}
	return map[string]any{"id": piece.ID, "position": piece.Position, "mediaPath": englishMediaPath(piece.MediaPath), "mediaType": piece.MediaType, "description": piece.Description, "decision": englishDecision(piece.Decision), "comments": comments}
}

func canonicalArea(area domain.ClientArea) map[string]any {
	posts := make([]map[string]any, len(area.Posts))
	for i, post := range area.Posts {
		posts[i] = map[string]any{"id": post.ID, "title": post.Title, "description": post.Description, "categoryName": post.CategoryName, "status": englishStatus(post.Status), "coverMedia": englishMediaPath(post.CoverMedia), "coverType": post.CoverType, "pieceCount": post.PieceCount, "deliveryAt": post.DeliveryAt, "updatedAt": post.UpdatedAt}
	}
	return map[string]any{"clientName": area.ClientName, "posts": posts}
}

func canonicalUpload(upload map[string]any) map[string]any {
	result := make(map[string]any, len(upload))
	for key, value := range upload {
		switch key {
		case "chaveTemporaria":
			result["temporaryKey"] = value
		case "comprovante":
			result["ticket"] = value
		case "tipo":
			result["contentType"] = value
		case "tamanho":
			result["size"] = value
		case "expiraEm":
			result["expiresAt"] = value
		default:
			result[key] = value
		}
	}
	return result
}

func englishStatus(status string) string {
	switch status {
	case "rascunho":
		return "draft"
	case "em_revisao":
		return "in_review"
	case "ajustes":
		return "changes_requested"
	case "aprovado":
		return "approved"
	default:
		return status
	}
}
func englishDecision(decision string) string {
	switch decision {
	case "pendente":
		return "pending"
	case "ajustes":
		return "changes_requested"
	case "aprovado":
		return "approved"
	default:
		return decision
	}
}
func englishRole(role string) string {
	if role == "cliente" {
		return "client"
	}
	return role
}
func englishPath(path string) string {
	if len(path) >= len("/revisao/") && path[:len("/revisao/")] == "/revisao/" {
		return "/review/" + path[len("/revisao/"):]
	}
	if len(path) >= len("/cliente/") && path[:len("/cliente/")] == "/cliente/" {
		return "/client/" + path[len("/cliente/"):]
	}
	return path
}

func englishMediaPath(path string) string {
	const legacy = "/api/arquivos/"
	if len(path) >= len(legacy) && path[:len(legacy)] == legacy {
		return "/api/media/" + path[len(legacy):]
	}
	return path
}
