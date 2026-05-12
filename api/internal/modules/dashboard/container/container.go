package container

import (
	"wemoove-data-api/api/internal/modules/dashboard/handlers"
	"wemoove-data-api/api/internal/modules/dashboard/repositories"
	"wemoove-data-api/api/internal/modules/dashboard/services"
)


type DashboardContainer struct {
	DashboardHandler *handlers.DashboardHandler
}

func BuildDashboardContainer() *DashboardContainer {
	repository := repositories.NewDashboardRepository()
	service := services.NewDashboardService(repository)
	handler := handlers.NewDashboardHandler(service)

	return &DashboardContainer{
		DashboardHandler: handler,
	}
}