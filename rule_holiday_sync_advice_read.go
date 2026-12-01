package businesscalendar

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

func (p *HolidaySyncAdvice) Read(a crud.CurrentUser, filter *HolidaySyncAdvice, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	advice := &HolidaySyncAdvice{HasSource: m.holidays != nil}
	if m.holidays != nil {
		rec := m.holidays.RecommendedSync()
		advice.Interval = rec.Interval
		advice.SyncDay = int64(rec.SyncDay)
		advice.SyncMonths = rec.Months
		advice.Reason = rec.Reason
	}
	if row, found, err := firstRow(m.store, func() model.Model { return &HolidaySyncConfig{} }); err == nil && found {
		cfg := row.(*HolidaySyncConfig)
		advice.Configured = true
		advice.ConfigId = cfg.Id
		advice.Enabled = cfg.Enabled
		advice.Interval = cfg.Interval
		advice.SyncDay = cfg.SyncDay
		advice.SyncMonths = cfg.SyncMonths
	}
	return &HolidaySyncAdviceList{advice}, nil
}
