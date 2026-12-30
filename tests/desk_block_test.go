package tests

import (
	"testing"

	ab "github.com/cerover/appointment_booking"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

func (e *env) deskBlock(id string, start, end int64) *ab.WorkCalendarException {
	return &ab.WorkCalendarException{Id: id, StaffId: "s1", SpecificDate: e.monday, ExceptionType: ab.ExcBlockedByDesk, StartTime: start, EndTime: end}
}

// freeAt dice si la hora se ofrece para reservar.
func (e *env) freeAt(minutes int) bool {
	e.t.Helper()
	list := ab.BookableSlotList{}
	e.must(e.do(op("bookable_slot", model.Read), &crud.ReadArgs{Limit: crud.MaxPage,
		Filter: &ab.BookableSlot{ServiceId: "v1", StaffId: "s1", From: int64(e.monday), To: int64(e.monday + time.Day)}}, &list))
	for _, sl := range list {
		if sl.StartUtc == e.at(minutes) {
			return true
		}
	}
	return false
}

func TestDeskBlock_TakesTheHourAndReleasesIt(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	args := &crud.CreateArgs{Records: []model.Model{e.deskBlock("x1", 540, 570), e.deskBlock("x2", 600, 630)}}
	e.must(e.do(op("work_calendar_exception", model.Create), args, nil))
	if e.freeAt(540) || !e.freeAt(570) || e.freeAt(600) {
		t.Fatal("solo las dos horas bloqueadas dejan de ofrecerse")
	}
	if _, err := e.book("r1", 540); err == nil {
		t.Fatal("una hora bloqueada no se puede reservar")
	}
	e.must(e.do(op("work_calendar_exception", model.Delete), &crud.DeleteArgs{IDs: []string{"x1"}}, nil))
	if !e.freeAt(540) || e.freeAt(600) {
		t.Fatal("liberar una hora no libera la otra")
	}
}

func TestDeskBlock_RejectsAnHourBookedMeanwhile(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.book("r1", 540); err != nil {
		t.Fatal(err)
	}
	args := &crud.CreateArgs{Records: []model.Model{e.deskBlock("x1", 570, 600), e.deskBlock("x2", 540, 570)}}
	if err := e.do(op("work_calendar_exception", model.Create), args, nil); err == nil {
		t.Fatal("se bloqueó una hora que ya tenía paciente")
	}
	if got := e.status("r1"); got != ab.StatusBooked {
		t.Fatalf("la reserva quedó %s", got)
	}
	if !e.freeAt(570) {
		t.Fatal("con una hora rechazada no se bloquea ninguna")
	}
}

func TestDeskBlock_ReadsOnlyTheDayAsked(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	other := e.deskBlock("x2", 540, 570)
	other.SpecificDate += 7 * time.Day
	e.must(e.do(op("work_calendar_exception", model.Create), &crud.CreateArgs{Records: []model.Model{e.deskBlock("x1", 540, 570), other}}, nil))
	list := ab.WorkCalendarExceptionList{}
	e.must(e.do(op("work_calendar_exception", model.Read), &crud.ReadArgs{Limit: crud.MaxPage,
		Filter: &ab.WorkCalendarException{StaffId: "s1", SpecificDate: e.monday}}, &list))
	if len(list) != 1 || list[0].Id != "x1" {
		t.Fatalf("filas del día: %d", len(list))
	}
}
