package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWorkScore(t *testing.T) {
	require.Equal(t, int32(72), WorkScore(nil))                       // no reviews → default
	require.Equal(t, int32(80), WorkScore([]int{4, 4}))              // avg 4 * 20
	require.Equal(t, int32(47), WorkScore([]int{2, 2, 3}))           // avg 2.333 * 20 = 46.67 → 47
}

func TestOverallScoreAndRating(t *testing.T) {
	require.Equal(t, int32(85), OverallScore(90, 80))
	require.Equal(t, "Good", Rating(75))
	require.Equal(t, "Average", Rating(62))
	require.Equal(t, "Average", Rating(74))
	require.Equal(t, "Needs attention", Rating(61))
}

func TestRecommendation(t *testing.T) {
	require.Contains(t, Recommendation("Needs attention"), "Schedule a 1:1")
	require.Contains(t, Recommendation("Average"), "room to grow")
	require.Contains(t, Recommendation("Good"), "Performing well")
}

func TestPayrollDeductions(t *testing.T) {
	require.Equal(t, int32(880), PayrollDeductions(8000)) // 11%
	require.Equal(t, int32(660), PayrollDeductions(6000))
}
