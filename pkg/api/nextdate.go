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

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return "", errors.New("empty repeat")
	}

	start, err := time.Parse(DateLayout, dstart)
	if err != nil {
		return "", fmt.Errorf("bad start date: %v", err)
	}

	date := start

	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	step := func() error {
		parts := strings.Fields(repeat)
		switch parts[0] {
		case "y":
			date = date.AddDate(1, 0, 0)
			return nil

		case "d":
			if len(parts) != 2 {
				return errors.New("bad d format")
			}
			n, err := strconv.Atoi(parts[1])
			if err != nil || n < 1 || n > 400 {
				return errors.New("bad d interval")
			}
			date = date.AddDate(0, 0, n)
			return nil

		default:
			return errors.New("unsupported repeat")
		}
	}

	if err := step(); err != nil {
		return "", err
	}

	for !date.After(now) {
		if err := step(); err != nil {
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
