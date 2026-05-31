package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/thaihmcsp/golang-capstone/internal/httpx"
	"github.com/thaihmcsp/golang-capstone/internal/service"
)

type AuditHandler struct{ audits *service.AuditService }

func NewAuditHandler(audits *service.AuditService) *AuditHandler {
	return &AuditHandler{audits: audits}
}
func (h *AuditHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	logs, err := h.audits.List(limit)
	if err != nil {
		httpx.Error(c, http.StatusInternalServerError, err)
		return
	}
	httpx.OK(c, logs)
}
