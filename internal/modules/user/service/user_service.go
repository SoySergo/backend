package userService

import (
	"context"

	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
)

type userServ struct {
	userRepo userDomain.UserRepository
}

func NewUserService(userRepo userDomain.UserRepository) userDomain.UserService {
	return &userServ{userRepo: userRepo}
}

func (s *userServ) Create(ctx context.Context, user *userDomain.User) (*userDomain.User, error) {
	return s.userRepo.Create(ctx, user)
}
func (s *userServ) GetByID(ctx context.Context, id int) (*userDomain.User, error) {
	return s.userRepo.GetByID(ctx, id)
}
func (s *userServ) GetByEmail(ctx context.Context, email string) (*userDomain.User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}
func (s *userServ) Update(ctx context.Context, user *userDomain.User) error {
	return s.userRepo.Update(ctx, user)
}
func (s *userServ) Delete(ctx context.Context, id int) error {
	return s.userRepo.Delete(ctx, id)
}
