package domain

import "time"

// Category is tenant-owned vocabulary used to classify creative deliveries.
type Category struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"-"`
	Name      string    `json:"nome"`
	CreatedAt time.Time `json:"criadaEm"`
}
