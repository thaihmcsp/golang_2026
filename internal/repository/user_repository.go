package repository

import (
	"errors"

	"github.com/thaihmcsp/golang-capstone/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository      { return &UserRepository{db: db} }
func (r *UserRepository) Create(user *models.User) error { return r.db.Create(user).Error }
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var u models.User
	err := r.db.Where("email = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &u, err
}
func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var u models.User
	err := r.db.First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &u, err
}
func (r *UserRepository) List() ([]models.User, error) {
	var users []models.User
	return users, r.db.Order("id asc").Find(&users).Error
}
func (r *UserRepository) SaveRevokedToken(token *models.RevokedToken) error {
	return r.db.Create(token).Error
}
func (r *UserRepository) IsTokenRevoked(tokenID string) (bool, error) {
	var count int64
	err := r.db.Model(&models.RevokedToken{}).Where("token_id = ?", tokenID).Count(&count).Error
	return count > 0, err
}
