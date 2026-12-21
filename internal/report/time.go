package report

import (
	"sync"
	"time"
)

const ukDateTimeLayout = "Date: 2006-01-02 Time: 15.04.05"

var ukLocation = sync.OnceValue(func() *time.Location {
	loc, err := time.LoadLocation("Europe/London")
	if err != nil {
		panic("load Europe/London timezone: " + err.Error())
	}
	return loc
})

func formatUKDateTime(t time.Time) string {
	return t.In(ukLocation()).Format(ukDateTimeLayout)
}
