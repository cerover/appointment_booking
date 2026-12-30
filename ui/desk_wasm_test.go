//go:build wasm

package ui

import (
	"testing"
	"webtyp.com/js"

	ab "github.com/cerover/appointment_booking"
	"webtyp.com/components/calendarslider"
	"webtyp.com/crud"
	"webtyp.com/document"
	"webtyp.com/dom"
	h "webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/view"
)

type fakePatientStep struct {
	resets int
	choose func(id, name string)
}

func (f *fakePatientStep) Render(choose func(id, name string)) *dom.Element {
	f.choose = choose
	return h.Div().Text("picker")
}

func (f *fakePatientStep) Reset() {
	f.resets++
}

type fakeIDGen struct{ n int }

func (g *fakeIDGen) NewID() string {
	g.n++
	return "id-1"
}

type fakeSlotTakenCaller struct{}

func (fakeSlotTakenCaller) Call(op router.Operation, _ model.Encodable, into model.Decodable, done func(error)) {
	if op.Entity == (&ab.EmployeeServiceConfig{}).ModelName() && op.Action == model.Read {
		if list, ok := into.(*ab.EmployeeServiceConfigList); ok {
			*list = append(*list, &ab.EmployeeServiceConfig{
				Id: "cfg-1", StaffId: "s1", ServiceId: "svc-1", DurationMin: 30, IsActive: true,
			})
		}
		if done != nil {
			done(nil)
		}
		return
	}
	if op.Entity == (&ab.Reservation{}).ModelName() && op.Action == model.Create {
		if done != nil {
			done(ab.ErrSlotTaken)
		}
		return
	}
	if done != nil {
		done(nil)
	}
}

func (fakeSlotTakenCaller) Dispatch(router.Operation, model.Encodable) {}

type fakeNotifier struct {
	kind msgtype.Type
	msg  string
}

func (n *fakeNotifier) Notify(t msgtype.Type, msg string, _ view.Duration) {
	n.kind = t
	n.msg = msg
}

type fakeVoucherEngine struct{}

func (fakeVoucherEngine) Supports(k document.Retention, p document.Paper) bool {
	return k == document.PrintOnly && p == document.Roll80mm
}

func (fakeVoucherEngine) Render(_ *document.Doc, done func(document.Rendered, error)) {
	done(document.Rendered{Format: document.FormatHTML, Bytes: []byte("<html></html>")}, nil)
}

