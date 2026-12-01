package businesscalendar

import "webtyp.com/crud"

func (p *BusinessHours) Delete(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	m.publish(CalendarKindBusinessHours, true, 0, 0)
	return crud.ApplyAndPublish(), nil
}
