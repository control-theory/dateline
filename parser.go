package dateline

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type ParseResult struct {
	Time          time.Time
	Format        string
	OriginalText  string
	StartIndex    int
	EndIndex      int
	ParsedString  string
	StringWithout string
}

var commonFormats = []string{
	// ISO 8601 and variants (including Go reference format)
	"2006-01-02T15:04:05Z07:00",
	"2006-01-02T15:04:05Z",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02",
	"20060102T150405Z",
	"20060102T150405",
	"20060102",
	
	// Go specific formats
	"Jan 2, 2006 at 3:04pm (MST)",
	"Jan _2 15:04:05",
	"Jan _2 15:04:05.000",
	"Monday, 02-Jan-06 15:04:05 MST",
	"Mon Jan 2 15:04:05 -0700 2006",
	"02 Jan 06 15:04 MST",
	"02 Jan 06 15:04 -0700",
	
	// Bracketed and parentheses formats
	"[02/Jan/2006:15:04:05 -0700]",
	"[15/Mar/2024:14:30:45 +0000]",
	"[2006-01-02T15:04:05Z]",
	"[2006-01-02 15:04:05]",
	"(2006-01-02T15:04:05Z)",
	"(2006-01-02 15:04:05)",
	"(Mon Jan _2 15:04:05 2006)",
	
	// RFC formats
	"Mon, 02 Jan 2006 15:04:05 MST",
	"Mon, 02 Jan 2006 15:04:05 -0700",
	"02 Jan 2006 15:04:05 MST",
	"Monday, 02-Jan-06 15:04:05 MST",
	"Mon Jan _2 15:04:05 MST 2006",
	"Mon Jan _2 15:04:05 2006",
	"Mon Jan 02 15:04:05 -0700 2006",
	time.RFC3339,
	time.RFC3339Nano,
	time.RFC822,
	time.RFC822Z,
	time.RFC850,
	time.RFC1123,
	time.RFC1123Z,
	
	// American formats
	"01/02/2006",
	"1/2/2006",
	"01/02/06",
	"1/2/06",
	"01-02-2006",
	"01.02.2006",
	"01 02 2006",
	"January 2, 2006",
	"Jan 2, 2006",
	"January 2nd, 2006",
	"Jan. 2, 2006",
	"January 2 2006",
	"2 January 2006",
	"2nd January 2006",
	"2nd January, 2006",
	
	// European formats
	"02/01/2006",
	"2/1/2006",
	"02.01.2006",
	"02-01-2006",
	"02 01 2006",
	"2 January 2006",
	"2. January 2006",
	
	// Time formats with dates
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05.999999",
	"2006-01-02 15:04:05.999",
	"01/02/2006 15:04:05",
	"01/02/2006 3:04:05 PM",
	"01/02/2006 3:04 PM",
	"2006/01/02 15:04:05",
	"02.01.2006 15:04:05",
	"02-01-2006 15:04:05",
	
	// MySQL/PostgreSQL
	"2006-01-02 15:04:05",
	"2006-01-02 15:04:05.999999",
	
	// Log formats
	"Jan _2 15:04:05",
	"Jan _2 2006 15:04:05",
	"02/Jan/2006:15:04:05 -0700",
	
	// Compact formats
	"Jan 2",
	"2 Jan",
	"01-02",
	"Jan-02",
	"02-Jan",
	"2006-01",
	"01/2006",
	"Jan 2006",
	"January 2006",
	
	// With timezone
	"2006-01-02T15:04:05-07:00",
	"2006-01-02 15:04:05 MST",
	"2006-01-02 15:04:05 -0700",
	"2006-01-02 15:04:05 -07:00",
	
	// Additional formats
	"2006/01/02",
	"02.01.2006",
	"02-01-2006",
	"2006.01.02",
	"2006_01_02",
	"20060102_150405",
	"2006-01-02_15-04-05",
	
	// Database formats (Oracle, etc.)
	"02-Jan-06",
	"02-JAN-06",
	"02-Jan-2006",
	"02-JAN-2006",
	"02-Jan-06 15.04.05",
	"02-JAN-2006 15:04:05.999999",
	
	// More technical formats
	"2006.01.02_15:04:05",
	"2006/01/02-15:04:05",
	"02.01.2006-15:04:05",
	
	// 12-hour formats
	"3:04 PM",
	"3:04:05 PM",
	"3:04:05.999 PM",
	"03:04 PM",
	"3:04PM",
	"3:04 pm",
	"3:04 P.M.",
	"3:04p",
}

