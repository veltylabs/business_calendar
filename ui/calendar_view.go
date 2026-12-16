package ui

import (
	businesscalendar "github.com/veltylabs/business_calendar"
	"webtyp.com/components/countbadge"
	"webtyp.com/components/modaldialog"
	"webtyp.com/components/targetlist"
	"webtyp.com/components/yeargrid"
	"webtyp.com/crud"
	. "webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/view"
	"webtyp.com/widget"
)

const NameCalendarView = widget.Name("bc-calendar")

const (
	PartLegend        = widget.Part("legend")
	PartLegendItem    = widget.Part("legend-item")
	PartSwatchHoliday = widget.Part("swatch-holiday")
	PartSwatchClosure = widget.Part("swatch-closure")
	PartSwatchToday   = widget.Part("swatch-today")
	PartSwatchOff     = widget.Part("swatch-off")
	PartSyncBar       = widget.Part("sync-bar")
)

const (
	FieldMarkDate     = "bc-mark-date"
	FieldMarkKind     = "bc-mark-kind"
	FieldMarkLabel    = "bc-mark-label"
	ButtonMarkSave    = "bc-mark-save"
	ButtonMarkDel     = "bc-mark-delete"
	ButtonSyncYear    = "bc-sync-year"
	FieldSyncInterval = "bc-sync-interval"
	FieldSyncDay      = "bc-sync-day"
	FieldSyncMonths   = "bc-sync-months"
	ButtonSyncCfgSave = "bc-sync-config-save"
	kindValHoliday    = "holiday"
	kindValClosure    = "closure"
)

var (
	clsCalRoot   = NameCalendarView.Root()
	clsCalHint   = NameCalendarView.Class(PartHint)
	clsCalLegend = NameCalendarView.Class(PartLegend)
	clsCalLItem  = NameCalendarView.Class(PartLegendItem)
	clsCalSHol   = NameCalendarView.Class(PartSwatchHoliday)
	clsCalSClos  = NameCalendarView.Class(PartSwatchClosure)
	clsCalSToday = NameCalendarView.Class(PartSwatchToday)
	clsCalSOff   = NameCalendarView.Class(PartSwatchOff)
	clsCalSync   = NameCalendarView.Class(PartSyncBar)
	clsCalForm   = NameCalendarView.Class(PartForm)
	clsCalField  = NameCalendarView.Class(PartField)
	clsCalLabel  = NameCalendarView.Class(PartLabel)
	clsCalInput  = NameCalendarView.Class(PartInput)
	clsCalActs   = NameCalendarView.Class(PartActions)
	clsCalPri    = NameCalendarView.Class(PartBtnPrimary)
	clsCalSec    = NameCalendarView.Class(PartBtnSecondary)
	clsCalDanger = NameCalendarView.Class(PartBtnDanger)
)

// CalendarView unifica Feriados y Cierres en una sola matriz anual 12×31 (yeargrid, D5/D6):
// sin timestamps Unix; tocar cualquier día abre el diálogo para marcar o quitar feriado/cierre.
type CalendarView struct {
	Element

	caller   router.Caller
	zone     time.Zone
	notifier view.Notifier
	active   bool
	year     int

	holidays   []businesscalendar.Holiday
	closures   []businesscalendar.Closure
	openDays   [7]bool // weekdays (0=Sunday) with at least one open business-hours band
	advice     businesscalendar.HolidaySyncAdvice
	gridNodes  *SignalNodes
	badgeCount *SignalString
	badgeVis   *SignalBool
	badge      *countbadge.CountBadge

	modal       *modaldialog.ModalDialog
	modalBody   *SignalNodes
	cfgModal    *modaldialog.ModalDialog
	cfgBody     *SignalNodes
	cfgInterval string
	cfgDay      string
	cfgMonths   string
	cfgEnabled  bool

	selDate   string // YYYY-MM-DD editable para mover un feriado/cierre de día (D8)
	selKind   string
	selLabel  string
	selHolID  string
	selClosID string
}

func NewCalendarView(caller router.Caller, zone time.Zone, notices events.Subscriber) *CalendarView {
	y, _, _, _, _, _ := time.CivilUTC(time.NowUnix())
	if y <= 0 {
		y = 2026
	}
	v := &CalendarView{caller: caller, zone: zone, year: y}
	if notices != nil {
		reloadIfActive := func(events.Event) {
			if v.active {
				v.reload()
			}
		}
		if topic := crud.EntityChangedTopic((&businesscalendar.Holiday{}).ModelName()); topic != "" {
			notices.Subscribe(topic, reloadIfActive)
		}
		if topic := crud.EntityChangedTopic((&businesscalendar.Closure{}).ModelName()); topic != "" {
			notices.Subscribe(topic, reloadIfActive)
		}
		if topic := crud.EntityChangedTopic((&businesscalendar.BusinessHours{}).ModelName()); topic != "" {
			notices.Subscribe(topic, reloadIfActive)
		}
	}
	return v
}

