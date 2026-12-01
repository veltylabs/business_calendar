//go:build !wasm

// Package stories trae las historias de usuario del calendario del establecimiento y lo que otros dominios necesitan
// de él, hecho por sus propias pantallas. Corre con webtyp.com/apptest.
package stories

import (
	"strconv"
	"time"

	"github.com/veltylabs/business_calendar/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/weekgrid"
	"webtyp.com/components/yeargrid"
)

// Given es lo que las historias del calendario necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin         func(ses *apptest.Session)
	SignInAdmin        func(ses *apptest.Session)
	AddSpecialty       func(admin *apptest.Session, prefix, name string)
	AddService         func(admin *apptest.Session, sku, name, price string)
	AddProfessional    func(admin *apptest.Session, rut, name, specialty string)
	EnableForStaff     func(admin *apptest.Session, durationMin string)
	EnableStaffDay     func(admin *apptest.Session, weekday int)
	OpenBookingToSlots func(admin *apptest.Session, specialty, service, professional string)
	PickCalendarDate   func(admin *apptest.Session, dateYYYYMMDD string)
	ExpectSlotVisible  func(admin *apptest.Session, hourHHMM string)
	ExpectNoDayButton  func(admin *apptest.Session, dateYYYYMMDD string)
	GiveRoomWithThisPC func(admin *apptest.Session, occupantName string)
	OpenRoomOccupancy  func(ses *apptest.Session, roomName string)
	BackToRoomAlerts   func(ses *apptest.Session)
}

// All son las historias de usuario del calendario del establecimiento.
var All = apptest.Stories[Given]{
	ScheduleLimitsSlotsAndHolidayOffersNone,
	LiveHoursUpdatePropagatesToOccupancy,
}

// OpenDay abre el establecimiento un día de la semana (1 = lunes … 6 = sábado, 0 = domingo) de opens a closes («HH:MM»)
// en «Horario» (weekgrid), desde la sesión del administrador (D4).
//
// Ejemplo: stories.OpenDay(admin, 1, "08:00", "18:00")
func OpenDay(admin *apptest.Session, day int, opens, closes string) {
	admin.OpenScreen(ui.HoursID)
	colIdx := (day + 6) % 7 // orden Lun(0)..Sáb(5)..Dom(6)
	x := (float64(colIdx) + 0.5) / 7.0
	admin.Find(weekgrid.ClsCanvas).DragThrough(apptest.Point{X: x, Y: 0.15}, apptest.Point{X: x, Y: 0.45})
	admin.Find(weekgrid.ClsBand).WithAttr("data-day", strconv.Itoa(day)).Click()
	admin.FindButton(weekgrid.ButtonEdit).Click()
	admin.FillField(ui.FieldHoursOpen, opens)
	admin.FillField(ui.FieldHoursClose, closes)
	admin.FindButton(ui.ButtonHoursSave).Click()
	admin.ExpectPageText(opens + "–" + closes)
}

// UpdateDay edita el horario de un día ya abierto en «Horario» (weekgrid) cambiando apertura y cierre («HH:MM»).
func UpdateDay(admin *apptest.Session, day int, opens, closes string) {
	admin.OpenScreen(ui.HoursID)
	admin.Find(weekgrid.ClsBand).WithAttr("data-day", strconv.Itoa(day)).Click()
	admin.FindButton(weekgrid.ButtonEdit).Click()
	admin.FillField(ui.FieldHoursOpen, opens)
	admin.FillField(ui.FieldHoursClose, closes)
	admin.FindButton(ui.ButtonHoursSave).Click()
	admin.ExpectPageText(opens + "–" + closes)
}

// AddHoliday registra un feriado para date en la matriz anual «Feriados y cierres» (yeargrid, D5).
func AddHoliday(admin *apptest.Session, date time.Time, name string) {
	admin.OpenScreen(ui.HolidaysID)
	btn := yeargrid.ButtonDay(int(date.Month()), date.Day())
	admin.FindButton(btn).Click()
	admin.FillField(ui.FieldMarkLabel, name)
	admin.FindButton(ui.ButtonMarkSave).Click()
	admin.Find(yeargrid.NameYearGrid.Class(yeargrid.PartCellHoliday)).ExpectVisible()
}
