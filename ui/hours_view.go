package ui

import (
	businesscalendar "github.com/veltylabs/business_calendar"
	"webtyp.com/components/modaldialog"
	"webtyp.com/components/weekgrid"
	"webtyp.com/crud"
	. "webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/view"
	"webtyp.com/widget"
)

const NameHoursView = widget.Name("bc-hours")

const (
	PartHint         = widget.Part("hint")
	PartForm         = widget.Part("form")
	PartField        = widget.Part("field")
	PartLabel        = widget.Part("label")
	PartInput        = widget.Part("input")
	PartActions      = widget.Part("actions")
	PartBtnPrimary   = widget.Part("btn-primary")
	PartBtnSecondary = widget.Part("btn-secondary")
	PartBtnDanger    = widget.Part("btn-danger")
)

const (
	FieldHoursDay   = "bc-hours-day"
	FieldHoursOpen  = "bc-hours-open"
	FieldHoursClose = "bc-hours-close"
	ButtonHoursSave = "bc-hours-save"
	ButtonHoursDel  = "bc-hours-delete"
	ButtonHoursBand = "bc-hours-band"
)

var (
	clsHoursRoot   = NameHoursView.Root()
	clsHoursHint   = NameHoursView.Class(PartHint)
	clsHoursForm   = NameHoursView.Class(PartForm)
	clsHoursField  = NameHoursView.Class(PartField)
	clsHoursLabel  = NameHoursView.Class(PartLabel)
	clsHoursInput  = NameHoursView.Class(PartInput)
	clsHoursActs   = NameHoursView.Class(PartActions)
	clsHoursPri    = NameHoursView.Class(PartBtnPrimary)
	clsHoursSec    = NameHoursView.Class(PartBtnSecondary)
	clsHoursDanger = NameHoursView.Class(PartBtnDanger)
)

var weekDayOrder = []int{1, 2, 3, 4, 5, 6, 0}

var weekDayShortKeys = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
var weekDayFullKeys = [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

// HoursView reemplaza el CRUD numérico por weekgrid: cada día puede tener 0 (cerrado),
// 1 (horario continuo) o múltiples tramos (mañana y tarde) sin recompilar (D4).
type HoursView struct {
	Element

	caller   router.Caller
	notifier view.Notifier
	active   bool

	rows       []businesscalendar.BusinessHours
	gridNodes  *SignalNodes
	editModal  *modaldialog.ModalDialog
	editNodes  *SignalNodes
	editID     string
	editDay    int
	editOpen   string
	editClose  string
}

func NewHoursView(caller router.Caller, notices events.Subscriber) *HoursView {
	v := &HoursView{caller: caller}
	if notices != nil {
		if topic := crud.EntityChangedTopic((&businesscalendar.BusinessHours{}).ModelName()); topic != "" {
			notices.Subscribe(topic, func(events.Event) {
				if v.active {
					v.reload()
				}
			})
		}
	}
	return v
}

func (v *HoursView) WidgetName() widget.Name { return NameHoursView }
func (v *HoursView) WidgetKind() widget.Kind { return widget.Region }
func (v *HoursView) UseNotifier(n view.Notifier) { v.notifier = n }

func (v *HoursView) Activate() {
	v.active = true
	v.reload()
}

func (v *HoursView) Render() *Element {
	v.gridNodes = NewNodes(v.buildGrid())
	v.editNodes = NewNodes()
	v.editModal = &modaldialog.ModalDialog{
		Title:   lang.Text("Edit"),
		Content: html.Div().BindChildren(v.editNodes),
	}
	hint := html.P().Set(clsHoursHint.AsAttr()).
		Text(lang.Translate("Public opening hours of the establishment. Tap an empty day to add a band, drag edges to adjust, or tap a band to edit or repeat.").String())
	return html.Div().Set(clsHoursRoot.AsAttr()).Child(hint, html.Div().BindChildren(v.gridNodes), v.editModal)
}

func (v *HoursView) reload() {
	if v.caller == nil {
		return
	}
	list := &businesscalendar.BusinessHoursList{}
	op := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.BusinessHours{}).ModelName(), Action: model.Read}
	v.caller.Call(op, &crud.ReadArgs{Limit: crud.MaxPage}, list, func(err error) {
		if err != nil {
			view.NotifySave(v.notifier, err)
			return
		}
		rows := make([]businesscalendar.BusinessHours, 0, len(*list))
		for _, r := range *list {
			rows = append(rows, *r)
		}
		// Cada guardado recarga dos veces (su respuesta y el aviso de cambio): con las mismas filas la grilla se
		// queda como está, porque rehacerla cierra el menú de la franja que el usuario acaba de tocar.
		if sameRows(rows, v.rows) {
			return
		}
		v.rows = rows
		if v.gridNodes != nil {
			v.gridNodes.Set([]*Element{v.buildGrid()})
		}
	})
}

