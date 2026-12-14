package task

import (
	"context"

	"github.com/google/uuid"
)

type store interface {
	create(context.Context, *uuid.UUID, Input) (Task, error)
	get(context.Context, uuid.UUID) (Task, error)
	list(context.Context, listOptions) ([]Task, error)
	update(context.Context, uuid.UUID, Input) (Task, error)
	delete(context.Context, uuid.UUID) error
}

type service struct{ repo store }

func (s *service) create(ctx context.Context, projectID *uuid.UUID, in Input) (Task, error) {
	return s.repo.create(ctx, projectID, in)
}

func (s *service) update(ctx context.Context, id uuid.UUID, in Input) (Task, error) {
	if err := in.normalize(); err != nil {
		return Task{}, err
	}
	return s.repo.update(ctx, id, in)
}

func (s *service) get(ctx context.Context, id uuid.UUID) (Task, error) {
	return s.repo.get(ctx, id)
}

func (s *service) list(ctx context.Context, opts listOptions) ([]Task, error) {
	return s.repo.list(ctx, opts)
}

func (s *service) delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.delete(ctx, id)
}
