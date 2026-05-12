package routes

import (
	"wemoove-data-api/api/internal/modules/dashboard/handlers"

	"github.com/gin-gonic/gin"
)


func Register(
	rg *gin.RouterGroup,
	handler *handlers.DashboardHandler,
){
	rg.GET("/approved-leads", handler.CountLeadsApproved)
}