package handlers

import (
	"strconv"
	"wemoove-data-api/api/internal/modules/leads/models"
	"wemoove-data-api/api/internal/modules/leads/services"

	"github.com/gin-gonic/gin"
)


type LeadHandler struct {
	service * services.LeadService
}

func NewLeadHandler(service *services.LeadService) *LeadHandler {
	return &LeadHandler{
		service: service,
	}
}

func (h *LeadHandler) GetLeads(c *gin.Context) {
	ctx := c.Request.Context()

	page, _ := strconv.ParseInt(
		c.DefaultQuery("page", "1"),
		10,
		64,
	)

	limit, _ := strconv.ParseInt(
		c.DefaultQuery("limit", "20"),
		10,
		64,
	)

	filter := models.LeadFilter{
		City:             c.Query("city"),
		Name:             c.Query("name"),
		Email:            c.Query("email"),
		ApprovedMovida:   c.Query("approved_movida"),
		ApprovedLocaliza: c.Query("approved_localiza"),
		CarCategory:      c.Query("car_category"),
		AppDriver:        c.Query("app_driver"),
		StartDate:        c.Query("start_date"),
		EndDate:          c.Query("end_date"),
		Page:             page,
		Limit:  				  limit,
	}

	response, err := h.service.GetLeads(ctx, filter)

	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200,response)
}