package httpapi

import (
	"net/http"

	"github.com/CavalheiroDev/finance-app/api/internal/service"

	"github.com/gin-gonic/gin"
)

func New(health *service.Health) http.Handler {
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		if err := health.Check(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return router
}
