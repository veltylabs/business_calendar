//go:build !wasm

package ui

import (
	"webtyp.com/css"
	"webtyp.com/widget/style"
)

// RenderCSS define la hoja de estilos de HoursView con tokens del catálogo.
func (v *HoursView) RenderCSS() *css.Stylesheet {
	return style.For(v).
		Root(style.Stack(style.Space3), style.Pad(style.Space3)).
		Part(PartHint, style.FontSize(style.TextSm), style.Glyph(style.Subtle)).
		Part(PartForm, style.Stack(style.Space3)).
		Part(PartField, style.Stack(style.Space1)).
		Part(PartLabel, style.FontSize(style.TextXs), style.FontWeight(style.WeightBold)).
		Part(PartInput, style.ControlBox(), style.As(style.Field), style.FontSize(style.TextSm)).
		Part(PartActions, style.Row(style.Space2)).
		Part(PartBtnPrimary, style.Button(style.Primary)).
		Part(PartBtnSecondary, style.Button(style.Secondary)).
		Part(PartBtnDanger, style.Button(style.DangerWash)).
		Stylesheet()
}

// RenderCSS define la hoja de estilos de CalendarView con tokens del catálogo.
func (v *CalendarView) RenderCSS() *css.Stylesheet {
	return style.For(v).
		Root(style.Stack(style.Space3), style.Pad(style.Space3)).
		Part(PartHint, style.FontSize(style.TextSm), style.Glyph(style.Subtle)).
		Part(PartLegend, style.Row(style.Space4), style.CenterContent()).
		Part(PartLegendItem, style.Row(style.Space2), style.CenterContent(), style.FontSize(style.TextXs)).
		Part(PartSwatchHoliday, style.As(style.Danger), style.Round(style.RadiusSm), style.Pad(style.Space2)).
		Part(PartSwatchClosure, style.As(style.Highlight), style.Round(style.RadiusSm), style.Pad(style.Space2)).
		Part(PartSwatchOff, style.As(style.Inset), style.Round(style.RadiusSm), style.Pad(style.Space2)).
		Part(PartSwatchToday, style.As(style.AccentOutline), style.Round(style.RadiusSm), style.Pad(style.Space2)).
		Part(PartSyncBar, style.Stack(style.Space2), style.CenterContent(), style.Pad(style.Space2)).
		Part(PartForm, style.Stack(style.Space3)).
		Part(PartField, style.Stack(style.Space1)).
		Part(PartLabel, style.FontSize(style.TextXs), style.FontWeight(style.WeightBold)).
		Part(PartInput, style.ControlBox(), style.As(style.Field), style.FontSize(style.TextSm)).
		Part(PartActions, style.Row(style.Space2)).
		Part(PartBtnPrimary, style.Button(style.Primary)).
		Part(PartBtnSecondary, style.Button(style.Secondary)).
		Part(PartBtnDanger, style.Button(style.DangerWash)).
		Stylesheet()
}