func (v *CalendarView) WidgetName() widget.Name     { return NameCalendarView }
func (v *CalendarView) WidgetKind() widget.Kind     { return widget.Region }
func (v *CalendarView) UseNotifier(n view.Notifier) { v.notifier = n }

// Badge expone la burbuja estándar de conteo de alertas pendientes al layout global (platformd / layout.Badged),
// igual que room_layout: si falta configurar la sincronización automática o el año actual no tiene feriados,
// el menú «Feriados y cierres» (y su grupo padre) muestra el conteo automáticamente.
func (v *CalendarView) Badge() *countbadge.CountBadge {
	if v.badge == nil {
		v.badgeCount = NewString("")
		v.badgeVis = NewBool(false)
		v.badge = &countbadge.CountBadge{Count: v.badgeCount, Visible: v.badgeVis, Level: countbadge.Fixed(countbadge.Error)}
		v.refreshBadge()
	}
	return v.badge
}

func (v *CalendarView) refreshBadge() {
	if v.caller == nil {
		return
	}
	adv := &businesscalendar.HolidaySyncAdviceList{}
	advOp := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.HolidaySyncAdvice{}).ModelName(), Action: model.Read}
	v.caller.Call(advOp, &crud.ReadArgs{Limit: 1}, adv, func(err error) {
		if err == nil && len(*adv) > 0 {
			v.advice = *(*adv)[0]
		}
		v.syncBadge()
	})
}

func (v *CalendarView) syncBadge() {
	if v.badge == nil {
		return
	}
	n := 0
	if v.advice.HasSource && !v.advice.Configured {
		n++
	}
	if n > 0 {
		v.badgeCount.Set(fmt.Sprint(n))
		v.badgeVis.Set(true)
	} else {
		v.badgeCount.Set("")
		v.badgeVis.Set(false)
	}
}

func (v *CalendarView) Activate() {
	v.active = true
	v.reload()
}

func (v *CalendarView) Render() *Element {
	hint := html.P().Set(clsCalHint.AsAttr()).
		Text(lang.Translate("Tap any day to mark or clear an official holiday or a local closure.").String())
	legend := html.Div().Set(clsCalLegend.AsAttr()).Child(
		html.Span().Set(clsCalLItem.AsAttr()).Child(html.Span().Set(clsCalSHol.AsAttr()), html.Span().Text(lang.Translate("Official holiday").String())),
		html.Span().Set(clsCalLItem.AsAttr()).Child(html.Span().Set(clsCalSClos.AsAttr()), html.Span().Text(lang.Translate("Local closure").String())),
		html.Span().Set(clsCalLItem.AsAttr()).Child(html.Span().Set(clsCalSOff.AsAttr()), html.Span().Text(lang.Translate("Not open").String())),
		html.Span().Set(clsCalLItem.AsAttr()).Child(html.Span().Set(clsCalSToday.AsAttr()), html.Span().Text(lang.Translate("Today").String())),
	)
	v.gridNodes = NewNodes(v.buildGridAndSync()...)
	v.modalBody = NewNodes()
	v.modal = &modaldialog.ModalDialog{
		Title:   lang.Text("Holidays and closures"),
		Content: html.Div().BindChildren(v.modalBody),
	}
	v.cfgBody = NewNodes()
	v.cfgModal = &modaldialog.ModalDialog{
		Title:   lang.Text("Automatic sync"),
		Content: html.Div().BindChildren(v.cfgBody),
	}
	return html.Div().Set(clsCalRoot.AsAttr()).Child(hint, legend, html.Div().BindChildren(v.gridNodes), v.modal, v.cfgModal)
}

