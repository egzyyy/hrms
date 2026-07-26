package service

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func d(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func TestLeaveDays(t *testing.T) {
	require.Equal(t, int32(1), LeaveDays(d("2026-08-01"), d("2026-08-01")))
	require.Equal(t, int32(3), LeaveDays(d("2026-08-03"), d("2026-08-05")))
	require.Equal(t, int32(6), LeaveDays(d("2026-05-20"), d("2026-05-25")))
	// End before start still yields at least 1.
	require.Equal(t, int32(1), LeaveDays(d("2026-08-05"), d("2026-08-01")))
}

func TestRangesOverlap(t *testing.T) {
	require.True(t, RangesOverlap(d("2026-08-01"), d("2026-08-05"), d("2026-08-04"), d("2026-08-06")))
	require.False(t, RangesOverlap(d("2026-08-01"), d("2026-08-05"), d("2026-08-06"), d("2026-08-07")))
	require.True(t, RangesOverlap(d("2026-08-01"), d("2026-08-01"), d("2026-08-01"), d("2026-08-01")))
}

func TestConflictCount(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	target := LeaveWindow{ID: uuid.New(), EmployeeID: a, Status: "Pending", Start: d("2026-08-03"), End: d("2026-08-05")}
	others := []LeaveWindow{
		{ID: uuid.New(), EmployeeID: b, Status: "Pending", Start: d("2026-08-04"), End: d("2026-08-06")},  // overlaps → counts
		{ID: uuid.New(), EmployeeID: c, Status: "Approved", Start: d("2026-08-01"), End: d("2026-08-03")}, // overlaps → counts
		{ID: uuid.New(), EmployeeID: b, Status: "Rejected", Start: d("2026-08-04"), End: d("2026-08-06")}, // rejected → ignored
		{ID: uuid.New(), EmployeeID: a, Status: "Pending", Start: d("2026-08-04"), End: d("2026-08-06")},  // same employee → ignored
		{ID: uuid.New(), EmployeeID: b, Status: "Pending", Start: d("2026-09-01"), End: d("2026-09-02")},  // no overlap → ignored
	}
	require.Equal(t, 2, ConflictCount(target, others))
}
