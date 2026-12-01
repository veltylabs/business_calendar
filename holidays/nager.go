package holidays

import (
	businesscalendar "github.com/veltylabs/business_calendar"
	"webtyp.com/fetch"
	"webtyp.com/fmt"
	"webtyp.com/json"
	"webtyp.com/model"
	"webtyp.com/time"
)

type nagerSource struct {
	countryCode string
}

type nagerRow struct {
	Date      string
	LocalName string
	Name      string
	Global    bool
}

func (r *nagerRow) Schema() []model.Field { return nil }
func (r *nagerRow) Pointers() []any       { return nil }
func (r *nagerRow) IsNil() bool           { return r == nil }

func (r *nagerRow) DecodeFields(rd model.FieldReader) {
	if v, ok := rd.String("date"); ok {
		r.Date = v
	}
	if v, ok := rd.String("localName"); ok {
		r.LocalName = v
	}
	if v, ok := rd.String("name"); ok {
		r.Name = v
	}
	if v, ok := rd.Bool("global"); ok {
		r.Global = v
	}
}

type nagerRows struct {
	items []*nagerRow
}

func (s *nagerRows) IsNil() bool                  { return s == nil }
func (s *nagerRows) DecodeFields(model.FieldReader) {}
func (s *nagerRows) Len() int                     { return len(s.items) }
func (s *nagerRows) At(i int) model.Fielder       { return s.items[i] }
func (s *nagerRows) Append() model.Fielder {
	row := &nagerRow{}
	s.items = append(s.items, row)
	return row
}

// Nager devuelve un proveedor internacional de feriados oficiales (date.nager.at, +100 países)
// a partir del código ISO 3166-1 alfa-2 del país (p. ej. "CL", "AR", "PE", "MX", "ES").
// Es isomórfico: usa webtyp/fetch + webtyp/json + webtyp/time para funcionar tanto en
// servidor nativo como en Cloudflare Workers sin dependencias de la stdlib.
func Nager(countryCode string) businesscalendar.HolidaySource {
	return nagerSource{countryCode: countryCode}
}

func (nagerSource) RecommendedSync() businesscalendar.SyncRecommendation {
	return businesscalendar.SyncRecommendation{
		Interval: "monthly",
		SyncDay:  1,
		Months:   "11,12",
		Reason:   "Sincronización mensual y preparación del año siguiente entre noviembre y diciembre.",
	}
}

func (n nagerSource) FetchHolidays(year int) ([]businesscalendar.Holiday, error) {
	if n.countryCode == "" {
		return nil, fmt.Err("holidays.Nager: country code is required")
	}
	url := fmt.Sprintf("https://date.nager.at/api/v3/PublicHolidays/%d/%s", year, n.countryCode)

	type fetchResult struct {
		resp *fetch.Response
		err  error
	}
	ch := make(chan fetchResult, 1)
	fetch.Get(url).
		Header("User-Agent", "veltylabs-business-calendar/1.0").
		Timeout(5000).
		Send(func(resp *fetch.Response, err error) {
			ch <- fetchResult{resp: resp, err: err}
		})
	res := <-ch
	if res.err != nil {
		return nil, res.err
	}
	if res.resp.Status != 200 {
		return nil, fmt.Errf("nager.at: status %d", res.resp.Status)
	}

	var rows nagerRows
	if err := json.Decode(res.resp.Body(), &rows); err != nil {
		return nil, err
	}
	return rowsToHolidays(rows.items), nil
}

func rowsToHolidays(items []*nagerRow) []businesscalendar.Holiday {
	out := make([]businesscalendar.Holiday, 0, len(items))
	for _, r := range items {
		if !r.Global {
			continue // solo feriados nacionales (evita feriados regionales como Arica)
		}
		label := r.LocalName
		if label == "" {
			label = r.Name
		}
		if r.Date == "" || label == "" {
			continue
		}
		u, parseErr := time.ParseDateUTC(r.Date)
		if parseErr != nil {
			continue
		}
		out = append(out, businesscalendar.Holiday{SpecificDate: int64(u), Name: label})
	}
	return out
}
