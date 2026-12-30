package seed

import (
	"webtyp.com/components/selectsearch"
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/document"
	. "webtyp.com/dom"
	"webtyp.com/events/inprocess"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/orm"
	"webtyp.com/printhtml"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
	"webtyp.com/unixid"
	"webtyp.com/view"

	ab "github.com/cerover/appointment_booking"
	"github.com/cerover/appointment_booking/migrate"
	"github.com/cerover/appointment_booking/ui"
)

const demoTenantID = "demo"

type fakeStaffReader struct{}

func (fakeStaffReader) StaffExists(tenantId, staffId string) (bool, error) { return true, nil }
func (fakeStaffReader) StaffCard(tenantId, staffId string) (string, string, bool, error) {
	switch staffId {
	case "staff-2":
		return "Dr. Tony Stark", "Cirugía", true, nil
	default:
		return "Dra. Natasha Romanoff", "Medicina", true, nil
	}
}
func (fakeStaffReader) OccupantOptions(tenantID string) ([]fmt.KeyValue, error) {
	return []fmt.KeyValue{
		{Key: "staff-1", Value: "Dra. Natasha Romanoff"},
		{Key: "staff-2", Value: "Dr. Tony Stark"},
	}, nil
}

type fakeCatalogReader struct{}

func (fakeCatalogReader) ServiceExists(tenantId, serviceId string) (bool, error) { return true, nil }
func (fakeCatalogReader) ServiceCard(tenantId, serviceId string) (string, float64, string, bool, error) {
	switch serviceId {
	case "svc-2":
		return "Ecografía", 25000, "CLP", true, nil
	case "svc-3":
		return "Evaluación Quirúrgica", 40000, "CLP", true, nil
	default:
		return "Consulta Médica", 35000, "CLP", true, nil
	}
}

// fakeUsers nombra a quien hizo cada cambio en la demo.
type fakeUsers struct{}

func (fakeUsers) StaffByUser(tenantID, userID string) (string, string, string, bool, error) {
	return "demo-reception", "Carla Muñoz", "", true, nil
}

type demoPatient struct {
	id, name, doc, phone, email string
}

type fakePatientDirectory struct {
	list []demoPatient
}

func newFakePatientDirectory() *fakePatientDirectory {
	return &fakePatientDirectory{
		list: []demoPatient{
			{id: "pat-1", name: "Juan Pérez", doc: "12.345.678-5", phone: "+56911223344", email: "juan@example.com"},
			{id: "pat-2", name: "María José Pérez", doc: "14.221.890-3", phone: "+56987654321", email: "maria.perez@mail.cl"},
		},
	}
}

func (d *fakePatientDirectory) GetPatient(tenantID, id string) (string, string, string, string, bool, error) {
	for _, p := range d.list {
		if p.id == id {
			return p.name, p.doc, p.phone, p.email, true, nil
		}
	}
	return "", "", "", "", false, nil
}

func (d *fakePatientDirectory) FindPatient(tenantID, documentNumber string) (string, string, string, string, bool, error) {
	for _, p := range d.list {
		if p.doc == documentNumber {
			return p.id, p.name, p.phone, p.email, true, nil
		}
	}
	return "", "", "", "", false, nil
}

func (d *fakePatientDirectory) CreatePatient(tenantID, id, documentNumber, name, phone, email string) (string, error) {
	d.list = append(d.list, demoPatient{id: id, name: name, doc: documentNumber, phone: phone, email: email})
	return id, nil
}

type fakeOpeningHours struct{}

func (fakeOpeningHours) DayLimits(date time.Unix) (time.DayLimits, error) {
	return time.DayLimits{Open: true, OpenMin: 480, CloseMin: 1200}, nil
}
func (fakeOpeningHours) WeekdayLimits(dayOfWeek int) (time.DayLimits, error) {
	return time.DayLimits{Open: true, OpenMin: 480, CloseMin: 1200}, nil
}
func (fakeOpeningHours) ClosedDates(from, to time.Unix) ([]string, []string, error) {
	return nil, nil, nil
}

type fakePaymentGateway struct{}

