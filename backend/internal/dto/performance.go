package dto

// PerformanceRecord is one employee's computed performance summary. Scores are
// derived on the fly (see handlers.computePerformance), not stored. Flagged is
// true when the rating is "Needs attention".
type PerformanceRecord struct {
	EmployeeID      string `json:"employeeId"`
	Name            string `json:"name"`
	Department      string `json:"department"`
	Title           string `json:"title"`
	AttendanceScore int32  `json:"attendanceScore"`
	WorkScore       int32  `json:"workScore"`
	OverallScore    int32  `json:"overallScore"`
	Rating          string `json:"rating"`
	HasManagerReport bool  `json:"hasManagerReport"`
	Flagged         bool   `json:"flagged"`
	ManagerComment  string `json:"managerComment"`
}

// PerformanceDetail is the single-employee view: the summary record (embedded,
// so its fields appear inline in the JSON) plus the full review history and a
// recommendation.
type PerformanceDetail struct {
	PerformanceRecord
	Reviews        []Review `json:"reviews"`
	Recommendation string   `json:"recommendation"`
}
