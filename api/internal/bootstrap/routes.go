package bootstrap

import (
	dashboardRoutes "wemoove-data-api/api/internal/modules/dashboard/routes"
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

	dashboardRoutes.Register(
		api.Group("/dashboard"),
		container.DashboardContainer.DashboardHandler,
	)

}