var monthNames = map[string]time.Month{
	"january": time.January, "jan": time.January,
	"february": time.February, "feb": time.February,
	"march": time.March, "mar": time.March,
	"april": time.April, "apr": time.April,
	"may": time.May,
	"june": time.June, "jun": time.June,
	"july": time.July, "jul": time.July,
	"august": time.August, "aug": time.August,
	"september": time.September, "sep": time.September, "sept": time.September,
	"october": time.October, "oct": time.October,
	"november": time.November, "nov": time.November,
	"december": time.December, "dec": time.December,
	// French
	"janvier": time.January, "février": time.February, "mars": time.March,
	"avril": time.April, "mai": time.May, "juin": time.June,
	"juillet": time.July, "août": time.August, "septembre": time.September,
	"octobre": time.October, "novembre": time.November, "décembre": time.December,
	// Spanish
	"enero": time.January, "febrero": time.February, "marzo": time.March,
	"abril": time.April, "mayo": time.May, "junio": time.June,
	"julio": time.July, "agosto": time.August, "septiembre": time.September,
	"octubre": time.October, "noviembre": time.November, "diciembre": time.December,
	// German
	"januar": time.January, "februar": time.February, "märz": time.March,
	"juni": time.June, "juli": time.July,
	"oktober": time.October, "dezember": time.December,
	// Italian
	"gennaio": time.January, "febbraio": time.February, 
	"aprile": time.April, "maggio": time.May, "giugno": time.June,
	"luglio": time.July, "settembre": time.September,
	"ottobre": time.October, "dicembre": time.December,
	// Portuguese
	"janeiro": time.January, "fevereiro": time.February, "março": time.March,
	"maio": time.May, "junho": time.June,
	"julho": time.July, "setembro": time.September,
	"outubro": time.October, "novembro": time.November,
}

var dateRegexes = []*regexp.Regexp{
	// Bracketed formats (priority - check first)
	regexp.MustCompile(`\[\d{1,2}/(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)/\d{4}:\d{2}:\d{2}:\d{2}\s+[+-]\d{4}\]`),
	regexp.MustCompile(`\[[^\]]*\d{4}[^\]]*\]`),
	regexp.MustCompile(`\([^)]*\d{4}[^)]*\)`),
	
	// ISO formats
	regexp.MustCompile(`\b\d{4}-\d{1,2}-\d{1,2}(?:[T\s]\d{1,2}:\d{1,2}(?::\d{1,2})?(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?)?\b`),
	regexp.MustCompile(`\b\d{8}(?:T\d{6}(?:Z)?)?\b`),
	
	// ISO Week formats
	regexp.MustCompile(`\b\d{4}-W\d{1,2}(?:-\d)?\b`),
	regexp.MustCompile(`\b\d{4}W\d{2}\d?\b`),
	regexp.MustCompile(`\bW\d{1,2}[/\-]\d{4}\b`),
	regexp.MustCompile(`\bCW\d{1,2}\s+\d{4}\b`),
	
	// Quarter formats
	regexp.MustCompile(`\bQ[1-4]\s+\d{4}\b`),
	regexp.MustCompile(`\b\d{4}\s+Q[1-4]\b`),
	regexp.MustCompile(`\b\d{4}Q[1-4]\b`),
	regexp.MustCompile(`\b[1-4]Q\d{4}\b`),
	regexp.MustCompile(`\bQ[1-4][/\-]\d{4}\b`),
	
	// Database formats (Oracle, etc.)
	regexp.MustCompile(`\b\d{1,2}-(?:JAN|FEB|MAR|APR|MAY|JUN|JUL|AUG|SEP|OCT|NOV|DEC)-\d{2,4}\b`),
	regexp.MustCompile(`\b\d{1,2}-(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)-\d{2,4}\b`),
	
	// American/European date formats
	regexp.MustCompile(`\b\d{1,2}[/\-\.]\d{1,2}[/\-\.]\d{2,4}\b`),
	regexp.MustCompile(`\b\d{2,4}[/\-\.]\d{1,2}[/\-\.]\d{1,2}\b`),
	
	// Written dates (multilingual)
	regexp.MustCompile(`\b(?:January|February|March|April|May|June|July|August|September|October|November|December|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Sept|Oct|Nov|Dec|janvier|février|mars|avril|mai|juin|juillet|août|septembre|octobre|novembre|décembre|enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|octubre|noviembre|diciembre|januar|februar|märz|juni|juli|oktober|dezember)\.?\s+\d{1,2}(?:st|nd|rd|th)?(?:,?\s+\d{2,4})?\b`),
	regexp.MustCompile(`\b\d{1,2}(?:st|nd|rd|th)?\s+(?:of\s+)?(?:January|February|March|April|May|June|July|August|September|October|November|December|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Sept|Oct|Nov|Dec|mars|marzo|märz|mai|juin|julio|agosto)\.?(?:,?\s+\d{2,4})?\b`),
	regexp.MustCompile(`\b\d{1,2}\s+de\s+(?:enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|octubre|noviembre|diciembre)\s+de\s+\d{4}\b`),
	
	// Time patterns
	regexp.MustCompile(`\b\d{1,2}:\d{2}(?::\d{2})?(?:\.\d+)?(?:\s*(?:AM|PM|am|pm|A\.M\.|P\.M\.|a|p))?\b`),
	
	// Unix timestamps (10-19 digits)
	regexp.MustCompile(`\b\d{10,19}\b`),
	regexp.MustCompile(`@\d{10,19}\b`),
	
	// Asian formats
	regexp.MustCompile(`\d{2,4}年\d{1,2}月\d{1,2}日`),
	regexp.MustCompile(`\d{2,4}년\s*\d{1,2}월\s*\d{1,2}일`),
	
	// Log format
	regexp.MustCompile(`\b(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+\d{1,2}\s+\d{1,2}:\d{2}:\d{2}\b`),
	
	// Technical formats with underscores, special separators
	regexp.MustCompile(`\b\d{8}_\d{6}\b`),
	regexp.MustCompile(`\b\d{4}[_\-\.]\d{2}[_\-\.]\d{2}[_\-]\d{2}[_\-]\d{2}[_\-]\d{2}\b`),
}

