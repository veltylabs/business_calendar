package businesscalendar

import (
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/storage"
	"webtyp.com/time"
)

// SyncYear importa los feriados oficiales de year desde Deps.Holidays. Si la fuente no está configurada, falla o
// devuelve vacío, copia los feriados del año anterior (year-1) como respaldo no destructivo y devuelve
// copiedFromPrev=true para avisar al administrador que revise feriados móviles (Semana Santa, elecciones; D7).
func (m *Module) SyncYear(year int) (copiedFromPrev bool, added int, err error) {
	if year < 1970 || year > 2200 {
		return false, 0, ErrDateRequired
	}
	var incoming []Holiday
	if m.holidays != nil {
		fetched, fetchErr := m.holidays.FetchHolidays(year)
		if fetchErr == nil && len(fetched) > 0 {
			incoming = fetched
		}
	}
	if len(incoming) == 0 {
		copied, copyErr := m.copyHolidaysFromYear(year - 1, year)
		if copyErr != nil {
			return false, 0, copyErr
		}
		incoming = copied
		copiedFromPrev = len(incoming) > 0
	}
	for _, h := range incoming {
		if h.SpecificDate == 0 || h.Name == "" {
			continue
		}
		if err := m.AddHoliday(Holiday{SpecificDate: h.SpecificDate, Name: h.Name, Notes: h.Notes}); err != nil {
			if model.KindOf(err) == model.ErrorConflict {
				continue // idempotente: nunca pisa feriados ya cargados o editados a mano
			}
			return copiedFromPrev, added, err
		}
		added++
	}
	return copiedFromPrev, added, nil
}

func (m *Module) copyHolidaysFromYear(fromYear, toYear int) ([]Holiday, error) {
	fromStart, err := time.ParseDateUTC(fmt.Sprintf("%04d-01-01", fromYear))
	if err != nil {
		return nil, err
	}
	fromEnd, err := time.ParseDateUTC(fmt.Sprintf("%04d-12-31", fromYear))
	if err != nil {
		return nil, err
	}
	rows, err := allRows(m.store, func() model.Model { return &Holiday{} },
		storage.Gte("specific_date", int64(fromStart)),
		storage.Lte("specific_date", int64(fromEnd)))
	if err != nil {
		return nil, err
	}
	out := make([]Holiday, 0, len(rows))
	for _, r := range rows {
		prev := r.(*Holiday)
		_, mo, d, _, _, _ := time.CivilUTC(time.Unix(prev.SpecificDate))
		if mo == 2 && d == 29 && !isLeapYear(toYear) {
			d = 28
		}
		nextDate, parseErr := time.ParseDateUTC(fmt.Sprintf("%04d-%02d-%02d", toYear, mo, d))
		if parseErr != nil {
			continue
		}
		out = append(out, Holiday{
			SpecificDate: int64(nextDate),
			Name:         prev.Name,
			Notes:        prev.Notes,
		})
	}
	return out, nil
}

func isLeapYear(y int) bool {
	return (y%4 == 0 && y%100 != 0) || y%400 == 0
}
