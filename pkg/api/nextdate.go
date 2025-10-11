package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"final-task-GO/pkg/db"
)

const DateLayout = "20060102"

func lastDayOfMonth(year int, month time.Month) int {
	t := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	t = t.AddDate(0, 0, -1)
	return t.Day()
}

func isLeap(year int) bool {
	return (year%4 == 0 && year%100 != 0) || (year%400 == 0)
}

func NextDate(now time.Time, dstart, repeat string) (string, error) {
	if strings.TrimSpace(repeat) == "" {
		return "", errors.New("repeat not set")
	}

	start, err := time.ParseInLocation(DateLayout, dstart, now.Location())
	if err != nil {
		return "", fmt.Errorf("incorrect date: %w", err)
	}
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, now.Location())
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", errors.New("invalid repeat format")
	}

	switch parts[0] {
	case "d":
		if len(parts) < 2 {
			return "", errors.New("the interval for d is not specified")
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n < 1 || n > 400 {
			return "", errors.New("incorrect interval for d")
		}
		date := start
		for !date.After(now) || !date.After(start) {
			date = date.AddDate(0, 0, n)
			if date.Year()-start.Year() > 1000 {
				return "", errors.New("The range is too large for d")
			}
		}
		return date.Format(DateLayout), nil

	case "y":
		date := start
		for !date.After(now) || !date.After(start) {
			year := date.Year() + 1
			day := date.Day()
			month := date.Month()
			if month == time.February && day == 29 && !isLeap(year) {
				day = 1
				month = time.March
			}
			date = time.Date(year, month, day, 0, 0, 0, 0, now.Location())
		}
		return date.Format(DateLayout), nil

	case "w":
		if len(parts) < 2 {
			return "", errors.New("there is no list of days for w")
		}
		daysToken := parts[1]
		weekParts := strings.Split(daysToken, ",")
		targetWeekdays := map[time.Weekday]bool{}
		for _, s := range weekParts {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 7 {
				return "", fmt.Errorf("incorrect day of the week: %s", s)
			}
			var wd time.Weekday
			if n == 7 {
				wd = time.Sunday
			} else {
				wd = time.Weekday(n)
			}
			targetWeekdays[wd] = true
		}
		startSearch := start
		if now.Before(startSearch) {
			startSearch = start
		}
		d := startSearch.AddDate(0, 0, 1)
		for i := 0; i < 7*400; i++ {
			if targetWeekdays[d.Weekday()] {
				if d.After(start) && d.After(now) {
					return d.Format(DateLayout), nil
				}
			}
			d = d.AddDate(0, 0, 1)
		}
		return "", errors.New("couldn't find the date for w")

	case "m":
		if len(parts) < 2 {
			return "", errors.New("the list of days for m is not specified")
		}
		daysToken := parts[1]
		monthToken := ""
		if len(parts) >= 3 {
			monthToken = parts[2]
		}

		rawDays := strings.Split(daysToken, ",")
		var daysSpec []int
		allNegative := true
		hasMinusOne := false
		for _, ds := range rawDays {
			ds = strings.TrimSpace(ds)
			if ds == "" {
				continue
			}
			n, err := strconv.Atoi(ds)
			if err != nil {
				return "", fmt.Errorf("incorrect day value in m: %s", ds)
			}
			if n == 0 || n < -31 || n > 31 {
				return "", fmt.Errorf("incorrect day value in m: %d", n)
			}
			if n > 0 {
				allNegative = false
			}
			if n == -1 {
				hasMinusOne = true
			}
			daysSpec = append(daysSpec, n)
		}
		if len(daysSpec) == 0 {
			return "", errors.New("there are no valid days for m")
		}

		if allNegative && len(daysSpec) > 1 && !hasMinusOne {
			return "", errors.New("incorrect rule m with several negative days without -1")
		}

		var monthsFilter map[int]bool
		if monthToken != "" {
			monthsFilter = map[int]bool{}
			rawMonths := strings.Split(monthToken, ",")
			for _, ms := range rawMonths {
				ms = strings.TrimSpace(ms)
				if ms == "" {
					continue
				}
				mn, err := strconv.Atoi(ms)
				if err != nil || mn < 1 || mn > 12 {
					return "", fmt.Errorf("incorrect month number in m: %s", ms)
				}
				monthsFilter[mn] = true
			}
			if len(monthsFilter) == 0 {
				monthsFilter = nil
			}
		}

		startSearch := start
		if now.After(startSearch) {
			startSearch = now
		}
		check := time.Date(startSearch.Year(), startSearch.Month(), 1, 0, 0, 0, 0, time.UTC)

		for monthIter := 0; monthIter < 400; monthIter++ {
			year, month, _ := check.Date()
			monthNum := int(month)
			if monthsFilter != nil && !monthsFilter[monthNum] {
				check = check.AddDate(0, 1, 0)
				continue
			}
			last := lastDayOfMonth(year, month)

			candidates := make([]int, 0, len(daysSpec))
			for _, ds := range daysSpec {
				if ds > 0 {
					if ds <= last {
						candidates = append(candidates, ds)
					} else {
						continue
					}
				} else {
					dd := last + ds + 1
					if dd >= 1 && dd <= last {
						candidates = append(candidates, dd)
					} else {
						return "", fmt.Errorf("incorrect negative day %d for the month %d-%02d", ds, year, month)
					}
				}
			}

			if len(candidates) > 1 {
				for i := 0; i < len(candidates); i++ {
					for j := i + 1; j < len(candidates); j++ {
						if candidates[i] > candidates[j] {
							candidates[i], candidates[j] = candidates[j], candidates[i]
						}
					}
				}
			}

			for _, day := range candidates {
				cand := time.Date(year, month, day, 0, 0, 0, 0, now.Location())
				if cand.After(start) && cand.After(now) {
					return cand.Format(DateLayout), nil
				}
			}

			check = check.AddDate(0, 1, 0)
		}
		return "", errors.New("couldn't find the date for m")

	default:
		return "", fmt.Errorf("unsupported repeat")
	}
}

func NextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	if dateStr == "" || strings.TrimSpace(repeat) == "" {
		http.Error(w, "date and repeat are required", http.StatusBadRequest)
		return
	}

	var now time.Time
	var err error
	if strings.TrimSpace(nowStr) == "" {
		now = time.Now()
	} else {
		now, err = time.ParseInLocation(DateLayout, nowStr, time.UTC)
		if err != nil {
			http.Error(w, "incorrect now format", http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, err := fmt.Fprint(w, next); err != nil {
		http.Error(w, "failed to write response", http.StatusInternalServerError)
		return
	}
}

func CheckDate(task *db.Task, now time.Time) error {
	layout := DateLayout
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	if task.Date == "" || task.Date == "today" {
		task.Date = now.Format(layout)
		return nil
	}

	t, err := time.ParseInLocation(layout, task.Date, time.UTC)
	if err != nil {
		return errors.New("incorrect date format")
	}

	if strings.TrimSpace(task.Repeat) != "" {
		if t.Before(now) {
			next, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return errors.New("incorrect repetition rule")
			}
			task.Date = next
		}
	} else {
		if t.Before(now) {
			task.Date = now.Format(layout)
		}
	}

	return nil
}
