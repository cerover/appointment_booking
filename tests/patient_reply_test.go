package tests

import (
	"testing"

	ab "github.com/cerover/appointment_booking"
	"webtyp.com/crud"
	"webtyp.com/model"
)

// reply records what the patient answered, as the front desk does.
func (e *env) reply(reservationID, channel, answer string) error {
	return e.create(&ab.PatientReply{ReservationId: reservationID, Channel: channel, Reply: answer}, &ab.PatientReply{})
}

// replies reads the attempts of one reservation.
func (e *env) replies(id string) ab.PatientReplyList {
	e.t.Helper()
	var list ab.PatientReplyList
	e.must(e.do(op("patient_reply", model.Read), &crud.ReadArgs{Filter: &ab.PatientReply{ReservationId: id}}, &list))
	return list
}

func TestPatientReply_KeepsEveryAttemptAndTheStatus(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.book("r1", 540); err != nil {
		t.Fatal(err)
	}
	e.must(e.reply("r1", ab.ByPhone, ab.ReplyNoAnswer))
	e.must(e.reply("r1", ab.ByPhone, ab.ReplyComing))

	got := e.replies("r1")
	if len(got) != 2 || got[0].Reply != ab.ReplyNoAnswer || got[1].Reply != ab.ReplyComing {
		t.Fatalf("replies = %+v, want the two attempts in order", got)
	}
	for _, r := range got {
		if r.ByUserId != "u1" || r.RepliedAt == 0 {
			t.Errorf("reply = %+v, want who and when", r)
		}
	}
	if status := e.reservation("r1").Status; status != ab.StatusBooked {
		t.Fatalf("status = %s, want it untouched", status)
	}
}

func TestPatientReply_NotComingFreesTheHour(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.book("r1", 540); err != nil {
		t.Fatal(err)
	}
	e.must(e.reply("r1", ab.ByPhone, ab.ReplyNotComing))

	if status := e.reservation("r1").Status; status != ab.StatusCancelled {
		t.Fatalf("status = %s, want %s", status, ab.StatusCancelled)
	}
	history := e.changes("r1")
	if len(history) != 2 || history[1].Status != ab.StatusCancelled || history[1].ByUserId != "u1" {
		t.Fatalf("history = %+v, want the cancellation by u1", history)
	}
	if _, err := e.book("r2", 540); err != nil {
		t.Fatalf("the hour was not freed: %v", err)
	}
}

func TestPatientReply_Rejected(t *testing.T) {
	e := newEnv(t)
	e.schedule(0)
	if _, err := e.book("r1", 540); err != nil {
		t.Fatal(err)
	}
	for name, err := range []error{
		e.reply("r1", "PIGEON", ab.ReplyComing),
		e.reply("r1", ab.ByPhone, "MAYBE"),
		e.reply("nope", ab.ByPhone, ab.ReplyComing),
	} {
		if err == nil {
			t.Errorf("case %d was accepted", name)
		}
	}
	if got := e.replies("r1"); len(got) != 0 {
		t.Fatalf("replies = %+v, want none", got)
	}
	e.must(e.reply("r1", ab.ByPhone, ab.ReplyNotComing))
	if err := e.reply("r1", ab.ByPhone, ab.ReplyComing); err == nil {
		t.Fatal("a cancelled reservation took a reply")
	}
}
