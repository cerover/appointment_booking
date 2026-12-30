package tests

import (
	"testing"

	ab "github.com/cerover/appointment_booking"
	"webtyp.com/time"
)

// birthPatients es el directorio de pacientes que además sabe cuándo nacieron.
type birthPatients struct {
	MockDirectoryReader
	ids, births []string
}

func (p *birthPatients) PatientBirthdates(string) ([]string, []string, error) {
	return p.ids, p.births, nil
}

// history guarda citas ya pasadas: dos años, tres pacientes.
func history(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, func(d *ab.Deps, _ *env) {
		d.Patients = &birthPatients{
			MockDirectoryReader: MockDirectoryReader{Exists: true},
			ids:                 []string{"ana", "beto", "caro", "nadie"},
			births:              []string{"1980-06-30", "", "2020-01-01", "1950-01-01"},
		}
	})
	e.schedule(0)
	for _, r := range []struct {
		id, client, at, status string
		price                  float64
	}{
		{"h1", "ana", "2025-03-10", ab.StatusCompleted, 0},
		{"h2", "ana", "2026-05-04", ab.StatusCompleted, 8000},
		{"h3", "beto", "2026-05-04", ab.StatusCompleted, 0},
		{"h4", "caro", "2026-06-01", ab.StatusCompleted, 0},
		{"h5", "caro", "2026-06-02", ab.StatusNoShow, 0},
		{"h6", "caro", "2026-06-03", ab.StatusCancelled, 0},
	} {
		day, err := time.ParseDateUTC(r.at)
		e.must(err)
		_, err = e.mod.ImportReservation(ab.Reservation{Id: r.id, TenantId: "t1", ClientId: r.client, EmployeeServiceConfigId: "cfg1",
			ReservationTime: int64(day + 9*time.Hour), Status: r.status, Origin: ab.OriginCounter, PriceSnapshot: r.price, CurrencySnapshot: "CLP"})
		e.must(err)
	}
	return e
}

func dateRange(t *testing.T, from, to string) (time.Unix, time.Unix) {
	t.Helper()
	a, err := time.ParseDateUTC(from)
	if err != nil {
		t.Fatal(err)
	}
	b, err := time.ParseDateUTC(to)
	if err != nil {
		t.Fatal(err)
	}
	return a, b
}

func TestStatistics_CancelledIsNotScheduledAndNoShowIsMissed(t *testing.T) {
	e := history(t)
	from, to := dateRange(t, "2024-01-01", "2027-01-01")

	years, scheduled, attended, missed, err := e.mod.AttendanceByYear("t1", from, to)
	e.must(err)
	if len(years) != 2 || years[0] != 2025 || years[1] != 2026 || scheduled[1] != 4 || attended[1] != 3 || missed[1] != 1 {
		t.Errorf("years %v scheduled %v attended %v missed %v", years, scheduled, attended, missed)
	}

	groups, gs, ga, gm, err := e.mod.AttendanceByGroup("t1", from, to)
	e.must(err)
	if len(groups) != 1 || groups[0] != "gen" || gs[0] != 5 || ga[0] != 4 || gm[0] != 1 {
		t.Errorf("groups %v %v %v %v", groups, gs, ga, gm)
	}
}

func TestStatistics_ServicesAndHoursCountOnlyWhatWasAttended(t *testing.T) {
	e := history(t)
	from, to := dateRange(t, "2026-01-01", "2027-01-01")

	names, counts, minutes, err := e.mod.DemandByService("t1", from, to)
	e.must(err)
	if len(names) != 1 || names[0] != "Consulta" || counts[0] != 3 || minutes[0] == 0 {
		t.Fatalf("services %v %v %v", names, counts, minutes)
	}
	_, _, scheduled, attended, hours, err := e.mod.WorkloadByMember("t1", from, to)
	e.must(err)
	if scheduled[0] != 4 || attended[0] != 3 || hours[0] != float64(3*minutes[0])/60 {
		t.Errorf("scheduled %v attended %v hours %v", scheduled, attended, hours)
	}
}

func TestStatistics_ReturningIsWhoWasAttendedBeforeThePeriod(t *testing.T) {
	e := history(t)
	from, to := dateRange(t, "2026-01-01", "2026-06-30")

	people, newPeople, returning, ages, err := e.mod.CommunitySummary("t1", from, to)
	e.must(err)
	if people != 3 || newPeople != 2 || returning != 1 {
		t.Errorf("people %d new %d returning %d", people, newPeople, returning)
	}
	// Ana cumple 46 el día siguiente al período; Beto no tiene fecha y «nadie» no se atendió.
	if len(ages) != 2 || ages[0] != 45 || ages[1] != 6 {
		t.Errorf("ages = %v, want [45 6]", ages)
	}
}

func TestStatistics_DailySettlement(t *testing.T) {
	e := history(t)
	from, to := dateRange(t, "2026-05-01", "2026-06-05")

	days, counts, err := e.mod.DailyActivityDays("t1", from, to)
	e.must(err)
	if len(days) != 2 || days[0] != "2026-06-01" || days[1] != "2026-05-04" || counts[1] != 2 {
		t.Errorf("days %v counts %v", days, counts)
	}

	hours, _, services, staff, _, amounts, currency, err := e.mod.DailySettlementVisits("t1", "2026-05-04", "")
	e.must(err)
	if len(hours) != 2 || hours[0] != "09:00" || services[0] != "Consulta" || currency != "CLP" || amounts[0]+amounts[1] != 8000 {
		t.Errorf("hours %v services %v amounts %v %s", hours, services, amounts, currency)
	}
	if hours, _, _, _, _, _, _, err = e.mod.DailySettlementVisits("t1", "2026-05-04", staff[0]+"x"); err != nil || len(hours) != 0 {
		t.Errorf("another professional: hours %v err %v", hours, err)
	}
	if _, _, err := e.mod.DailyActivityDays("other", from, to); err == nil {
		t.Error("another tenant read the agenda")
	}
}
