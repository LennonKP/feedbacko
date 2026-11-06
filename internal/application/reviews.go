package application

import (
	"context"
	"strings"
	"time"

	"feedbacko/internal/domain"
)

type reviewUpdater func(func(*domain.Post) error) (domain.Post, error)

func (e *Editorial) Review(ctx context.Context, token string) (domain.Review, error) {
	post, err := e.repository.ReviewPost(ctx, token)
	if err != nil {
		return domain.Review{}, err
	}
	return toReview(post), nil
}

// ReviewInClientArea scopes a review to the stable client-area token and the
// post id. The post never needs its own share link.
func (e *Editorial) ReviewInClientArea(ctx context.Context, areaToken, postID string) (domain.Review, error) {
	post, err := e.repository.ReviewPostInClientArea(ctx, areaToken, postID)
	if err != nil {
		return domain.Review{}, err
	}
	return toReview(post), nil
}

func (e *Editorial) AddComment(ctx context.Context, token, pieceID, author, authorRole, authorTenantID, parentID, text string) (domain.Review, error) {
	return e.addComment(ctx, func(change func(*domain.Post) error) (domain.Post, error) {
		return e.repository.UpdateReview(ctx, token, change)
	}, pieceID, author, authorRole, authorTenantID, parentID, text)
}

func (e *Editorial) AddCommentInClientArea(ctx context.Context, areaToken, postID, pieceID, author, authorRole, authorTenantID, parentID, text string) (domain.Review, error) {
	return e.addComment(ctx, func(change func(*domain.Post) error) (domain.Post, error) {
		return e.repository.UpdateReviewInClientArea(ctx, areaToken, postID, change)
	}, pieceID, author, authorRole, authorTenantID, parentID, text)
}

func (e *Editorial) addComment(ctx context.Context, update reviewUpdater, pieceID, author, authorRole, authorTenantID, parentID, text string) (domain.Review, error) {
	text = strings.TrimSpace(text)
	if len(text) < 2 || (authorRole != "cliente" && authorRole != "designer") || (parentID != "" && authorRole != "designer") {
		return domain.Review{}, domain.ErrInvalid
	}
	post, err := update(func(post *domain.Post) error {
		if isApprovedStatus(post.Status) {
			return domain.ErrForbidden
		}
		if authorRole == "designer" && post.TenantID != authorTenantID {
			return domain.ErrForbidden
		}
		for index := range post.Pieces {
			if post.Pieces[index].ID == pieceID {
				if parentID != "" {
					found := false
					for _, comment := range post.Pieces[index].Comments {
						if comment.ID == parentID {
							found = true
							break
						}
					}
					if !found {
						return domain.ErrNotFound
					}
				}
				if strings.TrimSpace(author) == "" {
					author = "Cliente"
				}
				post.Pieces[index].Comments = append(post.Pieces[index].Comments, domain.Comment{ID: newID("com"), Author: strings.TrimSpace(author), AuthorRole: authorRole, ParentID: parentID, Text: text, CreatedAt: time.Now().UTC()})
				post.UpdatedAt = time.Now().UTC()
				return nil
			}
		}
		return domain.ErrNotFound
	})
	if err != nil {
		return domain.Review{}, err
	}
	return toReview(post), nil
}

func (e *Editorial) ResolveComment(ctx context.Context, tenantID, token, pieceID, commentID string, resolved bool) (domain.Review, error) {
	return e.resolveComment(ctx, func(change func(*domain.Post) error) (domain.Post, error) {
		return e.repository.UpdateReview(ctx, token, change)
	}, tenantID, pieceID, commentID, resolved)
}

func (e *Editorial) ResolveCommentInClientArea(ctx context.Context, tenantID, areaToken, postID, pieceID, commentID string, resolved bool) (domain.Review, error) {
	return e.resolveComment(ctx, func(change func(*domain.Post) error) (domain.Post, error) {
		return e.repository.UpdateReviewInClientArea(ctx, areaToken, postID, change)
	}, tenantID, pieceID, commentID, resolved)
}

