package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/thaihmcsp/golang-capstone/internal/models"
)

type CacheService struct{ redis *redis.Client }

func NewCacheService(redis *redis.Client) *CacheService { return &CacheService{redis: redis} }
func (c *CacheService) SetTeamMembers(ctx context.Context, teamID uint, userIDs []uint) {
	_ = c.set(ctx, fmt.Sprintf("team:%d:members", teamID), userIDs, 30*time.Minute)
}
func (c *CacheService) InvalidateTeam(ctx context.Context, teamID uint) {
	_ = c.redis.Del(ctx, fmt.Sprintf("team:%d:members", teamID)).Err()
}
func (c *CacheService) SetFolder(ctx context.Context, f models.Folder) {
	_ = c.set(ctx, fmt.Sprintf("folder:%d", f.ID), f, 15*time.Minute)
}
func (c *CacheService) SetNote(ctx context.Context, n models.Note) {
	_ = c.set(ctx, fmt.Sprintf("note:%d", n.ID), n, 15*time.Minute)
}
func (c *CacheService) DeleteAsset(ctx context.Context, assetType models.AssetType, id uint) {
	_ = c.redis.Del(ctx, fmt.Sprintf("%s:%d", assetType, id), fmt.Sprintf("asset:%s:%d:acl", assetType, id)).Err()
}
func (c *CacheService) SetACL(ctx context.Context, assetType models.AssetType, assetID, userID uint, permission models.Permission) {
	_ = c.redis.HSet(ctx, fmt.Sprintf("asset:%s:%d:acl", assetType, assetID), fmt.Sprintf("user:%d", userID), string(permission)).Err()
	_ = c.redis.Expire(ctx, fmt.Sprintf("asset:%s:%d:acl", assetType, assetID), 10*time.Minute).Err()
}
func (c *CacheService) GetACL(ctx context.Context, assetType models.AssetType, assetID, userID uint) (models.Permission, bool) {
	v, err := c.redis.HGet(ctx, fmt.Sprintf("asset:%s:%d:acl", assetType, assetID), fmt.Sprintf("user:%d", userID)).Result()
	if err != nil {
		return "", false
	}
	return models.Permission(v), true
}
func (c *CacheService) set(ctx context.Context, key string, value any, ttl time.Duration) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.redis.Set(ctx, key, b, ttl).Err()
}
