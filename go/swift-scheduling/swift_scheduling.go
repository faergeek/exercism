package swiftscheduling

import (
	"strconv"
	"time"
)

func DeliveryDate(start, delivery string) string {
	now, err := time.Parse("2006-01-02T15:04:05", start)
	if err != nil {
		panic(err)
	}

	var result time.Time
	switch delivery {
	case "NOW":
		result = now.Add(2 * time.Hour)
	case "ASAP":
		if now.Hour() < 13 {
			result = time.Date(now.Year(), now.Month(), now.Day(), 17, 0, 0, 0, time.UTC)
		} else {
			result = time.Date(now.Year(), now.Month(), now.Day()+1, 13, 0, 0, 0, time.UTC)
		}
	case "EOW":
		if now.Weekday() <= time.Wednesday {
			result = time.Date(now.Year(), now.Month(), now.Day()+int(time.Friday-now.Weekday()), 17, 0, 0, 0, time.UTC)
		} else {
			result = time.Date(now.Year(), now.Month(), now.Day()+int(7-now.Weekday()), 20, 0, 0, 0, time.UTC)
		}
	default:
		if delivery[len(delivery)-1] == 'M' {
			n, err := strconv.Atoi(delivery[:len(delivery)-1])
			if err != nil {
				panic(err)
			}

			nth := time.Month(n)
			if now.Month() < nth {
				result = time.Date(now.Year(), nth, 1, 8, 0, 0, 0, time.UTC)
			} else {
				result = time.Date(now.Year()+1, nth, 1, 8, 0, 0, 0, time.UTC)
			}

			var daysToAdd int
			if result.Weekday() == time.Sunday {
				daysToAdd = 1
			} else if result.Weekday() == time.Saturday {
				daysToAdd = 2
			}

			result = time.Date(result.Year(), result.Month(), result.Day()+daysToAdd, 8, 0, 0, 0, time.UTC)
		} else if delivery[0] == 'Q' {
			n, err := strconv.Atoi(delivery[1:])
			if err != nil {
				panic(err)
			}

			nth := time.Month(n * 3)
			if now.Month() <= nth {
				result = time.Date(now.Year(), nth+1, 0, 8, 0, 0, 0, time.UTC)
			} else {
				result = time.Date(now.Year()+1, nth+1, 0, 8, 0, 0, 0, time.UTC)
			}

			var daysToSub int
			if result.Weekday() == time.Sunday {
				daysToSub = 2
			} else if result.Weekday() == time.Saturday {
				daysToSub = 1
			}

			result = time.Date(result.Year(), result.Month(), result.Day()-daysToSub, 8, 0, 0, 0, time.UTC)
		} else {
			panic("Not implemented: " + delivery)
		}
	}

	return result.Format("2006-01-02T15:04:05")
}
