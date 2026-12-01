package businesscalendar

import (
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/storage"
	"webtyp.com/time"
)

func (m *Module) getWeeklyBounds(dayOfWeek int) (DayDetail, error) {
	wins, err := m.weeklyWindows(dayOfWeek)
	if err != nil {
		return DayDetail{}, err
	}
	if len(wins) == 0 {
		return DayDetail{ClosedBy: ClosedWeekly}, nil
	}
	minOpen, maxClose := wins[0].OpenMin, wins[0].CloseMin
	for _, w := range wins[1:] {
		if w.OpenMin < minOpen {
			minOpen = w.OpenMin
		}
		if w.CloseMin > maxClose {
			maxClose = w.CloseMin
		}
	}
	return DayDetail{Limits: time.DayLimits{Open: true, OpenMin: minOpen, CloseMin: maxClose}}, nil
}

// DayWindows returns every open attention window for date (supporting continuous
// or split morning/afternoon schedules). Returns nil when closed by holiday,
// local closure, or weekly schedule.
func (m *Module) DayWindows(date time.Unix) ([]time.DayLimits, error) {
	if _, found, err := firstRow(m.store, func() model.Model { return &Closure{} },
		storage.Eq("specific_date", int64(date))); err != nil {
		return nil, err
	} else if found {
		return nil, nil
	}
	if _, found, err := firstRow(m.store, func() model.Model { return &Holiday{} },
		storage.Eq("specific_date", int64(date))); err != nil {
		return nil, err
	} else if found {
		return nil, nil
	}
	return m.weeklyWindows(time.WeekdayUTC(date))
}

func (m *Module) weeklyWindows(dayOfWeek int) ([]time.DayLimits, error) {
	rows, err := allRows(m.store, func() model.Model { return &BusinessHours{} },
		storage.Eq("day_of_week", int64(dayOfWeek)))
	if err != nil {
		return nil, err
	}
	var wins []time.DayLimits
	for _, r := range rows {
		bh := r.(*BusinessHours)
		if !bh.IsOpen {
			continue
		}
		open, err := storedClock("open_min", bh.OpenMin)
		if err != nil {
			return nil, err
		}
		closeAt, err := storedClock("close_min", bh.CloseMin)
		if err != nil {
			return nil, err
		}
		wins = append(wins, time.DayLimits{Open: true, OpenMin: open, CloseMin: closeAt})
	}
	for i := 1; i < len(wins); i++ {
		for j := i; j > 0 && wins[j-1].OpenMin > wins[j].OpenMin; j-- {
			wins[j-1], wins[j] = wins[j], wins[j-1]
		}
	}
	return wins, nil
}

func (m *Module) GetDayDetail(date time.Unix) (DayDetail, error) {
	if _, found, err := firstRow(m.store, func() model.Model { return &Closure{} },
		storage.Eq("specific_date", int64(date))); err != nil {
		return DayDetail{}, err
	} else if found {
		return DayDetail{ClosedBy: ClosedLocal}, nil
	}
	if _, found, err := firstRow(m.store, func() model.Model { return &Holiday{} },
		storage.Eq("specific_date", int64(date))); err != nil {
		return DayDetail{}, err
	} else if found {
		return DayDetail{ClosedBy: ClosedHoliday}, nil
	}
	return m.getWeeklyBounds(time.WeekdayUTC(date))
}

func (m *Module) DayLimits(date time.Unix) (time.DayLimits, error) {
	d, err := m.GetDayDetail(date)
	return d.Limits, err
}

func (m *Module) WeekdayLimits(dayOfWeek int) (time.DayLimits, error) {
	if dayOfWeek < 0 || dayOfWeek > 6 {
		return time.DayLimits{}, ErrInvalidWeekday
	}
	d, err := m.getWeeklyBounds(dayOfWeek)
	return d.Limits, err
}

func (m *Module) ClosedDates(from, to time.Unix) (holidays, closures []string, err error) {
	hs, err := m.ListHolidays(int64(from), int64(to), "", "", 0)
	if err != nil {
		return nil, nil, err
	}
	cs, err := m.ListClosures(int64(from), int64(to), "", "", 0)
	if err != nil {
		return nil, nil, err
	}
	for _, h := range hs {
		holidays = append(holidays, dateText(time.Unix(h.SpecificDate)))
	}
	for _, c := range cs {
		closures = append(closures, dateText(time.Unix(c.SpecificDate)))
	}
	return holidays, closures, nil
}

func dateText(day time.Unix) string {
	y, mo, d, _, _, _ := time.CivilUTC(day)
	return fmt.Sprintf("%04d-%02d-%02d", y, mo, d)
}