func Parse(input string, removeDate bool) (*ParseResult, error) {
	result := &ParseResult{
		OriginalText: input,
	}
	
	// Try relative dates first
	if parsedTime, ok := parseRelativeDate(input); ok {
		result.Time = parsedTime
		result.Format = "relative"
		result.ParsedString = input
		if removeDate {
			result.StringWithout = ""
		} else {
			result.StringWithout = input
		}
		return result, nil
	}
	
	// Try standard formats
	for _, format := range commonFormats {
		if t, err := time.Parse(format, input); err == nil {
			result.Time = t
			result.Format = format
			result.ParsedString = input
			if removeDate {
				result.StringWithout = ""
			} else {
				result.StringWithout = input
			}
			return result, nil
		}
	}
	
	// Try to find dates using regex patterns
	for _, re := range dateRegexes {
		if matches := re.FindStringIndex(input); matches != nil {
			dateStr := input[matches[0]:matches[1]]
			
			// Try to parse the matched string
			parsedTime, format, err := tryParseDate(dateStr)
			if err == nil {
				result.Time = parsedTime
				result.Format = format
				result.ParsedString = dateStr
				result.StartIndex = matches[0]
				result.EndIndex = matches[1]
				
				if removeDate {
					result.StringWithout = strings.TrimSpace(input[:matches[0]] + input[matches[1]:])
				} else {
					result.StringWithout = input
				}
				return result, nil
			}
			
			// Try Unix timestamp
			if ts, ok := parseUnixTimestamp(dateStr); ok {
				result.Time = ts
				result.Format = "unix"
				result.ParsedString = dateStr
				result.StartIndex = matches[0]
				result.EndIndex = matches[1]
				
				if removeDate {
					result.StringWithout = strings.TrimSpace(input[:matches[0]] + input[matches[1]:])
				} else {
					result.StringWithout = input
				}
				return result, nil
			}
		}
	}
	
	// Try to find and parse any number that could be a Unix timestamp
	if ts, start, end, ok := findUnixTimestamp(input); ok {
		result.Time = ts
		result.Format = "unix"
		result.ParsedString = input[start:end]
		result.StartIndex = start
		result.EndIndex = end
		
		if removeDate {
			result.StringWithout = strings.TrimSpace(input[:start] + input[end:])
		} else {
			result.StringWithout = input
		}
		return result, nil
	}
	
	return nil, fmt.Errorf("no date/time found in input string")
}