func (v *CalendarView) reload() {
	if v.caller == nil {
		return
	}
	hols := &businesscalendar.HolidayList{}
	holOp := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.Holiday{}).ModelName(), Action: model.Read}
	v.caller.Call(holOp, &crud.ReadArgs{Limit: crud.MaxPage}, hols, func(err error) {
		if err != nil {
			view.NotifySave(v.notifier, err)
			return
		}
		v.holidays = make([]businesscalendar.Holiday, 0, len(*hols))
		for _, h := range *hols {
			v.holidays = append(v.holidays, *h)
		}
		clos := &businesscalendar.ClosureList{}
		closOp := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.Closure{}).ModelName(), Action: model.Read}
		v.caller.Call(closOp, &crud.ReadArgs{Limit: crud.MaxPage}, clos, func(err error) {
			if err != nil {
				view.NotifySave(v.notifier, err)
				return
			}
			v.closures = make([]businesscalendar.Closure, 0, len(*clos))
			for _, c := range *clos {
				v.closures = append(v.closures, *c)
			}
			hours := &businesscalendar.BusinessHoursList{}
			hoursOp := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.BusinessHours{}).ModelName(), Action: model.Read}
			v.caller.Call(hoursOp, &crud.ReadArgs{Limit: crud.MaxPage}, hours, func(err error) {
				if err != nil {
					view.NotifySave(v.notifier, err)
					return
				}
				v.openDays = [7]bool{}
				for _, h := range *hours {
					if h.IsOpen && h.DayOfWeek >= 0 && h.DayOfWeek < 7 {
						v.openDays[h.DayOfWeek] = true
					}
				}
				adv := &businesscalendar.HolidaySyncAdviceList{}
				advOp := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.HolidaySyncAdvice{}).ModelName(), Action: model.Read}
				v.caller.Call(advOp, &crud.ReadArgs{Limit: 1}, adv, func(advErr error) {
					if advErr == nil && len(*adv) > 0 {
						v.advice = *(*adv)[0]
					}
					v.syncBadge()
					v.repaintGrid()
				})
			})
		})
	})
}

func (v *CalendarView) repaintGrid() {
	if v.gridNodes != nil {
		v.gridNodes.Set(v.buildGridAndSync())
	}
}

func (v *CalendarView) buildGridAndSync() []*Element {
	var out []*Element
	if v.advice.HasSource && !v.advice.Configured {
		// Mismo contrato visual que Ocupación (targetlist con punto rojo Tone:"danger"): tocar abre la solución.
		tl := &targetlist.TargetList{
			OnSelect: func(targetlist.Item) { v.openSyncConfigModal() },
		}
		tl.SetItems([]model.Item{{
			ID:          "sync-not-configured",
			Label:       lang.Translate("Automatic holiday sync is not configured yet.").String(),
			Description: lang.Translate("Automatic sync").String(),
			Tone:        "danger",
		}})
		out = append(out, tl.Render())
	}
	out = append(out, v.buildGrid())

	if v.advice.HasSource {
		syncBtn := html.Button().Set(clsCalPri.AsAttr()).
			Attr("type", "button").
			Attr("name", ButtonSyncYear).
			Text(lang.Translate("Load official holidays for").String() + " " + fmt.Sprint(v.year)).
			OnClick(func(Event) { v.openSyncConfigModal() })
		syncHelp := html.P().Set(clsCalHint.AsAttr()).
			Text(lang.Translate("Fetches missing official holidays for this year without overwriting local closures or manual edits. Falls back to the previous year if offline.").String())
		syncBar := html.Div().Set(clsCalSync.AsAttr()).Child(syncBtn, syncHelp)
		out = append(out, syncBar)
	}
	return out
}

func (v *CalendarView) openSyncConfigModal() {
	v.cfgInterval = v.advice.Interval
	if v.cfgInterval == "" {
		v.cfgInterval = "monthly"
	}
	day := v.advice.SyncDay
	if day <= 0 {
		day = 1
	}
	v.cfgDay = fmt.Sprint(day)
	v.cfgMonths = v.advice.SyncMonths
	if v.cfgMonths == "" {
		v.cfgMonths = "11,12"
	}
	v.cfgEnabled = !v.advice.Configured || v.advice.Enabled
	v.renderSyncConfigModal()
	v.cfgModal.Open()
}

