package tests

import (
	"sync/atomic"
	"testing"

	businesscalendar "github.com/veltylabs/business_calendar"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
)

type countingHolidaySource struct {
	calls atomic.Int32
}

func (s *countingHolidaySource) FetchHolidays(int) ([]businesscalendar.Holiday, error) {
	s.calls.Add(1)
	return nil, nil
}

func (s *countingHolidaySource) RecommendedSync() businesscalendar.SyncRecommendation {
	return businesscalendar.SyncRecommendation{Interval: "monthly", SyncDay: 1, Months: "11,12", Reason: "test"}
}

func TestNew_DoesNotStartBackgroundTimer(t *testing.T) {
	db := orm.New(mem.New())
	if err := db.Create(&businesscalendar.HolidaySyncConfig{
		Id:       "cfg-1",
		Enabled:  true,
		Interval: "monthly",
		SyncDay:  1,
	}); err != nil {
		t.Fatal(err)
	}

	src := &countingHolidaySource{}
	if _, err := businesscalendar.New(db, businesscalendar.Deps{IDs: &fakeIDs{}, Holidays: src}); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	time.AfterFunc(2500, func() { close(done) })
	<-done
	if got := src.calls.Load(); got != 0 {
		t.Fatalf("HolidaySource calls after 2.5s = %d, want 0 (module must not start background work in New)", got)
	}
}
