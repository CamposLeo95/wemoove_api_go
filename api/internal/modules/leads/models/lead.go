package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)
type Lead struct {
	ID                    primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	ClientID              string             `json:"client_id" bson:"client_id"`
	DealID                string             `json:"deal_id" bson:"deal_id"`
	Name                  string             `json:"name" bson:"name"`
	CPF                   string             `json:"cpf" bson:"cpf"`
	Phone                 string             `json:"phone" bson:"phone"`
	Email                 string             `json:"email" bson:"email"`
	ApprovedLocaliza      string             `json:"approved_localiza" bson:"approved_localiza"`
	ValueApprovedLocaliza string             `json:"value_approved_localiza" bson:"value_approved_localiza"`
	ApprovedMovida        string             `json:"approved_movida" bson:"approved_movida"`
	AppDriver             string             `json:"app_driver" bson:"app_driver"`
	CarCategory           string             `json:"car_category" bson:"car_category"`
	TimeContract          string             `json:"time_contract" bson:"time_contract"`
	City                  string             `json:"city" bson:"city"`
	CreatedAt             time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt             time.Time          `json:"updatedAt" bson:"updatedAt"`
}