func (v *HoursView) buildGrid() *Element {
	const fallbackOpen, fallbackClose = 8 * 60, 20 * 60
	var bands []weekgrid.Band
	minOpen, maxClose := fallbackOpen, fallbackClose
	first := true
	for _, r := range v.rows {
		if !r.IsOpen {
			continue
		}
		sm, ok1 := parseHHMM(r.OpenMin)
		em, ok2 := parseHHMM(r.CloseMin)
		if !ok1 || !ok2 || sm >= em {
			continue
		}
		if first {
			minOpen, maxClose, first = sm, em, false
		} else {
			if sm < minOpen {
				minOpen = sm
			}
			if em > maxClose {
				maxClose = em
			}
		}
		bands = append(bands, weekgrid.Band{
			ID:       r.Id,
			Day:      int(r.DayOfWeek),
			StartMin: sm,
			EndMin:   em,
		})
	}
	days := make([]weekgrid.Day, 0, 7)
	for _, wd := range weekDayOrder {
		days = append(days, weekgrid.Day{
			Weekday:  wd,
			Label:    lang.Translate(weekDayShortKeys[wd]).String(),
			OpenMin:  minOpen,
			CloseMin: maxClose,
		})
	}
	wg := &weekgrid.WeekGrid{
		Days:               days,
		Bands:              bands,
		StepMin:            30,
		DefaultDurationMin: 240,
		HorizontalLabels:   true,
		BandButtonName:     ButtonHoursBand,
		OnCreate: func(day, startMin, endMin int) {
			v.createBand(day, startMin, endMin)
		},
		OnChange: func(id string, day, startMin, endMin int) {
			v.updateBand(id, day, startMin, endMin)
		},
		OnRepeat: func(b weekgrid.Band, targetDays []int) {
			v.repeatBand(b, targetDays)
		},
		OnTap: func(b weekgrid.Band) {
			v.openEditModal(b)
		},
		OnDelete: func(b weekgrid.Band) {
			v.deleteBand(b.ID)
		},
	}
	return wg.Render()
}

func (v *HoursView) createBand(day, startMin, endMin int) {
	if v.caller == nil {
		return
	}
	rec := &businesscalendar.BusinessHours{
		DayOfWeek: int64(day),
		OpenMin:   time.FormatMinutes(startMin),
		CloseMin:  time.FormatMinutes(endMin),
		IsOpen:    true,
	}
	op := router.Operation{Module: businesscalendar.Definition.Name, Entity: rec.ModelName(), Action: model.Create}
	v.caller.Call(op, &crud.CreateArgs{Records: []model.Model{rec}}, nil, func(err error) {
		if view.NotifySave(v.notifier, err) {
			v.reload()
		}
	})
}

func (v *HoursView) updateBand(id string, day, startMin, endMin int) {
	if v.caller == nil {
		return
	}
	rec := &businesscalendar.BusinessHours{
		DayOfWeek: int64(day),
		OpenMin:   time.FormatMinutes(startMin),
		CloseMin:  time.FormatMinutes(endMin),
		IsOpen:    true,
	}
	op := router.Operation{Module: businesscalendar.Definition.Name, Entity: rec.ModelName(), Action: model.Update}
	args := &crud.UpdateArgs{
		IDs:    []string{id},
		Record: rec,
		Fields: []string{
			businesscalendar.BusinessHours_.DayOfWeek,
			businesscalendar.BusinessHours_.OpenMin,
			businesscalendar.BusinessHours_.CloseMin,
			businesscalendar.BusinessHours_.IsOpen,
		},
	}
	v.caller.Call(op, args, nil, func(err error) {
		if view.NotifySave(v.notifier, err) {
			v.reload()
		}
	})
}

