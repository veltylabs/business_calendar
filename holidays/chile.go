// Package holidays provee adaptadores isomórficos de businesscalendar.HolidaySource por país.
// Se inyectan solo en el backend/edge de la app (config/services/backend.go), por lo que
// nunca entran al bundle del navegador (0 bytes en cliente; D9).
package holidays

import businesscalendar "github.com/veltylabs/business_calendar"

type chileSource struct {
	inner businesscalendar.HolidaySource
}

// Chile devuelve el proveedor de feriados nacionales de Chile respaldado por Nager.Date (date.nager.at/api/v3),
// con la recomendación de sincronización propia del calendario legal chileno (noviembre–diciembre + mensual).
func Chile() businesscalendar.HolidaySource {
	return chileSource{inner: Nager("CL")}
}

func (chileSource) RecommendedSync() businesscalendar.SyncRecommendation {
	return businesscalendar.SyncRecommendation{
		Interval: "monthly",
		SyncDay:  1,
		Months:   "11,12",
		Reason:   "En Chile los feriados del año siguiente se publican entre noviembre y diciembre, y durante el año pueden decretarse elecciones o feriados adicionales.",
	}
}

func (c chileSource) FetchHolidays(year int) ([]businesscalendar.Holiday, error) {
	return c.inner.FetchHolidays(year)
}
