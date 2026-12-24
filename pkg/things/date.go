package things

import "time"

func encodeDate(t time.Time) int {
	return t.Year()<<16 | int(t.Month())<<12 | t.Day()<<7
}

func decodeDate(packed int, loc *time.Location) time.Time {
	year := packed >> 16
	month := time.Month((packed >> 12) & 15)
	day := (packed >> 7) & 31

	return time.Date(year, month, day, 0, 0, 0, 0, loc)
}
