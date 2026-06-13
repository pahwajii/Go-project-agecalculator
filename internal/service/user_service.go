package service

import (
	"context"
	"fmt"
	"time"

	"github.com/yourusername/age-calculator/internal/logger"
	"github.com/yourusername/age-calculator/internal/models"
	"github.com/yourusername/age-calculator/internal/repository"
	"go.uber.org/zap"
)

// UserService defines the interface for user business logic
type UserService interface {
	CreateUser(ctx context.Context, name string, dob string) (*models.User, error)
	GetUser(ctx context.Context, id int) (*models.User, error)
	GetAllUsers(ctx context.Context) ([]*models.User, error)
	GetAllUsersPaginated(ctx context.Context, limit, offset int) ([]*models.User, error)
	UpdateUser(ctx context.Context, id int, name string, dob string) (*models.User, error)
	DeleteUser(ctx context.Context, id int) error
	CalculateAge(dob time.Time) int
}

// DefaultUserService implements UserService
type DefaultUserService struct {
	repo repository.UserRepository
}

// NewDefaultUserService creates a new user service
func NewDefaultUserService(repo repository.UserRepository) UserService {
	return &DefaultUserService{repo: repo}
}

// CreateUser creates a new user
func (s *DefaultUserService) CreateUser(ctx context.Context, name string, dob string) (*models.User, error) {
	parsedDOB, err := time.Parse("2006-01-02", dob)
	if err != nil {
		logger.Warn("invalid date format", zap.String("dob", dob), zap.Error(err))
		return nil, fmt.Errorf("invalid date format: %w", err)
	}

	user, err := s.repo.CreateUser(ctx, name, parsedDOB)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetUser retrieves a user by ID and calculates age
func (s *DefaultUserService) GetUser(ctx context.Context, id int) (*models.User, error) {
	user, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}

	user.Age = s.CalculateAge(user.DOB)
	return user, nil
}

// GetAllUsers retrieves all users and calculates their ages
func (s *DefaultUserService) GetAllUsers(ctx context.Context) ([]*models.User, error) {
	users, err := s.repo.GetAllUsers(ctx)
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		user.Age = s.CalculateAge(user.DOB)
	}

	return users, nil
}

// GetAllUsersPaginated retrieves paginated users and calculates their ages
func (s *DefaultUserService) GetAllUsersPaginated(ctx context.Context, limit, offset int) ([]*models.User, error) {
	users, err := s.repo.GetAllUsersPaginated(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	for _, user := range users {
		user.Age = s.CalculateAge(user.DOB)
	}

	return users, nil
}

// UpdateUser updates a user
func (s *DefaultUserService) UpdateUser(ctx context.Context, id int, name string, dob string) (*models.User, error) {
	parsedDOB, err := time.Parse("2006-01-02", dob)
	if err != nil {
		logger.Warn("invalid date format", zap.String("dob", dob), zap.Error(err))
		return nil, fmt.Errorf("invalid date format: %w", err)
	}

	user, err := s.repo.UpdateUser(ctx, id, name, parsedDOB)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// DeleteUser deletes a user
func (s *DefaultUserService) DeleteUser(ctx context.Context, id int) error {
	return s.repo.DeleteUser(ctx, id)
}

// CalculateAge calculates age from date of birth
func (s *DefaultUserService) CalculateAge(dob time.Time) int {
	today := time.Now()
	age := today.Year() - dob.Year()

	// Adjust if birthday hasn't occurred this year
	if today.Month() < dob.Month() || (today.Month() == dob.Month() && today.Day() < dob.Day()) {
		age--
	}

	return age
}
