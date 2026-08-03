package dto

import (
	"encoding/json"

	"hrms/backend/internal/db"
)

// Review is a performance review as sent to the frontend. Ratings is a flexible
// map (criterion name -> score), which is why the DB stores it as JSON.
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

// FromReview converts a DB review row into its API DTO. The DB stores Ratings as
// raw JSON bytes, so we unmarshal them back into a map here. A malformed value
// yields an empty map rather than failing the whole response.
func FromReview(r db.Review) Review {
	ratings := map[string]int{}
	_ = json.Unmarshal(r.Ratings, &ratings)
	return Review{
		ID: r.ID.String(), EmployeeID: r.EmployeeID.String(), ReviewerID: r.ReviewerID.String(),
		Cycle: r.Cycle, Ratings: ratings, Strengths: r.Strengths, Improvements: r.Improvements,
		Comments: r.Comments, Status: r.Status,
	}
}

// ReviewTarget pairs an employee with their most recent review (nil if none),
// used by the reviewer's list to show who is due.
type ReviewTarget struct {
	Employee   Employee `json:"employee"`
	LastReview *Review  `json:"lastReview"`
}

// ReviewInput is the request body for creating a review. The server fills in the
// reviewer from the token, so ReviewerID here is not trusted.
type ReviewInput struct {
	EmployeeID   string         `json:"employeeId"`
	ReviewerID   string         `json:"reviewerId"`
	Cycle        string         `json:"cycle"`
	Ratings      map[string]int `json:"ratings"`
	Strengths    string         `json:"strengths"`
	Improvements string         `json:"improvements"`
	Comments     string         `json:"comments"`
}
