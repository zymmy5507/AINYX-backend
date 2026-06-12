package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/varun/ainyx-backend/internal/logger"
	"github.com/varun/ainyx-backend/internal/models"
	"github.com/varun/ainyx-backend/internal/repository"
)

const dobLayout = "2006-01-02"

// UserService contains the business-logic layer for the users domain.
// It sits between the HTTP handler and the repository, so each layer has
// a single, well-defined responsibility.
type UserService struct {
	repo repository.UserRepository
	log  *zap.Logger
}

// NewUserService constructs a UserService with its dependencies injected.
func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
		log:  logger.Get(),
	}
}

// CreateUser validates the DOB string, persists the new user, and returns
// a trimmed API response (no age on create, matching the spec).
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dobLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	s.log.Info("creating user", zap.String("name", req.Name), zap.String("dob", req.DOB))

	u, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		s.log.Error("failed to create user", zap.Error(err))
		return models.UserResponse{}, err
	}

	s.log.Info("user created", zap.Int64("id", u.ID))
	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.Dob.Format(dobLayout),
	}, nil
}

// GetUserByID fetches a user and attaches a dynamically-calculated age.
func (s *UserService) GetUserByID(ctx context.Context, id int64) (models.UserDetailResponse, error) {
	s.log.Info("fetching user", zap.Int64("id", id))

	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserDetailResponse{}, err
	}

	return models.UserDetailResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.Dob.Format(dobLayout),
		Age:  models.CalculateAge(u.Dob),
	}, nil
}

// UpdateUser replaces the name and DOB of an existing user.
func (s *UserService) UpdateUser(ctx context.Context, id int64, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dobLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	s.log.Info("updating user", zap.Int64("id", id))

	u, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		s.log.Error("failed to update user", zap.Int64("id", id), zap.Error(err))
		return models.UserResponse{}, err
	}

	s.log.Info("user updated", zap.Int64("id", id))
	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.Dob.Format(dobLayout),
	}, nil
}

// DeleteUser removes a user row from the database.
func (s *UserService) DeleteUser(ctx context.Context, id int64) error {
	s.log.Info("deleting user", zap.Int64("id", id))
	err := s.repo.Delete(ctx, id)
	if err != nil {
		s.log.Error("failed to delete user", zap.Int64("id", id), zap.Error(err))
		return err
	}
	s.log.Info("user deleted", zap.Int64("id", id))
	return nil
}

// ListUsers returns a paginated list of users with calculated ages.
func (s *UserService) ListUsers(ctx context.Context, page, pageSize int) ([]models.UserDetailResponse, int64, error) {
	if pageSize <= 0 {
		pageSize = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := int32((page - 1) * pageSize)

	s.log.Info("listing users", zap.Int("page", page), zap.Int("page_size", pageSize))

	users, err := s.repo.List(ctx, int32(pageSize), offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	resp := make([]models.UserDetailResponse, len(users))
	for i, u := range users {
		resp[i] = models.UserDetailResponse{
			ID:   u.ID,
			Name: u.Name,
			DOB:  u.Dob.Format(dobLayout),
			Age:  models.CalculateAge(u.Dob),
		}
	}
	return resp, total, nil
}
