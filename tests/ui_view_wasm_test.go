//go:build browser

package tests

import (
	"testing"
	"webtyp.com/router"
	"webtyp.com/view"

	"webtyp.com/model"

	"github.com/veltylabs/business_calendar/ui"
)

type mockCaller struct {
	lastOp   string
	lastArgs model.Encodable
	onCall   func(op string, args model.Encodable, into model.Decodable) error
}

func (m *mockCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(err error)) {
	m.lastOp = op.String()
	m.lastArgs = args
	if m.onCall != nil {
		err := m.onCall(op.String(), args, into)
		done(err)
	} else {
		done(nil)
	}
}

func (m *mockCaller) Dispatch(op router.Operation, args model.Encodable) {
	m.lastOp = op.String()
	m.lastArgs = args
}

func TestWASM_BusinessCalendar_Screens(t *testing.T) {
	mock := &mockCaller{}

	screens := ui.Screens(view.BrowserDeps{Caller: mock})
	if len(screens) != 1 {
		t.Fatalf("se esperaba 1 pantalla raíz, pero devolvió %d", len(screens))
	}

	root := screens[0]
	if err := root.Validate(); err != nil {
		t.Fatalf("la pantalla raíz falló la validación: %v", err)
	}
	if root.ID != ui.ID {
		t.Errorf("se esperaba ID %q, pero se obtuvo %q", ui.ID, root.ID)
	}

	children := root.Children
	if len(children) != 2 {
		t.Fatalf("se esperaban 2 pantallas hijas (Horario y Feriados y cierres), pero hay %d", len(children))
	}

	expectedIDs := []string{
		ui.ID + "." + ui.TabHoursID,
		ui.ID + "." + ui.TabHolidaysID,
	}

	for i, child := range children {
		if err := child.Validate(); err != nil {
			t.Errorf("el hijo %d falló la validación: %v", i, err)
		}
		if child.Permission == "" {
			t.Errorf("el hijo %d no tiene Permiso definido", i)
		}
		if child.ID != expectedIDs[i] {
			t.Errorf("el hijo %d debería tener ID %q, pero tiene %q", i, expectedIDs[i], child.ID)
		}
		if child.PrimaryCard == nil {
			t.Errorf("el hijo %d no tiene PrimaryCard definido", i)
		}
	}
	if children[0].Icon == children[1].Icon {
		t.Errorf("las pantallas Horario y Feriados y cierres deben tener íconos distintos (D6), ambas tienen %q", children[0].Icon)
	}
}
