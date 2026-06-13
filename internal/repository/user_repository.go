package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	dbsqlc "github.com/yourusername/age-calculator/db/sqlc"
	"github.com/yourusername/age-calculator/internal/logger"
	"github.com/yourusername/age-calculator/internal/models"
	"go.uber.org/zap"
)

var ErrUserNotFound = errors.New("user not found")

// UserRepository defines the interface for user database operations
type UserRepository interface {
	CreateUser(ctx context.Context, name string, dob time.Time) (*models.User, error)
	GetUser(ctx context.Context, id int) (*models.User, error)
	GetAllUsers(ctx context.Context) ([]*models.User, error)
	GetAllUsersPaginated(ctx context.Context, limit, offset int) ([]*models.User, error)
	UpdateUser(ctx context.Context, id int, name string, dob time.Time) (*models.User, error)
	DeleteUser(ctx context.Context, id int) error
	UserExists(ctx context.Context, id int) (bool, error)
}

// PostgresUserRepository implements UserRepository for PostgreSQL
type PostgresUserRepository struct {
	queries *dbsqlc.Queries
}

// NewPostgresUserRepository creates a new PostgreSQL user repository
func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &PostgresUserRepository{queries: dbsqlc.New(db)}
}

func toModelUser(user dbsqlc.User) *models.User {
	return &models.User{
		ID:        int(user.ID),
		Name:      user.Name,
		DOB:       user.Dob,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

// CreateUser creates a new user
func (r *PostgresUserRepository) CreateUser(ctx context.Context, name string, dob time.Time) (*models.User, error) {
	user, err := r.queries.CreateUser(ctx, dbsqlc.CreateUserParams{Name: name, Dob: dob})
	if err != nil {
		logger.Error("failed to create user", zap.Error(err), zap.String("name", name))
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	logger.Info("user created successfully", zap.Int32("id", user.ID), zap.String("name", name))
	return toModelUser(user), nil
}

// GetUser retrieves a user by ID
func (r *PostgresUserRepository) GetUser(ctx context.Context, id int) (*models.User, error) {
	user, err := r.queries.GetUser(ctx, int32(id))
	if err != nil {
		if err == sql.ErrNoRows {
			logger.Warn("user not found", zap.Int("id", id))
			return nil, ErrUserNotFound
		}
		logger.Error("failed to get user", zap.Error(err), zap.Int("id", id))
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return toModelUser(user), nil
}

// GetAllUsers retrieves all users
func (r *PostgresUserRepository) GetAllUsers(ctx context.Context) ([]*models.User, error) {
	rows, err := r.queries.GetAllUsers(ctx)
	if err != nil {
		logger.Error("failed to get all users", zap.Error(err))
		return nil, fmt.Errorf("failed to get all users: %w", err)
	}

	users := make([]*models.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toModelUser(row))
	}

	logger.Info("retrieved all users", zap.Int("count", len(users)))
	return users, nil
}

// GetAllUsersPaginated retrieves all users with pagination
func (r *PostgresUserRepository) GetAllUsersPaginated(ctx context.Context, limit, offset int) ([]*models.User, error) {
	rows, err := r.queries.GetAllUsersPaginated(ctx, dbsqlc.GetAllUsersPaginatedParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		logger.Error("failed to get paginated users", zap.Error(err), zap.Int("limit", limit), zap.Int("offset", offset))
		return nil, fmt.Errorf("failed to get paginated users: %w", err)
	}

	users := make([]*models.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toModelUser(row))
	}

	return users, nil
}

// UpdateUser updates a user
func (r *PostgresUserRepository) UpdateUser(ctx context.Context, id int, name string, dob time.Time) (*models.User, error) {
	user, err := r.queries.UpdateUser(ctx, dbsqlc.UpdateUserParams{Name: name, Dob: dob, ID: int32(id)})
	if err != nil {
		if err == sql.ErrNoRows {
			logger.Warn("user not found for update", zap.Int("id", id))
			return nil, ErrUserNotFound
		}
		logger.Error("failed to update user", zap.Error(err), zap.Int("id", id))
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	logger.Info("user updated successfully", zap.Int("id", id))
	return toModelUser(user), nil
}

// DeleteUser deletes a user
func (r *PostgresUserRepository) DeleteUser(ctx context.Context, id int) error {
	rowsAffected, err := r.queries.DeleteUser(ctx, int32(id))
	if err != nil {
		logger.Error("failed to delete user", zap.Error(err), zap.Int("id", id))
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if rowsAffected == 0 {
		logger.Warn("user not found for deletion", zap.Int("id", id))
		return ErrUserNotFound
	}

	logger.Info("user deleted successfully", zap.Int("id", id))
	return nil
}

// UserExists checks if a user exists
func (r *PostgresUserRepository) UserExists(ctx context.Context, id int) (bool, error) {
	exists, err := r.queries.UserExists(ctx, int32(id))
	if err != nil {
		logger.Error("failed to check if user exists", zap.Error(err), zap.Int("id", id))
		return false, fmt.Errorf("failed to check if user exists: %w", err)
	}

	return exists, nil
}
