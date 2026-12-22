package repo

import (
	"context"
	"errors"
	"example.com/pz9-auth/internal/core"
	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("user not found")
var ErrEmailTaken = errors.New("email already in use")

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }
func (r *UserRepo) AutoMigrate() error  { return r.db.AutoMigrate(&core.User{}) }
func (r *UserRepo) Create(ctx context.Context, u *core.User) error {
	e := r.db.WithContext(ctx).Create(u).Error
	if errors.Is(e, gorm.ErrDuplicatedKey) {
		return ErrEmailTaken
	}
	return e
}
func (r *UserRepo) ByEmail(ctx context.Context, email string) (core.User, error) {
	var u core.User
	e := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return core.User{}, ErrUserNotFound
	}
	return u, e
}
