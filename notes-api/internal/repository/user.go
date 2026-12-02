package repository

import (
	"context"
	"errors"

	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
	"gorm.io/gorm"
)

// GormUserRepository stores users in PostgreSQL.
type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) *GormUserRepository {
	return &GormUserRepository{db: db}
}

// Create inserts the user. The unique index on email makes a duplicate fail
// even when two registrations race; that failure becomes ErrEmailTaken.
func (r *GormUserRepository) Create(ctx context.Context, u model.User) (model.User, error) {
	err := r.db.WithContext(ctx).Create(&u).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return model.User{}, service.ErrEmailTaken
	}
	return u, err
}

func (r *GormUserRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	var u model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, service.ErrNotFound
	}
	return u, err
}
