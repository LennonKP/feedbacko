package domain

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("não encontrado")
var ErrInvalid = errors.New("dados inválidos")
var ErrForbidden = errors.New("ação não permitida")
var ErrConflict = errors.New("conflito")

type Client struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"-"`
	Name      string    `json:"nome"`
	Contact   string    `json:"contato,omitempty"`
	PostCount int       `json:"quantidadePosts"`
	CreatedAt time.Time `json:"criadoEm"`
}

type Post struct {
	ReviewCycle    string    `json:"reviewCycle,omitempty"`
	ApprovalStatus string    `json:"approvalStatus,omitempty"`
	ID             string    `json:"id"`
	TenantID       string    `json:"-"`
	ClientID       string    `json:"clienteId"`
	ClientName     string    `json:"cliente"`
	Title          string    `json:"titulo"`
	Description    string    `json:"descricao,omitempty"`
	CategoryID     string    `json:"categoriaId"`
	CategoryName   string    `json:"categoria"`
	Status         string    `json:"status"`
	ReviewToken    string    `json:"-"`
	ReviewPath     string    `json:"linkRevisao,omitempty"`
	CreatedAt      time.Time `json:"criadoEm"`
	DeliveryAt     time.Time `json:"entregaEm"`
	UpdatedAt      time.Time `json:"atualizadoEm"`
	Pieces         []Piece   `json:"pecas"`
}

type Piece struct {
	ID          string    `json:"id"`
	Position    int       `json:"posicao"`
	ObjectKey   string    `json:"-"`
	MediaPath   string    `json:"arquivo"`
	MediaType   string    `json:"tipoMidia"`
	Description string    `json:"descricao,omitempty"`
	Decision    string    `json:"decisao"`
	Comments    []Comment `json:"comentarios"`
}

type Comment struct {
	ID         string    `json:"id"`
	Author     string    `json:"autor"`
	AuthorRole string    `json:"papelAutor"`
	ParentID   string    `json:"respostaA,omitempty"`
	Text       string    `json:"texto"`
	Resolved   bool      `json:"resolvido"`
	CreatedAt  time.Time `json:"criadoEm"`
}

type Review struct {
	PostID       string    `json:"id"`
	ClientName   string    `json:"cliente"`
	Title        string    `json:"titulo"`
	Description  string    `json:"descricao,omitempty"`
	CategoryName string    `json:"categoria"`
	Status       string    `json:"status"`
	UpdatedAt    time.Time `json:"atualizadoEm"`
	Pieces       []Piece   `json:"pecas"`
}

type ClientArea struct {
	ClientName string           `json:"cliente"`
	Posts      []ClientAreaPost `json:"posts"`
}

type ClientAreaPost struct {
	ID           string    `json:"id"`
	Title        string    `json:"titulo"`
	Description  string    `json:"descricao,omitempty"`
	CategoryName string    `json:"categoria"`
	Status       string    `json:"status"`
	ReviewPath   string    `json:"linkRevisao"`
	CoverMedia   string    `json:"capa,omitempty"`
	CoverType    string    `json:"tipoCapa,omitempty"`
	PieceCount   int       `json:"quantidadePecas"`
	DeliveryAt   time.Time `json:"entregaEm"`
	UpdatedAt    time.Time `json:"atualizadoEm"`
}

type PostFilter struct {
	// View is the semantic dashboard queue. Status and date ranges remain
	// available as compatibility filters for older API consumers.
	View                                             string
	Status                                           string
	ClientID                                         string
	CategoryID                                       string
	CreatedFrom, CreatedTo, DeliveryFrom, DeliveryTo *time.Time
}

type NewClient struct{ Name, Contact string }
