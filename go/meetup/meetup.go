package meetup

import "time"

type WeekSchedule = int

const (
	First WeekSchedule = iota
	Second
	Third
	Fourth
	Teenth
	Last
)

func findNthWeekday(n int, wDay time.Weekday, month time.Month, year int) time.Time {
	result := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	daysToAdd := int(7+wDay-result.Weekday())%7 + n*7

	return result.Add(time.Duration(daysToAdd) * 24 * time.Hour)
}

func Day(wSched WeekSchedule, wDay time.Weekday, month time.Month, year int) int {
	var result time.Time
	switch wSched {
	case First:
		result = findNthWeekday(0, wDay, month, year)
	case Second:
		result = findNthWeekday(1, wDay, month, year)
	case Third:
		result = findNthWeekday(2, wDay, month, year)
	case Fourth:
		result = findNthWeekday(3, wDay, month, year)
	case Teenth:
		result = time.Date(year, month, 13, 0, 0, 0, 0, time.UTC)
		daysToAdd := (7 + wDay - result.Weekday()) % 7
		result = result.Add(time.Duration(daysToAdd) * 24 * time.Hour)
	case Last:
		result = time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
		daysToAdd := (wDay - result.Weekday() - 7) % 7
		result = result.Add(time.Duration(daysToAdd) * 24 * time.Hour)
	}

	return result.Day()
}
