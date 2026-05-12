package bootstrap

import (
	leadRoutes "wemoove-data-api/api/internal/modules/leads/routes"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	r *gin.Engine,
	container *Container,
) {
	api := r.Group("/api")

	leadRoutes.Register(
		api.Group("/leads"),
		container.LeadContainer.LeadHandler,
	)
}