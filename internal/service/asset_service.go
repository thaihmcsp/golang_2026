package service

import (
	"context"
	"errors"

	"github.com/thaihmcsp/golang-capstone/internal/events"
	"github.com/thaihmcsp/golang-capstone/internal/models"
	"github.com/thaihmcsp/golang-capstone/internal/repository"
)

type AssetService struct {
	assets    *repository.AssetRepository
	teams     *repository.TeamRepository
	cache     *CacheService
	publisher EventPublisher
}

func NewAssetService(assets *repository.AssetRepository, teams *repository.TeamRepository, cache *CacheService, publisher EventPublisher) *AssetService {
	return &AssetService{assets: assets, teams: teams, cache: cache, publisher: publisher}
}
func (s *AssetService) CreateFolder(ctx context.Context, actor models.User, name string) (*models.Folder, error) {
	if name == "" {
		return nil, errors.New("folder name is required")
	}
	f := &models.Folder{OwnerID: actor.ID, Name: name}
	if err := s.assets.CreateFolder(f); err != nil {
		return nil, err
	}
	s.cache.SetFolder(ctx, *f)
	_ = s.publisher.Publish(ctx, events.ExchangeAsset, events.New(events.FolderCreated, actor.ID, "folder", f.ID, map[string]any{"name": name}))
	return f, nil
}
func (s *AssetService) ListFolders(ctx context.Context, actor models.User) ([]models.Folder, error) {
	ids := []uint{}
	if actor.Role == models.RoleManager {
		ids, _ = s.teams.ManagedMemberOwnerIDs(actor.ID)
	}
	return s.assets.ListFolders(actor.ID, ids)
}
func (s *AssetService) GetFolder(ctx context.Context, actor models.User, id uint) (*models.Folder, error) {
	f, err := s.assets.FindFolder(id)
	if err != nil || f == nil {
		return f, err
	}
	if !s.canReadFolder(ctx, actor, *f) {
		return nil, errors.New("no read access")
	}
	return f, nil
}
func (s *AssetService) UpdateFolder(ctx context.Context, actor models.User, id uint, name string) (*models.Folder, error) {
	f, err := s.assets.FindFolder(id)
	if err != nil || f == nil {
		return f, err
	}
	if !s.canWriteFolder(ctx, actor, *f) {
		return nil, errors.New("no write access")
	}
	f.Name = name
	if err := s.assets.UpdateFolder(f); err != nil {
		return nil, err
	}
	s.cache.SetFolder(ctx, *f)
	_ = s.publisher.Publish(ctx, events.ExchangeAsset, events.New(events.FolderUpdated, actor.ID, "folder", f.ID, map[string]any{"name": name}))
	return f, nil
}
func (s *AssetService) DeleteFolder(ctx context.Context, actor models.User, id uint) error {
	f, err := s.assets.FindFolder(id)
	if err != nil || f == nil {
		return err
	}
	if f.OwnerID != actor.ID {
		return errors.New("only owner can delete folder")
	}
	if err := s.assets.DeleteFolder(id); err != nil {
		return err
	}
	s.cache.DeleteAsset(ctx, models.AssetTypeFolder, id)
	_ = s.publisher.Publish(ctx, events.ExchangeAsset, events.New(events.FolderDeleted, actor.ID, "folder", id, nil))
	return nil
}
func (s *AssetService) CreateNote(ctx context.Context, actor models.User, folderID uint, title, content string) (*models.Note, error) {
	f, err := s.assets.FindFolder(folderID)
	if err != nil || f == nil {
		return nil, errors.New("folder not found")
	}
	if !s.canWriteFolder(ctx, actor, *f) {
		return nil, errors.New("no write access to folder")
	}
	n := &models.Note{FolderID: folderID, OwnerID: actor.ID, Title: title, Content: content}
	if err := s.assets.CreateNote(n); err != nil {
		return nil, err
	}
	s.cache.SetNote(ctx, *n)
	_ = s.publisher.Publish(ctx, events.ExchangeAsset, events.New(events.NoteCreated, actor.ID, "note", n.ID, map[string]any{"folder_id": folderID, "title": title}))
	return n, nil
}
func (s *AssetService) GetNote(ctx context.Context, actor models.User, id uint) (*models.Note, error) {
	n, err := s.assets.FindNote(id)
	if err != nil || n == nil {
		return n, err
	}
	if !s.canReadNote(ctx, actor, *n) {
		return nil, errors.New("no read access")
	}
	return n, nil
}
func (s *AssetService) UpdateNote(ctx context.Context, actor models.User, id uint, title, content string) (*models.Note, error) {
	n, err := s.assets.FindNote(id)
	if err != nil || n == nil {
		return n, err
	}
	if !s.canWriteNote(ctx, actor, *n) {
		return nil, errors.New("no write access")
	}
	n.Title = title
	n.Content = content
	if err := s.assets.UpdateNote(n); err != nil {
		return nil, err
	}
	s.cache.SetNote(ctx, *n)
	_ = s.publisher.Publish(ctx, events.ExchangeAsset, events.New(events.NoteUpdated, actor.ID, "note", n.ID, map[string]any{"title": title}))
	return n, nil
}
func (s *AssetService) DeleteNote(ctx context.Context, actor models.User, id uint) error {
	n, err := s.assets.FindNote(id)
	if err != nil || n == nil {
		return err
	}
	if n.OwnerID != actor.ID {
		return errors.New("only owner can delete note")
	}
	if err := s.assets.DeleteNote(id); err != nil {
		return err
	}
	s.cache.DeleteAsset(ctx, models.AssetTypeNote, id)
	_ = s.publisher.Publish(ctx, events.ExchangeAsset, events.New(events.NoteDeleted, actor.ID, "note", id, nil))
	return nil
}
func (s *AssetService) Share(ctx context.Context, actor models.User, assetType models.AssetType, assetID, targetUserID uint, permission models.Permission) (*models.Share, error) {
	if permission != models.PermissionRead && permission != models.PermissionWrite {
		return nil, errors.New("permission must be read or write")
	}
	if assetType == models.AssetTypeFolder {
		f, err := s.assets.FindFolder(assetID)
		if err != nil || f == nil {
			return nil, errors.New("folder not found")
		}
		if f.OwnerID != actor.ID {
			return nil, errors.New("only owner can share folder")
		}
	} else if assetType == models.AssetTypeNote {
		n, err := s.assets.FindNote(assetID)
		if err != nil || n == nil {
			return nil, errors.New("note not found")
		}
		if n.OwnerID != actor.ID {
			return nil, errors.New("only owner can share note")
		}
	} else {
		return nil, errors.New("invalid asset type")
	}
	sr := &models.Share{AssetType: assetType, AssetID: assetID, UserID: targetUserID, Permission: permission, CreatedBy: actor.ID}
	if err := s.assets.UpsertShare(sr); err != nil {
		return nil, err
	}
	s.cache.SetACL(ctx, assetType, assetID, targetUserID, permission)
	if assetType == models.AssetTypeFolder {
		notes, _ := s.assets.NotesByFolder(assetID)
		for _, n := range notes {
			inherited := &models.Share{AssetType: models.AssetTypeNote, AssetID: n.ID, UserID: targetUserID, Permission: permission, CreatedBy: actor.ID}
			_ = s.assets.UpsertShare(inherited)
			s.cache.SetACL(ctx, models.AssetTypeNote, n.ID, targetUserID, permission)
		}
	}
	eventType := events.NoteShared
	if assetType == models.AssetTypeFolder {
		eventType = events.FolderShared
	}
	_ = s.publisher.Publish(ctx, events.ExchangeAsset, events.New(eventType, actor.ID, string(assetType), assetID, map[string]any{"target_user_id": targetUserID, "permission": permission}))
	return sr, nil
}
func (s *AssetService) RevokeShare(ctx context.Context, actor models.User, shareID uint) error {
	sh, err := s.assets.FindShare(shareID)
	if err != nil || sh == nil {
		return errors.New("share not found")
	}
	if sh.CreatedBy != actor.ID {
		return errors.New("only share creator can revoke")
	}
	if err := s.assets.DeleteShare(shareID); err != nil {
		return err
	}
	s.cache.DeleteAsset(ctx, sh.AssetType, sh.AssetID)
	_ = s.publisher.Publish(ctx, events.ExchangeAsset, events.New(events.ShareRevoked, actor.ID, string(sh.AssetType), sh.AssetID, map[string]any{"share_id": shareID}))
	return nil
}
func (s *AssetService) canReadFolder(ctx context.Context, actor models.User, f models.Folder) bool {
	if f.OwnerID == actor.ID {
		return true
	}
	if p, ok := s.cache.GetACL(ctx, models.AssetTypeFolder, f.ID, actor.ID); ok && (p == models.PermissionRead || p == models.PermissionWrite) {
		return true
	}
	sh, _ := s.assets.FindShareForUser(models.AssetTypeFolder, f.ID, actor.ID)
	if sh != nil {
		s.cache.SetACL(ctx, models.AssetTypeFolder, f.ID, actor.ID, sh.Permission)
		return true
	}
	if actor.Role == models.RoleManager {
		ok, _ := s.teams.IsInSameTeam(actor.ID, f.OwnerID)
		return ok
	}
	return false
}
func (s *AssetService) canWriteFolder(ctx context.Context, actor models.User, f models.Folder) bool {
	if f.OwnerID == actor.ID {
		return true
	}
	if p, ok := s.cache.GetACL(ctx, models.AssetTypeFolder, f.ID, actor.ID); ok && p == models.PermissionWrite {
		return true
	}
	sh, _ := s.assets.FindShareForUser(models.AssetTypeFolder, f.ID, actor.ID)
	return sh != nil && sh.Permission == models.PermissionWrite
}
func (s *AssetService) canReadNote(ctx context.Context, actor models.User, n models.Note) bool {
	if n.OwnerID == actor.ID {
		return true
	}
	if p, ok := s.cache.GetACL(ctx, models.AssetTypeNote, n.ID, actor.ID); ok && (p == models.PermissionRead || p == models.PermissionWrite) {
		return true
	}
	sh, _ := s.assets.FindShareForUser(models.AssetTypeNote, n.ID, actor.ID)
	if sh != nil {
		s.cache.SetACL(ctx, models.AssetTypeNote, n.ID, actor.ID, sh.Permission)
		return true
	}
	f, _ := s.assets.FindFolder(n.FolderID)
	return f != nil && s.canReadFolder(ctx, actor, *f)
}
func (s *AssetService) canWriteNote(ctx context.Context, actor models.User, n models.Note) bool {
	if n.OwnerID == actor.ID {
		return true
	}
	if p, ok := s.cache.GetACL(ctx, models.AssetTypeNote, n.ID, actor.ID); ok && p == models.PermissionWrite {
		return true
	}
	sh, _ := s.assets.FindShareForUser(models.AssetTypeNote, n.ID, actor.ID)
	if sh != nil && sh.Permission == models.PermissionWrite {
		return true
	}
	f, _ := s.assets.FindFolder(n.FolderID)
	return f != nil && s.canWriteFolder(ctx, actor, *f)
}
