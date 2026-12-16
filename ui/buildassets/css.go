package buildassets

import (
	"github.com/veltylabs/business_calendar/ui"
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// hoursCSS define la hoja de estilos de HoursView con tokens del catálogo.
func hoursCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.HoursView{}).
		Root(widgetstyle.Stack(widgetstyle.Space3), widgetstyle.Pad(widgetstyle.Space3)).
		Part(ui.PartHint, widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(ui.PartForm, widgetstyle.Stack(widgetstyle.Space3)).
		Part(ui.PartField, widgetstyle.Stack(widgetstyle.Space1)).
		Part(ui.PartLabel, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartInput, widgetstyle.ControlBox(), widgetstyle.As(widgetstyle.Field), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartBtnPrimary, widgetstyle.Button(widgetstyle.Primary)).
		Part(ui.PartBtnSecondary, widgetstyle.Button(widgetstyle.Secondary)).
		Part(ui.PartBtnDanger, widgetstyle.Button(widgetstyle.DangerWash)).
		Stylesheet()
}

// calendarCSS define la hoja de estilos de CalendarView con tokens del catálogo.
func calendarCSS() *css.Stylesheet {
	return widgetstyle.For(&ui.CalendarView{}).
		Root(widgetstyle.Stack(widgetstyle.Space3), widgetstyle.Pad(widgetstyle.Space3)).
		Part(ui.PartHint, widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(ui.PartLegend, widgetstyle.Row(widgetstyle.Space4), widgetstyle.CenterContent()).
		Part(ui.PartLegendItem, widgetstyle.Row(widgetstyle.Space2), widgetstyle.CenterContent(), widgetstyle.FontSize(widgetstyle.TextXs)).
		Part(ui.PartSwatchHoliday, widgetstyle.As(widgetstyle.Danger), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.Pad(widgetstyle.Space2)).
		Part(ui.PartSwatchClosure, widgetstyle.As(widgetstyle.Highlight), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.Pad(widgetstyle.Space2)).
		Part(ui.PartSwatchOff, widgetstyle.As(widgetstyle.Inset), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.Pad(widgetstyle.Space2)).
		Part(ui.PartSwatchToday, widgetstyle.As(widgetstyle.AccentOutline), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.Pad(widgetstyle.Space2)).
		Part(ui.PartSyncBar, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.CenterContent(), widgetstyle.Pad(widgetstyle.Space2)).
		Part(ui.PartForm, widgetstyle.Stack(widgetstyle.Space3)).
		Part(ui.PartField, widgetstyle.Stack(widgetstyle.Space1)).
		Part(ui.PartLabel, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(ui.PartInput, widgetstyle.ControlBox(), widgetstyle.As(widgetstyle.Field), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(ui.PartActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(ui.PartBtnPrimary, widgetstyle.Button(widgetstyle.Primary)).
		Part(ui.PartBtnSecondary, widgetstyle.Button(widgetstyle.Secondary)).
		Part(ui.PartBtnDanger, widgetstyle.Button(widgetstyle.DangerWash)).
		Stylesheet()
}

// RenderCSS lo ejecuta sitec al construir: las hojas del paquete ui en una.
func RenderCSS() *css.Stylesheet {
	return css.NewStylesheet(hoursCSS(), calendarCSS())
}
