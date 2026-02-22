package helper

import "time"

const formatDate1 = "2006-01-02 15:04:05"

func ParseDate1(value string) (time.Time, error) {
	return time.Parse(formatDate1, value)
}

func ParseDateTime1(value string) (time.Time, error) {
	return time.Parse(formatDate1, value)
}

func FormatDate1(t time.Time) string {
	return t.Format(formatDate1)
}

func FormatDateTime1(t time.Time) string {
	return t.Format(formatDate1)
}
