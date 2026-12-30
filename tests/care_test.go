package tests

import (
	"testing"

	ab "github.com/cerover/appointment_booking"
)

// Abrir la ficha deja la cita en atención aunque el paciente no figure como llegado, y pasar a otro la cierra.
func TestCare_StartAndLeave(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	booked, err := e.book("r1", 540)
	if err != nil {
		t.Fatal(err)
	}
	staff := booked.StaffIdsnapshot

	e.must(e.mod.StartCare(e.mod.StoreReservation(), "t1", "r1", staff, "u1"))
	if got := e.status("r1"); got != ab.StatusInCare {
		t.Fatalf("status after start = %q, want %q", got, ab.StatusInCare)
	}

	// solo miró la ficha: vuelve a lo que era
	e.must(e.mod.LeaveCare(e.mod.StoreReservation(), "t1", "r1", staff, "u1", false))
	if got := e.status("r1"); got != ab.StatusBooked {
		t.Fatalf("status after leaving without writing = %q, want %q", got, ab.StatusBooked)
	}

	e.must(e.mod.StartCare(e.mod.StoreReservation(), "t1", "r1", staff, "u1"))
	e.must(e.mod.LeaveCare(e.mod.StoreReservation(), "t1", "r1", staff, "u1", true))
	if got := e.status("r1"); got != ab.StatusCompleted {
		t.Fatalf("status after leaving = %q, want %q", got, ab.StatusCompleted)
	}

	// volver a abrirla no la saca de atendida
	e.must(e.mod.StartCare(e.mod.StoreReservation(), "t1", "r1", staff, "u1"))
	if got := e.status("r1"); got != ab.StatusCompleted {
		t.Fatalf("status after reopening = %q, want %q", got, ab.StatusCompleted)
	}
}

func TestCare_AnotherProfessionalCannotStart(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.book("r1", 540); err != nil {
		t.Fatal(err)
	}
	if err := e.mod.StartCare(e.mod.StoreReservation(), "t1", "r1", "someone-else", "u2"); err == nil {
		t.Fatal("another professional started the care")
	}
	if got := e.status("r1"); got != ab.StatusBooked {
		t.Fatalf("status = %q, want %q", got, ab.StatusBooked)
	}
}
