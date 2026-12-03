package meetup

import "time"

type WeekSchedule int

// Represents an offset for a day of the month to start from.
const (
	First  WeekSchedule = 1
	Second WeekSchedule = 8
	Third  WeekSchedule = 15
	Fourth WeekSchedule = 22
	Teenth WeekSchedule = 13
	Last   WeekSchedule = -6
)

// Day returns the day of the month for a meetup.
func Day(wSched WeekSchedule, wDay time.Weekday, month time.Month, year int) int {
	if wSched < 0 {
		month++
	}

	base := time.Date(year, month, int(wSched), 0, 0, 0, 0, time.UTC)
	return base.Day() + int(7+wDay-base.Weekday())%7
}
