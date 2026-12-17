package stories

import (
	"time"

	"webtyp.com/apptest"
)

// ScheduleLimitsSlotsAndHolidayOffersNone: el horario del profesional limita las horas ofrecidas; un feriado no ofrece horas.
var ScheduleLimitsSlotsAndHolidayOffersNone = apptest.Story[Given]{
	ID:   "H-CALENDAR-01",
	Says: "El horario del profesional limita las horas ofrecidas; un feriado no ofrece horas",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		// Próximo lunes y martes (siempre futuros y dentro del horizonte del calendario).
		now := time.Now().UTC()
		daysUntilMon := (int(time.Monday) - int(now.Weekday()) + 7) % 7
		if daysUntilMon == 0 {
			daysUntilMon = 7
		}
		nextMon := now.AddDate(0, 0, daysUntilMon)
		nextTue := nextMon.AddDate(0, 0, 1)

		OpenDay(admin, int(time.Monday), "08:00", "18:00")
		OpenDay(admin, int(time.Tuesday), "08:00", "18:00")
		g.AddSpecialty(admin, "md", "Medicina general")
		g.AddService(admin, "MD001", "Consulta médica", "25000")
		g.AddProfessional(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		g.EnableForStaff(admin, "Consulta médica", "60")
		g.EnableStaffDay(admin, int(time.Monday))
		g.EnableStaffDay(admin, int(time.Tuesday))
		AddHoliday(admin, nextTue, "Feriado prueba")

		g.OpenBookingToSlots(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas")
		g.PickCalendarDate(admin, nextMon.Format("2006-01-02"))
		g.ExpectSlotVisible(admin, "09:00")
		g.ExpectNoDayButton(admin, nextTue.Format("2006-01-02"))
	},
}
