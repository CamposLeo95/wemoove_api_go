package container

import (
	"wemoove-data-api/api/internal/modules/leads/handlers"
	"wemoove-data-api/api/internal/modules/leads/repositories"
	"wemoove-data-api/api/internal/modules/leads/services"
)

type LeadContainer struct {
	LeadHandler *handlers.LeadHandler
}
func BuildLeadContainer() *LeadContainer {
	repository := repositories.NewLeadRepository()
	service := services.NewLeadService(repository)
	handler := handlers.NewLeadHandler(service)
	
	return &LeadContainer{
		LeadHandler: handler,
	}
}