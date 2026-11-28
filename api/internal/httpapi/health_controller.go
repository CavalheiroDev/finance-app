package httpapi

import (
	"net/http"

	"github.com/CavalheiroDev/finance-app/api/internal/service"
	"github.com/gin-gonic/gin"
)

type HealthController struct {
	health *service.Health
}

func NewHealthController(health *service.Health) *HealthController {
	return &HealthController{health: health}
}

func (c *HealthController) Check(request *gin.Context) {
	if err := c.health.Check(request.Request.Context()); err != nil {
		request.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	request.JSON(http.StatusOK, gin.H{"status": "ok"})
}
