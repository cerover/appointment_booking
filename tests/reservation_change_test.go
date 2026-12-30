package tests

import (
	"testing"

	ab "github.com/cerover/appointment_booking"
	"webtyp.com/crud"
	"webtyp.com/model"
)

// changes reads the history of one reservation, oldest first, as a screen would.
func (e *env) changes(id string) []ab.ReservationChange {
	e.t.Helper()
	var list ab.ReservationChangeList
	e.must(e.do(op("reservation_change", model.Read),
		&crud.ReadArgs{Filter: &ab.ReservationChange{ReservationId: id}}, &list))
	out := make([]ab.ReservationChange, 0, len(list))
	for _, c := range list {
		out = append(out, *c)
	}
	return out
}

// Every change of state leaves who and when; a note leaves nothing.
func TestReservationChange_EveryStatusLeavesWhoAndWhen(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.book("r1", 540); err != nil {
		t.Fatal(err)
	}
	update := func(field string, rec *ab.Reservation) {
		e.must(e.do(op("reservation", model.Update), &crud.UpdateArgs{IDs: []string{"r1"}, Fields: []string{field}, Record: rec}, nil))
	}
	update(ab.Reservation_.Notes, &ab.Reservation{Id: "r1", Notes: "llega con acompañante"})
	update(ab.Reservation_.Status, &ab.Reservation{Id: "r1", Status: ab.StatusWaiting})
	update(ab.Reservation_.Status, &ab.Reservation{Id: "r1", Status: ab.StatusCancelled})

	got := e.changes("r1")
	want := []string{ab.StatusBooked, ab.StatusWaiting, ab.StatusCancelled}
	if len(got) != len(want) {
		t.Fatalf("changes = %+v, want %v", got, want)
	}
	for i, c := range got {
		if c.Status != want[i] || c.ByUserId != "u1" || c.ChangedAt == 0 {
			t.Errorf("change %d = %+v, want %s by u1 with its time", i, c, want[i])
		}
	}
}

// A rejected change writes no line.
func TestReservationChange_RejectedChangeLeavesNothing(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.book("r1", 540); err != nil {
		t.Fatal(err)
	}
	rec := &ab.Reservation{Id: "r1", Status: ab.StatusRescheduled}
	if err := e.do(op("reservation", model.Update), &crud.UpdateArgs{IDs: []string{"r1"}, Fields: []string{ab.Reservation_.Status}, Record: rec}, nil); err == nil {
		t.Fatal("BOOKED → RESCHEDULED was accepted")
	}
	if got := e.changes("r1"); len(got) != 1 {
		t.Fatalf("changes = %+v, want only the booking", got)
	}
}