func tryParseDate(dateStr string) (time.Time, string, error) {
	// Clean the string
	dateStr = strings.TrimSpace(dateStr)
	
	// Try ISO week dates first
	if t, format, err := parseISOWeek(dateStr); err == nil {
		return t, format, nil
	}
	
	// Try quarter formats
	if t, format, err := parseQuarter(dateStr); err == nil {
		return t, format, nil
	}
	
	// Try bracketed formats by removing brackets
	cleaned := dateStr
	if (strings.HasPrefix(dateStr, "[") && strings.HasSuffix(dateStr, "]")) ||
		(strings.HasPrefix(dateStr, "(") && strings.HasSuffix(dateStr, ")")) {
		cleaned = dateStr[1 : len(dateStr)-1]
		if t, format, err := tryParseDate(cleaned); err == nil {
			return t, "bracketed_" + format, nil
		}
	}
	
	// Try all common formats
	for _, format := range commonFormats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, format, nil
		}
	}
	
	// Try multilingual month parsing
	if t, format, err := parseMultilingualDate(dateStr); err == nil {
		return t, format, nil
	}
	
	// Try with normalized separators
	normalized := dateStr
	normalized = strings.ReplaceAll(normalized, ".", "/")
	normalized = strings.ReplaceAll(normalized, "-", "/")
	
	for _, format := range []string{"01/02/2006", "02/01/2006", "2006/01/02"} {
		if t, err := time.Parse(format, normalized); err == nil {
			return t, format, nil
		}
	}
	
	// Try removing ordinal suffixes
	ordinalCleaned := regexp.MustCompile(`(\d+)(?:st|nd|rd|th)`).ReplaceAllString(dateStr, "$1")
	if ordinalCleaned != dateStr {
		return tryParseDate(ordinalCleaned)
	}
	
	return time.Time{}, "", fmt.Errorf("unable to parse date: %s", dateStr)
}