func (fakePaymentGateway) PaidAmount(tenantId, paymentId, referenceModule, referenceId string) (int64, string, error) {
	return 35000, "CLP", nil
}
func (fakePaymentGateway) ChargeDetail(tenantID, referenceModule, referenceID string) (bool, bool, int64, string, error) {
	return true, false, 35000, "CLP", nil
}
func (fakePaymentGateway) RegisterCounterPayment(tenantID, id, referenceModule, referenceID, method, actorID string) (string, error) {
	return id, nil
}
func (fakePaymentGateway) StartTerminalPayment(tenantID, id, referenceModule, referenceID, method string) (string, error) {
	return id, nil
}
func (fakePaymentGateway) RefreshTerminalPayment(tenantID, paymentID string) (string, error) {
	return "paid", nil
}
func (fakePaymentGateway) StartOnlinePayment(tenantID, id, referenceModule, referenceID, returnTo string) (string, string, string, error) {
	return "/demo-success", "", "", nil
}

// demoPatientStep permite buscar y elegir cualquiera de los pacientes semilla por RUT o nombre en la demo,
// simular búsqueda en servidor (OnSearch) y abrir el alta rápida al pulsar Enter sobre un nombre inexistente (OnCreate).
type demoPatientStep struct {
	dir      *fakePatientDirectory
	picker   *selectsearch.SelectSearch
	onCreate func(module string, start []fmt.KeyValue)
}

func (s *demoPatientStep) options() []selectsearch.SsOption {
	out := make([]selectsearch.SsOption, 0, len(s.dir.list))
	for _, p := range s.dir.list {
		sub := p.doc
		if p.email != "" {
			if sub != "" {
				sub += " · "
			}
			sub += p.email
		}
		out = append(out, selectsearch.SsOption{ID: p.id, Label: p.name, Sublabel: sub})
	}
	return out
}

func (s *demoPatientStep) SetOnCreate(fn func(module string, start []fmt.KeyValue)) {
	s.onCreate = fn
}

func (s *demoPatientStep) Render(choose func(id, name string)) *Element {
	s.picker = &selectsearch.SelectSearch{
		Placeholder: "Search patient by name or RUT…",
		Search:      selectsearch.SearchAlways,
		Clearable:   true,
		Options:     s.options(),
		OnSearch: func(term string) []selectsearch.SsOption {
			// Simula búsqueda en servidor contra el directorio de pacientes.
			q := fmt.Convert(term).ToLower().TrimSpace().String()
			var hits []selectsearch.SsOption
			for _, o := range s.options() {
				if fmt.Contains(fmt.Convert(o.Label).ToLower().String(), q) || fmt.Contains(fmt.Convert(o.Sublabel).ToLower().String(), q) {
					hits = append(hits, o)
				}
			}
			return hits
		},
		OnCreate: func(term string) {
			if s.onCreate != nil { // el directorio de mentira del demo hace de client_directory: entrega el nombre escrito
				s.onCreate("demo_patients", []fmt.KeyValue{{Key: "name", Value: fmt.Convert(term).TrimSpace().String()}})
			}
		},
		OnSelect: func(id, _ string) {
			if id == "" {
				choose("", "")
				return
			}
			for _, p := range s.dir.list {
				if p.id == id {
					choose(p.id, p.name)
					return
				}
			}
		},
	}
	s.picker.Init(nil)
	return s.picker.Render()
}

func (s *demoPatientStep) Select(id string) {
	if s.picker != nil {
		s.picker.Select(id)
	}
}

func (s *demoPatientStep) Reset() {
	if s.picker != nil {
		s.picker.Select("")
	}
}

func (s *demoPatientStep) SyncOptions(selectedID string) {
	if s.picker != nil {
		s.picker.SetOptions(s.options())
		s.picker.Select(selectedID)
	}
}

type demoNewPatientForm struct {
	Element
	dir      *fakePatientDirectory
	step     *demoPatientStep
	name     string // lo que se buscó, ya escrito en «Nombre»
	onSaved  func(view.RecordResult)
	onCancel func()
}

