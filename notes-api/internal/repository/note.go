package repository

import (
	"context"
	"errors"

	"github.com/lokeshchauhan2801/notes-api/internal/model"
	"github.com/lokeshchauhan2801/notes-api/internal/service"
	"gorm.io/gorm"
)

// GormNoteRepository stores notes in PostgreSQL.
type GormNoteRepository struct {
	db *gorm.DB
}

func NewGormNoteRepository(db *gorm.DB) *GormNoteRepository {
	return &GormNoteRepository{db: db}
}

// noteOrders is the allow-list for ?sort=. ORDER BY cannot use a ? parameter,
// so user input only ever picks one of these fixed strings.
var noteOrders = map[string]string{
	service.SortNewest: "created_at DESC, id DESC",
	service.SortOldest: "created_at ASC, id ASC",
	service.SortTitle:  "title ASC, id ASC",
}

// List returns the user's notes in the given order (newest first by default).
// When search is not empty, only notes whose title contains it
// (case-insensitive) are returned. The search text is sent as a bound
// parameter, never concatenated into the SQL.
func (r *GormNoteRepository) List(ctx context.Context, userID uint, search, sort string) ([]model.Note, error) {
	order, ok := noteOrders[sort]
	if !ok {
		order = noteOrders[service.SortNewest]
	}
	var notes []model.Note
	q := r.db.WithContext(ctx).Where("user_id = ?", userID).Order(order)
	if search != "" {
		q = q.Where("title ILIKE ?", "%"+search+"%")
	}
	if err := q.Find(&notes).Error; err != nil {
		return nil, err
	}
	return notes, nil
}

func (r *GormNoteRepository) Get(ctx context.Context, id uint) (model.Note, error) {
	var n model.Note
	err := r.db.WithContext(ctx).First(&n, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Note{}, service.ErrNotFound
	}
	return n, err
}

func (r *GormNoteRepository) Create(ctx context.Context, n model.Note) (model.Note, error) {
	err := r.db.WithContext(ctx).Create(&n).Error
	return n, err
}

func (r *GormNoteRepository) Update(ctx context.Context, n model.Note) (model.Note, error) {
	err := r.db.WithContext(ctx).Model(&n).Updates(map[string]any{
		"title":    n.Title,
		"content":  n.Content,
		"priority": n.Priority,
	}).Error
	return n, err
}

func (r *GormNoteRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&model.Note{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return service.ErrNotFound
	}
	return nil
}
