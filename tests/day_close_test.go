package tests

import (
	"testing"

	ab "github.com/cerover/appointment_booking"
	"webtyp.com/time"
)

// El cierre deja cada reserva vieja donde quedó el paciente, y no toca las de hoy.
func TestDayClose(t *testing.T) {
	e := newEnv(t)
	now := time.NowUnix()
	seed := func(id, status string, at, hold time.Unix) {
		row := &ab.Reservation{Id: id, ClientId: "c", EmployeeServiceConfigId: "cfg1", StaffIdsnapshot: "s1", ServiceIdsnapshot: "v1",
			ReservationTime: int64(at), HoldUntil: hold, Status: status, Origin: ab.OriginCounter, Revision: 1}
		if err := e.mod.StoreReservation().Create(row); err != nil {
			t.Fatal(err)
		}
	}
	yesterday := now - time.Unix(time.Day)
	seed("never-came", ab.StatusBooked, yesterday, 0)
	seed("left-open", ab.StatusInCare, yesterday, 0)
	seed("was-waiting", ab.StatusWaiting, yesterday, 0)
	seed("today", ab.StatusBooked, now, 0)
	seed("unpaid", ab.StatusBooked, now+time.Unix(time.Day), now-1)

	n, err := e.mod.CloseElapsedReservations("t1", now)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("closed = %d, want 3", n)
	}
	for id, want := range map[string]string{
		"never-came": ab.StatusNoShow, "left-open": ab.StatusCompleted, "was-waiting": ab.StatusWaiting,
		"today": ab.StatusBooked, "unpaid": ab.StatusExpired,
	} {
		if got := e.reservation(id).Status; got != want {
			t.Errorf("%s = %s, want %s", id, got, want)
		}
	}
	// cada historia es solo la de su reserva
	if history := e.changes("never-came"); len(history) != 1 || history[0].ByUserId != ab.ActorSystem {
		t.Errorf("history = %+v, want the close written by the system", history)
	}
}
