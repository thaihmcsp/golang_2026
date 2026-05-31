package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/thaihmcsp/golang-capstone/internal/httpx"
	"github.com/thaihmcsp/golang-capstone/internal/models"
	"github.com/thaihmcsp/golang-capstone/internal/service"
)

type AssetHandler struct{ assets *service.AssetService }

func NewAssetHandler(assets *service.AssetService) *AssetHandler {
	return &AssetHandler{assets: assets}
}

type folderReq struct {
	Name string `json:"name"`
}
type noteReq struct {
	FolderID uint   `json:"folder_id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}
type shareReq struct {
	AssetType  models.AssetType  `json:"asset_type"`
	AssetID    uint              `json:"asset_id"`
	UserID     uint              `json:"user_id"`
	Permission models.Permission `json:"permission"`
}

func (h *AssetHandler) CreateFolder(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	var req folderReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	f, err := h.assets.CreateFolder(c.Request.Context(), user, req.Name)
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, err)
		return
	}
	httpx.Created(c, f)
}
func (h *AssetHandler) ListFolders(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	folders, err := h.assets.ListFolders(c.Request.Context(), user)
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, err)
		return
	}
	httpx.OK(c, folders)
}
func (h *AssetHandler) GetFolder(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	id, ok := httpx.ParamUint(c, "id")
	if !ok {
		return
	}
	f, err := h.assets.GetFolder(c.Request.Context(), user, id)
	if err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.OK(c, f)
}
func (h *AssetHandler) UpdateFolder(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	id, ok := httpx.ParamUint(c, "id")
	if !ok {
		return
	}
	var req folderReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	f, err := h.assets.UpdateFolder(c.Request.Context(), user, id, req.Name)
	if err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.OK(c, f)
}
func (h *AssetHandler) DeleteFolder(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	id, ok := httpx.ParamUint(c, "id")
	if !ok {
		return
	}
	if err := h.assets.DeleteFolder(c.Request.Context(), user, id); err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.OK(c, gin.H{"message": "folder deleted"})
}
func (h *AssetHandler) CreateNote(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	var req noteReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	n, err := h.assets.CreateNote(c.Request.Context(), user, req.FolderID, req.Title, req.Content)
	if err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.Created(c, n)
}
func (h *AssetHandler) GetNote(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	id, ok := httpx.ParamUint(c, "id")
	if !ok {
		return
	}
	n, err := h.assets.GetNote(c.Request.Context(), user, id)
	if err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.OK(c, n)
}
func (h *AssetHandler) UpdateNote(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	id, ok := httpx.ParamUint(c, "id")
	if !ok {
		return
	}
	var req noteReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	n, err := h.assets.UpdateNote(c.Request.Context(), user, id, req.Title, req.Content)
	if err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.OK(c, n)
}
func (h *AssetHandler) DeleteNote(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	id, ok := httpx.ParamUint(c, "id")
	if !ok {
		return
	}
	if err := h.assets.DeleteNote(c.Request.Context(), user, id); err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.OK(c, gin.H{"message": "note deleted"})
}
func (h *AssetHandler) Share(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	var req shareReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	sh, err := h.assets.Share(c.Request.Context(), user, req.AssetType, req.AssetID, req.UserID, req.Permission)
	if err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.Created(c, sh)
}
func (h *AssetHandler) RevokeShare(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	id, ok := httpx.ParamUint(c, "id")
	if !ok {
		return
	}
	if err := h.assets.RevokeShare(c.Request.Context(), user, id); err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.OK(c, gin.H{"message": "share revoked"})
}
