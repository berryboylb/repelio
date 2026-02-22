package repelio

import (
	"time"
)


func getTimeRange() (time.Time, time.Time) {
	now := time.Now()
	// Truncate to the beginning of the current day
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// Calculate the number of days to roll back to the start of the current week (Monday)
	// Go's Weekday: Sunday=0, Monday=1, ..., Saturday=6
	daysSinceMonday := int(today.Weekday()) - 1
	if daysSinceMonday < 0 {
		daysSinceMonday = 6 // It's Sunday, so Monday was 6 days ago
	}

	startOfCurrentWeek := today.AddDate(0, 0, -daysSinceMonday)
	startOfPreviousWeek := startOfCurrentWeek.AddDate(0, 0, -7)
	endOfPreviousWeek := startOfCurrentWeek.Add(-time.Nanosecond)

	return startOfPreviousWeek, endOfPreviousWeek
}
