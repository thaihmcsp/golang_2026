package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/thaihmcsp/golang-capstone/internal/httpx"
	"github.com/thaihmcsp/golang-capstone/internal/models"
	"github.com/thaihmcsp/golang-capstone/internal/service"
)

type TeamHandler struct{ teams *service.TeamService }

func NewTeamHandler(teams *service.TeamService) *TeamHandler { return &TeamHandler{teams: teams} }

type teamCreateReq struct {
	Name string `json:"name"`
}
type teamUserReq struct {
	UserID uint            `json:"user_id"`
	Role   models.UserRole `json:"role"`
}

func (h *TeamHandler) Create(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	var req teamCreateReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	team, err := h.teams.Create(c.Request.Context(), user, req.Name)
	if err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.Created(c, team)
}
func (h *TeamHandler) List(c *gin.Context) {
	user, _ := httpx.CurrentUser(c)
	teams, err := h.teams.List(user.ID)
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, err)
		return
	}
	httpx.OK(c, teams)
}
func (h *TeamHandler) AddMember(c *gin.Context)     { h.addUser(c, models.RoleMember) }
func (h *TeamHandler) AddManager(c *gin.Context)    { h.addUser(c, models.RoleManager) }
func (h *TeamHandler) RemoveMember(c *gin.Context)  { h.removeUser(c, models.RoleMember) }
func (h *TeamHandler) RemoveManager(c *gin.Context) { h.removeUser(c, models.RoleManager) }
func (h *TeamHandler) addUser(c *gin.Context, role models.UserRole) {
	user, _ := httpx.CurrentUser(c)
	teamID, ok := httpx.ParamUint(c, "id")
	if !ok {
		return
	}
	var req teamUserReq
	if !httpx.BindJSON(c, &req) {
		return
	}
	if req.Role != "" {
		role = req.Role
	}
	if err := h.teams.AddUser(c.Request.Context(), user, teamID, req.UserID, role); err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.OK(c, gin.H{"message": "user added"})
}
func (h *TeamHandler) removeUser(c *gin.Context, role models.UserRole) {
	user, _ := httpx.CurrentUser(c)
	teamID, ok := httpx.ParamUint(c, "id")
	if !ok {
		return
	}
	userID, ok := httpx.ParamUint(c, "userId")
	if !ok {
		return
	}
	if err := h.teams.RemoveUser(c.Request.Context(), user, teamID, userID, role); err != nil {
		httpx.Error(c, http.StatusForbidden, err)
		return
	}
	httpx.OK(c, gin.H{"message": "user removed"})
}
