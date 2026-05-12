package bootstrap

import (
	dashboardContainer "wemoove-data-api/api/internal/modules/dashboard/container"
	leadContainer "wemoove-data-api/api/internal/modules/leads/container"
)

type Container struct {
	LeadContainer *leadContainer.LeadContainer
	DashboardContainer *dashboardContainer.DashboardContainer
}

func BuildContainer() *Container {
	leadContainer := leadContainer.BuildLeadContainer()
	dashboardContainer := dashboardContainer.BuildDashboardContainer()
	return &Container{
		LeadContainer: leadContainer,
		DashboardContainer: dashboardContainer,
	}
}