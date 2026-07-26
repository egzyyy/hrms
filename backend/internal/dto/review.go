package dto

import (
	"encoding/json"

	"hrms/backend/internal/db"
)

type Review struct {
	ID           string         `json:"id"`
	EmployeeID   string         `json:"employeeId"`
	ReviewerID   string         `json:"reviewerId"`
	Cycle        string         `json:"cycle"`
	Ratings      map[string]int `json:"ratings"`
	Strengths    string         `json:"strengths"`
	Improvements string         `json:"improvements"`
	Comments     string         `json:"comments"`
	Status       string         `json:"status"`
}

func FromReview(r db.Review) Review {
	ratings := map[string]int{}
	_ = json.Unmarshal(r.Ratings, &ratings)
	return Review{
		ID: r.ID.String(), EmployeeID: r.EmployeeID.String(), ReviewerID: r.ReviewerID.String(),
		Cycle: r.Cycle, Ratings: ratings, Strengths: r.Strengths, Improvements: r.Improvements,
		Comments: r.Comments, Status: r.Status,
	}
}

type ReviewTarget struct {
	Employee   Employee `json:"employee"`
	LastReview *Review  `json:"lastReview"`
}

type ReviewInput struct {
	EmployeeID   string         `json:"employeeId"`
	ReviewerID   string         `json:"reviewerId"`
	Cycle        string         `json:"cycle"`
	Ratings      map[string]int `json:"ratings"`
	Strengths    string         `json:"strengths"`
	Improvements string         `json:"improvements"`
	Comments     string         `json:"comments"`
}
