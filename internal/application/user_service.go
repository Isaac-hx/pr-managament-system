package application

import (
	"context"
	"errors"
	"log/slog"
	"pr-management-system/internal/domain"
	"uuid"
)

type UserCommand struct {
	FullName string
	Role     domain.Role
}

type Userservice struct {
	logger   *slog.Logger
	userRepo domain.UserRepository
}

func NewUserService(logger *slog.Logger, userRepo domain.UserRepository) *Userservice {
	return &Userservice{
		logger:   logger,
		userRepo: userRepo,
	}
}

func (s *Userservice) CreateNewUser(ctx context.Context, cmd UserCommand) (*domain.User, error) {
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

	s.logger.InfoContext(ctx, "success create a user", "user_id", user.UserId, "full_name", user.FullName)
	return user, nil
}

func (s *Userservice) FindByUserID(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	user, err := s.userRepo.FindByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			s.logger.ErrorContext(ctx, "failed to read data, no rows match to user_id", "user_id", userID, "error", err)
			return nil, err

		}
		s.logger.ErrorContext(ctx, "failed to read user_id", "user_id", userID, "error", err)
		return nil, err
	}
	return user, nil

}