func (v *CalendarView) renderSyncConfigModal() {
	if v.cfgBody == nil {
		return
	}
	intSel := NewElement("select").Set(clsCalInput.AsAttr()).Attr("name", FieldSyncInterval).
		OnChange(func(e Event) { v.cfgInterval = e.TargetValue() })
	for _, opt := range []struct{ val, key string }{
		{"monthly", "Monthly"},
		{"weekly", "Weekly"},
		{"yearly", "Yearly"},
	} {
		o := html.Option(opt.val, lang.Translate(opt.key).String())
		if v.cfgInterval == opt.val {
			o.Attr("selected", "")
		}
		intSel.Child(o)
	}
	dayInp := html.Input("number").Set(clsCalInput.AsAttr()).
		Attr("name", FieldSyncDay).Attr("min", "1").Attr("max", "28").Attr("value", v.cfgDay).
		OnChange(func(e Event) { v.cfgDay = e.TargetValue() })
	monthsInp := html.Input("text").Set(clsCalInput.AsAttr()).
		Attr("name", FieldSyncMonths).Attr("value", v.cfgMonths).
		OnChange(func(e Event) { v.cfgMonths = e.TargetValue() })
	saveBtn := html.Button().Set(clsCalPri.AsAttr()).Attr("type", "button").Attr("name", ButtonSyncCfgSave).
		Text(lang.Translate("Save and sync").String() + " " + fmt.Sprint(v.year)).
		OnClick(func(Event) { v.saveSyncConfig() })
	cancelBtn := html.Button().Set(clsCalSec.AsAttr()).Attr("type", "button").
		Text(lang.Translate("Cancel").String()).
		OnClick(func(Event) { v.cfgModal.Close() })

	form := html.Div().Set(clsCalForm.AsAttr())
	if v.advice.Reason != "" {
		form.Child(html.P().Set(clsCalHint.AsAttr()).Text(v.advice.Reason))
	}
	form.Child(
		html.Div().Set(clsCalField.AsAttr()).Child(html.Label().Set(clsCalLabel.AsAttr()).Text(lang.Translate("Frequency").String()), intSel),
		html.Div().Set(clsCalField.AsAttr()).Child(html.Label().Set(clsCalLabel.AsAttr()).Text(lang.Translate("Day of month").String()), dayInp),
		html.Div().Set(clsCalField.AsAttr()).Child(html.Label().Set(clsCalLabel.AsAttr()).Text(lang.Translate("Next-year months").String()), monthsInp),
		html.Div().Set(clsCalActs.AsAttr()).Child(saveBtn, cancelBtn),
	)
	v.cfgBody.Set([]*Element{form})
}

func (v *CalendarView) saveSyncConfig() {
	if v.caller == nil {
		return
	}
	day, err := fmt.Convert(v.cfgDay).Int()
	if err != nil || day < 1 || day > 28 {
		day = 1
	}
	v.cfgModal.Close()
	rec := &businesscalendar.HolidaySyncConfig{
		Enabled:    true,
		Interval:   v.cfgInterval,
		SyncDay:    int64(day),
		SyncMonths: v.cfgMonths,
	}
	if v.advice.Configured && v.advice.ConfigId != "" {
		op := router.Operation{Module: businesscalendar.Definition.Name, Entity: rec.ModelName(), Action: model.Update}
		args := &crud.UpdateArgs{
			IDs:    []string{v.advice.ConfigId},
			Record: rec,
			Fields: []string{"enabled", "interval", "sync_day", "sync_months"},
		}
		v.caller.Call(op, args, nil, func(err error) {
			if err != nil {
				view.NotifySave(v.notifier, err)
				return
			}
			v.syncCurrentYear()
		})
		return
	}
	op := router.Operation{Module: businesscalendar.Definition.Name, Entity: rec.ModelName(), Action: model.Create}
	v.caller.Call(op, &crud.CreateArgs{Records: []model.Model{rec}}, nil, func(err error) {
		if err != nil {
			view.NotifySave(v.notifier, err)
			return
		}
		v.syncCurrentYear()
	})
}

func (v *CalendarView) todayYMD() (int, int, int) {
	now := time.NowUnix()
	if iso := v.zone.Date(now); len(iso) == 10 {
		y, err1 := fmt.Convert(iso[0:4]).Int()
		mo, err2 := fmt.Convert(iso[5:7]).Int()
		d, err3 := fmt.Convert(iso[8:10]).Int()
		if err1 == nil && err2 == nil && err3 == nil {
			return y, mo, d
		}
	}
	y, mo, d, _, _, _ := time.CivilUTC(now)
	return y, mo, d
}

