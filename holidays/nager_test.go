package holidays

import (
	"testing"

	"webtyp.com/json"
	"webtyp.com/time"
)

func TestNagerDecodeFiltersGlobal(t *testing.T) {
	payload := `[
		{"date":"2026-01-01","localName":"Año Nuevo","name":"New Year's Day","global":true},
		{"date":"2026-06-07","localName":"Asalto y Toma del Morro de Arica","name":"Battle of Arica","global":false},
		{"date":"2026-09-18","localName":"","name":"Independence Day","global":true}
	]`
	var rows nagerRows
	if err := json.Decode([]byte(payload), &rows); err != nil {
		t.Fatalf("json.Decode failed: %v", err)
	}
	if len(rows.items) != 3 {
		t.Fatalf("expected 3 raw rows, got %d", len(rows.items))
	}
	holidays := rowsToHolidays(rows.items)
	if len(holidays) != 2 {
		t.Fatalf("expected 2 global holidays, got %d", len(holidays))
	}
	wantJan1, _ := time.ParseDateUTC("2026-01-01")
	if holidays[0].SpecificDate != int64(wantJan1) || holidays[0].Name != "Año Nuevo" {
		t.Fatalf("unexpected first holiday: %+v", holidays[0])
	}
	if holidays[1].Name != "Independence Day" {
		t.Fatalf("expected Name fallback when LocalName is empty, got %q", holidays[1].Name)
	}
}
