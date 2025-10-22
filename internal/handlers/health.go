package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthCheck godoc
// @Summary Health check endpoint
// @Description Returns OK if the service is healthy
// @Tags health
// @Success 200 {string} string "OK"
// @Router /healthz [get]
func HealthCheck(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}
