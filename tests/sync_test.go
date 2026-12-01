//go:build !wasm

package tests

import (
	"errors"
	"testing"

	businesscalendar "github.com/veltylabs/business_calendar"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
)

type stubHolidaySource struct {
	rows []businesscalendar.Holiday
	err  error
}

func (s stubHolidaySource) FetchHolidays(int) ([]businesscalendar.Holiday, error) {
	return s.rows, s.err
}

func (s stubHolidaySource) RecommendedSync() businesscalendar.SyncRecommendation {
	return businesscalendar.SyncRecommendation{Interval: "monthly", SyncDay: 1, Months: "11,12", Reason: "test"}
}

func newModuleWithHolidays(t *testing.T, src businesscalendar.HolidaySource) *businesscalendar.Module {
	t.Helper()
	db := orm.New(mem.New())
	m, err := businesscalendar.New(db, businesscalendar.Deps{IDs: &fakeIDs{}, Holidays: src})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestHolidaySync_UsesInjectedSource(t *testing.T) {
	jan1, _ := time.ParseDateUTC("2027-01-01")
	may1, _ := time.ParseDateUTC("2027-05-01")
	m := newModuleWithHolidays(t, stubHolidaySource{
		rows: []businesscalendar.Holiday{
			{SpecificDate: int64(jan1), Name: "Año Nuevo"},
			{SpecificDate: int64(may1), Name: "Día del Trabajo"},
		},
	})
	fallback, added, err := m.SyncYear(2027)
	if err != nil || fallback || added != 2 {
		t.Fatalf("SyncYear(2027) = (fallback=%v, added=%d, err=%v), want (false, 2, nil)", fallback, added, err)
	}
	// Idempotente: una segunda sincronización no duplica feriados.
	fallback, added, err = m.SyncYear(2027)
	if err != nil || fallback || added != 0 {
		t.Fatalf("second SyncYear(2027) = (fallback=%v, added=%d, err=%v), want (false, 0, nil)", fallback, added, err)
	}
}

func TestHolidaySync_FallsBackToPreviousYearOnError(t *testing.T) {
	m := newModuleWithHolidays(t, stubHolidaySource{err: errors.New("api offline")})
	jan1_2026, _ := time.ParseDateUTC("2026-01-01")
	if err := m.AddHoliday(businesscalendar.Holiday{SpecificDate: int64(jan1_2026), Name: "Año Nuevo"}); err != nil {
		t.Fatal(err)
	}
	fallback, added, err := m.SyncYear(2027)
	if err != nil || !fallback || added != 1 {
		t.Fatalf("fallback SyncYear(2027) = (fallback=%v, added=%d, err=%v), want (true, 1, nil)", fallback, added, err)
	}
	jan1_2027, _ := time.ParseDateUTC("2027-01-01")
	d, err := m.GetDayDetail(jan1_2027)
	if err != nil || d.ClosedBy != businesscalendar.ClosedHoliday {
		t.Fatalf("expected 2027-01-01 closed as holiday, got %+v err=%v", d, err)
	}
}

func TestHolidaySync_IsSyncDueCatchUp(t *testing.T) {
	nov01, _ := time.ParseDateUTC("2026-11-01")
	nov10, _ := time.ParseDateUTC("2026-11-10")
	dec03, _ := time.ParseDateUTC("2026-12-03")
	cfg := businesscalendar.HolidaySyncConfig{Enabled: true, Interval: "monthly", SyncDay: 1, LastSyncAt: int64(nov01)}
	if businesscalendar.IsSyncDue(cfg, nov10) {
		t.Fatalf("should not be due 9 days into same month")
	}
	// Si el servidor estuvo apagado el 1 de diciembre y arranca el 3, debe detectar el atraso y sincronizar.
	if !businesscalendar.IsSyncDue(cfg, dec03) {
		t.Fatalf("should be due on Dec 3 after missing Dec 1 while offline")
	}
}
