package tests

import (
	"strings"
	"testing"

	ab "github.com/cerover/appointment_booking"
	"github.com/cerover/appointment_booking/ui"
	"github.com/cerover/appointment_booking/ui/buildassets"
	"webtyp.com/crud"
	"webtyp.com/document"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/time"
)

func TestDeskCSSValidates(t *testing.T) {
	sheet := buildassets.RenderCSS()
	if sheet == nil || sheet.String() == "" {
		t.Fatal("RenderCSS returned empty stylesheet")
	}
}

func TestPatientReservationHistoryAndDeskOrigin(t *testing.T) {
	e := newEnv(t)
	cfg, err := e.mod.CreateEmployeeServiceConfig(ab.EmployeeServiceConfig{
		Id: "cfg-1", TenantId: "t1", StaffId: "staff-1", ServiceId: "svc-1",
		DurationMin: 30, IsActive: true,
	})
	if err != nil {
		t.Fatalf("create config: %v", err)
	}
	if err := e.mod.UpsertCalendarConfig(ab.WorkCalendarConfig{
		Id: "cal-1", TenantId: "t1", StaffId: "staff-1", IsActive: true, MaxOverbookPerDay: 2,
	}); err != nil {
		t.Fatalf("upsert calendar config: %v", err)
	}
	day1 := e.monday
	day2 := day1 + time.Day
	for _, d := range []time.Unix{day1, day2} {
		if err := e.mod.SaveDateBlocks("t1", "staff-1", int64(d), []ab.WorkCalendarBlock{{
			Id: "blk-" + zoneUTC.Date(d), TenantId: "t1", StaffId: "staff-1",
			SpecificDate: d, StartMin: 540, EndMin: 720, IsActive: true,
		}}); err != nil {
			t.Fatalf("add block: %v", err)
		}
	}

	t1 := day1 + 540*60
	t2 := day2 + 600*60

	if _, err := e.mod.CreateReservation(ab.CreateReservationCmd{
		Id: "r-old", TenantId: "t1", ClientId: "pat-1",
		EmployeeServiceConfigId: cfg.Id, SlotTimeUtc: t1,
		Origin: ab.OriginCounter, Notes: "primera visita",
	}); err != nil {
		t.Fatalf("create r-old: %v", err)
	}
	if _, err := e.mod.CreateReservation(ab.CreateReservationCmd{
		Id: "r-new", TenantId: "t1", ClientId: "pat-1",
		EmployeeServiceConfigId: cfg.Id, SlotTimeUtc: t2,
		Origin: ab.OriginOnline, Notes: "control",
	}); err != nil {
		t.Fatalf("create r-new: %v", err)
	}

	var hist ab.PatientReservationList
	var callErr error
	e.caller.Call(op((&ab.PatientReservation{}).ModelName(), model.Read),
		&crud.ReadArgs{Limit: crud.MaxPage, Filter: &ab.PatientReservation{ClientId: "pat-1"}},
		&hist, func(err error) { callErr = err })
	if callErr != nil {
		t.Fatalf("PatientReservation read: %v", callErr)
	}
	if len(hist) != 2 {
		t.Fatalf("expected 2 history rows, got %d", len(hist))
	}
	if hist[0].Id != "r-new" || hist[1].Id != "r-old" {
		t.Fatalf("expected newest first [r-new, r-old], got [%s, %s]", hist[0].Id, hist[1].Id)
	}
	if hist[0].Origin != ab.OriginOnline || hist[1].Origin != ab.OriginCounter {
		t.Fatalf("expected origins [ONLINE, COUNTER], got [%s, %s]", hist[0].Origin, hist[1].Origin)
	}

	var desk ab.DeskReservationList
	e.caller.Call(op((&ab.DeskReservation{}).ModelName(), model.Read),
		&crud.ReadArgs{Limit: crud.MaxPage, Filter: &ab.DeskReservation{Date: zoneUTC.Date(day2)}},
		&desk, func(err error) { callErr = err })
	if callErr != nil {
		t.Fatalf("DeskReservation read: %v", callErr)
	}
	if len(desk) != 1 || desk[0].Origin != ab.OriginOnline || desk[0].ServiceId != "svc-1" || desk[0].Specialty != "gen" {
		t.Fatalf("unexpected DeskReservation row: %+v", desk)
	}
}

type noopDeskCaller struct{}

func (noopDeskCaller) Call(_ router.Operation, _ model.Encodable, _ model.Decodable, done func(error)) {
	if done != nil {
		done(nil)
	}
}

func (noopDeskCaller) Dispatch(router.Operation, model.Encodable) {}

type fakeVoucherEngine struct{}

func (fakeVoucherEngine) Supports(k document.Retention, p document.Paper) bool {
	return k == document.PrintOnly && p == document.Roll80mm
}

func (fakeVoucherEngine) Render(_ *document.Doc, done func(document.Rendered, error)) {
	done(document.Rendered{Format: document.FormatHTML, Bytes: []byte("<html><body>ok</body></html>")}, nil)
}

func TestDeskView_ActivateRendersVoucher(t *testing.T) {
	cat := document.NewCatalog(document.Letterhead{}, fakeVoucherEngine{})
	dv := ui.NewDeskView(
		noopDeskCaller{},
		zoneUTC,
		nil,
		ui.Steps{},
		nil,
		cat.Require(document.PrintOnly, document.Roll80mm),
	)
	dv.Activate()
	out := dv.Render().String()
	if !strings.Contains(out, "<iframe") {
		t.Fatalf("DeskView.Activate must render voucher into mediaviewer (expected <iframe>), got:\n%s", out)
	}
}

// La hora de la cita tiene su propia línea en el comprobante; sin hora elegida lo dice, en vez de mostrar solo la fecha.
func TestVoucher_TimeHasItsOwnLine(t *testing.T) {
	rows := func(d ui.VoucherData) [][2]string {
		var out [][2]string
		for _, b := range d.Document().Blocks {
			for _, r := range b.Rows {
				out = append(out, [2]string{r.Cells[0].Text, r.Cells[1].Text})
			}
		}
		return out
	}
	after := func(all [][2]string, label string) [2]string {
		for i, r := range all {
			if r[0] == label && i+1 < len(all) {
				return all[i+1]
			}
		}
		t.Fatalf("no row %q in %v", label, all)
		return [2]string{}
	}
	date, clock := lang.Translate("Date").String(), lang.Translate("Time").String()

	got := after(rows(ui.VoucherData{DateLabel: "Mar 8 de dic del 2026", TimeLabel: "09:30", DurationMin: 15}), date)
	if want := [2]string{clock, "09:30 (15 min)"}; got != want {
		t.Fatalf("below the date = %q, want %q", got, want)
	}
	got = after(rows(ui.VoucherData{DateLabel: "Mar 8 de dic del 2026", DurationMin: 15}), date)
	if want := [2]string{clock, lang.Translate("The time is not chosen yet").String()}; got != want {
		t.Fatalf("without a time = %q, want %q", got, want)
	}
}