func parseRelativeDate(input string) (time.Time, bool) {
	lower := strings.ToLower(strings.TrimSpace(input))
	now := time.Now()
	
	switch lower {
	case "today":
		return now, true
	case "yesterday":
		return now.AddDate(0, 0, -1), true
	case "tomorrow":
		return now.AddDate(0, 0, 1), true
	case "now":
		return now, true
	}
	
	// Parse relative patterns like "2 days ago", "in 3 hours", etc.
	relativePatterns := []struct {
		re   *regexp.Regexp
		unit string
	}{
		{regexp.MustCompile(`^(\d+)\s+(second|seconds?)\s+ago$`), "second"},
		{regexp.MustCompile(`^(\d+)\s+(minute|minutes?)\s+ago$`), "minute"},
		{regexp.MustCompile(`^(\d+)\s+(hour|hours?)\s+ago$`), "hour"},
		{regexp.MustCompile(`^(\d+)\s+(day|days?)\s+ago$`), "day"},
		{regexp.MustCompile(`^(\d+)\s+(week|weeks?)\s+ago$`), "week"},
		{regexp.MustCompile(`^(\d+)\s+(month|months?)\s+ago$`), "month"},
		{regexp.MustCompile(`^(\d+)\s+(year|years?)\s+ago$`), "year"},
		{regexp.MustCompile(`^in\s+(\d+)\s+(second|seconds?)$`), "second_future"},
		{regexp.MustCompile(`^in\s+(\d+)\s+(minute|minutes?)$`), "minute_future"},
		{regexp.MustCompile(`^in\s+(\d+)\s+(hour|hours?)$`), "hour_future"},
		{regexp.MustCompile(`^in\s+(\d+)\s+(day|days?)$`), "day_future"},
		{regexp.MustCompile(`^in\s+(\d+)\s+(week|weeks?)$`), "week_future"},
		{regexp.MustCompile(`^in\s+(\d+)\s+(month|months?)$`), "month_future"},
		{regexp.MustCompile(`^in\s+(\d+)\s+(year|years?)$`), "year_future"},
	}
	
	for _, pattern := range relativePatterns {
		if matches := pattern.re.FindStringSubmatch(lower); matches != nil {
			n, _ := strconv.Atoi(matches[1])
			future := strings.HasSuffix(pattern.unit, "_future")
			unit := strings.TrimSuffix(pattern.unit, "_future")
			
			if !future {
				n = -n
			}
			
			switch unit {
			case "second":
				return now.Add(time.Duration(n) * time.Second), true
			case "minute":
				return now.Add(time.Duration(n) * time.Minute), true
			case "hour":
				return now.Add(time.Duration(n) * time.Hour), true
			case "day":
				return now.AddDate(0, 0, n), true
			case "week":
				return now.AddDate(0, 0, n*7), true
			case "month":
				return now.AddDate(0, n, 0), true
			case "year":
				return now.AddDate(n, 0, 0), true
			}
		}
	}
	
	// Check for day names
	weekdays := map[string]time.Weekday{
		"monday": time.Monday, "mon": time.Monday,
		"tuesday": time.Tuesday, "tue": time.Tuesday, "tues": time.Tuesday,
		"wednesday": time.Wednesday, "wed": time.Wednesday,
		"thursday": time.Thursday, "thu": time.Thursday, "thurs": time.Thursday,
		"friday": time.Friday, "fri": time.Friday,
		"saturday": time.Saturday, "sat": time.Saturday,
		"sunday": time.Sunday, "sun": time.Sunday,
	}
	
	if strings.HasPrefix(lower, "last ") {
		dayName := strings.TrimPrefix(lower, "last ")
		if weekday, ok := weekdays[dayName]; ok {
			daysBack := int(now.Weekday() - weekday)
			if daysBack <= 0 {
				daysBack += 7
			}
			return now.AddDate(0, 0, -daysBack), true
		}
	}
	
	if strings.HasPrefix(lower, "next ") {
		dayName := strings.TrimPrefix(lower, "next ")
		if weekday, ok := weekdays[dayName]; ok {
			daysForward := int(weekday - now.Weekday())
			if daysForward <= 0 {
				daysForward += 7
			}
			return now.AddDate(0, 0, daysForward), true
		}
	}
	
	return time.Time{}, false
}

func parseUnixTimestamp(s string) (time.Time, bool) {
	// Remove @ prefix if present
	s = strings.TrimPrefix(s, "@")
	
	// Try to parse as number
	if num, err := strconv.ParseInt(s, 10, 64); err == nil {
		// Determine if it's seconds, milliseconds, microseconds, or nanoseconds
		switch len(s) {
		case 10: // seconds
			return time.Unix(num, 0), true
		case 13: // milliseconds
			return time.Unix(num/1000, (num%1000)*1e6), true
		case 16: // microseconds
			return time.Unix(num/1e6, (num%1e6)*1000), true
		case 19: // nanoseconds
			return time.Unix(num/1e9, num%1e9), true
		default:
			// Try to guess based on reasonable date range
			// Seconds: 1000000000 (2001) to 2000000000 (2033)
			if num >= 1000000000 && num < 2000000000 {
				return time.Unix(num, 0), true
			}
			// Milliseconds: 1000000000000 (2001) to 2000000000000 (2033)
			if num >= 1000000000000 && num < 2000000000000 {
				return time.Unix(num/1000, (num%1000)*1e6), true
			}
		}
	}
	
	// Try parsing as float (with decimal)
	if num, err := strconv.ParseFloat(s, 64); err == nil {
		sec := int64(num)
		nsec := int64((num - float64(sec)) * 1e9)
		return time.Unix(sec, nsec), true
	}
	
	return time.Time{}, false
}

func findUnixTimestamp(input string) (time.Time, int, int, bool) {
	// Look for 10-19 digit numbers that could be Unix timestamps
	re := regexp.MustCompile(`\b\d{10,19}\b`)
	if matches := re.FindStringIndex(input); matches != nil {
		numStr := input[matches[0]:matches[1]]
		if ts, ok := parseUnixTimestamp(numStr); ok {
			return ts, matches[0], matches[1], true
		}
	}
	
	// Look for @-prefixed timestamps
	re = regexp.MustCompile(`@\d{10,19}\b`)
	if matches := re.FindStringIndex(input); matches != nil {
		numStr := input[matches[0]:matches[1]]
		if ts, ok := parseUnixTimestamp(numStr); ok {
			return ts, matches[0], matches[1], true
		}
	}
	
	return time.Time{}, 0, 0, false
}

