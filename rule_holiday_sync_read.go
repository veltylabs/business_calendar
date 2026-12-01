package businesscalendar

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

func (p *HolidaySync) Read(a crud.CurrentUser, filter *HolidaySync, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	if filter == nil || filter.Year == 0 {
		return nil, ErrDateRequired
	}
	fallback, added, err := m.SyncYear(int(filter.Year))
	if err != nil {
		return nil, err
	}
	return &HolidaySyncList{{Year: filter.Year, Added: int64(added), Fallback: fallback}}, nil
}
