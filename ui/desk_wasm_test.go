//go:build wasm

package ui

import (
	"testing"
	"webtyp.com/js"

	ab "github.com/veltylabs/appointment_booking"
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
