package tests

import (
	"testing"

	ab "github.com/cerover/appointment_booking"
	"webtyp.com/crud"
	"webtyp.com/model"
)

type fakeUsers struct{}

func (fakeUsers) StaffByUser(_, userID string) (string, string, string, bool, error) {
	return "s9", "Carla Muñoz", "", userID == "u1", nil
}

// «Cambios de esta cita» junta estados y respuestas, lo más reciente primero, con el nombre de quien lo hizo.
func TestReservationHistory_NewestFirstWithNames(t *testing.T) {
	e := newEnv(t, func(d *ab.Deps, _ *env) { d.Users = fakeUsers{} })
	e.schedule(0)
	if _, err := e.book("r1", 540); err != nil {
		t.Fatal(err)
	}
	e.must(e.reply("r1", ab.ByPhone, ab.ReplyComing))
	rec := &ab.Reservation{Id: "r1", Status: ab.StatusWaiting}
	e.must(e.do(op("reservation", model.Update), &crud.UpdateArgs{IDs: []string{"r1"}, Fields: []string{ab.Reservation_.Status}, Record: rec}, nil))

	var list ab.ReservationHistoryList
	e.must(e.do(op("reservation_history", model.Read), &crud.ReadArgs{Filter: &ab.ReservationHistory{ReservationId: "r1"}}, &list))
	if len(list) != 3 || list[0].Status != ab.StatusWaiting || list[1].Reply != ab.ReplyComing || list[2].Status != ab.StatusBooked {
		t.Fatalf("history = %+v, want arrival, reply, booking", list)
	}
	for _, item := range list {
		if item.ByName != "Carla Muñoz" || item.Automatic || item.ChangedAt == 0 {
			t.Errorf("item = %+v, want the person and the time", item)
		}
	}
}
