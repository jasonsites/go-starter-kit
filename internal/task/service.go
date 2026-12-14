package task

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Task struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Input struct {
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type ListOptions struct {
	Limit, Offset int
}

var (
	ErrNotFound = errors.New("task not found")
	ErrTitle    = errors.New("title must contain 1 to 200 characters")
)

type Repository interface {
	Create(context.Context, uuid.UUID, Input) (Task, error)
	Get(context.Context, uuid.UUID) (Task, error)
	List(context.Context, ListOptions) ([]Task, error)
	Update(context.Context, uuid.UUID, Input) (Task, error)
	Delete(context.Context, uuid.UUID) error
}

type Service struct {
	repo  Repository
	newID func() (uuid.UUID, error)
}

func NewService(repo Repository, newID func() (uuid.UUID, error)) *Service {
	return &Service{repo: repo, newID: newID}
}

func (s *Service) Create(ctx context.Context, in Input) (Task, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || len([]rune(in.Title)) > 200 {
		return Task{}, ErrTitle
	}
	id, err := s.newID()
	if err != nil {
		return Task{}, err
	}
	return s.repo.Create(ctx, id, in)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, in Input) (Task, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || len([]rune(in.Title)) > 200 {
		return Task{}, ErrTitle
	}
	return s.repo.Update(ctx, id, in)
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (Task, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) List(ctx context.Context, opts ListOptions) ([]Task, error) {
	return s.repo.List(ctx, opts)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
