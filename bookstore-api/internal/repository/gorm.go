package repository

import (
	"context"
	"errors"

	"github.com/lokeshchauhan2801/bookstore-api/internal/model"
	"github.com/lokeshchauhan2801/bookstore-api/internal/service"
	"gorm.io/gorm"
)

// mapErr turns GORM's not-found error into the service's sentinel error.
func mapErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return service.ErrNotFound
	}
	return err
}

// GormBookRepository stores books in PostgreSQL.
type GormBookRepository struct {
	db *gorm.DB
}

func NewGormBookRepository(db *gorm.DB) *GormBookRepository {
	return &GormBookRepository{db: db}
}

// List returns all books with their author, filtered by author name when
// author is not empty.
func (r *GormBookRepository) List(ctx context.Context, author string) ([]model.Book, error) {
	var books []model.Book
	q := r.db.WithContext(ctx).Joins("Author").Order("books.id")
	if author != "" {
		q = q.Where(`LOWER("Author".name) = LOWER(?)`, author)
	}
	if err := q.Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *GormBookRepository) Get(ctx context.Context, id uint) (model.Book, error) {
	var b model.Book
	err := r.db.WithContext(ctx).Preload("Author").First(&b, id).Error
	return b, mapErr(err)
}

func (r *GormBookRepository) Create(ctx context.Context, b model.Book) (model.Book, error) {
	if err := r.db.WithContext(ctx).Create(&b).Error; err != nil {
		return model.Book{}, err
	}
	return r.Get(ctx, b.ID)
}

func (r *GormBookRepository) Update(ctx context.Context, id uint, b model.Book) (model.Book, error) {
	var existing model.Book
	if err := r.db.WithContext(ctx).First(&existing, id).Error; err != nil {
		return model.Book{}, mapErr(err)
	}
	err := r.db.WithContext(ctx).Model(&existing).Updates(map[string]any{
		"title":     b.Title,
		"year":      b.Year,
		"author_id": b.AuthorID,
	}).Error
	if err != nil {
		return model.Book{}, err
	}
	return r.Get(ctx, id)
}

func (r *GormBookRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Book{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return service.ErrNotFound
	}
	return nil
}

// GormAuthorRepository stores authors in PostgreSQL.
type GormAuthorRepository struct {
	db *gorm.DB
}

func NewGormAuthorRepository(db *gorm.DB) *GormAuthorRepository {
	return &GormAuthorRepository{db: db}
}

func (r *GormAuthorRepository) Create(ctx context.Context, a model.Author) (model.Author, error) {
	err := r.db.WithContext(ctx).Create(&a).Error
	return a, err
}

// Get returns the author with all their books, loaded in one extra query.
func (r *GormAuthorRepository) Get(ctx context.Context, id uint) (model.Author, error) {
	var a model.Author
	err := r.db.WithContext(ctx).Preload("Books").First(&a, id).Error
	return a, mapErr(err)
}
