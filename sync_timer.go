//go:build !wasm

package businesscalendar

import "webtyp.com/time"

func (m *Module) startAutoSync() {
	if m.holidays == nil {
		return
	}
	// Al arrancar (tras breve pausa para inicialización) evalúa si quedó pendiente alguna sincronización
	// mientras la app estuvo cerrada (D10), y luego reprograma la revisión cada 24 h usando webtyp/time.
	const initialDelayMs = 2000
	const checkIntervalMs = int(time.Day) * 1000
	var schedule func(delayMs int)
	schedule = func(delayMs int) {
		time.AfterFunc(delayMs, func() {
			_, _ = m.RunScheduledSyncIfDue(time.NowUnix())
			schedule(checkIntervalMs)
		})
	}
	schedule(initialDelayMs)
}