// ParseWithOptions provides more control over parsing behavior
func ParseWithOptions(input string, opts ...ParseOption) (*ParseResult, error) {
	config := &parseConfig{
		removeDate: false,
		location:   time.Local,
	}
	
	for _, opt := range opts {
		opt(config)
	}
	
	result, err := Parse(input, config.removeDate)
	if err != nil {
		return nil, err
	}
	
	// Adjust for location if needed
	if config.location != nil && result.Time.Location() != config.location {
		result.Time = result.Time.In(config.location)
	}
	
	return result, nil
}

type parseConfig struct {
	removeDate bool
	location   *time.Location
}

type ParseOption func(*parseConfig)

func WithDateRemoval(remove bool) ParseOption {
	return func(c *parseConfig) {
		c.removeDate = remove
	}
}

func WithLocation(loc *time.Location) ParseOption {
	return func(c *parseConfig) {
		c.location = loc
	}
}

// Helper function to find all dates in a string
func FindAllDates(input string) ([]*ParseResult, error) {
	var results []*ParseResult
	remaining := input
	offset := 0
	
	for remaining != "" {
		result, err := Parse(remaining, false)
		if err != nil {
			break
		}
		
		// Adjust indices based on offset
		result.StartIndex += offset
		result.EndIndex += offset
		results = append(results, result)
		
		// Move past this date
		if result.EndIndex > result.StartIndex {
			offset += result.EndIndex
			remaining = input[offset:]
		} else {
			break
		}
	}
	
	if len(results) == 0 {
		return nil, fmt.Errorf("no dates found in input")
	}
	
	return results, nil
}

// parseISOWeek parses ISO week date formats like 2024-W11, 2024-W11-5
func parseISOWeek(dateStr string) (time.Time, string, error) {
	// 2024-W11 format
	weekRe := regexp.MustCompile(`^(\d{4})-W(\d{1,2})$`)
	if matches := weekRe.FindStringSubmatch(dateStr); matches != nil {
		year, _ := strconv.Atoi(matches[1])
		week, _ := strconv.Atoi(matches[2])
		
		// Calculate date from ISO week
		jan1 := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		// Find first Monday of the year
		daysToMonday := (8 - int(jan1.Weekday())) % 7
		if jan1.Weekday() == time.Sunday {
			daysToMonday = 1
		}
		firstMonday := jan1.AddDate(0, 0, daysToMonday)
		
		weekDate := firstMonday.AddDate(0, 0, 7*(week-1))
		return weekDate, "iso_week", nil
	}
	
	// 2024-W11-5 format (with day)
	weekDayRe := regexp.MustCompile(`^(\d{4})-W(\d{1,2})-(\d)$`)
	if matches := weekDayRe.FindStringSubmatch(dateStr); matches != nil {
		year, _ := strconv.Atoi(matches[1])
		week, _ := strconv.Atoi(matches[2])
		day, _ := strconv.Atoi(matches[3])
		
		// Calculate date from ISO week and day
		jan1 := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		daysToMonday := (8 - int(jan1.Weekday())) % 7
		if jan1.Weekday() == time.Sunday {
			daysToMonday = 1
		}
		firstMonday := jan1.AddDate(0, 0, daysToMonday)
		
		weekDate := firstMonday.AddDate(0, 0, 7*(week-1)+(day-1))
		return weekDate, "iso_week_day", nil
	}
	
	// 2024W115 format
	compactWeekRe := regexp.MustCompile(`^(\d{4})W(\d{2})(\d)?$`)
	if matches := compactWeekRe.FindStringSubmatch(dateStr); matches != nil {
		year, _ := strconv.Atoi(matches[1])
		week, _ := strconv.Atoi(matches[2])
		day := 1
		if matches[3] != "" {
			day, _ = strconv.Atoi(matches[3])
		}
		
		jan1 := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		daysToMonday := (8 - int(jan1.Weekday())) % 7
		if jan1.Weekday() == time.Sunday {
			daysToMonday = 1
		}
		firstMonday := jan1.AddDate(0, 0, daysToMonday)
		
		weekDate := firstMonday.AddDate(0, 0, 7*(week-1)+(day-1))
		return weekDate, "iso_week_compact", nil
	}
	
	return time.Time{}, "", fmt.Errorf("not an ISO week format")
}

