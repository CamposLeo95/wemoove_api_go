package models

import "time"

type LeadApproved struct {
	ApprovedLocaliza string `json:"approved_localiza" bson:"approved_localiza"`
	ApprovedMovida   string `json:"approved_movida" bson:"approved_movida"`
	CreatedAt       time.Time `json:"created_at" bson:"created_at"`
}