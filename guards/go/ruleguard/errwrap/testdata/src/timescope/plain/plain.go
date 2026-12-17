package plain

import "time"

func Build(loc *time.Location) time.Time {
	_ = time.Now().In(time.Local)
	return time.Date(2024, 1, 2, 3, 4, 5, 6, loc)
}
