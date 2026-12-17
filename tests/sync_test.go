package tests

import (
	"testing"

	ab "github.com/veltylabs/appointment_booking"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
)

type staffOfUser struct{ userID, staffID string }

func (s staffOfUser) StaffByUser(_, userID string) (string, string, string, bool, error) {
	if userID != s.userID {
		return "", "", "", false, nil
	}
	return s.staffID, "", "", true, nil
}

// Baja la agenda de hoy de ese profesional, no la de ayer ni la de otro; quien no es profesional no recibe nada; y sus
// pacientes son los de esas reservas (D22).
func TestSync_ReservationsAreTodaysOfTheProfessional(t *testing.T) {
	db := orm.New(mem.New())
	now := time.NowUnix()
	for _, r := range []*ab.Reservation{
		{Id: "today", TenantId: "t1", StaffIdsnapshot: "doc1", ClientId: "p1", ReservationTime: int64(now), Status: ab.StatusConfirmed},
		{Id: "yesterday", TenantId: "t1", StaffIdsnapshot: "doc1", ClientId: "p2", ReservationTime: int64(now - time.Day), Status: ab.StatusConfirmed},
		{Id: "other", TenantId: "t1", StaffIdsnapshot: "doc2", ClientId: "p3", ReservationTime: int64(now), Status: ab.StatusConfirmed},
	} {
		if err := db.Create(r); err != nil {
			t.Fatal(err)
		}
	}
	staff := staffOfUser{userID: "u1", staffID: "doc1"}
	rule := ab.SyncRules("t1", zoneUTC, staff)[0]
	read := func(userID string) []string {
		t.Helper()
		conds, err := rule.Scope(userID)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		err = orm.GlobalStore(db, nil).ReadAll(ab.SyncTables[0], crud.Query{Conditions: conds},
			func(m model.Model) { got = append(got, m.(*ab.Reservation).Id) })
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := read("u1"); len(got) != 1 || got[0] != "today" {
		t.Fatalf("doc1 gets %v, want only today's", got)
	}
	if got := read("u9"); len(got) != 0 {
		t.Fatalf("someone who is not a professional gets %v, want none", got)
	}
	m, err := ab.New(db, SetupDependencies())
	if err != nil {
		t.Fatal(err)
	}
	patients, err := m.TodayPatients(staff, "u1")
	if err != nil || len(patients) != 1 || patients[0] != "p1" {
		t.Fatalf("today's patients %v (%v), want p1", patients, err)
	}
}
