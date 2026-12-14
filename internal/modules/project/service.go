package project

import (
	"context"
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var (
	validate    = validator.New()
	errName     = errors.New("Name must contain 1 to 200 characters")
	errNotFound = errors.New("Project not found")
)

type store interface {
	create(context.Context, uuid.UUID, input) (detail, error)
	get(context.Context, uuid.UUID, options) (detail, error)
	list(context.Context, int, int) ([]project, error)
}

type service struct {
	repo  store
	newID func() (uuid.UUID, error)
}

func (s *service) create(ctx context.Context, in input) (detail, error) {
	in.Name = strings.TrimSpace(in.Name)
	if validate.Struct(in) != nil || strings.ContainsRune(in.Name, 0) {
		return detail{}, errName
	}
	id, err := s.newID()
	if err != nil {
		return detail{}, err
	}
	return s.repo.create(ctx, id, in)
}

func (s *service) get(ctx context.Context, id uuid.UUID, opts options) (detail, error) {
	return s.repo.get(ctx, id, opts)
}

func (s *service) list(ctx context.Context, limit, offset int) ([]project, error) {
	return s.repo.list(ctx, limit, offset)
}
