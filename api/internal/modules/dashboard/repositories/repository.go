package repositories

import (
	"context"
	"wemoove-data-api/api/database"
	"wemoove-data-api/api/internal/modules/dashboard/models"

	"go.mongodb.org/mongo-driver/bson"
)

type DashboardRepository struct {}

func NewDashboardRepository() *DashboardRepository {
	return &DashboardRepository{}
}

func (r *DashboardRepository) LeadsApproved(ctx context.Context, filter bson.M) ([]models.LeadApproved, error) {
	 collection := database.DB.Collection("clients")

		cursor, err := collection.Find(ctx, filter)

		if err != nil {
			return nil, err
		}

		var leadsApproved []models.LeadApproved

		err = cursor.All(ctx, &leadsApproved)

		if err != nil {
			return nil, err
		}

		return leadsApproved, nil
}


