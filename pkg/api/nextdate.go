package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateLayout = "20060102"

func truncateDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return "", errors.New("empty repeat")
	}

	start, err := time.ParseInLocation(DateLayout, dstart, now.Location())
	if err != nil {
		return "", fmt.Errorf("bad start date: %v", err)
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("bad repeat format")
	}

	stepOnce := func(d time.Time) (time.Time, error) {
		switch parts[0] {
		case "y":
			y, m, day := d.Date()
			nextYear := y + 1
			if m == time.February && day == 29 {
				if _, err := time.ParseInLocation(DateLayout, fmt.Sprintf("%04d0229", nextYear), d.Location()); err != nil {
					return time.Date(nextYear, time.March, 1, 0, 0, 0, 0, d.Location()), nil
				}
				return time.Date(nextYear, time.February, 29, 0, 0, 0, 0, d.Location()), nil
			}
			return d.AddDate(1, 0, 0), nil

		case "d":
			if len(parts) != 2 {
				return time.Time{}, errors.New("bad d format")
			}
			n, err := strconv.Atoi(parts[1])
			if err != nil || n < 1 || n > 400 {
				return time.Time{}, errors.New("bad d interval")
			}
			return d.AddDate(0, 0, n), nil

		default:
			return time.Time{}, errors.New("unsupported repeat")
		}
	}

	today := truncateDate(now)
	date := start

	date, err = stepOnce(date)
	if err != nil {
		return "", err
	}

	for !afterNow(date, today) {
		date, err = stepOnce(date)
		if err != nil {
			return "", err
		}
	}

	return date.Format(DateLayout), nil
}

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	sNow := strings.TrimSpace(q.Get("now"))
	sDate := strings.TrimSpace(q.Get("date"))
	repeat := q.Get("repeat")

	if sNow == "" || sDate == "" {
		_, _ = w.Write([]byte("bad params"))
		return
	}
	now, err := time.Parse(DateLayout, sNow)
	if err != nil {
		_, _ = w.Write([]byte("bad now"))
		return
	}

	next, err := NextDate(now, sDate, repeat)
	if err != nil {
		_, _ = w.Write([]byte(err.Error()))
		return
	}
	_, _ = w.Write([]byte(next))
}
