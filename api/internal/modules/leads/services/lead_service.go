package services

import (
	"context"
	"time"
	"wemoove-data-api/api/internal/modules/leads/models"
	"wemoove-data-api/api/internal/modules/leads/repositories"

	"go.mongodb.org/mongo-driver/bson"
)

type LeadService struct {
	repository *repositories.LeadRepository
}

func NewLeadService(repository *repositories.LeadRepository) *LeadService {
	return &LeadService {
		repository: repository,
	}
}

func (s *LeadService) GetLeads(ctx context.Context,leadFilter models.LeadFilter) (*models.PaginatedResponse, error) {
	filter := bson.M{}

	if leadFilter.City != "" {
		filter["city"] = leadFilter.City
	}

	if leadFilter.Name != "" {
		filter["name"] = leadFilter.Name
	}

	if leadFilter.Email != "" {
		filter["email"] = leadFilter.Email
	}

	if leadFilter.ApprovedLocaliza != "" {
		filter["approved_localiza"] = leadFilter.ApprovedLocaliza
	}

	if leadFilter.ApprovedMovida != "" {
		filter["approved_movida"] = leadFilter.ApprovedMovida
	}

	if leadFilter.CarCategory != "" {
		filter["car_category"] = leadFilter.CarCategory
	}

	if leadFilter.AppDriver != "" {
		filter["app_driver"] = leadFilter.AppDriver
	}

	if leadFilter.StartDate != "" && leadFilter.EndDate != "" {
		startDate, err := time.Parse("2006-01-02", leadFilter.StartDate)
		if err != nil {
			return nil, err
		}

		endDate, err := time.Parse("2006-01-02", leadFilter.EndDate)
		if err != nil {
			return nil, err
		}

		endDate = endDate.AddDate(0,0,1)
		filter["createdAt"] = bson.M{
			"$gte": startDate,
			"$lte": endDate,
		}
	}

	leads, total, err := s.repository.FindAll(ctx, filter, leadFilter.Page, leadFilter.Limit)

	if err != nil {
		return nil, err
	}

	totalPages := total / leadFilter.Limit

	if total%leadFilter.Limit != 0 {
		totalPages++
	}

	response := &models.PaginatedResponse{
		Data: leads,
		Meta: models.Meta{
			Total: total,
			Page:  leadFilter.Page,
			Limit: leadFilter.Limit,
			TotalPages: totalPages,
		},
	}

	return response, nil
}
	
