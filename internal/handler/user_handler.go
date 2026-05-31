package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/thaihmcsp/golang-capstone/internal/httpx"
	"github.com/thaihmcsp/golang-capstone/internal/service"
)

type UserHandler struct {
	users       *service.UserService
	bulkWorkers int
}

func NewUserHandler(users *service.UserService, bulkWorkers int) *UserHandler {
	return &UserHandler{users: users, bulkWorkers: bulkWorkers}
}
func (h *UserHandler) Register(c *gin.Context) {
	var in service.RegisterInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	user, err := h.users.Register(in)
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, err)
		return
	}
	httpx.Created(c, user)
}
func (h *UserHandler) Login(c *gin.Context) {
	var in service.LoginInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	res, err := h.users.Login(in)
	if err != nil {
		httpx.Error(c, http.StatusUnauthorized, err)
		return
	}
	httpx.OK(c, res)
}
func (h *UserHandler) Logout(c *gin.Context) {
	tokenID, _ := c.Get("token_id")
	exp, _ := c.Get("token_expires_at")
	if tokenID != nil && exp != nil {
		_ = h.users.RevokeToken(tokenID.(string), exp.(time.Time))
	}
	httpx.OK(c, gin.H{"message": "logged out"})
}
func (h *UserHandler) List(c *gin.Context) {
	users, err := h.users.List()
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, err)
		return
	}
	httpx.OK(c, users)
}
func (h *UserHandler) Import(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, err)
		return
	}
	f, err := file.Open()
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, err)
		return
	}
	defer f.Close()
	summary, err := h.users.BulkImportUsers(c.Request.Context(), f, h.bulkWorkers)
	if err != nil {
		httpx.Error(c, http.StatusBadRequest, err)
		return
	}
	httpx.OK(c, summary)
}
