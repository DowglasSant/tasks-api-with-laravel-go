package tasks

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

type Task struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var ErrInvalidTitle = errors.New("O título deve ter de 1 a 255 caracteres.")

type Repository interface {
	List(ctx context.Context) ([]Task, error)
	Find(ctx context.Context, id int64) (Task, error)
	Create(ctx context.Context, title string, done bool) (Task, error)
	Update(ctx context.Context, id int64, title string, done bool) (Task, error)
	Delete(ctx context.Context, id int64) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]Task, error) {
	return s.repo.List(ctx)
}

func (s *Service) Find(ctx context.Context, id int64) (Task, error) {
	return s.repo.Find(ctx, id)
}

func (s *Service) Create(ctx context.Context, title string, done bool) (Task, error) {
	title, err := normalizeTitle(title)
	if err != nil {
		return Task{}, err
	}

	return s.repo.Create(ctx, title, done)
}

func (s *Service) Update(ctx context.Context, id int64, title string, done bool) (Task, error) {
	title, err := normalizeTitle(title)
	if err != nil {
		return Task{}, err
	}

	return s.repo.Update(ctx, id, title, done)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func normalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 255 {
		return "", ErrInvalidTitle
	}

	return title, nil
}
