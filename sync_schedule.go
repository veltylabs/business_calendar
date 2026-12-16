package businesscalendar

import (
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/schedule"
	"webtyp.com/time"
)

// Tasks declara la sincronización periódica de feriados para que appkit la ejecute en el servidor
// (un módulo nunca arranca su propio corredor).
//
//	tasks := mod.Tasks()
func (m *Module) Tasks() []schedule.Task {
	return []schedule.Task{{Name: "holidays", When: schedule.Cron("0 3 * * *"), Run: m.syncHolidaysIfDue}}
}

func (m *Module) syncHolidaysIfDue(now time.Unix) error {
	if m.holidays == nil {
		return nil
	}
	_, err := m.RunScheduledSyncIfDue(now)
	return err
}

// RunScheduledSyncIfDue revisa HolidaySyncConfig y ejecuta SyncYear cuando corresponde según frecuencia,
// día configurado o atraso por apagado del servidor (D10).
// Es isomórfico: puede ser invocado tanto por schedule.Runner en appkit como por un Cron Trigger en Cloudflare Workers.
func (m *Module) RunScheduledSyncIfDue(now time.Unix) (bool, error) {
	row, found, err := firstRow(m.store, func() model.Model { return &HolidaySyncConfig{} })
	if err != nil || !found {
		return false, err
	}
	cfg := row.(*HolidaySyncConfig)
	if !cfg.Enabled || !IsSyncDue(*cfg, now) {
		return false, nil
	}
	y, mo, _, _, _, _ := time.CivilUTC(now)
	if _, _, err := m.SyncYear(y); err != nil {
		return false, err
	}
	if monthInCSV(cfg.SyncMonths, mo) {
		if _, _, err := m.SyncYear(y + 1); err != nil {
			return false, err
		}
	}
	cfg.LastSyncAt = int64(now)
	cfg.UpdatedAt = time.NowNano()
	if err := m.store.UpdateFields(cfg, cfg.Id, []string{"last_sync_at", "updated_at"}); err != nil {
		return false, err
	}
	return true, nil
}

// IsSyncDue determina si toca sincronizar en now dado el intervalo y día configurados.
func IsSyncDue(cfg HolidaySyncConfig, now time.Unix) bool {
	if cfg.LastSyncAt == 0 {
		return true
	}
	elapsed := int64(now) - cfg.LastSyncAt
	const daySec = int64(time.Day)
	switch cfg.Interval {
	case "weekly":
		return elapsed >= 7*daySec
	case "yearly":
		return elapsed >= 360*daySec
	default: // monthly
		if elapsed >= 28*daySec {
			return true
		}
		ny, nm, nd, _, _, _ := time.CivilUTC(now)
		ly, lm, _, _, _, _ := time.CivilUTC(time.Unix(cfg.LastSyncAt))
		if (ny > ly || nm > lm) && int64(nd) >= cfg.SyncDay {
			return true
		}
		return false
	}
}

func monthInCSV(csv string, month int) bool {
	target := fmt.Sprint(month)
	for _, part := range fmt.Convert(csv).Split(",") {
		if fmt.Convert(part).TrimSpace().String() == target {
			return true
		}
	}
	return false
}
