package todo

import (
	"errors"
	"strings"

	"my-project/user"
)

type Service interface {
	CreateTodo(dto CreateTodoDTO) (*Todo, error)
	ListTodos() ([]Todo, error)
	ListTodosByUser(userID int64) ([]Todo, error)
	ToggleTodo(id int64) (*Todo, error)
	DeleteTodo(id int64) error
}

type todoService struct {
	repo     Repository
	userRepo user.Repository
}

func NewService(repo Repository, userRepo user.Repository) Service {
	return &todoService{repo: repo, userRepo: userRepo}
}

func (s *todoService) CreateTodo(dto CreateTodoDTO) (*Todo, error) {
	dto.Title = strings.TrimSpace(dto.Title)

	if dto.UserID <= 0 {
		return nil, errors.New("valid user_id is required")
	}

	if len(dto.Title) < 3 {
		return nil, errors.New("title must be at least 3 characters long")
	}

	// Verify target user actually exists
	_, err := s.userRepo.GetByID(dto.UserID)
	if err != nil {
		return nil, errors.New("user does not exist")
	}

	return s.repo.Create(dto)
}

func (s *todoService) ListTodos() ([]Todo, error) {
	return s.repo.GetAll()
}

func (s *todoService) ListTodosByUser(userID int64) ([]Todo, error) {
	if userID <= 0 {
		return nil, errors.New("invalid user ID")
	}
	return s.repo.GetByUserID(userID)
}

func (s *todoService) ToggleTodo(id int64) (*Todo, error) {
	if id <= 0 {
		return nil, errors.New("invalid todo ID")
	}
	return s.repo.Toggle(id)
}

func (s *todoService) DeleteTodo(id int64) error {
	if id <= 0 {
		return errors.New("invalid todo ID")
	}
	deleted, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	if !deleted {
		return errors.New("todo not found")
	}
	return nil
}