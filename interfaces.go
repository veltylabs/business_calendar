package businesscalendar

// SyncRecommendation describe cuándo conviene sincronizar los feriados oficiales según el calendario legal
// de cada país (p. ej. Chile publica los del año siguiente entre noviembre y diciembre; D10).
type SyncRecommendation struct {
	Interval string // "monthly", "weekly" o "yearly"
	SyncDay  int    // día del mes (1..28)
	Months   string // meses CSV para preparar año+1 (ej. "11,12")
	Reason   string // explicación breve mostrada al usuario en la UI
}

// HolidaySource obtiene los feriados oficiales de un año calendario y recomienda cuándo sincronizarlos.
// La app inyecta el adaptador de su país (p. ej. business_calendar/holidays.Chile() o holidays.Nager("CL"))
// para que business_calendar nunca quede acoplado a una API ni a un país fijo (D7, D9, D10).
type HolidaySource interface {
	FetchHolidays(year int) ([]Holiday, error)
	RecommendedSync() SyncRecommendation
}
