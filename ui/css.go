//go:build !wasm

package ui

import (
	"webtyp.com/css"
	"webtyp.com/widgetstyle"
)

// RenderCSS define la hoja de estilos de HoursView con tokens del catálogo.
func (v *HoursView) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(v).
		Root(widgetstyle.Stack(widgetstyle.Space3), widgetstyle.Pad(widgetstyle.Space3)).
		Part(PartHint, widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(PartForm, widgetstyle.Stack(widgetstyle.Space3)).
		Part(PartField, widgetstyle.Stack(widgetstyle.Space1)).
		Part(PartLabel, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(PartInput, widgetstyle.ControlBox(), widgetstyle.As(widgetstyle.Field), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(PartBtnPrimary, widgetstyle.Button(widgetstyle.Primary)).
		Part(PartBtnSecondary, widgetstyle.Button(widgetstyle.Secondary)).
		Part(PartBtnDanger, widgetstyle.Button(widgetstyle.DangerWash)).
		Stylesheet()
}

// RenderCSS define la hoja de estilos de CalendarView con tokens del catálogo.
func (v *CalendarView) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(v).
		Root(widgetstyle.Stack(widgetstyle.Space3), widgetstyle.Pad(widgetstyle.Space3)).
		Part(PartHint, widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(PartLegend, widgetstyle.Row(widgetstyle.Space4), widgetstyle.CenterContent()).
		Part(PartLegendItem, widgetstyle.Row(widgetstyle.Space2), widgetstyle.CenterContent(), widgetstyle.FontSize(widgetstyle.TextXs)).
		Part(PartSwatchHoliday, widgetstyle.As(widgetstyle.Danger), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.Pad(widgetstyle.Space2)).
		Part(PartSwatchClosure, widgetstyle.As(widgetstyle.Highlight), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.Pad(widgetstyle.Space2)).
		Part(PartSwatchOff, widgetstyle.As(widgetstyle.Inset), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.Pad(widgetstyle.Space2)).
		Part(PartSwatchToday, widgetstyle.As(widgetstyle.AccentOutline), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.Pad(widgetstyle.Space2)).
		Part(PartSyncBar, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.CenterContent(), widgetstyle.Pad(widgetstyle.Space2)).
		Part(PartForm, widgetstyle.Stack(widgetstyle.Space3)).
		Part(PartField, widgetstyle.Stack(widgetstyle.Space1)).
		Part(PartLabel, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(PartInput, widgetstyle.ControlBox(), widgetstyle.As(widgetstyle.Field), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartActions, widgetstyle.Row(widgetstyle.Space2)).
		Part(PartBtnPrimary, widgetstyle.Button(widgetstyle.Primary)).
		Part(PartBtnSecondary, widgetstyle.Button(widgetstyle.Secondary)).
		Part(PartBtnDanger, widgetstyle.Button(widgetstyle.DangerWash)).
		Stylesheet()
}
