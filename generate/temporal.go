package generate

import (
	"strings"
	"time"
)

// normalizeDateFormat converts strftime-style formats (%Y, %m, %d, %H, %M, %S) to Go time format
func normalizeDateFormat(layout string) string {
	if layout == "" {
		return "2006-01-02 15:04:05"
	}
	r := strings.NewReplacer(
		"%Y", "2006",
		"%y", "06",
		"%m", "01",
		"%d", "02",
		"%H", "15",
		"%I", "03",
		"%M", "04",
		"%S", "05",
		"%p", "PM",
	)
	return r.Replace(layout)
}

func parseDateWindow(ctx *Context, dateType string, dataRangeYears int, startStr, stopStr string) (time.Time, time.Time) {
	now := time.Now()
	var begin, end time.Time

	layoutOptions := []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"02/01/2006 15:04:05",
		"02/01/2006",
	}

	parseDate := func(s string) (time.Time, bool) {
		for _, layout := range layoutOptions {
			if t, err := time.Parse(layout, s); err == nil {
				return t, true
			}
		}
		return time.Time{}, false
	}

	if startStr != "" {
		if t, ok := parseDate(startStr); ok {
			begin = t
		}
	}
	if stopStr != "" {
		if t, ok := parseDate(stopStr); ok {
			end = t
		}
	}

	if begin.IsZero() || end.IsZero() {
		dur := time.Duration(dataRangeYears*365*24) * time.Hour
		switch strings.ToLower(dateType) {
		case "future":
			if begin.IsZero() {
				begin = now
			}
			if end.IsZero() {
				end = now.Add(dur)
			}
		case "past":
			if begin.IsZero() {
				begin = now.Add(-dur)
			}
			if end.IsZero() {
				end = now
			}
		default: // "all"
			if begin.IsZero() {
				begin = now.Add(-dur)
			}
			if end.IsZero() {
				end = now.Add(dur)
			}
		}
	}

	if begin.After(end) {
		begin, end = end, begin
	}
	return begin, end
}

func randomTimeBetween(ctx *Context, begin, end time.Time) time.Time {
	diff := end.Unix() - begin.Unix()
	if diff <= 0 {
		return begin
	}
	sec := ctx.RNG.Int63n(diff)
	return begin.Add(time.Duration(sec) * time.Second)
}

// GenerateDate generates a formatted date
func GenerateDate(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	valueFormat := ParseStringParam(params, rawArgs, 0, "valueFormat", "2006-01-02 15:04:05")
	dateType := ParseStringParam(params, rawArgs, 1, "dateType", "all")
	dataRange := ParseIntParam(params, rawArgs, 2, "dataRange", 5)
	start := ParseStringParam(params, rawArgs, 3, "start", "")
	stop := ParseStringParam(params, rawArgs, 4, "stop", "")

	layout := normalizeDateFormat(valueFormat)
	begin, end := parseDateWindow(ctx, dateType, dataRange, start, stop)
	randomTime := randomTimeBetween(ctx, begin, end)
	return randomTime.Format(layout)
}

// GenerateISODate generates an ISO 8601 / RFC3339 date string
func GenerateISODate(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	dateType := ParseStringParam(params, rawArgs, 0, "dateType", "all")
	dataRange := ParseIntParam(params, rawArgs, 1, "dataRange", 5)
	start := ParseStringParam(params, rawArgs, 2, "start", "")
	stop := ParseStringParam(params, rawArgs, 3, "stop", "")
	dateOnly := ParseBoolParam(params, rawArgs, 4, "dateOnly", false)

	begin, end := parseDateWindow(ctx, dateType, dataRange, start, stop)
	randomTime := randomTimeBetween(ctx, begin, end)
	if dateOnly {
		return randomTime.Format("2006-01-02")
	}
	return randomTime.UTC().Format(time.RFC3339)
}

// GenerateTimestamp generates a Unix timestamp
func GenerateTimestamp(ctx *Context, params map[string]interface{}, rawArgs []string) int64 {
	unit := ParseStringParam(params, rawArgs, 0, "unit", "s")
	dateType := ParseStringParam(params, rawArgs, 1, "dateType", "past")
	dataRange := ParseIntParam(params, rawArgs, 2, "dataRange", 5)
	start := ParseStringParam(params, rawArgs, 3, "start", "")
	stop := ParseStringParam(params, rawArgs, 4, "stop", "")

	begin, end := parseDateWindow(ctx, dateType, dataRange, start, stop)
	randomTime := randomTimeBetween(ctx, begin, end)

	if strings.ToLower(unit) == "ms" || strings.ToLower(unit) == "millis" {
		return randomTime.UnixNano() / int64(time.Millisecond)
	}
	return randomTime.Unix()
}

// GenerateTimeOfDay generates a random time of day (HH:MM:SS)
func GenerateTimeOfDay(ctx *Context, params map[string]interface{}, rawArgs []string) string {
	format := ParseStringParam(params, rawArgs, 0, "valueFormat", "15:04:05")
	layout := normalizeDateFormat(format)
	sec := ctx.RNG.Intn(24 * 3600)
	t := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(sec) * time.Second)
	return t.Format(layout)
}

// GenerateAge generates a realistic age integer
func GenerateAge(ctx *Context, params map[string]interface{}, rawArgs []string) int {
	min := ParseIntParam(params, rawArgs, 0, "min", 18)
	max := ParseIntParam(params, rawArgs, 1, "max", 80)
	if min > max {
		min, max = max, min
	}
	return min + ctx.RNG.Intn(max-min+1)
}
