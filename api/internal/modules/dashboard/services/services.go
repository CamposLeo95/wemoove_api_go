package services

import (
	"context"
	"time"
	"wemoove-data-api/api/internal/modules/dashboard/models"
	"wemoove-data-api/api/internal/modules/dashboard/repositories"

	"go.mongodb.org/mongo-driver/bson"
)

type DashboardService struct {
	Repository *repositories.DashboardRepository
}

func NewDashboardService(repository *repositories.DashboardRepository) *DashboardService {
	return &DashboardService{
		Repository: repository,
	}
}

func (s *DashboardService) CountLeadsApproved(
	ctx context.Context, 
	leadApprovedFilter models.LeadApprovedFilter,
	) (int64, error) {

		filter := bson.M{}

		if leadApprovedFilter.StartDate != "" && leadApprovedFilter.EndDate != "" {
			startDate, err := time.Parse("2006-01-02", leadApprovedFilter.StartDate)
			if err != nil {
				return 0, err
			}
			endDate, err := time.Parse("2006-01-02", leadApprovedFilter.EndDate)
			if err != nil {
				return 0, err
			}
			endDate = endDate.AddDate(0,0,1)

			filter["createdAt"] = bson.M{
				"$gte": startDate,
				"$lte": endDate,
			}
		}

	leadsApproved, err := s.Repository.LeadsApproved(ctx, filter)

	var totalApproved int64 = 0

	var localizaRules = map[string]int {
		"Erro de Conversão do Lead": 1,
    "Aprovado": 1,
    "Aprovado com proposta vigente": 1,
	}

	var movidaRules = map[string]int {
		"Aprovado": 1,
	}

	for _, lead := range leadsApproved {
		if value, ok := localizaRules[lead.ApprovedLocaliza]; ok {
			totalApproved += int64(value)
		}
		if value, ok := movidaRules[lead.ApprovedMovida]; ok {
			totalApproved += int64(value)
		}
	}

	if err != nil {
		return 0, err
	}

	return totalApproved, nil
}