package service

import "math"

// WorkScore averages all rating values across an employee's reviews and scales
// to 0-100. With no reviews it defaults to 72 (mirrors the mock).
func WorkScore(ratingValues []int) int32 {
	if len(ratingValues) == 0 {
		return 72
	}
	sum := 0
	for _, v := range ratingValues {
		sum += v
	}
	avg := float64(sum) / float64(len(ratingValues))
	return int32(math.Round(avg * 20))
}

// OverallScore is the equal-weight blend of attendance and work scores.
func OverallScore(attendance, work int32) int32 {
	return int32(math.Round(0.5*float64(attendance) + 0.5*float64(work)))
}

// Rating buckets an overall score. Thresholds match the mock.
func Rating(overall int32) string {
	switch {
	case overall >= 75:
		return "Good"
	case overall >= 62:
		return "Average"
	default:
		return "Needs attention"
	}
}

// Recommendation is the verbatim guidance string shown for a rating.
func Recommendation(rating string) string {
	switch rating {
	case "Needs attention":
		return "Schedule a 1:1. Address attendance and the concerns in the manager's review; agree on a short improvement plan and review next month."
	case "Average":
		return "On track with room to grow — set a stretch goal and check in next cycle."
	default:
		return "Performing well — recognise the contribution and keep growing responsibilities."
	}
}

// PayrollDeductions is the statutory deduction (11%) rounded to the nearest unit.
func PayrollDeductions(base int32) int32 {
	return int32(math.Round(float64(base) * 0.11))
}

// Allowance is the flat monthly allowance added to every payslip.
const Allowance = 500
