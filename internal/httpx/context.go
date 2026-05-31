package httpx

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/thaihmcsp/golang-capstone/internal/models"
)

const CurrentUserKey = "current_user"

func CurrentUser(c *gin.Context) (models.User, bool) {
	v, ok := c.Get(CurrentUserKey)
	if !ok {
		return models.User{}, false
	}
	user, ok := v.(models.User)
	return user, ok
}
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return false
	}
	return true
}
func ParamUint(c *gin.Context, name string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid " + name})
		return 0, false
	}
	return uint(v), true
}
func OK(c *gin.Context, data any)                 { c.JSON(http.StatusOK, data) }
func Created(c *gin.Context, data any)            { c.JSON(http.StatusCreated, data) }
func Error(c *gin.Context, status int, err error) { c.JSON(status, gin.H{"error": err.Error()}) }
