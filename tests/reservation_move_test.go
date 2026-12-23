package tests

import (
	"strings"
	"testing"

	ab "github.com/cerover/appointment_booking"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

// proposeMove pide la propuesta de pasar las reservas ids al día day.
func (e *env) proposeMove(day string, ids ...string) []ab.ReservationMoveItem {
	e.t.Helper()
	filter := &ab.ReservationMoveProposal{TargetDay: day, ReservationIds: ab.JoinMoveIDs(ids)}
	var out ab.ReservationMoveProposalList
	e.must(e.do(op("reservation_move_proposal", model.Read), &crud.ReadArgs{Limit: crud.MaxPage, Filter: filter}, &out))
	if len(out) != 1 {
		e.t.Fatalf("proposal rows = %d, want 1", len(out))
	}
	return out[0].Items
}

// move envía una fila de reservation_move por reserva, todas en una llamada (una transacción), como la pantalla.
func (e *env) move(items ...ab.ReservationMoveItem) error {
	return e.moveTo("", items...)
}

func (e *env) moveTo(staff string, items ...ab.ReservationMoveItem) error {
	recs := make([]model.Model, len(items))
	for i, it := range items {
		recs[i] = &ab.ReservationMove{Id: "mv" + it.NewId, ReservationId: it.ReservationId, NewId: it.NewId, NewTime: time.Unix(it.NewTime), TargetStaffId: staff}
	}
	var out ab.ReservationMove
	return e.do(op("reservation_move", model.Create), &crud.CreateArgs{Records: recs}, &out)
}

func (e *env) nextMonday() (time.Unix, string) {
	d := e.monday + 7*time.Day
	return d, zoneUTC.Date(d)
}

func TestMoveProposal_KeepsTheTimeOfDayAndNeverOffersTheSameHourTwice(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.mustBook("r1", 9*60)
	e.mustBook("r2", 9*60+30)
	next, day := e.nextMonday()

	got := e.proposeMove(day, "r2", "r1")

	if len(got) != 2 || got[0].ReservationId != "r1" || got[1].ReservationId != "r2" {
		t.Fatalf("items must come earliest first: %+v", got)
	}
	if got[0].NewTime != int64(next)+9*3600 || got[1].NewTime != int64(next)+9*3600+1800 {
		t.Errorf("proposed times = %d, %d; want 09:00 and 09:30 of the target day", got[0].NewTime, got[1].NewTime)
	}
}

func TestMoveProposal_SaysWhyAReservationDoesNotFit(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.mustBook("r1", 9*60)
	tuesday := zoneUTC.Date(e.monday + 8*time.Day) // the professional does not work on Tuesdays

	got := e.proposeMove(tuesday, "r1")

	if got[0].NewTime != 0 || got[0].Reason != ab.ErrNoFreeSlot.Error() {
		t.Errorf("proposal = %+v, want no time and reason %q", got[0], ab.ErrNoFreeSlot)
	}
}

func TestMoveProposal_RefusesReservationsThatCannotBeMoved(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.mustBook("r1", 9*60)
	rec := &ab.Reservation{Id: "r1", Status: ab.StatusCancelled}
	e.must(e.do(op("reservation", model.Update), &crud.UpdateArgs{IDs: []string{"r1"}, Fields: []string{ab.Reservation_.Status}, Record: rec}, nil))
	_, day := e.nextMonday()

	got := e.proposeMove(day, "r1")

	if got[0].NewTime != 0 || got[0].Reason != ab.ErrInvalidTransition.Error() {
		t.Errorf("proposal = %+v, want reason %q", got[0], ab.ErrInvalidTransition)
	}
}

func TestMoveConfirm_CreatesTheNewOnesAndMarksTheOriginals(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.mustBook("r1", 9*60)
	e.mustBook("r2", 10*60)
	next, _ := e.nextMonday()

	e.must(e.move(
		ab.ReservationMoveItem{ReservationId: "r1", NewId: "n1", NewTime: int64(next) + 9*3600},
		ab.ReservationMoveItem{ReservationId: "r2", NewId: "n2", NewTime: int64(next) + 10*3600},
	))

	for _, id := range []string{"r1", "r2"} {
		if got := e.reservation(id).Status; got != ab.StatusRescheduled {
			t.Errorf("%s status = %s, want %s", id, got, ab.StatusRescheduled)
		}
	}
	n1 := e.reservation("n1")
	if n1.Status != ab.StatusPending || n1.RescheduledFromId != "r1" || n1.ClientId != "c-r1" || n1.ReservationTime != int64(next)+9*3600 {
		t.Errorf("n1 = %+v", n1)
	}
	if n1.PriceSnapshot != e.reservation("r1").PriceSnapshot {
		t.Errorf("price must be kept: %v vs %v", n1.PriceSnapshot, e.reservation("r1").PriceSnapshot)
	}
	if !published(e.events, ab.EventReservationRescheduled) {
		t.Error("the patient notice event must be published for each moved reservation")
	}
}

func TestMoveConfirm_IsAllOrNothing(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.mustBook("r1", 9*60)
	e.mustBook("r2", 10*60)
	next, _ := e.nextMonday()

	err := e.move(
		ab.ReservationMoveItem{ReservationId: "r1", NewId: "n1", NewTime: int64(next) + 9*3600},
		ab.ReservationMoveItem{ReservationId: "r2", NewId: "n2", NewTime: int64(next) + 3*3600}, // 03:00, outside the schedule
	)

	if err == nil {
		t.Fatal("a move with one slot outside the schedule must fail")
	}
	if got := e.reservation("r1").Status; got != ab.StatusPending {
		t.Errorf("r1 status = %s, want it untouched (%s)", got, ab.StatusPending)
	}
	if n := len(e.reservations()); n != 2 {
		t.Errorf("reservations = %d, want the original 2 (nothing created)", n)
	}
}

func TestMoveConfirm_AllowsAnotherHourOfTheSameDay(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.mustBook("r1", 9*60)

	e.must(e.move(ab.ReservationMoveItem{ReservationId: "r1", NewId: "n1", NewTime: int64(e.at(9*60 + 30))}))

	if got := e.reservation("n1").ReservationTime; got != int64(e.at(9*60+30)) {
		t.Errorf("n1 time = %d", got)
	}
}

func (e *env) mustBook(id string, minutes int) {
	e.t.Helper()
	if _, err := e.book(id, minutes); err != nil {
		e.t.Fatal(err)
	}
}

func published(p *MockEventPublisher, topic string) bool {
	for _, got := range p.PublishedEvents {
		if got == topic {
			return true
		}
	}
	return false
}

// scheduleStaff da a otro profesional una oferta del servicio service y el mismo horario de los lunes.
func (e *env) scheduleStaff(staff, service string) string {
	e.t.Helper()
	cfg := &ab.EmployeeServiceConfig{Id: "cfg-" + staff + "-" + service, StaffId: staff, ServiceId: service, DurationMin: 30, IsActive: true}
	e.must(e.create(cfg, &ab.EmployeeServiceConfig{}))
	if service == "v1" {
		e.must(e.create(&ab.WorkCalendarConfig{Id: "wc-" + staff, StaffId: staff, IsActive: true}, &ab.WorkCalendarConfig{}))
		e.must(e.create(&ab.WorkCalendarBlock{Id: "b-" + staff, StaffId: staff, DayOfWeek: 1, StartMin: 540, EndMin: 1020}, &ab.WorkCalendarBlock{}))
	}
	return cfg.Id
}

func (e *env) proposeMoveTo(day, staff string, ids ...string) ([]ab.ReservationMoveItem, error) {
	e.t.Helper()
	filter := &ab.ReservationMoveProposal{TargetDay: day, TargetStaffId: staff, ReservationIds: ab.JoinMoveIDs(ids)}
	var out ab.ReservationMoveProposalList
	err := e.do(op("reservation_move_proposal", model.Read), &crud.ReadArgs{Limit: crud.MaxPage, Filter: filter}, &out)
	if err != nil {
		return nil, err
	}
	return out[0].Items, nil
}

func TestMoveProposal_ToAnotherProfessionalUsesTheirSchedule(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.mustBook("r1", 9*60)
	e.scheduleStaff("s2", "v1")
	next, day := e.nextMonday()

	got, err := e.proposeMoveTo(day, "s2", "r1")

	e.must(err)
	if got[0].NewTime != int64(next)+9*3600 || got[0].Reason != "" {
		t.Errorf("proposal = %+v, want 09:00 of the target day with the other professional", got[0])
	}
}

func TestMoveProposal_RefusesAWholeBatchWhenTheProfessionalLacksTheService(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.mustBook("r1", 9*60)
	e.scheduleStaff("s2", "other-service") // s2 does not offer v1
	_, day := e.nextMonday()

	_, err := e.proposeMoveTo(day, "s2", "r1")

	if err == nil || !strings.Contains(err.Error(), ab.ErrStaffLacksService.Error()) {
		t.Errorf("err = %v, want %q: a professional without the service gets no half proposal", err, ab.ErrStaffLacksService)
	}
}

func TestMoveConfirm_ToAnotherProfessionalCreatesTheReservationOnTheirOffer(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	e.mustBook("r1", 9*60)
	s2cfg := e.scheduleStaff("s2", "v1")
	next, _ := e.nextMonday()

	e.must(e.moveTo("s2", ab.ReservationMoveItem{ReservationId: "r1", NewId: "r1b", NewTime: int64(next) + 9*3600}))

	if got := e.reservation("r1b").EmployeeServiceConfigId; got != s2cfg {
		t.Errorf("new reservation offer = %q, want %q (the other professional's)", got, s2cfg)
	}
	if e.status("r1") != ab.StatusRescheduled {
		t.Errorf("original status = %s, want %s", e.status("r1"), ab.StatusRescheduled)
	}
}
