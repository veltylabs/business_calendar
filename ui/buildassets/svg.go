package buildassets

import (
	"github.com/veltylabs/business_calendar/ui"
	"webtyp.com/svg"
	"webtyp.com/svg/sprite"
)

// IconSvg declara los dos íconos propios del módulo: reloj (Horario) y calendario anual (Feriados y cierres).
func IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		// Calendario anual: marco + encabezado. Un solo path, currentColor.
		sprite.Define(svg.Icon(ui.ID), "0 0 16 16",
			sprite.Path("M4 1a1 1 0 0 1 1 1v1h6V2a1 1 0 1 1 2 0v1h1a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H2a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h1V2a1 1 0 0 1 1-1zM2 6v8h12V6H2z"),
		),
		// Reloj: aro + agujas para «Horario». Un solo path, currentColor.
		sprite.Define(svg.Icon(ui.IconHours), "0 0 16 16",
			sprite.Path("M8 1a7 7 0 1 0 0 14A7 7 0 0 0 8 1zm0 1.5a5.5 5.5 0 1 1 0 11 5.5 5.5 0 0 1 0-11zM7.25 4.5v3.8l2.7 1.6.75-1.25-2-1.15V4.5h-1.45z"),
		),
	)
}
