package abc

import "time"

func Build(loc *time.Location) time.Time {
	return time.Date(2024, 1, 2, 3, 4, 5, 6, loc)
}