// parseQuarter parses quarter formats like Q1 2024, 2024 Q1, etc.
func parseQuarter(dateStr string) (time.Time, string, error) {
	quarterFormats := []struct {
		re     *regexp.Regexp
		format string
	}{
		{regexp.MustCompile(`^Q([1-4])\s+(\d{4})$`), "quarter_space"},
		{regexp.MustCompile(`^(\d{4})\s+Q([1-4])$`), "quarter_year_first"},
		{regexp.MustCompile(`^(\d{4})Q([1-4])$`), "quarter_compact"},
		{regexp.MustCompile(`^([1-4])Q(\d{4})$`), "quarter_number_first"},
		{regexp.MustCompile(`^Q([1-4])[/\-](\d{4})$`), "quarter_separator"},
		{regexp.MustCompile(`^Q([1-4])-(\d{4})$`), "quarter_dash"},
	}
	
	for _, qf := range quarterFormats {
		matches := qf.re.FindStringSubmatch(dateStr)
		if matches != nil {
			var year, quarter int
			var err error
			
			if qf.format == "quarter_year_first" {
				year, _ = strconv.Atoi(matches[1])
				quarter, _ = strconv.Atoi(matches[2])
			} else if qf.format == "quarter_number_first" {
				quarter, _ = strconv.Atoi(matches[1])
				year, _ = strconv.Atoi(matches[2])
			} else {
				quarter, _ = strconv.Atoi(matches[1])
				year, _ = strconv.Atoi(matches[2])
			}
			
			if err != nil || quarter < 1 || quarter > 4 {
				continue
			}
			
			// Convert quarter to first month of quarter
			month := time.Month((quarter-1)*3 + 1)
			quarterDate := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
			return quarterDate, qf.format, nil
		}
	}
	
	return time.Time{}, "", fmt.Errorf("not a quarter format")
}

// parseMultilingualDate handles dates with multilingual month names
func parseMultilingualDate(dateStr string) (time.Time, string, error) {
	lower := strings.ToLower(dateStr)
	
	// Try to find month names in different languages
	for monthName, month := range monthNames {
		if strings.Contains(lower, monthName) {
			// Try various patterns with this month name
			patterns := []string{
				fmt.Sprintf(`(\d{1,2})\s+%s\s+(\d{2,4})`, monthName),
				fmt.Sprintf(`%s\s+(\d{1,2}),?\s+(\d{2,4})`, monthName),
				fmt.Sprintf(`(\d{1,2})\.?\s+%s\.?\s+(\d{2,4})`, monthName),
				fmt.Sprintf(`(\d{1,2})\s+de\s+%s\s+de\s+(\d{2,4})`, monthName), // Spanish "de"
			}
			
			for _, pattern := range patterns {
				re := regexp.MustCompile(pattern)
				matches := re.FindStringSubmatch(lower)
				if matches != nil {
					var day, year int
					var err error
					
					if strings.Contains(pattern, "de") {
						// Spanish format with "de"
						day, err = strconv.Atoi(matches[1])
						if err != nil {
							continue
						}
						year, err = strconv.Atoi(matches[2])
						if err != nil {
							continue
						}
					} else if strings.Contains(pattern, `%s\s+\(\d`) {
						// Month first format
						day, err = strconv.Atoi(matches[1])
						if err != nil {
							continue
						}
						year, err = strconv.Atoi(matches[2])
						if err != nil {
							continue
						}
					} else {
						// Day first format
						day, err = strconv.Atoi(matches[1])
						if err != nil {
							continue
						}
						year, err = strconv.Atoi(matches[2])
						if err != nil {
							continue
						}
					}
					
					// Handle 2-digit years
					if year < 100 {
						if year < 50 {
							year += 2000
						} else {
							year += 1900
						}
					}
					
					date := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
					return date, "multilingual_" + monthName, nil
				}
			}
		}
	}
	
	return time.Time{}, "", fmt.Errorf("not a multilingual date format")
}