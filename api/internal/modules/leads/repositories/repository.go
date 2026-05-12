package repositories

import (
	"context"
	"wemoove-data-api/api/database"
	"wemoove-data-api/api/internal/modules/leads/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)
type LeadRepository struct {}

func NewLeadRepository() *LeadRepository{
	return &LeadRepository{}
}

func (r *LeadRepository) FindAll(
	ctx context.Context, 
	filter bson.M,
	page int64,
	limit int64,
	) ([]models.Lead, int64, error){
	collection := database.DB.Collection("clients")

	skip := (page - 1) * limit

	opts := options.Find()

	opts.SetSkip(skip)
	opts.SetLimit(limit)

	cursor, err := collection.Find(
		ctx,
		filter,
		opts,
	)

	if err != nil {
		return nil, 0, err
	}

	var leads []models.Lead

	err = cursor.All(ctx, &leads)

	if err != nil {
		return nil, 0, err
	}

	count, err := collection.CountDocuments(
		ctx,
		filter,
	)

	return leads, count, nil
}