func (v *CalendarView) buildGrid() *Element {
	var marks []yeargrid.DayMark
	for _, h := range v.holidays {
		y, mo, d, _, _, _ := time.CivilUTC(time.Unix(h.SpecificDate))
		if y == v.year {
			marks = append(marks, yeargrid.DayMark{Month: mo, Day: d, Label: h.Name, Kind: yeargrid.KindHoliday})
		}
	}
	for _, c := range v.closures {
		y, mo, d, _, _, _ := time.CivilUTC(time.Unix(c.SpecificDate))
		if y == v.year {
			marks = append(marks, yeargrid.DayMark{Month: mo, Day: d, Label: c.Reason, Kind: yeargrid.KindClosure})
		}
	}
	marks = append(marks, v.notOpenMarks()...)
	ty, tm, td := v.todayYMD()
	yg := &yeargrid.YearGrid{
		Year:       v.year,
		TodayYear:  ty,
		TodayMonth: tm,
		TodayDay:   td,
		Marks:      marks,
		OnYearChange: func(nextYear int) {
			v.year = nextYear
			v.repaintGrid()
		},
		OnSelectDay: func(year, month, day int) {
			v.openDayModal(year, month, day)
		},
	}
	return yg.Render()
}

// notOpenMarks bloquea cada fecha del año cuyo día de semana no tiene tramos en
// Horario de atención (p. ej. «Domingo: No se atiende»). Sin ningún horario
// cargado no bloquea nada: aún no hay semana que respetar.
func (v *CalendarView) notOpenMarks() []yeargrid.DayMark {
	anyOpen := false
	for _, open := range v.openDays {
		anyOpen = anyOpen || open
	}
	if !anyOpen {
		return nil
	}
	var labels [7]string
	for wd, open := range v.openDays {
		if !open {
			labels[wd] = lang.Translate(weekDayFullKeys[wd]).String() + ": " + lang.Translate("Not open").String()
		}
	}
	var marks []yeargrid.DayMark
	for mo := 1; mo <= 12; mo++ {
		for d := 1; d <= yeargrid.DaysInMonth(v.year, mo); d++ {
			wd := time.WeekdayUTC(time.DateUTC(v.year, mo, d, 0, 0, 0))
			if !v.openDays[wd] {
				marks = append(marks, yeargrid.DayMark{Month: mo, Day: d, Label: labels[wd], Kind: yeargrid.KindUnavailable})
			}
		}
	}
	return marks
}

func (v *CalendarView) syncCurrentYear() {
	if v.caller == nil {
		return
	}
	res := &businesscalendar.HolidaySyncList{}
	op := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.HolidaySync{}).ModelName(), Action: model.Read}
	args := &crud.ReadArgs{Limit: 1, Filter: &businesscalendar.HolidaySync{Year: int64(v.year)}}
	v.caller.Call(op, args, res, func(err error) {
		if err != nil {
			view.NotifySave(v.notifier, err)
			return
		}
		if v.notifier != nil && len(*res) > 0 && (*res)[0].Fallback {
			v.notifier.Notify(msgtype.Warning, lang.Translate("Holiday API unavailable: copied previous year's holidays. Please review movable dates.").String(), view.Persistent())
		} else if v.notifier != nil {
			v.notifier.Notify(msgtype.Success, lang.Translate("Holidays synced").String(), view.Auto())
		}
		v.reload()
	})
}

func (v *CalendarView) openDayModal(year, month, day int) {
	v.selDate = fmt.Sprintf("%04d-%02d-%02d", year, month, day)
	v.selHolID, v.selClosID = "", ""
	v.selKind = kindValHoliday
	v.selLabel = ""

	targetUnix, err := time.ParseDateUTC(v.selDate)
	if err == nil {
		for _, h := range v.holidays {
			if h.SpecificDate == int64(targetUnix) {
				v.selHolID = h.Id
				v.selKind = kindValHoliday
				v.selLabel = h.Name
				break
			}
		}
		for _, c := range v.closures {
			if c.SpecificDate == int64(targetUnix) {
				v.selClosID = c.Id
				v.selKind = kindValClosure
				v.selLabel = c.Reason
				break
			}
		}
	}
	v.renderDayModal()
	v.modal.Open()
}