func TestDeskView_ClearPatientCallsReset(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "desk-reset-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	ps := &fakePatientStep{}
	cat := document.NewCatalog(document.Letterhead{}, fakeVoucherEngine{})
	zone, err := time.LoadZone("UTC")
	if err != nil {
		t.Fatal(err)
	}
	dv := NewDeskView(fakeSlotTakenCaller{}, zone, &fakeIDGen{}, Steps{Patient: ps}, nil, cat.Require(document.PrintOnly, document.Roll80mm))
	if err := dom.Render("desk-reset-root", dv.Render()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	dv.Activate()

	if ps.choose == nil {
		t.Fatal("PatientStep.Render was not called")
	}
	ps.choose("p1", "Ana")

	chip := doc.Call("querySelector", "#desk-reset-root ."+clsDeskPatientChip.String())
	if chip.IsNull() {
		t.Fatal("patient chip not rendered after choose")
	}
	chip.Call("click")

	if ps.resets != 1 {
		t.Fatalf("PatientStep.Reset() calls = %d, want 1", ps.resets)
	}
}

func TestDeskView_SaveSlotTakenShowsTranslatedWarning(t *testing.T) {
	cat := document.NewCatalog(document.Letterhead{}, fakeVoucherEngine{})
	zone, err := time.LoadZone("UTC")
	if err != nil {
		t.Fatal(err)
	}
	dv := NewDeskView(fakeSlotTakenCaller{}, zone, &fakeIDGen{}, Steps{}, nil, cat.Require(document.PrintOnly, document.Roll80mm))
	notif := &fakeNotifier{}
	dv.UseNotifier(notif)
	dv.Activate()

	dv.offers = []ab.BookableService{{OfferId: "cfg-1", ServiceId: "svc-1", StaffId: "s1"}}
	dv.serviceID = "svc-1"
	dv.staffID = "s1"
	dv.patientID = "p1"
	dv.slotUTC = 1797460000
	dv.save()

	want := lang.Translate(textTimeJustTaken).String()
	if notif.kind != msgtype.Warning || notif.msg != want {
		t.Fatalf("notify = (%v, %q), want (%v, %q)", notif.kind, notif.msg, msgtype.Warning, want)
	}
}

// El calendario se vuelve a dibujar cada vez que llegan horas (al elegir profesional, al reservar otra persona): debe
// seguir en el mes que recepción está mirando, no volver al mes de hoy.
func TestDeskView_CalendarStaysOnTheMonthWhenHoursArrive(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "desk-month-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	cat := document.NewCatalog(document.Letterhead{}, fakeVoucherEngine{})
	zone, err := time.LoadZone("UTC")
	if err != nil {
		t.Fatal(err)
	}
	dv := NewDeskView(fakeSlotTakenCaller{}, zone, &fakeIDGen{}, Steps{Patient: &fakePatientStep{}}, nil, cat.Require(document.PrintOnly, document.Roll80mm))
	aside := &DeskAside{desk: dv}
	dv.Render()
	if err := dom.Render("desk-month-root", aside.Render()); err != nil {
		t.Fatalf("Render: %v", err)
	}

	shownMonth := func() string {
		card := root.Call("querySelector", "."+string(calendarslider.NameCalendarSlider.Class(calendarslider.PartMonth))+"[data-current='true']")
		if card.IsNull() {
			return ""
		}
		return card.Call("getAttribute", "data-month").String()
	}
	first := shownMonth()
	root.Call("querySelector", "."+string(calendarslider.NameCalendarSlider.Class(calendarslider.PartMonth))+"[data-current='true'] ."+
		string(calendarslider.NameCalendarSlider.Class(calendarslider.PartNext))).Call("click")
	next := shownMonth()
	if next == "" || next == first {
		t.Fatalf("la flecha › no cambió de mes: antes %q, después %q", first, next)
	}

	dv.reloadAgenda()

	if got := shownMonth(); got != next {
		t.Errorf("al llegar horas nuevas el calendario muestra %q, se estaba mirando %q", got, next)
	}
}

// blockCaller responde las horas bloqueadas del día y guarda lo que la pantalla pide crear o borrar.
type blockCaller struct {
	blocked []*ab.WorkCalendarException
	created []model.Model
	deleted []string
}

func (c *blockCaller) Call(op router.Operation, args model.Encodable, into model.Decodable, done func(error)) {
	if op.Entity == (&ab.WorkCalendarException{}).ModelName() {
		switch a := args.(type) {
		case *crud.CreateArgs:
			c.created = append(c.created, a.Records...)
		case *crud.DeleteArgs:
			c.deleted = append(c.deleted, a.IDs...)
		}
		if list, ok := into.(*ab.WorkCalendarExceptionList); ok {
			*list = append(*list, c.blocked...)
		}
	}
	if done != nil {
		done(nil)
	}
}

func (*blockCaller) Dispatch(router.Operation, model.Encodable) {}

// Recepción se guarda horas desde el ⋮ de una hora libre, una o varias, y ve y libera las que ya están bloqueadas.
func TestDeskView_BlocksAndReleasesHours(t *testing.T) {
	doc := js.Global().Get("document")
	root := doc.Call("createElement", "div")
	root.Set("id", "desk-block-root")
	doc.Get("body").Call("appendChild", root)
	t.Cleanup(func() { root.Set("innerHTML", "") })

	zone, err := time.LoadZone("UTC")
	if err != nil {
		t.Fatal(err)
	}
	day, _ := time.ParseDateUTC("2030-01-07")
	caller := &blockCaller{blocked: []*ab.WorkCalendarException{
		{Id: "x1", StaffId: "s1", SpecificDate: day, ExceptionType: ab.ExcBlockedByDesk, StartTime: 540, EndTime: 555, Notes: "cristel"},
		{Id: "x2", StaffId: "s1", SpecificDate: day, ExceptionType: ab.ExcBlocked, StartTime: 600, EndTime: 660}, // del horario del profesional
	}}
	cat := document.NewCatalog(document.Letterhead{}, fakeVoucherEngine{})
	dv := NewDeskView(caller, zone, &fakeIDGen{}, Steps{Patient: &fakePatientStep{}}, nil, cat.Require(document.PrintOnly, document.Roll80mm))
	dv.Render()
	dv.selectedDay = "2030-01-07"
	dv.offers = []ab.BookableService{{OfferId: "cfg-1", ServiceId: "svc-1", StaffId: "s1", DurationMin: 15}}
	dv.serviceID, dv.staffID = "svc-1", "s1"
	if err := dom.Render("desk-block-root", (&DeskAside{desk: dv}).Render()); err != nil {
		t.Fatalf("Render: %v", err)
	}
	at := func(minutes int64) time.Unix { return day + time.Unix(minutes*60) }
	free := func() {
		dv.slots = []ab.BookableSlot{{StartUtc: at(495)}, {StartUtc: at(510)}, {StartUtc: at(525)}}
		dv.rebuildDayView()
	}
	dv.reloadBlocked()
	free()

	count := func(cls string) int { return root.Call("querySelectorAll", "."+cls).Get("length").Int() }
	if got := count(string(clsAsideSlotBlocked)); got != 1 {
		t.Fatalf("horas bloqueadas a la vista = %d, want 1 (la del horario del profesional no es de recepción)", got)
	}
	if got := count(string(clsAsideSlotFree)); got != 3 {
		t.Fatalf("horas libres = %d, want 3", got)
	}

	dv.startBlocking(freeSlotKey(dv.slots[0]))
	root.Call("querySelectorAll", "."+string(clsAsideSlotFree)).Index(2).Call("click")
	if dv.slotUTC != 0 {
		t.Fatal("marcar una hora empezó una reserva")
	}
	root.Call("querySelector", "."+string(clsAsideBlockSave)).Call("click")
	if len(caller.created) != 2 {
		t.Fatalf("bloqueos creados = %d, want 2", len(caller.created))
	}
	for i, start := range []int64{495, 525} {
		x := caller.created[i].(*ab.WorkCalendarException)
		if x.StaffId != "s1" || x.SpecificDate != day || x.ExceptionType != ab.ExcBlockedByDesk || x.StartTime != start || x.EndTime != start+15 {
			t.Errorf("bloqueo %d = %+v", i, x)
		}
	}
	if dv.blocking() {
		t.Error("tras guardar, la lista sigue en el modo de marcar")
	}

	dv.releaseBlocked("x1")
	if len(caller.deleted) != 1 || caller.deleted[0] != "x1" {
		t.Errorf("borrados = %v, want [x1]", caller.deleted)
	}
}
