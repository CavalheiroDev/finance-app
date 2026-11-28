package httpapi

import "github.com/gin-gonic/gin"

func registerHealthRoutes(router gin.IRoutes, controller *HealthController) {
	router.GET("/health", controller.Check)
}