func (v *HoursView) repeatBand(b weekgrid.Band, targetDays []int) {
	if v.caller == nil || len(targetDays) == 0 {
		return
	}
	recs := make([]model.Model, 0, len(targetDays))
	for _, wd := range targetDays {
		recs = append(recs, &businesscalendar.BusinessHours{
			DayOfWeek: int64(wd),
			OpenMin:   time.FormatMinutes(b.StartMin),
			CloseMin:  time.FormatMinutes(b.EndMin),
			IsOpen:    true,
		})
	}
	op := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.BusinessHours{}).ModelName(), Action: model.Create}
	v.caller.Call(op, &crud.CreateArgs{Records: recs}, nil, func(err error) {
		if view.NotifySave(v.notifier, err) {
			v.reload()
		}
	})
}

func (v *HoursView) deleteBand(id string) {
	if v.caller == nil {
		return
	}
	op := router.Operation{Module: businesscalendar.Definition.Name, Entity: (&businesscalendar.BusinessHours{}).ModelName(), Action: model.Delete}
	v.caller.Call(op, &crud.DeleteArgs{IDs: []string{id}}, nil, func(err error) {
		if view.NotifySave(v.notifier, err) {
			v.reload()
		}
	})
}

func (v *HoursView) openEditModal(b weekgrid.Band) {
	v.editID = b.ID
	v.editDay = b.Day
	v.editOpen = time.FormatMinutes(b.StartMin)
	v.editClose = time.FormatMinutes(b.EndMin)
	v.renderEditForm()
	v.editModal.Open()
}

func (v *HoursView) renderEditForm() {
	if v.editNodes == nil {
		return
	}
	daySel := NewElement("select").Set(clsHoursInput.AsAttr()).Attr("name", FieldHoursDay).
		OnChange(func(e Event) {
			if n, err := fmt.Convert(e.TargetValue()).Int(); err == nil {
				v.editDay = n
			}
		})
	for _, wd := range weekDayOrder {
		opt := html.Option(fmt.Sprint(wd), lang.Translate(weekDayFullKeys[wd]).String())
		if wd == v.editDay {
			opt.Attr("selected", "")
		}
		daySel.Child(opt)
	}

	openInp := html.Input("time").Set(clsHoursInput.AsAttr()).Attr("name", FieldHoursOpen).Attr("value", v.editOpen).
		OnChange(func(e Event) { v.editOpen = e.TargetValue() })
	closeInp := html.Input("time").Set(clsHoursInput.AsAttr()).Attr("name", FieldHoursClose).Attr("value", v.editClose).
		OnChange(func(e Event) { v.editClose = e.TargetValue() })

	saveBtn := html.Button().Set(clsHoursPri.AsAttr()).Attr("type", "button").Attr("name", ButtonHoursSave).
		Text(lang.Translate("Save").String()).
		OnClick(func(Event) {
			sm, ok1 := parseHHMM(v.editOpen)
			em, ok2 := parseHHMM(v.editClose)
			if !ok1 || !ok2 || sm >= em {
				return
			}
			v.editModal.Close()
			v.updateBand(v.editID, v.editDay, sm, em)
		})
	delBtn := html.Button().Set(clsHoursDanger.AsAttr()).Attr("type", "button").Attr("name", ButtonHoursDel).
		Text(lang.Translate("Delete").String()).
		OnClick(func(Event) {
			v.editModal.Close()
			v.deleteBand(v.editID)
		})
	cancelBtn := html.Button().Set(clsHoursSec.AsAttr()).Attr("type", "button").
		Text(lang.Translate("Cancel").String()).
		OnClick(func(Event) { v.editModal.Close() })

	form := html.Div().Set(clsHoursForm.AsAttr()).Child(
		html.Div().Set(clsHoursField.AsAttr()).Child(html.Label().Set(clsHoursLabel.AsAttr()).Text(lang.Translate("Day of week").String()), daySel),
		html.Div().Set(clsHoursField.AsAttr()).Child(html.Label().Set(clsHoursLabel.AsAttr()).Text(lang.Translate("Opens at").String()), openInp),
		html.Div().Set(clsHoursField.AsAttr()).Child(html.Label().Set(clsHoursLabel.AsAttr()).Text(lang.Translate("Closes at").String()), closeInp),
		html.Div().Set(clsHoursActs.AsAttr()).Child(saveBtn, delBtn, cancelBtn),
	)
	v.editNodes.Set([]*Element{form})
}

// sameRows dice si a y b traen los mismos horarios, en el mismo orden.
func sameRows(a, b []businesscalendar.BusinessHours) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func parseHHMM(s string) (int, bool) {
	if len(s) != 5 || s[2] != ':' {
		return 0, false
	}
	h, err1 := fmt.Convert(s[:2]).Int()
	m, err2 := fmt.Convert(s[3:]).Int()
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}
