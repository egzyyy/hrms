// Package service holds pure business logic — the rules of the app (how many
// leave days a range is, how a performance score is computed, etc.), with no
// HTTP and no database involved. Keeping these rules here, separate from the
// handlers, has two benefits: the same rule can be reused by several handlers,
// and because every function takes plain values and returns plain values, they
// are trivial to unit-test without spinning up a server or a database.
package service

import (
	"time"

	"github.com/google/uuid"
)

// LeaveDays returns the inclusive number of days in [start, end] (minimum 1).
// Mirrors the mock's daysInclusive.
func LeaveDays(start, end time.Time) int32 {
	days := int32(end.Sub(start).Hours()/24) + 1
	if days < 1 {
		return 1
	}
	return days
}

// RangesOverlap reports whether the date range [aStart,aEnd] intersects
// [bStart,bEnd]. The trick: two ranges overlap UNLESS one ends before the other
// begins. So "not (A starts after B ends) and not (B starts after A ends)" is
// the concise way to say "they touch". Used for leave scheduling conflicts and
// marking calendar days as on-leave.
func RangesOverlap(aStart, aEnd, bStart, bEnd time.Time) bool {
	return !aStart.After(bEnd) && !bStart.After(aEnd)
}

// LeaveWindow is the minimal shape needed to compute scheduling conflicts.
type LeaveWindow struct {
	ID         uuid.UUID
	EmployeeID uuid.UUID
	Status     string
	Start, End time.Time
}

// ConflictCount counts other pending/approved requests, for different
// employees, whose dates overlap the target. Mirrors the mock's conflictCount.
func ConflictCount(target LeaveWindow, others []LeaveWindow) int {
	n := 0
	for _, o := range others {
		if o.ID == target.ID || o.EmployeeID == target.EmployeeID {
			continue
		}
		if o.Status != "Approved" && o.Status != "Pending" {
			continue
		}
		if RangesOverlap(target.Start, target.End, o.Start, o.End) {
			n++
		}
	}
	return n
}
