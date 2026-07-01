package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const dateLayout = "20060102"

// NextDate вычисляет следующую дату выполнения задачи по правилу repeat.
func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	if repeat == "" {
		return "", errors.New("repeat rule is empty")
	}

	startDate, err := time.Parse(dateLayout, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid start date: %w", err)
	}

	parts := strings.Fields(repeat)

	switch parts[0] {
	case "d":
		return nextDaily(now, startDate, parts)
	case "y":
		return nextYearly(now, startDate)
	case "w":
		return nextWeekly(now, parts)
	case "m":
		return nextMonthly(now, startDate, parts)
	default:
		return "", errors.New("unknown repeat rule")
	}
}

// nextDaily вычисляет следующую дату для правила d
func nextDaily(now time.Time, dstart time.Time, parts []string) (string, error) {
	if len(parts) != 2 {
		return "", errors.New("invalid daily rule")
	}

	intervalDays, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", errors.New("invalid daily interval")
	}
	if intervalDays < 1 || intervalDays > 400 {
		return "", fmt.Errorf("invalid daily interval %d", intervalDays)
	}

	dstart = dstart.AddDate(0, 0, intervalDays)

	for !afterNow(dstart, now) {
		dstart = dstart.AddDate(0, 0, intervalDays)
	}

	return dstart.Format(dateLayout), nil

}

// nextYearly вычисляет следующую дату для ежегодного повторения.
func nextYearly(now time.Time, dstart time.Time) (string, error) {
	dstart = dstart.AddDate(1, 0, 0)
	for !afterNow(dstart, now) {
		dstart = dstart.AddDate(1, 0, 0)

	}
	return dstart.Format(dateLayout), nil
}

// nextWeekly ищет ближайшую дату после now,
// день недели которой указан в правиле w.
func nextWeekly(now time.Time, parts []string) (string, error) {

	if len(parts) != 2 {
		return "", errors.New("invalid weekly rule")
	}
	weekdayParts := strings.Split(parts[1], ",")

	var weekdays []int

	for _, d := range weekdayParts {
		value, err := strconv.Atoi(d)
		if err != nil {
			return "", errors.New("invalid weekday")
		}
		if value < 1 || value > 7 {
			return "", fmt.Errorf("invalid weekday: %d", value)
		}
		weekdays = append(weekdays, value)
	}

	date := now.AddDate(0, 0, 1)

	for i := 0; i < 7; i++ {
		weekday := weekdayNumber(date)

		if containsWeekday(weekdays, weekday) {
			return date.Format(dateLayout), nil
		}

		date = date.AddDate(0, 0, 1)
	}

	return date.Format(dateLayout), nil

}

// nextMonthly вычисляет следующую дату для ежемесячного повторения.
func nextMonthly(now time.Time, dstart time.Time, parts []string) (string, error) {
	if len(parts) < 2 || len(parts) > 3 {
		return "", errors.New("invalid monthly rule")
	}
	if len(parts[1]) == 0 {
		return "", errors.New("invalid monthly day")
	}

	monthDays, err := parseDays(parts[1])

	if err != nil {
		return "", err
	}

	months := []int{}

	if len(parts) == 3 {
		months, err = parseMonths(parts[2])
		if err != nil {
			return "", err
		}
	}

	date := now.AddDate(0, 0, 1)

	if afterNow(dstart, now) {
		date = dstart.AddDate(0, 0, 1)
	}

	for {
		if matchesMonth(date, months) && matchesMonthDay(date, monthDays) {
			return date.Format(dateLayout), nil
		}
		date = date.AddDate(0, 0, 1)
	}

}

// date > now
func afterNow(date, now time.Time) bool {
	if date.After(now) {
		return true
	}
	return false
}

// Меняем формат недели под формат задания
func weekdayNumber(date time.Time) int {
	weekday := int(date.Weekday())
	if weekday == 0 {
		return 7
	}
	return weekday
}

func matchesMonth(date time.Time, months []int) bool {
	if len(months) == 0 {
		return true
	}
	for _, m := range months {
		if int(date.Month()) == m {
			return true
		}
	}
	return false
}

func matchesMonthDay(date time.Time, intervalDays []int) bool {
	lastDay := time.Date(
		date.Year(),
		date.Month()+1,
		0,
		0, 0, 0, 0,
		date.Location(),
	).Day()

	for _, d := range intervalDays {
		switch d {
		case -1:
			if date.Day() == lastDay {
				return true
			}
		case -2:
			if date.Day() == lastDay-1 {
				return true
			}
		default:
			if date.Day() == d {
				return true
			}
		}
	}
	return false
}

func parseDays(intervalDaysRepeat string) ([]int, error) {
	weekdayParts := strings.Split(intervalDaysRepeat, ",")

	var intervalDays []int

	for _, d := range weekdayParts {
		value, err := strconv.Atoi(d)
		if err != nil {
			return nil, errors.New("invalid monthly day")
		}
		if !validMonthDay(value) {
			return intervalDays, errors.New("invalid monthly day")
		}

		intervalDays = append(intervalDays, value)
	}
	return intervalDays, nil
}

func parseMonths(monthRepeat string) ([]int, error) {
	monthStr := strings.Split(monthRepeat, ",")

	var months []int

	for _, d := range monthStr {
		value, err := strconv.Atoi(d)
		if err != nil {
			return nil, errors.New("invalid month")
		}
		if value > 12 || value < 1 {
			return months, errors.New("invalid month")
		}
		months = append(months, value)
	}
	return months, nil
}

// containsWeekday возвращает true, если текущий день недели присутствует в правиле повторения задачи.
func containsWeekday(intervalDays []int, weekday int) bool {
	for _, day := range intervalDays {
		if day == weekday {
			return true
		}
	}
	return false
}

func validMonthDay(day int) bool {
	return day == -1 || day == -2 || day >= 1 && day <= 31
}
