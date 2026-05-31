package repository

import (
	"errors"

	"github.com/thaihmcsp/golang-capstone/internal/models"
	"gorm.io/gorm"
)

type AssetRepository struct{ db *gorm.DB }

func NewAssetRepository(db *gorm.DB) *AssetRepository          { return &AssetRepository{db: db} }
func (r *AssetRepository) CreateFolder(f *models.Folder) error { return r.db.Create(f).Error }
func (r *AssetRepository) UpdateFolder(f *models.Folder) error { return r.db.Save(f).Error }
func (r *AssetRepository) DeleteFolder(id uint) error          { return r.db.Delete(&models.Folder{}, id).Error }
func (r *AssetRepository) FindFolder(id uint) (*models.Folder, error) {
	var f models.Folder
	err := r.db.First(&f, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &f, err
}
func (r *AssetRepository) ListFolders(ownerID uint, oversightOwnerIDs []uint) ([]models.Folder, error) {
	ids := append([]uint{ownerID}, oversightOwnerIDs...)
	var folders []models.Folder
	err := r.db.Where("owner_id IN ?", ids).Or("id IN (SELECT asset_id FROM shares WHERE asset_type = ? AND user_id = ?)", models.AssetTypeFolder, ownerID).Order("id asc").Find(&folders).Error
	return folders, err
}
func (r *AssetRepository) CreateNote(n *models.Note) error { return r.db.Create(n).Error }
func (r *AssetRepository) UpdateNote(n *models.Note) error { return r.db.Save(n).Error }
func (r *AssetRepository) DeleteNote(id uint) error        { return r.db.Delete(&models.Note{}, id).Error }
func (r *AssetRepository) FindNote(id uint) (*models.Note, error) {
	var n models.Note
	err := r.db.First(&n, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &n, err
}
func (r *AssetRepository) NotesByFolder(folderID uint) ([]models.Note, error) {
	var notes []models.Note
	return notes, r.db.Where("folder_id = ?", folderID).Find(&notes).Error
}
func (r *AssetRepository) UpsertShare(s *models.Share) error {
	return r.db.Where(models.Share{AssetType: s.AssetType, AssetID: s.AssetID, UserID: s.UserID}).Assign(models.Share{Permission: s.Permission, CreatedBy: s.CreatedBy}).FirstOrCreate(s).Error
}
func (r *AssetRepository) DeleteShare(id uint) error { return r.db.Delete(&models.Share{}, id).Error }
func (r *AssetRepository) FindShare(id uint) (*models.Share, error) {
	var s models.Share
	err := r.db.First(&s, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &s, err
}
func (r *AssetRepository) FindShareForUser(assetType models.AssetType, assetID, userID uint) (*models.Share, error) {
	var s models.Share
	err := r.db.Where("asset_type = ? AND asset_id = ? AND user_id = ?", assetType, assetID, userID).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &s, err
}
