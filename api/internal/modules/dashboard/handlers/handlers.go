package handlers

import (
	"fmt"
	"wemoove-data-api/api/internal/modules/dashboard/models"
	"wemoove-data-api/api/internal/modules/dashboard/services"

	"github.com/gin-gonic/gin"
)


type DashboardHandler struct {
	Service *services.DashboardService
}

func NewDashboardHandler(service *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{
		Service: service,
	}
}

func (h *DashboardHandler) CountLeadsApproved(c *gin.Context) {
	ctx := c.Request.Context()

	filter := models.LeadApprovedFilter{
		StartDate: 		c.Query("start_date"),
		EndDate:   		c.Query("end_date"),
	}

	fmt.Println("Received filter:", filter)

	count, err := h.Service.CountLeadsApproved(ctx, filter)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"total": count})
}