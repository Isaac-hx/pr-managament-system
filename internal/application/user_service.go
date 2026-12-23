package application

import (
	"context"
	"errors"
	"log/slog"
	"pr-management-system/internal/domain"

	"github.com/google/uuid"
)

type UserCommand struct {
	FullName string
	Role     domain.Role
}

type UserService struct {
	logger   *slog.Logger
	userRepo domain.UserRepository
}

func NewUserService(logger *slog.Logger, userRepo domain.UserRepository) *UserService {
	return &UserService{
		logger:   logger,
		userRepo: userRepo,
	}
}

func (s *UserService) CreateNewUser(ctx context.Context, cmd UserCommand) (*domain.User, error) {
	user, err := domain.NewUser(cmd.FullName, cmd.Role)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to create a user object", "error", err)
		return nil, err
	}

	isExistUser, err := s.userRepo.ExistByFullName(ctx, user.FullName)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to check existing fullname", "full_name", user.FullName, "error", err)
		return nil, err
	}
	if isExistUser {
		s.logger.WarnContext(ctx, "user already exist", "full_name", user.FullName)
		return nil, domain.ErrUserAlreadyExists
	}

	if err := s.userRepo.Save(ctx, user); err != nil {
		s.logger.ErrorContext(ctx, "failed to save user", "full_name", user.FullName, "error", err)
		return nil, err
	}

	s.logger.InfoContext(ctx, "success create a user", "user_id", user.UserID, "full_name", user.FullName)
	return user, nil
}

func (s *UserService) FindByUserID(ctx context.Context, UserID uuid.UUID) (*domain.User, error) {
	user, err := s.userRepo.FindByUserID(ctx, UserID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			s.logger.ErrorContext(ctx, "failed to read data, no rows match to user_id", "user_id", UserID, "error", err)
			return nil, err

		}
		s.logger.ErrorContext(ctx, "failed to read user_id", "user_id", UserID, "error", err)
		return nil, err
	}
	return user, nil

}

func (s *UserService) FindAllUsers(ctx context.Context, filter *domain.UserFilter) ([]*domain.User, error) {
	filter.UserFilter.Normalize()
	usersData, err := s.userRepo.FindAll(ctx, filter)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to find all users", "error", err)
		return nil, err
	}
	s.logger.InfoContext(ctx, "success find all users", "count", len(usersData))
	return usersData, nil
}
