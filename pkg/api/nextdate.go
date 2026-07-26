package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	dateOnly := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)
	nowOnly := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)
	return dateOnly.After(nowOnly)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat is empty")
	}

	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", err
	}

	parts := strings.Split(repeat, " ")
	if len(parts) == 0 || parts[0] == "" {
		return "", errors.New("invalid repeat")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("invalid d rule")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", errors.New("invalid d interval")
		}
		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format("20060102"), nil

	case "y":
		if len(parts) != 1 {
			return "", errors.New("invalid y rule")
		}
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format("20060102"), nil

	case "w":
		if len(parts) != 2 {
			return "", errors.New("invalid w rule")
		}
		dayStrs := strings.Split(parts[1], ",")
		weekdays := make(map[time.Weekday]bool)
		for _, s := range dayStrs {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 7 {
				return "", errors.New("invalid weekday")
			}
			if n == 7 {
				weekdays[time.Sunday] = true
			} else {
				weekdays[time.Weekday(n)] = true
			}
		}
		for {
			date = date.AddDate(0, 0, 1)
			if afterNow(date, now) && weekdays[date.Weekday()] {
				return date.Format("20060102"), nil
			}
		}

	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("invalid m rule")
		}
		days, err := parseMonthDays(parts[1])
		if err != nil {
			return "", err
		}
		months := map[time.Month]bool{
			1: true, 2: true, 3: true, 4: true, 5: true, 6: true,
			7: true, 8: true, 9: true, 10: true, 11: true, 12: true,
		}
		if len(parts) == 3 {
			months = make(map[time.Month]bool)
			for _, s := range strings.Split(parts[2], ",") {
				n, err := strconv.Atoi(s)
				if err != nil || n < 1 || n > 12 {
					return "", errors.New("invalid month")
				}
				months[time.Month(n)] = true
			}
		}
		for {
			date = date.AddDate(0, 0, 1)
			if afterNow(date, now) && months[date.Month()] && matchMonthDay(date, days) {
				return date.Format("20060102"), nil
			}
		}

	default:
		return "", fmt.Errorf("unsupported repeat: %s", parts[0])
	}
}

func parseMonthDays(s string) ([]int, error) {
	var days []int
	for _, part := range strings.Split(s, ",") {
		n, err := strconv.Atoi(part)
		if err != nil || n < -2 || n == 0 || n > 31 {
			return nil, errors.New("invalid day of month")
		}
		days = append(days, n)
	}
	if len(days) == 0 {
		return nil, errors.New("empty days")
	}
	return days, nil
}

func matchMonthDay(date time.Time, days []int) bool {
	day := date.Day()
	last := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	for _, d := range days {
		switch {
		case d > 0:
			if day == d {
				return true
			}
		case d == -1:
			if day == last {
				return true
			}
		case d == -2:
			if day == last-1 {
				return true
			}
		}
	}
	return false
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.URL.Query().Get("now")
	dstart := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	now := time.Now()
	if nowStr != "" {
		t, err := time.Parse("20060102", nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		now = t
	}

	next, err := NextDate(now, dstart, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(next))
}