func (f *demoNewPatientForm) Render() *Element {
	nameSig := NewString(f.name)
	docSig := NewString("")
	phoneSig := NewString("")
	emailSig := NewString("")

	return Div().Set(ui.NameDeskView.Class(ui.PartDeskBody).AsAttr()).Child(
		H2().Text("Nuevo paciente"),
		Div().Child(Label().Text("Nombre"), Input("text").Set(ui.NameDeskView.Class(ui.PartDeskInput).AsAttr()).Attr("name", "demo-pat-name").Bind(nameSig)),
		Div().Child(Label().Text("RUT / Documento"), Input("text").Set(ui.NameDeskView.Class(ui.PartDeskInput).AsAttr()).Attr("name", "demo-pat-doc").Bind(docSig)),
		Div().Child(Label().Text("Teléfono"), Input("text").Set(ui.NameDeskView.Class(ui.PartDeskInput).AsAttr()).Attr("name", "demo-pat-phone").Bind(phoneSig)),
		Div().Child(Label().Text("Correo electrónico"), Input("text").Set(ui.NameDeskView.Class(ui.PartDeskInput).AsAttr()).Attr("name", "demo-pat-email").Bind(emailSig)),
		Div().Set(ui.NameDeskView.Class(ui.PartDeskActions).AsAttr()).Child(
			Button().Attr("type", "button").Set(ui.NameDeskView.Class(ui.PartDeskSubtle).AsAttr()).Text("Cancelar").OnClick(func(Event) {
				f.onCancel()
			}),
			Button().Attr("type", "button").Set(ui.NameDeskView.Class(ui.PartDeskPrimary).AsAttr()).Text("Guardar paciente").OnClick(func(Event) {
				name := fmt.Convert(nameSig.Get()).TrimSpace().String()
				if name == "" {
					return
				}
				id := "pat-" + fmt.Convert(len(f.dir.list)+1).String()
				_, _ = f.dir.CreatePatient(demoTenantID, id, docSig.Get(), name, phoneSig.Get(), emailSig.Get())
				f.step.SyncOptions(id)
				f.onSaved(view.RecordResult{ID: id, Label: name})
			}),
		),
	)
}

// demoPaymentStep reemplaza la pantalla de payment_manager: registra un pago de demostración.
type demoPaymentStep struct{}

func (demoPaymentStep) Render(reservationID string, paid func(paymentID string)) *Element {
	return Div().Child(
		P().Text("Cobro de la reserva "+reservationID),
		Button().Attr("type", "button").Text("Registrar pago").OnClick(func(Event) { paid("pay-demo") }),
	)
}

// Demo crea una demostración ejecutable del módulo appointment_booking sobre una base en memoria con datos semilla.
// Los pasos de paciente y cobro son dobles: este módulo no importa a los módulos que los implementan.
//
// Ejemplo: demo, err := seed.Demo()
func Demo() (view.Demo, error) {
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	zone, err := time.LoadZone("America/Santiago")
	if err != nil {
		return view.Demo{}, err
	}
	patients := newFakePatientDirectory()
	mod, err := ab.New(orm.New(mem.New()), ab.Deps{
		Publisher: &inprocess.Broker{},
		IDs:       ids,
		TenantID:  demoTenantID,
		Zone:      zone,
		Staff:     fakeStaffReader{},
		Catalog:   fakeCatalogReader{},
		Patients:  patients,
		Users:     fakeUsers{},
		Hours:     fakeOpeningHours{},
		Payments:  fakePaymentGateway{},
	})
	if err != nil {
		return view.Demo{}, err
	}
	if _, err := Load(mod, demoTenantID, LoadOptions{
		Staff: []StaffSeed{
			{ID: "staff-1", Name: "Dra. Natasha Romanoff", Specialty: "Medicina"},
			{ID: "staff-2", Name: "Dr. Tony Stark", Specialty: "Cirugía"},
		},
		Services: []ServiceSeed{
			{ID: "svc-1", Specialty: "Medicina"},
			{ID: "svc-2", Specialty: "Medicina"},
			{ID: "svc-3", Specialty: "Cirugía"},
		},
		PatientIDs: []string{"pat-1", "pat-2"},
	}); err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:           ui.NavLabel,
		Timezone:        "America/Santiago",
		DocumentEngines: []document.Engine{printhtml.NewEngine()},
		Cases:           []view.DemoCase{{ActingAs: "demo-user-ana"}},
		Modules:         []crud.Module{mod},
		Migrations:      []ddl.Step{{Name: ab.Definition.Name, Run: migrate.Migrate}},
		Screens: func(d view.BrowserDeps) []view.Screen {
			if d.Documents == nil {
				d.Documents = document.NewCatalog(document.Letterhead{}, printhtml.NewEngine())
			}
			patStep := &demoPatientStep{dir: patients}
			return ui.Screens(d, ui.Steps{
				Patient: patStep,
				Payment: demoPaymentStep{},
				OpenForm: func(_ string, start []fmt.KeyValue, onSaved func(view.RecordResult), onCancel func()) Component {
					name := ""
					for _, kv := range start {
						if kv.Key == "name" {
							name = kv.Value
						}
					}
					return &demoNewPatientForm{dir: patients, step: patStep, name: name, onSaved: onSaved, onCancel: onCancel}
				},
				CashierEnabled: true,
				PrinterEnabled: true,
				EmailEnabled:   true,
			})
		},
	}, nil
}
