//go:build !wasm

package stories

import (
	"time"

	"webtyp.com/apptest"
	"webtyp.com/components/countbadge"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// LiveHoursUpdatePropagatesToOccupancy: cuando el encargado extiende o recorta el horario de atención en «Horario»,
// otra sesión abierta en «Ocupación» actualiza la grilla semanal en vivo sin recargar y alerta los turnos que
// quedaron fuera de horario sin borrarlos (OPERATING_HOURS D1–D3).
var LiveHoursUpdatePropagatesToOccupancy = apptest.Story[Given]{
	ID:   "H-CALENDAR-02",
	Says: "Al extender o recortar el horario en «Horario», «Ocupación» actualiza en vivo sin recargar y alerta turnos fuera de horario",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		// Preparación: lunes 08:00–17:00, especialidad, profesional y Box 1 con turno lunes mañana.
		OpenDay(admin, int(time.Monday), "08:00", "17:00")
		g.AddSpecialty(admin, "md", "Medicina general")
		g.AddProfessional(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		g.GiveRoomWithThisPC(admin, "Dra. Ana Rojas")

		// Sesión 2: otro usuario abre «Ocupación» y deja abierto Box 1 (ve 08:00 y 17:00).
		viewer := app.NewSession()
		g.SignInAdmin(viewer)
		g.OpenRoomOccupancy(viewer, "Box 1")
		viewer.ExpectPageText("08:00")
		viewer.ExpectPageText("17:00")

		// Sesión 1 extiende el cierre del lunes a 18:30 → Sesión 2 ve 18:30 en vivo sin recargar.
		UpdateDay(admin, int(time.Monday), "08:00", "18:30")
		viewer.ExpectPageText("18:30")

		// Sesión 1 recorta la apertura del lunes a 10:00 → Sesión 2 recibe alerta en vivo sin perder el turno.
		UpdateDay(admin, int(time.Monday), "10:00", "18:30")
		clsDangerBadge := countbadge.NameCountBadge.Class(countbadge.PartDanger)
		viewer.Find(clsDangerBadge).ExpectState(widget.Open)
		g.BackToRoomAlerts(viewer)
		viewer.ExpectPageText(lang.Translate("Outside opening hours").String())
		viewer.ExpectPageText("Dra. Ana Rojas")
	},
}
