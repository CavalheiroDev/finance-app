package health

import (
	"net/http"

	healthapp "github.com/CavalheiroDev/finance-app/api/application/health"
	"github.com/gin-gonic/gin"
)

type CheckHealthController struct {
	service *healthapp.CheckHealthService
}

func NewCheckHealthController(service *healthapp.CheckHealthService) *CheckHealthController {
	return &CheckHealthController{service: service}
}

func (c *CheckHealthController) Check(request *gin.Context) {
	if err := c.service.Check(request.Request.Context()); err != nil {
		request.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	request.JSON(http.StatusOK, gin.H{"status": "ok"})
}
