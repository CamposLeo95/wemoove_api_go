package bootstrap

import (
	leadContainer "wemoove-data-api/api/internal/modules/leads/container"
)

type Container struct {
	LeadContainer *leadContainer.LeadContainer
}

func BuildContainer() *Container {
	leadContainer := leadContainer.BuildLeadContainer()
	return &Container{
		LeadContainer: leadContainer,
	}
}