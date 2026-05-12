package routes

import (
	"wemoove-data-api/api/internal/modules/leads/handlers"

	"github.com/gin-gonic/gin"
)

func Register(
	rg *gin.RouterGroup,
	handler *handlers.LeadHandler,
) {
	rg.GET("/", handler.GetLeads)
}