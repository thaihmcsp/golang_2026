package repository

import (
	"github.com/thaihmcsp/golang-capstone/internal/models"
	"gorm.io/gorm"
)

type AuditRepository struct{ db *gorm.DB }

func NewAuditRepository(db *gorm.DB) *AuditRepository        { return &AuditRepository{db: db} }
func (r *AuditRepository) Create(log *models.AuditLog) error { return r.db.Create(log).Error }
func (r *AuditRepository) List(limit int) ([]models.AuditLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var logs []models.AuditLog
	return logs, r.db.Order("id desc").Limit(limit).Find(&logs).Error
}
