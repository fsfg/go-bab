package helpers

import "time"

// 2006-01-02 -- Mon Jan 2 15:04:05 -0700 MST 2006
const layout = "2006-01-02"

func HumanDate(t time.Time) string {
	return t.Format(layout)
}

func ParseDate(d string) (time.Time, error) {
	return time.Parse(layout, d)
}

func FormatDate(t time.Time, f string) string {
	return t.Format(f)
}
