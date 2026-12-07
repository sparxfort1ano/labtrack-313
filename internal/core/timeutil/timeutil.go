package timeutil

import (
	"time"
	_ "time/tzdata"
)

const displayLayout = "02.01.2006 15:04"

// Formatter converts UTC moments into the display time zone.
type Formatter struct {
	loc *time.Location
}

func NewFormatter(loc *time.Location) *Formatter {
	return &Formatter{
		loc: loc,
	}
}

func (f *Formatter) Format(t time.Time) string {
	return t.In(f.loc).Format(displayLayout)
}
