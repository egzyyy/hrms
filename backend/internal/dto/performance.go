package dto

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

type PerformanceDetail struct {
	PerformanceRecord
	Reviews        []Review `json:"reviews"`
	Recommendation string   `json:"recommendation"`
}
