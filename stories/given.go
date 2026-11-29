//go:build !wasm

// Package stories trae las historias de usuario del calendario del establecimiento y lo que otros dominios necesitan
// de él, hecho por sus propias pantallas. Corre con webtyp.com/apptest.
package stories

import (
	"strconv"
	"time"

	businesscalendar "github.com/veltylabs/business_calendar"
	"github.com/veltylabs/business_calendar/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/targetlist"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// crudToggle es el botón «+» de la lista (layout/crudview): abre una ficha nueva.
const crudToggle = "cv-crudtoggle"

// closedLabel es como la lista describe un día cerrado (view.go): el día recién creado, antes de abrirlo.
var (
	closedLabel = lang.Translate("Closed").String()
	clsRow      = targetlist.NameTargetList.Class(targetlist.PartRow)
)

// Given es lo que las historias del calendario necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin         func(ses *apptest.Session)
	AddSpecialty       func(admin *apptest.Session, prefix, name string)
	AddService         func(admin *apptest.Session, sku, name, price string)
	AddProfessional    func(admin *apptest.Session, rut, name, specialty string)
	EnableForStaff     func(admin *apptest.Session, durationMin string)
	EnableStaffDay     func(admin *apptest.Session, weekday int)
	OpenBookingToSlots func(admin *apptest.Session, specialty, service, professional string)
	PickCalendarDate   func(admin *apptest.Session, dateYYYYMMDD string)
	ExpectSlotVisible  func(admin *apptest.Session, hourHHMM string)
	ExpectNoDayButton  func(admin *apptest.Session, dateYYYYMMDD string)
}

// All son las historias de usuario del calendario del establecimiento.
var All = apptest.Stories[Given]{
	ScheduleLimitsSlotsAndHolidayOffersNone,
}

// OpenDay abre el establecimiento un día de la semana (1 = lunes … 6 = sábado) de opens a closes («HH:MM») en
// «Horario», desde la sesión del administrador. Una instalación nueva no tiene horario: sin él no se ofrecen horas
// ni bloques en el mapa de ocupación.
//
// Ejemplo: stories.OpenDay(admin, 1, "08:00", "18:00")
func OpenDay(admin *apptest.Session, day int, opens, closes string) {
	admin.OpenScreen(ui.HoursID)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open) // la ficha nueva ya está dibujada
	admin.FillField(businesscalendar.BusinessHours_.DayOfWeek, strconv.Itoa(day))
	admin.FillField(businesscalendar.BusinessHours_.OpenMin, opens)
	admin.FillField(businesscalendar.BusinessHours_.CloseMin, closes)
	admin.Find(clsRow).WithText(closedLabel).ExpectVisible() // ya creado (cerrado): «Abierto» actualiza ese registro
	admin.Check(businesscalendar.BusinessHours_.IsOpen)
	admin.Find(clsRow).WithText(closedLabel).ExpectGone() // ya abierto y persistido en la base
	admin.FindButton(crudToggle).Click()                  // cierra la ficha recién editada para dejar «+» listo si se carga otro día
}

// AddHoliday registra un feriado para date (medianoche UTC) en «Feriados», desde la sesión del administrador.
func AddHoliday(admin *apptest.Session, date time.Time, name string) {
	midnightUTC := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC).Unix()
	admin.OpenScreen(ui.HolidaysID)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open)
	admin.FillField(businesscalendar.Holiday_.SpecificDate, strconv.FormatInt(midnightUTC, 10))
	admin.FillField(businesscalendar.Holiday_.Name, name)
	admin.ExpectPageText(name)
	admin.FindButton(crudToggle).Click()
}
