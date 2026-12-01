package ui

import (
	businesscalendar "github.com/veltylabs/business_calendar"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

// Identidad de cada pantalla, para que la app las ponga en su menú.
//
// Ejemplo: Screens: []string{ui.HoursID, ui.HolidaysID}
const (
	HoursID    = ID + "." + TabHoursID
	HolidaysID = ID + "." + TabHolidaysID
	ClosuresID = ID + "." + TabClosuresID // alias legacy; unificada en HolidaysID (D6)
)

const (
	TabHoursID       = "hours"
	TabHoursLabel    = "Horario de atención"
	TabHolidaysID    = "holidays"
	TabHolidaysLabel = "Feriados y cierres"
	TabClosuresID    = "closures"

	iconHours = ID + "_hours"
)

const (
	descCalendarGroup lang.Text = "Business calendar: opening hours, official holidays and scheduled closures."
	descHours         lang.Text = "Public opening hours of the establishment by day of week (not staff shifts)."
	descHolidays      lang.Text = "Official holidays and extraordinary local closures in one annual calendar."
)

// Screens declara las dos pantallas del módulo con íconos distintos: «Horario» (reloj, weekgrid) y
// «Feriados y cierres» (calendario anual, yeargrid) (D4–D6).
func Screens(d view.BrowserDeps) []view.Screen {
	return []view.Screen{{
		ID:    ID,
		Label: Label,
		Icon:  ID,
		Help:  descCalendarGroup,
		Children: []view.Screen{
			{
				ID:          HoursID,
				Label:       TabHoursLabel,
				Icon:        iconHours,
				Permission:  model.ResourceOf(&businesscalendar.BusinessHoursModel),
				PrimaryCard: NewHoursView(d.Caller, d.Notices),
				Help:        descHours,
			},
			{
				ID:          HolidaysID,
				Label:       TabHolidaysLabel,
				Icon:        ID,
				Permission:  model.ResourceOf(&businesscalendar.HolidayModel),
				PrimaryCard: NewCalendarView(d.Caller, d.Zone, d.Notices),
				Help:        descHolidays,
			},
		},
	}}
}