func (v *CalendarView) renderDayModal() {
	if v.modalBody == nil {
		return
	}
	dateInp := html.Input("date").Set(clsCalInput.AsAttr()).
		Attr("name", FieldMarkDate).
		Attr("value", v.selDate).
		OnChange(func(e Event) { v.selDate = e.TargetValue() })

	kindSel := NewElement("select").Set(clsCalInput.AsAttr()).Attr("name", FieldMarkKind).
		OnChange(func(e Event) { v.selKind = e.TargetValue() })
	optHol := html.Option(kindValHoliday, lang.Translate("Official holiday").String())
	optClos := html.Option(kindValClosure, lang.Translate("Local closure").String())
	if v.selKind == kindValClosure {
		optClos.Attr("selected", "")
	} else {
		optHol.Attr("selected", "")
	}
	kindSel.Child(optHol, optClos)

	labelInp := html.Input("text").Set(clsCalInput.AsAttr()).
		Attr("name", FieldMarkLabel).
		Attr("value", v.selLabel).
		OnChange(func(e Event) { v.selLabel = e.TargetValue() })

	saveBtn := html.Button().Set(clsCalPri.AsAttr()).Attr("type", "button").Attr("name", ButtonMarkSave).
		Text(lang.Translate("Save").String()).
		OnClick(func(Event) { v.saveSelectedDay() })
	cancelBtn := html.Button().Set(clsCalSec.AsAttr()).Attr("type", "button").
		Text(lang.Translate("Cancel").String()).
		OnClick(func(Event) { v.modal.Close() })

	acts := html.Div().Set(clsCalActs.AsAttr()).Child(saveBtn)
	if v.selHolID != "" || v.selClosID != "" {
		delBtn := html.Button().Set(clsCalDanger.AsAttr()).Attr("type", "button").Attr("name", ButtonMarkDel).
			Text(lang.Translate("Delete").String()).
			OnClick(func(Event) { v.deleteSelectedDay() })
		acts.Child(delBtn)
	}
	acts.Child(cancelBtn)

	form := html.Div().Set(clsCalForm.AsAttr()).Child(
		html.Div().Set(clsCalField.AsAttr()).Child(html.Label().Set(clsCalLabel.AsAttr()).Text(lang.Translate("Date").String()), dateInp),
		html.Div().Set(clsCalField.AsAttr()).Child(html.Label().Set(clsCalLabel.AsAttr()).Text(lang.Translate("Type").String()), kindSel),
		html.Div().Set(clsCalField.AsAttr()).Child(html.Label().Set(clsCalLabel.AsAttr()).Text(lang.Translate("Reason").String()), labelInp),
		acts,
	)
	v.modalBody.Set([]*Element{form})
}

func (v *CalendarView) saveSelectedDay() {
	if v.caller == nil || v.selLabel == "" || v.selDate == "" {
		return
	}
	unixDate, err := time.ParseDateUTC(v.selDate)
	if err != nil {
		return
	}
	v.modal.Close()

	createRecord := func() {
		if v.selKind == kindValClosure {
			rec := &businesscalendar.Closure{SpecificDate: int64(unixDate), Reason: v.selLabel}
			op := router.Operation{Module: businesscalendar.Definition.Name, Entity: rec.ModelName(), Action: model.Create}
			v.caller.Call(op, &crud.CreateArgs{Records: []model.Model{rec}}, nil, func(err error) {
				if view.NotifySave(v.notifier, err) {
					v.reload()
				}
			})
			return
		}
		rec := &businesscalendar.Holiday{SpecificDate: int64(unixDate), Name: v.selLabel}
		op := router.Operation{Module: businesscalendar.Definition.Name, Entity: rec.ModelName(), Action: model.Create}
		v.caller.Call(op, &crud.CreateArgs{Records: []model.Model{rec}}, nil, func(err error) {
			if view.NotifySave(v.notifier, err) {
				v.reload()
			}
		})
	}

	// Si ya existía una marca en esa fecha, se reemplaza limpiamente.
	if v.selHolID != "" {
		op := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.Holiday{}).ModelName(), Action: model.Delete}
		v.caller.Call(op, &crud.DeleteArgs{IDs: []string{v.selHolID}}, nil, func(error) { createRecord() })
		return
	}
	if v.selClosID != "" {
		op := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.Closure{}).ModelName(), Action: model.Delete}
		v.caller.Call(op, &crud.DeleteArgs{IDs: []string{v.selClosID}}, nil, func(error) { createRecord() })
		return
	}
	createRecord()
}

func (v *CalendarView) deleteSelectedDay() {
	if v.caller == nil {
		return
	}
	v.modal.Close()
	if v.selHolID != "" {
		op := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.Holiday{}).ModelName(), Action: model.Delete}
		v.caller.Call(op, &crud.DeleteArgs{IDs: []string{v.selHolID}}, nil, func(err error) {
			if view.NotifySave(v.notifier, err) {
				v.reload()
			}
		})
		return
	}
	if v.selClosID != "" {
		op := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.Closure{}).ModelName(), Action: model.Delete}
		v.caller.Call(op, &crud.DeleteArgs{IDs: []string{v.selClosID}}, nil, func(err error) {
			if view.NotifySave(v.notifier, err) {
				v.reload()
			}
		})
	}
}
