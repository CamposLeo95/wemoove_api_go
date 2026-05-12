package models

type LeadFilter struct {
	City             string
	Name             string
	Email            string
	ApprovedMovida   string
	ApprovedLocaliza string
	CarCategory      string
	AppDriver        string
	StartDate 			 string
	EndDate   			 string
	Page						 int64
	Limit					 	 int64
}