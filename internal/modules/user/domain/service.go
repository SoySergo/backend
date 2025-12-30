package userDomain

import (
	"context"
)

type UserService interface {
	Create(ctx context.Context, user *User) (*User, error)
	GetByID(ctx context.Context, id int) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id int) error
}

type OwnerService interface {
	GetOrCreateOwners(ctx context.Context, owners []OwnerEstateCreate) (map[uint64]int, error)
	GetPhone(ctx context.Context, id int) (string, error)
	GetOwner(ctx context.Context, id int) (*OwnerShortInfo, error)
}
