package httpapi

import "github.com/gin-gonic/gin"

func NewRouter(health *HealthController) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	registerHealthRoutes(router, health)
	return router
}
