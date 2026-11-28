package transport

import (
	"github.com/CavalheiroDev/finance-app/api/transport/health"
	"github.com/gin-gonic/gin"
)

func NewRouter(checkHealth *health.CheckHealthController) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	health.RegisterRoutes(router, checkHealth)
	return router
}
