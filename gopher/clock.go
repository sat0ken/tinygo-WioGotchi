package gopher

// Calendar arithmetic and the clock editor (ClockEditor.h). Timestamps are
// Unix seconds in local time, as on the original's RTC.

const ClockMinYear, ClockMaxYear = 2024, 2063

func leapYear(year uint32) bool { return year%4 == 0 && (year%100 != 0 || year%400 == 0) }

var monthLengths = [12]uint8{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}

func monthDays(year, month uint32) uint32 {
	return uint32(monthLengths[month-1]) + b2u(month == 2 && leapYear(year))
}

func ClockTimestamp(year, month, day, hour, minute uint32) uint32 {
	var days uint32
	for y := uint32(2000); y < year; y++ {
		days += 365 + b2u(leapYear(y))
	}
	for m := uint32(1); m < month; m++ {
		days += monthDays(year, m)
	}
	return 946684800 + (days+day-1)*86400 + hour*3600 + minute*60
}

func ValidClock(stamp uint32) bool {
	return stamp >= ClockTimestamp(ClockMinYear, 1, 1, 0, 0) && stamp < ClockTimestamp(ClockMaxYear+1, 1, 1, 0, 0)
}

type ClockEditor struct {
	Year, Month, Day, Hour, Minute, Field uint32
}

func newClockEditor() ClockEditor {
	return ClockEditor{Year: ClockMinYear, Month: 1, Day: 1, Field: 3}
}

func (c *ClockEditor) Begin(stamp uint32) {
	if !ValidClock(stamp) {
		stamp = ClockTimestamp(ClockMinYear, 1, 1, 0, 0)
	}
	days := (stamp - 946684800) / 86400
	c.Year = 2000
	for days >= 365+b2u(leapYear(c.Year)) {
		days -= 365 + b2u(leapYear(c.Year))
		c.Year++
	}
	c.Month = 1
	for days >= monthDays(c.Year, c.Month) {
		days -= monthDays(c.Year, c.Month)
		c.Month++
	}
	c.Day = days + 1
	c.Hour = stamp / 3600 % 24
	c.Minute = stamp / 60 % 60
	c.Field = 3
}

func (c *ClockEditor) Move(direction int) { c.Field = uint32((int(c.Field) + direction + 5) % 5) }

func (c *ClockEditor) Adjust(direction int) {
	const years = ClockMaxYear - ClockMinYear + 1
	switch c.Field {
	case 0:
		c.Year = ClockMinYear + uint32((int(c.Year-ClockMinYear)+direction+years)%years)
	case 1:
		c.Month = 1 + uint32((int(c.Month)-1+direction+12)%12)
	case 2:
		n := int(monthDays(c.Year, c.Month))
		c.Day = 1 + uint32((int(c.Day)-1+direction+n)%n)
	case 3:
		c.Hour = uint32((int(c.Hour) + direction + 24) % 24)
	case 4:
		c.Minute = uint32((int(c.Minute) + direction + 60) % 60)
	}
	if limit := monthDays(c.Year, c.Month); c.Day > limit {
		c.Day = limit
	}
}

func (c *ClockEditor) Timestamp() uint32 {
	return ClockTimestamp(c.Year, c.Month, c.Day, c.Hour, c.Minute)
}