func (e *Editorial) resolveComment(ctx context.Context, update reviewUpdater, tenantID, pieceID, commentID string, resolved bool) (domain.Review, error) {
	post, err := update(func(post *domain.Post) error {
		if isApprovedStatus(post.Status) {
			return domain.ErrForbidden
		}
		if post.TenantID != tenantID {
			return domain.ErrForbidden
		}
		for pieceIndex := range post.Pieces {
			if post.Pieces[pieceIndex].ID != pieceID {
				continue
			}
			for commentIndex := range post.Pieces[pieceIndex].Comments {
				if post.Pieces[pieceIndex].Comments[commentIndex].ID == commentID {
					post.Pieces[pieceIndex].Comments[commentIndex].Resolved = resolved
					post.UpdatedAt = time.Now().UTC()
					return nil
				}
			}
			return domain.ErrNotFound
		}
		return domain.ErrNotFound
	})
	if err != nil {
		return domain.Review{}, err
	}
	return toReview(post), nil
}

func (e *Editorial) Decide(ctx context.Context, token, pieceID, decision string) (domain.Review, error) {
	return e.decide(ctx, func(change func(*domain.Post) error) (domain.Post, error) {
		return e.repository.UpdateReview(ctx, token, change)
	}, pieceID, decision)
}

func (e *Editorial) DecideInClientArea(ctx context.Context, areaToken, postID, pieceID, decision string) (domain.Review, error) {
	return e.decide(ctx, func(change func(*domain.Post) error) (domain.Post, error) {
		return e.repository.UpdateReviewInClientArea(ctx, areaToken, postID, change)
	}, pieceID, decision)
}

func (e *Editorial) decide(ctx context.Context, update reviewUpdater, pieceID, decision string) (domain.Review, error) {
	if decision != "aprovado" && decision != "ajustes" && decision != "approved" && decision != "changes_requested" {
		return domain.Review{}, domain.ErrInvalid
	}
	post, err := update(func(post *domain.Post) error {
		if isApprovedStatus(post.Status) {
			return domain.ErrForbidden
		}
		index := pieceIndex(post.Pieces, pieceID)
		if index < 0 {
			return domain.ErrNotFound
		}
		if decision == "aprovado" || decision == "approved" {
			approvedDecision := decision
			if post.Status == "em_revisao" || post.Status == "ajustes" || post.Status == "rascunho" {
				approvedDecision = "aprovado"
			}
			for index := range post.Pieces {
				post.Pieces[index].Decision = approvedDecision
			}
			if approvedDecision == "approved" {
				post.Status = "approved"
			} else {
				post.Status = "aprovado"
			}
		} else {
			pieceDecision := decision
			if decision == "changes_requested" && (post.Status == "em_revisao" || post.Status == "ajustes" || post.Status == "rascunho") {
				pieceDecision = "ajustes"
			}
			post.Pieces[index].Decision = pieceDecision
			post.Status = deriveStatus(post.Pieces)
		}
		post.UpdatedAt = time.Now().UTC()
		return nil
	})
	if err != nil {
		return domain.Review{}, err
	}
	return toReview(post), nil
}

func hasApprovedPiece(pieces []domain.Piece) bool {
	for _, piece := range pieces {
		if piece.Decision == "aprovado" || piece.Decision == "approved" {
			return true
		}
	}
	return false
}

func toReview(post domain.Post) domain.Review {
	return domain.Review{PostID: post.ID, ClientName: post.ClientName, Title: post.Title, Description: post.Description, CategoryName: post.CategoryName, Status: post.Status, UpdatedAt: post.UpdatedAt, Pieces: post.Pieces}
}

func deriveStatus(pieces []domain.Piece) string {
	allApproved := true
	canonical := false
	for _, piece := range pieces {
		if piece.Decision == "changes_requested" {
			canonical = true
			return "changes_requested"
		}
		if piece.Decision == "ajustes" {
			return "ajustes"
		}
		if piece.Decision == "approved" {
			canonical = true
		}
		if piece.Decision != "aprovado" && piece.Decision != "approved" {
			allApproved = false
		}
	}
	if allApproved {
		if canonical {
			return "approved"
		}
		return "aprovado"
	}
	if canonical {
		return "in_review"
	}
	return "em_revisao"
}

func isApprovedStatus(status string) bool { return status == "aprovado" || status == "approved" }
