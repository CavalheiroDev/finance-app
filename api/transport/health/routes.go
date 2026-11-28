package health

import "github.com/gin-gonic/gin"

func RegisterRoutes(router gin.IRoutes, controller *CheckHealthController) {
	router.GET("/health", controller.Check)
}
