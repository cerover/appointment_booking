package ui

import (
	ab "github.com/cerover/appointment_booking"
	"webtyp.com/components/anchorpopover"
	"webtyp.com/components/calendarslider"
	"webtyp.com/components/crudfooter"
	"webtyp.com/components/listselect"
	"webtyp.com/components/mediaviewer"
	"webtyp.com/components/modaldialog"
	"webtyp.com/components/rowmenu"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/tapinfotip"
	"webtyp.com/components/undobar"
	"webtyp.com/crud"
	"webtyp.com/document"
	. "webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/fmt"
	. "webtyp.com/html"
	"webtyp.com/icons/note"
	"webtyp.com/input"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/view"
	"webtyp.com/widget"
)

// NameDeskView es la identidad de widget de la tarjeta izquierda del panel único de recepción (v3).
const NameDeskView = widget.Name("deskview")

// NameDeskAside es la identidad de widget de la tarjeta derecha (filtros, calendario, horas e historial).
const NameDeskAside = widget.Name("deskaside")

const (
	PartDeskBody        = widget.Part("body")
	PartDeskTopBar      = widget.Part("top-bar")
	PartDeskPatientBar  = widget.Part("patient-bar")
	PartDeskPatientChip = widget.Part("patient-chip")
	PartDeskPatientBtn  = widget.Part("patient-btn")
	PartDeskViewer      = widget.Part("viewer")
	PartDeskActions     = widget.Part("actions")
	PartDeskToggle      = widget.Part("toggle")
	PartDeskPrimary     = widget.Part("primary")
	PartDeskSubtle      = widget.Part("subtle")
	PartDeskOpenForm    = widget.Part("openform")
	PartDeskInput       = widget.Part("input") // lo usa el formulario de paciente del demo (seed/demo.go), que hace de client_directory porque este módulo no lo importa
	PartDeskHistLink    = widget.Part("hist-link")
	PartDeskSearch      = widget.Part("search")
	PartDeskChipTop     = widget.Part("chip-top")

	PartAsideFilters       = widget.Part("filters")
	PartAsideFilterTop     = widget.Part("filter-top")
	PartAsideSpecChips     = widget.Part("spec-chips")
	PartAsideSpecChip      = widget.Part("spec-chip")
	PartAsideCoopGrid      = widget.Part("coop-grid")
	PartAsideAgenda        = widget.Part("agenda")
	PartAsideCalendar      = widget.Part("calendar")
	PartAsideSlotsCol      = widget.Part("slots-col")
	PartAsideSlotsHead     = widget.Part("slots-head")
	PartAsideSlotsList     = widget.Part("slots-list")
	PartAsideSlotRow       = widget.Part("slot-row")
	PartAsideSlotHit       = widget.Part("slot-hit")       // la zona que abre la reserva; el ⋮ es su vecino, nunca su hijo
	PartAsideSlotCard      = widget.Part("slot-card")      // las líneas de la tarjeta; el ⋮ queda a su lado, centrado
	PartAsideSlotNoteIcon  = widget.Part("slot-note-icon") // el icono de «observación» (líneas de texto)
	PartAsideSlotNoteText  = widget.Part("slot-note-text")
	PartAsideSlotNote      = widget.Part("slot-note") // 3.ª línea: la observación interna
	PartAsideSlotMain      = widget.Part("slot-main") // 1.ª y 2.ª línea: la zona que abre la reserva y el ⋮
	PartAsideSlotNoteInput = widget.Part("slot-note-input")
	PartAsideSlotFree      = widget.Part("slot-free")
	PartAsideSlotTime      = widget.Part("slot-time")
	PartAsideSlotBody      = widget.Part("slot-body")
	PartAsideSlotName      = widget.Part("slot-name")
	PartAsideSlotMeta      = widget.Part("slot-meta")
	PartAsideSlotTags      = widget.Part("slot-tags")
	PartAsideSlotEdge      = widget.Part("slot-edge") // las etiquetas de la reserva, en el borde inferior derecho de la tarjeta
	PartAsideTag           = widget.Part("tag")
	PartAsideTagOk         = widget.Part("tag-ok")
	PartAsideTagWarn       = widget.Part("tag-warn")
	PartAsideTagDanger     = widget.Part("tag-danger")
	PartAsideTagDone       = widget.Part("tag-done")
	PartAsideChange        = widget.Part("change")
	PartAsideHistBar       = widget.Part("hist-bar")
	PartAsideHistList      = widget.Part("hist-list")
	PartAsideHistRow       = widget.Part("hist-row")
	PartAsideHistTop       = widget.Part("hist-top")
	PartAsideHistFoot      = widget.Part("hist-foot")
	PartAsideHistCTA       = widget.Part("hist-cta")
	PartAsideEmpty         = widget.Part("empty")
)

var (
	clsDeskRoot        = NameDeskView.Root()
	clsDeskBody        = NameDeskView.Class(PartDeskBody)
	clsDeskTopBar      = NameDeskView.Class(PartDeskTopBar)
	clsDeskPatientBar  = NameDeskView.Class(PartDeskPatientBar)
	clsDeskPatientChip = NameDeskView.Class(PartDeskPatientChip)
	clsDeskPatientBtn  = NameDeskView.Class(PartDeskPatientBtn)
	clsDeskViewer      = NameDeskView.Class(PartDeskViewer)
	clsDeskActions     = NameDeskView.Class(PartDeskActions)
	clsDeskToggle      = NameDeskView.Class(PartDeskToggle)
	clsDeskSubtle      = NameDeskView.Class(PartDeskSubtle)
	clsDeskOpenForm    = NameDeskView.Class(PartDeskOpenForm)
	clsDeskHistLink    = NameDeskView.Class(PartDeskHistLink)
	clsDeskSearch      = NameDeskView.Class(PartDeskSearch)
	clsDeskChipTop     = NameDeskView.Class(PartDeskChipTop)

	clsAsideRoot          = NameDeskAside.Root()
	clsAsideFilters       = NameDeskAside.Class(PartAsideFilters)
	clsAsideFilterTop     = NameDeskAside.Class(PartAsideFilterTop)
	clsAsideSpecChips     = NameDeskAside.Class(PartAsideSpecChips)
	clsAsideSpecChip      = NameDeskAside.Class(PartAsideSpecChip)
	clsAsideCoopGrid      = NameDeskAside.Class(PartAsideCoopGrid)
	clsAsideAgenda        = NameDeskAside.Class(PartAsideAgenda)
	clsAsideCalendar      = NameDeskAside.Class(PartAsideCalendar)
	clsAsideSlotsCol      = NameDeskAside.Class(PartAsideSlotsCol)
	clsAsideSlotsHead     = NameDeskAside.Class(PartAsideSlotsHead)
	clsAsideSlotsList     = NameDeskAside.Class(PartAsideSlotsList)
	clsAsideSlotRow       = NameDeskAside.Class(PartAsideSlotRow)
	clsAsideSlotHit       = NameDeskAside.Class(PartAsideSlotHit)
	clsAsideSlotCard      = NameDeskAside.Class(PartAsideSlotCard)
	clsAsideSlotNoteIcon  = NameDeskAside.Class(PartAsideSlotNoteIcon)
	clsAsideSlotNoteText  = NameDeskAside.Class(PartAsideSlotNoteText)
	clsAsideSlotNote      = NameDeskAside.Class(PartAsideSlotNote)
	clsAsideSlotMain      = NameDeskAside.Class(PartAsideSlotMain)
	clsAsideSlotNoteInput = NameDeskAside.Class(PartAsideSlotNoteInput)
	clsAsideSlotFree      = NameDeskAside.Class(PartAsideSlotFree)
	clsAsideSlotTime      = NameDeskAside.Class(PartAsideSlotTime)
	clsAsideSlotBody      = NameDeskAside.Class(PartAsideSlotBody)
	clsAsideSlotName      = NameDeskAside.Class(PartAsideSlotName)
	clsAsideSlotMeta      = NameDeskAside.Class(PartAsideSlotMeta)
	clsAsideSlotEdge      = NameDeskAside.Class(PartAsideSlotEdge)
	clsAsideSlotTags      = NameDeskAside.Class(PartAsideSlotTags)
	clsAsideTag           = NameDeskAside.Class(PartAsideTag)
	clsAsideTagOk         = NameDeskAside.Class(PartAsideTagOk)
	clsAsideTagWarn       = NameDeskAside.Class(PartAsideTagWarn)
	clsAsideTagDanger     = NameDeskAside.Class(PartAsideTagDanger)
	clsAsideTagDone       = NameDeskAside.Class(PartAsideTagDone)
	clsAsideChange        = NameDeskAside.Class(PartAsideChange)
	clsAsideHistBar       = NameDeskAside.Class(PartAsideHistBar)
	clsAsideHistList      = NameDeskAside.Class(PartAsideHistList)
	clsAsideHistRow       = NameDeskAside.Class(PartAsideHistRow)
	clsAsideHistTop       = NameDeskAside.Class(PartAsideHistTop)
	clsAsideHistFoot      = NameDeskAside.Class(PartAsideHistFoot)
	clsAsideHistCTA       = NameDeskAside.Class(PartAsideHistCTA)
	clsAsideEmpty         = NameDeskAside.Class(PartAsideEmpty)
)

const (
	textDeskHistory         lang.Text = "History"
	textDeskAll             lang.Text = "All"
	textDeskClearFilters    lang.Text = "Clear filters"
	TextAllServices         lang.Text = "All services…"
	TextAllStaff            lang.Text = "All professionals…"
	textDeskNewPatient      lang.Text = "+ New"
	textDeskEditPatient     lang.Text = "Edit"
	textDeskPatient         lang.Text = "Patient"
	textDeskCalled          lang.Text = "Called by phone"
	textDeskArrived         lang.Text = "Arrived"
	textDeskComing          lang.Text = "Coming"
	textDeskNoAnswer        lang.Text = "No answer"
	textDeskNotComing       lang.Text = "Not coming"
	textDeskNotConfirmed    lang.Text = "Not confirmed"
	textDeskNotArrived      lang.Text = "Not arrived"
	textDeskChanges         lang.Text = "Changes of this reservation"
	textDeskAutomatic       lang.Text = "Automatic"
	textByPhone             lang.Text = "by phone"
	textByWhatsApp          lang.Text = "by WhatsApp"
	textByEmail             lang.Text = "by email"
	textDeskSave            lang.Text = "Save reservation"
	textDeskSaveChanges     lang.Text = "Save changes"
	textDeskSaved           lang.Text = "Reservation saved"
	textUndoChanged         lang.Text = "Condition changed"
	textUndoRemoved         lang.Text = "Reservation removed"
	textDeskNotePlaceholder lang.Text = "Add a note"
	textDeskNoteAdd         lang.Text = "Add a note"
	textDeskNoteEdit        lang.Text = "Edit note"
	textDeskCashier         lang.Text = "Cashier"
	textDeskCashierHelp     lang.Text = "Sends the payment notice to the Cashier module automatically on save. Disabled if Cashier is not enabled or already paid."
	textDeskPrint           lang.Text = "Print"
	textDeskEmail           lang.Text = "Email"
	textDeskEmailHelp       lang.Text = "Sends the voucher and preparation instructions to the patient's email on save. Disabled when the patient has no email."
	textDeskOverbookBtn     lang.Text = "+ Overbook"
	textDeskAvailable       lang.Text = "Available"
	textDeskOnlineTag       lang.Text = "Online"
	textDeskPaidTag         lang.Text = "Paid"
	textDeskOverbookedTag   lang.Text = "Overbooking"
	textDeskBookAgain       lang.Text = "Book again →"
	textDeskNoHistory       lang.Text = "Select a patient to view their reservation history"
	textDeskHistoryEmpty    lang.Text = "No reservations found for this patient"
	textDeskNoDaySlots      lang.Text = "No reservations or free slots for this date"
	textDeskHoliday         lang.Text = "Holiday"
	textDeskSelectPatient   lang.Text = "Select a patient and a time slot first"
	textDeskPatientFound    lang.Text = "Patient found"
	textDeskClinicAllDay    lang.Text = "All clinic reservations"
)

// DeskView es la pantalla única de recepción (v3):
//   - Tarjeta izquierda (PrimaryCard): buscador compacto de paciente (+ OpenForm), visor PDF en vivo del comprobante
//     (resumen único, sin duplicación), observación interna ⓘ, condición y barra de 1 clic (Guardar · Caja · Imprimir · Correo).
//   - Tarjeta derecha (SecondaryCard): agenda directa sin pestañas (el historial del paciente es un enlace que abre un diálogo), 3 filtros cooperativos arriba
//     y Calendario | Lista de horas lado a lado abajo.
type DeskView struct {
	undo    pendingChange   // cambio de estado esperando su plazo de «Deshacer»
	undoBar undobar.UndoBar // la barra «… · Deshacer» del framework; el plazo y el envío los lleva ella
	Element

	caller   router.Caller
	zone     time.Zone
	ids      model.IDGenerator
	steps    Steps
	notices  events.Subscriber
	notifier view.Notifier
	aside    *DeskAside

	// Estado de catálogos y filtros cooperativos
	offers        []ab.BookableService
	specialty     string
	serviceID     string
	staffID       string
	selectedDay   string
	slots         []ab.BookableSlot
	dayRes        []ab.DeskReservation
	patientHist   []ab.PatientReservation
	histFilterOff bool

	// Reserva activa (nueva si editingID == "", existente si editingID != "")
	editingID     string
	editingPaid   bool
	editingOrigin string
	slotUTC       time.Unix
	overbook      bool
	patientID     string
	patientName   string
	patientDoc    string
	patientPhone  string
	patientDetail string // lo que el paso dice junto al nombre (la edad); detailFor es el paciente al que corresponde
	detailFor     string
	patientEmail  string

	// Señales reactivas
	histPopover *anchorpopover.AnchorPopover
	condition   *SignalString
	tick        *SignalString // cambia cada minuto: redibuja «En espera · 12 min»
	ticking     bool

	changes      *SignalNodes // las líneas de «Cambios de esta cita»
	changesPanel *modaldialog.ModalDialog
	busy         *SignalBool
	showOpenForm *SignalBool
	histCount    *SignalString
	move         deskMove
	block        deskBlock // horas que recepción se guarda
	slotsHead    *SignalString
	selectedSlot *SignalString
	noteInput    *Element      // el campo de observación abierto, para llevarle el cursor
	noteEditing  *SignalString // id de la reserva cuya observación se está escribiendo ("" = ninguna)

	// Toggles automáticos (Caja / Imprimir / Correo)
	autoCashier *SignalBool
	autoPrint   *SignalBool
	autoEmail   *SignalBool

	// Subárboles dinámicos
	patientSlot  *SignalNodes
	openFormSlot *SignalNodes
	specChips    *SignalNodes
	calSlot      *SignalNodes
	calendar     *calendarslider.CalendarSlider // uno solo: guarda el mes y el día que recepción está mirando
	slotsList    *SignalNodes
	histBar      *SignalNodes
	histList     *SignalNodes

	// Controles cooperativos y visor único (mediaviewer)
	svcPicker *selectsearch.SelectSearch
	proPicker *selectsearch.SelectSearch
	viewer    *mediaviewer.MediaViewer
	voucher   document.Renderer

	holidays []calendarslider.Holiday // los feriados desde hoy hasta calendarMonths, leídos una vez al abrir (D1)

	active  bool
	loadSeq int
}

// DeskAside es la tarjeta derecha (SecondaryCard) del panel único de recepción.
type DeskAside struct {
	Element
	desk *DeskView
}

func (v *DeskView) WidgetName() widget.Name     { return NameDeskView }
func (v *DeskView) WidgetKind() widget.Kind     { return widget.Form }
func (v *DeskView) UseNotifier(n view.Notifier) { v.notifier = n }
func (a *DeskAside) WidgetName() widget.Name    { return NameDeskAside }

// WidgetKind es Form (y no Tabs) porque la tarjeta usa Selected, Open e Invalid a la vez: lo que Tabs no permite.
func (a *DeskAside) WidgetKind() widget.Kind { return widget.Form }

var _ view.UsesNotifier = (*DeskView)(nil)

func (v *DeskView) notifyErr(err error) {
	if v.notifier != nil && err != nil {
		v.notifier.Notify(msgtype.Error, view.ErrorMessage(err), view.Auto())
	}
}

func (v *DeskView) notifyText(t msgtype.Type, key lang.Text) {
	if v.notifier != nil {
		v.notifier.Notify(t, lang.Translate(key).String(), view.Auto())
	}
}

// NewDeskView construye el panel único de recepción (PrimaryCard + SecondaryCard).
func NewDeskView(caller router.Caller, zone time.Zone, ids model.IDGenerator, steps Steps, notices events.Subscriber, voucher document.Renderer) *DeskView {
	v := &DeskView{
		caller:       caller,
		zone:         zone,
		ids:          ids,
		steps:        steps,
		notices:      notices,
		condition:    NewString(ab.StatusBooked),
		tick:         NewString(""),
		busy:         NewBool(false),
		showOpenForm: NewBool(false),
		histCount:    NewString("0"),
		slotsHead:    NewString(""),
		selectedSlot: NewString(""),
		noteEditing:  NewString(""),
		autoCashier:  NewBool(steps.CashierEnabled),
		autoPrint:    NewBool(steps.PrinterEnabled),
		autoEmail:    NewBool(false),
		patientSlot:  NewNodes(),
		openFormSlot: NewNodes(),
		specChips:    NewNodes(),
		calSlot:      NewNodes(),
		slotsList:    NewNodes(),
		histBar:      NewNodes(),
		histList:     NewNodes(),
		viewer:       mediaviewer.New(),
		voucher:      voucher,
	}
	v.initMove()
	v.initBlock()
	v.aside = &DeskAside{desk: v}
	v.svcPicker = &selectsearch.SelectSearch{
		Placeholder: TextAllServices,
		Clearable:   true,
		OnSelect: func(id, _ string) {
			v.serviceID = id
			v.syncCooperativeFilters()
			v.reloadAgenda()
		},
	}
	v.svcPicker.Init(nil)
	v.proPicker = &selectsearch.SelectSearch{
		Placeholder: TextAllStaff,
		Clearable:   true,
		OnSelect: func(id, _ string) {
			v.staffID = id
			v.syncCooperativeFilters()
			v.reloadAgenda()
			if id != "" {
				v.guideFilters()
			}
		},
	}
	v.proPicker.Init(nil)

	if notices != nil {
		if topic := crud.EntityChangedTopic((&ab.PatientReply{}).ModelName()); topic != "" {
			notices.Subscribe(topic, func(events.Event) { // otra recepción llamó a un paciente
				if v.active {
					v.reloadDayReservations()
				}
			})
		}
		if topic := crud.EntityChangedTopic((&ab.WorkCalendarException{}).ModelName()); topic != "" {
			notices.Subscribe(topic, func(events.Event) { // otra recepción bloqueó o liberó una hora
				if v.active {
					v.reloadAgenda()
				}
			})
		}
		if topic := crud.EntityChangedTopic((&ab.Reservation{}).ModelName()); topic != "" {
			notices.Subscribe(topic, func(events.Event) {
				if v.active {
					v.reloadDayReservations()
					if v.patientID != "" {
						v.reloadPatientHistory()
					}
				}
			})
		}
	}
	return v
}

// SecondaryCard devuelve la tarjeta derecha del panel único con reparto 1/3 - 2/3 (view.SplitOneThird):
// el paciente ocupa un tercio y la agenda los dos tercios restantes,
// agenda directa sin pestañas arriba (columna de filtros+calendario | columna de reservas).
func (v *DeskView) SecondaryCard() view.SecondaryCard {
	return view.SecondaryCard{
		List:  v.aside,
		Split: view.SplitOneThird,
	}
}

// Activate carga ofertas de servicios y la agenda de hoy al entrar a la pantalla.
func (v *DeskView) Activate() {
	v.active = true
	if v.selectedDay == "" {
		v.selectedDay = v.zone.Date(time.NowUnix())
	}
	if !v.ticking {
		v.ticking = true
		v.everyMinute()
	}
	v.loadOffers()
	v.rebuildPatientBar()
	v.renderVoucher()
}

// everyMinute hace avanzar los minutos de espera de las filas sin volver a pedir la agenda.
func (v *DeskView) everyMinute() {
	AfterFunc(minuteMillis, func() {
		v.tick.Set(time.FormatCompact(time.NowUnix()))
		v.everyMinute()
	})
}

// Render construye el panel único v3: dos tarjetas separadas visualmente —
// izquierda (paciente + visor único mediaviewer + nota interna/acciones) y derecha (filtros + agenda).
func (v *DeskView) Render() *Element {
	// Reiniciar señales de nodos al remontar (regla Deck).
	v.patientSlot = NewNodes()
	v.openFormSlot = NewNodes()
	v.histBar = NewNodes()
	v.histList = NewNodes()
	v.rebuildPatientBar()
	v.rebuildHistoryView()

	cashTip := &tapinfotip.TapInfotip{Help: textDeskCashierHelp}
	mailTip := &tapinfotip.TapInfotip{Help: textDeskEmailHelp}

	voucherPane := Div().Set(clsDeskBody.AsAttr()).Child(
		Div().Set(clsDeskViewer.AsAttr()).Child(v.viewer.Render()),
		v.buildActionsBar(cashTip, mailTip),
	)

	topBar := Div().Set(clsDeskTopBar.AsAttr()).Child(
		Div().Set(clsDeskPatientBar.AsAttr()).BindChildren(v.patientSlot),
	)

	normalPane := Div().Set(clsDeskBody.AsAttr()).Child(
		topBar,
		voucherPane,
	)

	openFormPane := Div().Set(clsDeskOpenForm.AsAttr()).BindChildren(v.openFormSlot)

	return Div().Set(clsDeskRoot.AsAttr()).Child(
		Show(DeriveBool(func() bool { return !v.showOpenForm.Get() }), func() *Element { return normalPane }),
		Show(v.showOpenForm, func() *Element { return openFormPane }),
	)
}

func (v *DeskView) buildActionsBar(cashTip, mailTip *tapinfotip.TapInfotip) *Element {
	cashDisabled := DeriveBool(func() bool { return !v.steps.CashierEnabled || v.editingPaid })
	cashToggle := Label().Set(clsDeskToggle.AsAttr()).
		BindState(widget.Selected, v.autoCashier).
		BindState(widget.Disabled, cashDisabled).
		Child(
			Input("checkbox").BindAttrBool("checked", v.autoCashier).BindAttrBool("disabled", cashDisabled).
				OnChange(func(e Event) { v.autoCashier.Set(e.TargetChecked()) }),
			Span().Text(lang.Translate(textDeskCashier).String()),
			cashTip.Button(),
		)

	printDisabled := DeriveBool(func() bool { return !v.steps.PrinterEnabled })
	printToggle := Label().Set(clsDeskToggle.AsAttr()).
		BindState(widget.Selected, v.autoPrint).
		BindState(widget.Disabled, printDisabled).
		Child(
			Input("checkbox").BindAttrBool("checked", v.autoPrint).BindAttrBool("disabled", printDisabled).
				OnChange(func(e Event) { v.autoPrint.Set(e.TargetChecked()) }),
			Span().Text(lang.Translate(textDeskPrint).String()),
		)

	emailDisabled := DeriveBool(func() bool { return !v.steps.EmailEnabled || v.patientEmail == "" })
	emailToggle := Label().Set(clsDeskToggle.AsAttr()).
		BindState(widget.Selected, v.autoEmail).
		BindState(widget.Disabled, emailDisabled).
		Child(
			Input("checkbox").BindAttrBool("checked", v.autoEmail).BindAttrBool("disabled", emailDisabled).
				OnChange(func(e Event) { v.autoEmail.Set(e.TargetChecked()) }),
			Span().Text(lang.Translate(textDeskEmail).String()),
			mailTip.Button(),
		)

	overbookBtn := Show(DeriveBool(func() bool { return v.editingID != "" && v.slotUTC > 0 }), func() *Element {
		return Button().Attr("type", "button").
			Set(clsDeskSubtle.AsAttr()).
			Text(lang.Translate(textDeskOverbookBtn).String()).
			OnClick(func(Event) { v.startOverbookAtCurrentSlot() })
	})

	return Div().Child(
		Div().Set(clsDeskActions.AsAttr()).Child(cashToggle, printToggle, emailToggle, overbookBtn),
		cashTip.Panel(),
		mailTip.Panel(),
	)
}

// Render de la tarjeta derecha: sin pestañas arriba; flujo ergonómico derecha → izquierda:
// columna izquierda (centro, junto al paciente/Guardar) = reservas y horas del día;
// columna derecha (junto al menú de platformd) = filtros en 1 columna + calendario.
func (a *DeskAside) Render() *Element {
	v := a.desk
	v.specChips = NewNodes()
	v.calSlot = NewNodes()
	v.slotsList = NewNodes()
	v.changes = NewNodes()
	v.changesPanel = &modaldialog.ModalDialog{Title: textDeskChanges, Content: Div().BindChildren(v.changes)}
	v.changesPanel.Init(nil)

	filters := Div().Set(clsAsideFilters.AsAttr()).Child(
		Div().Set(clsAsideFilterTop.AsAttr()).Child(
			Div().Set(clsAsideSpecChips.AsAttr()).BindChildren(v.specChips),
		),
		Div().Set(clsAsideCoopGrid.AsAttr()).Child(
			v.proPicker.Render(),
			v.svcPicker.Render(),
		),
	)

	v.rebuildSpecialtyChips()
	v.rebuildCalendar(v.dayOccupation())
	v.rebuildDayView()

	v.syncFooter()

	return Div().Set(clsAsideRoot.AsAttr()).
		BindStateFunc(widget.Open, func() bool { return v.move.mode.On().Get() || v.blocking() }).
		Child(
			Div().Set(clsAsideAgenda.AsAttr()).Child(
				Div().Set(clsAsideSlotsCol.AsAttr()).Child(
					Show(DeriveBool(func() bool { return v.slotsHead.Get() != "" }), func() *Element {
						return Div().Set(clsAsideSlotsHead.AsAttr()).BindText(v.slotsHead)
					}),
					Show(v.move.picking, func() *Element { return v.move.picker.Render() }),
					Show(v.move.header, func() *Element {
						return listselect.HeaderWithLead(&v.move.mode, v.shownIDs, NameDeskAside, v.infoButton())
					}),
					Show(v.block.mode.On(), func() *Element {
						return listselect.Header(&v.block.mode, v.freeSlotKeys, NameDeskAside)
					}),
					Div().Set(clsAsideSlotsList.AsAttr()).BindChildren(v.slotsList),
					v.undoBar.Render(),
					Show(v.move.footerOn, v.footer),
					Show(v.block.mode.On(), v.blockBar),
				),
				Div().Set(clsAsideCalendar.AsAttr()).Child(
					filters,
					Div().BindChildren(v.calSlot),
				),
			),
			v.changesPanel.Render(),
		)
}

func (v *DeskView) rebuildPatientBar() {
	// Si el PatientStep soporta sincronización (SelectSearch con Clearable), se mantiene montado
	// siempre: un clic sobre el paciente ya elegido abre el buscador en 1 paso sin resetear,
	// y solo el botón × limpia la selección.
	// El paso que ofrece «+ Añadir» al buscar un RUT sin ficha abre el alta oficial; entonces sobra el botón aparte.
	creatable := false
	if pc, ok := v.steps.Patient.(PatientStepCreatable); ok && v.steps.OpenForm != nil {
		pc.SetOnCreate(v.openNewPatientForm)
		creatable = true
	}
	if ps, ok := v.steps.Patient.(PatientStepSync); ok {
		bar := Div().Set(clsDeskPatientBar.AsAttr()).Child(
			Div().Set(clsDeskSearch.AsAttr()).Child(v.steps.Patient.Render(func(id, name string) {
				v.setPatientFromPicker(id, name)
			})),
		)
		if v.steps.OpenForm != nil && !creatable {
			bar.Child(v.newPatientButton())
		}
		bar.Child(v.historyLink())
		v.patientSlot.Set([]*Element{bar})
		if v.patientID != "" {
			ps.Select(v.patientID)
		}
		return
	}
	var nodes []*Element
	if v.patientID != "" {
		// Cabecera: nombre y edad; el RUT y el teléfono ya están en el comprobante, debajo (RECEPTION_DESK D6).
		v.loadPatientDetail()
		title := input.FormatName(v.patientName)
		meta := v.patientDetail
		clearPatient := func() {
			v.patientID, v.patientName, v.patientDoc, v.patientPhone, v.patientEmail = "", "", "", "", ""
			v.patientDetail, v.detailFor = "", ""
			v.patientHist = nil
			v.histCount.Set("0")
			v.autoEmail.Set(false)
			if v.steps.Patient != nil {
				v.steps.Patient.Reset()
			}
			v.clearSelection()
			v.rebuildPatientBar()
			v.rebuildHistoryView()
			v.renderVoucher()
		}
		chip := Div().Set(clsDeskPatientChip.AsAttr()).
			Attr("role", "button").
			Attr("tabindex", "0").
			OnClick(func(Event) { clearPatient() }).
			Child(
				Div().Set(clsDeskChipTop.AsAttr()).Child(
					Div().Set(clsAsideSlotBody.AsAttr()).Child(
						Strong().Text(title),
						Span().Set(clsAsideSlotMeta.AsAttr()).Text(meta),
					),
					v.editPatientButton(),
					Button().Attr("type", "button").Set(clsDeskSubtle.AsAttr()).Text("×").OnClick(func(e Event) {
						e.StopPropagation()
						clearPatient()
					}),
				),
				// «Historial (N)» va solo en su fila: su panel mide lo que esa fila (anchorpopover) y así usa el ancho de la tarjeta.
				v.historyLink(),
			)
		bar := Div().Set(clsDeskPatientBar.AsAttr()).Child(chip)
		if v.steps.OpenForm != nil && !creatable {
			bar.Child(v.newPatientButton())
		}
		nodes = append(nodes, bar)
	} else {
		bar := Div().Set(clsDeskPatientBar.AsAttr())
		if v.steps.Patient != nil {
			bar.Child(Div().Set(clsDeskSearch.AsAttr()).Child(v.steps.Patient.Render(func(id, name string) {
				v.setPatient(id, name, "", "", "")
				v.bookIfReady(true)
			})))
		}
		if v.steps.OpenForm != nil && !creatable {
			bar.Child(v.newPatientButton())
		}
		nodes = append(nodes, bar)
	}
	v.patientSlot.Set(nodes)
}

// historyLink arma el enlace «Historial (N)» con su popover. Va en su propia fila al pie de la tarjeta del paciente: el
// panel se abre sobre el enlace (lo cubre y crece desde él) y mide lo mismo que esa fila. Se arma de nuevo cada vez que se
// reconstruye la tarjeta y solo se muestra si hay reservas. Un clic dentro nunca llega a la tarjeta, que borra la búsqueda al pulsarla en cualquier punto.
func (v *DeskView) historyLink() *Element {
	trigger := Button().Attr("type", "button").Set(clsDeskHistLink.AsAttr()).
		Child(
			Span().Text(lang.Translate(textDeskHistory).String()),
			Span().BindText(DeriveString(func() string { return " (" + v.histCount.Get() + ")" })),
		)
	pop := &anchorpopover.AnchorPopover{
		Title:       textDeskHistory,
		Trigger:     trigger,
		OverTrigger: true,
		Content: Div().Child(
			Div().Set(clsAsideHistBar.AsAttr()).BindChildren(v.histBar),
			Div().Set(clsAsideHistList.AsAttr()).BindChildren(v.histList),
		),
	}
	pop.Init(nil)
	v.histPopover = pop
	host := Div().OnClick(func(e Event) { e.StopPropagation() }).Child(pop.Render())
	return Show(DeriveBool(func() bool { return v.histCount.Get() != "0" }), func() *Element { return host })
}

// editPatientButton es «Editar» de la cabecera, arriba junto a la «×»: abre la ficha oficial del paciente elegido. Sin OpenRecord no aparece.
// Un clic aquí nunca llega a la cabecera, que al tocarla quita al paciente.
func (v *DeskView) editPatientButton() *Element {
	if v.steps.OpenRecord == nil {
		return Span()
	}
	return Button().Attr("type", "button").Set(clsDeskHistLink.AsAttr()).
		Text(lang.Translate(textDeskEditPatient).String()).
		OnClick(func(e Event) {
			e.StopPropagation()
			v.openEditPatientForm()
		})
}

// openEditPatientForm muestra en la columna izquierda la ficha oficial del paciente elegido, la misma de «Pacientes»;
// cada campo se guarda al escribirlo y «Listo» vuelve al comprobante con el nombre y la edad al día.
func (v *DeskView) openEditPatientForm() {
	id := v.patientID
	if v.steps.OpenRecord == nil || id == "" {
		return
	}
	comp := v.steps.OpenRecord(patientModule, id, func(res view.RecordResult) {
		v.showOpenForm.Set(false)
		v.openFormSlot.Set(nil)
		if v.patientID != id {
			return
		}
		if res.Label != "" {
			v.patientName = res.Label
		}
		v.detailFor = "" // la fecha de nacimiento pudo cambiar
		v.rebuildPatientBar()
		v.renderVoucher()
	}, func() {
		v.showOpenForm.Set(false)
		v.openFormSlot.Set(nil)
	})
	if comp == nil {
		return
	}
	v.openFormSlot.Set([]*Element{Div().Child(comp)})
	v.showOpenForm.Set(true)
}

// loadPatientDetail pide al paso la edad del paciente elegido, una vez por paciente, y redibuja la cabecera al llegar.
func (v *DeskView) loadPatientDetail() {
	pd, ok := v.steps.Patient.(PatientStepDetail)
	if !ok || v.patientID == "" || v.detailFor == v.patientID {
		return
	}
	id := v.patientID
	v.detailFor, v.patientDetail = id, ""
	pd.Detail(id, func(detail string) {
		if v.patientID != id || detail == v.patientDetail {
			return
		}
		v.patientDetail = detail
		v.rebuildPatientBar()
	})
}

func (v *DeskView) newPatientButton() *Element {
	return Button().Attr("type", "button").
		Set(clsDeskPatientBtn.AsAttr()).
		Text(lang.Translate(textDeskNewPatient).String()).
		OnClick(func(Event) { v.openNewPatientForm(patientModule, nil) })
}

// openNewPatientForm muestra en la columna izquierda el formulario oficial de alta del módulo de pacientes, con start
// ya escrito; tiene su propio «Cancelar» y su «Listo», que deja elegido al paciente creado.
func (v *DeskView) openNewPatientForm(module string, start []fmt.KeyValue) {
	if v.steps.OpenForm == nil {
		return
	}
	comp := v.steps.OpenForm(module, start, func(res view.RecordResult) {
		v.showOpenForm.Set(false)
		v.openFormSlot.Set(nil)
		v.setPatient(res.ID, res.Label, "", "", "")
		v.bookIfReady(false)
	}, func() {
		v.showOpenForm.Set(false)
		v.openFormSlot.Set(nil)
	})
	if comp == nil {
		return
	}
	v.openFormSlot.Set([]*Element{Div().Child(comp)})
	v.showOpenForm.Set(true)
}

func (v *DeskView) setPatientFromPicker(id, name string) {
	v.patientID = id
	v.patientName = name
	if id == "" {
		v.patientDoc = ""
		v.patientPhone = ""
		v.patientEmail = ""
	}
	v.autoEmail.Set(v.steps.EmailEnabled && v.patientEmail != "")
	v.syncFooter() // ✔ se enciende cuando ya hay paciente
	v.reloadPatientHistory()
	v.renderVoucher()
	if id != "" {
		v.bookIfReady(true)
	}
}

// bookIfReady reserva de inmediato la hora elegida cuando el paciente recién buscado (o registrado) completa lo que
// faltaba: la recepcionista ya filtró, ya ofreció la hora y solo faltaba el RUT, así que no hay un paso «confirmar»
// de por medio. Solo en una reserva nueva: abrir una existente o mover reservas nunca reserva sola.
func (v *DeskView) bookIfReady(found bool) {
	if v.editingID != "" || v.slotUTC == 0 || v.patientID == "" || v.busy.Get() || v.move.mode.On().Get() {
		return
	}
	if _, ok := v.currentOffer(); !ok {
		return
	}
	if found {
		v.notifyText(msgtype.Success, textDeskPatientFound)
	}
	v.save()
}

func (v *DeskView) setPatient(id, name, doc, phone, email string) {
	v.patientID = id
	v.patientName = name
	if doc != "" {
		v.patientDoc = doc
	}
	if phone != "" {
		v.patientPhone = phone
	}
	if email != "" {
		v.patientEmail = email
	}
	v.autoEmail.Set(v.steps.EmailEnabled && v.patientEmail != "")
	v.syncFooter()
	if ps, ok := v.steps.Patient.(PatientStepSync); ok {
		ps.Select(id)
	} else {
		v.rebuildPatientBar()
	}
	v.reloadPatientHistory()
	v.renderVoucher()
}

func (v *DeskView) loadOffers() {
	v.loadHolidays()
	list := ab.BookableServiceList{}
	readFiltered(v.caller, &ab.BookableService{}, &ab.BookableService{}, &list, func(err error) {
		if err != nil {
			v.notifyErr(err)
			return
		}
		v.offers = make([]ab.BookableService, 0, len(list))
		for _, it := range list {
			v.offers = append(v.offers, *it)
		}
		v.syncCooperativeFilters()
		v.reloadAgenda()
	})
}

// loadHolidays lee una vez los feriados desde hoy hasta calendarMonths para pintarlos en rojo en el calendario.
func (v *DeskView) loadHolidays() {
	from := v.agendaFrom()
	filter := &ab.ClosureOption{From: int64(from), To: int64(from) + calendarMonths*31*secondsPerDay}
	list := ab.ClosureOptionList{}
	readFiltered(v.caller, &ab.ClosureOption{}, filter, &list, func(err error) {
		if err != nil {
			v.notifyErr(err)
			return
		}
		holidays, _ := splitClosures(list)
		name := lang.Translate(textDeskHoliday).String()
		v.holidays = make([]calendarslider.Holiday, 0, len(holidays))
		for _, d := range holidays {
			v.holidays = append(v.holidays, calendarslider.Holiday{Date: d, Name: name}) // el nombre es el título al pasar el cursor
		}
		v.rebuildCalendar(v.dayOccupation()) // las horas pueden haber llegado antes: se repinta con lo que hay
	})
}

// agendaFrom es la medianoche UTC del día de hoy en la zona del establecimiento: el inicio del calendario.
func (v *DeskView) agendaFrom() time.Unix {
	from, err := time.ParseDateUTC(v.zone.Date(time.NowUnix()))
	if err != nil {
		return time.MidnightUTC(time.NowUnix())
	}
	return from
}

func (v *DeskView) clearFilters() {
	v.specialty, v.serviceID, v.staffID = "", "", ""
	v.svcPicker.Select("")
	v.proPicker.Select("")
	v.syncCooperativeFilters()
	v.reloadAgenda()
}

// syncCooperativeFilters actualiza en ambos sentidos Especialidad, Servicio y Profesional,
// y autocompleta cuando queda una sola opción disponible (D6).
func (v *DeskView) syncCooperativeFilters() {
	// Si el servicio o profesional actual ya no existe en las ofertas filtradas, limpiar silenciosamente.
	svcOpts := v.serviceOptions()
	if v.serviceID != "" && !hasOptionID(svcOpts, v.serviceID) {
		v.serviceID = ""
	}
	proOpts := v.staffOptions()
	if v.staffID != "" && !hasOptionID(proOpts, v.staffID) {
		v.staffID = ""
	}
	// Autocompletado cooperativo: al elegir servicio con 1 solo profesional (o viceversa).
	if v.serviceID != "" && v.staffID == "" && len(proOpts) == 1 {
		v.staffID = proOpts[0].ID
	}
	if v.staffID != "" && v.serviceID == "" && len(svcOpts) == 1 {
		v.serviceID = svcOpts[0].ID
	}
	v.svcPicker.SetOptions(svcOpts)
	v.svcPicker.Select(v.serviceID)
	v.proPicker.SetOptions(proOpts)
	v.proPicker.Select(v.staffID)
	v.rebuildSpecialtyChips()
	v.rebuildHistoryView()
}

// guideFilters lleva al usuario por el orden área → profesional → servicio sin clics de más: con varios profesionales
// abre su lista; con uno solo lo deja elegido; y con el profesional elegido abre la lista de servicios (si hay uno solo,
// syncCooperativeFilters ya lo eligió). Quien llama no lo invoca al quitar un filtro.
func (v *DeskView) guideFilters() {
	if v.staffID == "" {
		opts := v.staffOptions()
		if len(opts) > 1 {
			v.proPicker.Open()
			return
		}
		if len(opts) == 1 {
			v.staffID = opts[0].ID
			v.syncCooperativeFilters()
			v.reloadAgenda()
		}
	}
	if v.staffID != "" && v.serviceID == "" {
		v.svcPicker.Open()
	}
}

func (v *DeskView) serviceOptions() []selectsearch.SsOption {
	var out []selectsearch.SsOption
	for _, o := range v.offers {
		if v.specialty != "" && o.Specialty != v.specialty {
			continue
		}
		if v.staffID != "" && o.StaffId != v.staffID {
			continue
		}
		if hasOptionID(out, o.ServiceId) {
			continue
		}
		// Nombre arriba, duración debajo y precio como insignia a la derecha: tres datos, tres lugares.
		out = append(out, selectsearch.SsOption{
			ID:          o.ServiceId,
			Label:       o.ServiceName,
			Sublabel:    fmt.Convert(o.DurationMin).String() + " min",
			Description: priceLabel(o.Price, o.Currency),
		})
	}
	return out
}

func (v *DeskView) staffOptions() []selectsearch.SsOption {
	var out []selectsearch.SsOption
	for _, o := range v.offers {
		if v.specialty != "" && o.Specialty != v.specialty {
			continue
		}
		if v.serviceID != "" && o.ServiceId != v.serviceID {
			continue
		}
		if hasOptionID(out, o.StaffId) {
			continue
		}
		out = append(out, selectsearch.SsOption{
			ID:    o.StaffId,
			Label: input.FormatName(o.StaffName),
		})
	}
	return out
}

func hasOptionID(opts []selectsearch.SsOption, id string) bool {
	for _, o := range opts {
		if o.ID == id {
			return true
		}
	}
	return false
}

func (v *DeskView) rebuildSpecialtyChips() {
	var specs []string
	for _, o := range v.offers {
		if o.Specialty == "" {
			continue
		}
		found := false
		for _, s := range specs {
			if s == o.Specialty {
				found = true
				break
			}
		}
		if !found {
			specs = append(specs, o.Specialty)
		}
	}
	nodes := make([]*Element, 0, len(specs)+1)
	allBtn := Button().Attr("type", "button").Set(clsAsideSpecChip.AsAttr()).
		BindStateFunc(widget.Selected, func() bool { return v.specialty == "" }).
		Text(lang.Translate(textDeskAll).String()).
		OnClick(func(Event) { v.clearFilters() })
	nodes = append(nodes, allBtn)
	for _, sp := range specs {
		s := sp
		label := s
		if v.specialty == s {
			label = s + " ×"
		}
		btn := Button().Attr("type", "button").Set(clsAsideSpecChip.AsAttr()).
			BindStateFunc(widget.Selected, func() bool { return v.specialty == s }).
			Text(label).
			OnClick(func(Event) {
				if v.specialty == s {
					v.specialty = ""
				} else {
					v.specialty = s
				}
				v.syncCooperativeFilters()
				v.reloadAgenda()
				if v.specialty != "" {
					v.guideFilters()
				}
			})
		nodes = append(nodes, btn)
	}
	v.specChips.Set(nodes)
}

func (v *DeskView) currentOffer() (ab.BookableService, bool) {
	for _, o := range v.offers {
		if v.serviceID != "" && o.ServiceId != v.serviceID {
			continue
		}
		if v.staffID != "" && o.StaffId != v.staffID {
			continue
		}
		if v.specialty != "" && o.Specialty != v.specialty {
			continue
		}
		if v.serviceID != "" && v.staffID != "" {
			return o, true
		}
	}
	return ab.BookableService{}, false
}

func (v *DeskView) reloadAgenda() {
	v.loadSeq++
	seq := v.loadSeq
	v.slots = nil
	v.reloadDayReservations()
	v.reloadBlocked()

	// Con servicio y profesional, las horas de esa prestación; con solo el profesional, las de todos sus servicios (D4).
	serviceID, staffID := "", v.staffID
	if offer, ok := v.currentOffer(); ok {
		serviceID, staffID = offer.ServiceId, offer.StaffId
	}
	if staffID == "" {
		v.rebuildCalendar(nil)
		return
	}
	from := v.agendaFrom()
	filter := &ab.BookableSlot{
		ServiceId:    serviceID,
		StaffId:      staffID,
		From:         int64(from),
		To:           int64(from) + calendarMonths*31*secondsPerDay,
		IncludeTaken: true, // sobrecupos y horas tomadas siempre visibles (D4)
	}
	list := ab.BookableSlotList{}
	readFiltered(v.caller, &ab.BookableSlot{}, filter, &list, func(err error) {
		if seq != v.loadSeq {
			return
		}
		if err != nil {
			v.notifyErr(err)
			return
		}
		v.slots = make([]ab.BookableSlot, 0, len(list))
		for _, it := range list {
			v.slots = append(v.slots, *it)
		}
		v.rebuildCalendar(v.dayOccupation())
		v.rebuildDayView()
	})
}

func (v *DeskView) reloadDayReservations() {
	if v.move.stage == moveIdle && !v.move.single { // al mover una sola, la carga con sus filtros no suelta la marca
		v.move.mode.Clear() // las marcas eran de otro día o de otro filtro
	}
	filter := &ab.DeskReservation{
		Date:      v.selectedDay,
		Specialty: v.specialty,
		ServiceId: v.serviceID,
		StaffId:   v.staffID,
	}
	list := ab.DeskReservationList{}
	readFiltered(v.caller, &ab.DeskReservation{}, filter, &list, func(err error) {
		if err != nil {
			v.notifyErr(err)
			return
		}
		v.dayRes = make([]ab.DeskReservation, 0, len(list))
		for _, it := range list {
			v.dayRes = append(v.dayRes, *it)
		}
		v.rebuildDayView()
	})
}

// rebuildCalendar vuelve a dibujar el calendario con la ocupación occ, en el mismo mes y con el mismo día marcado: llegan
// horas nuevas mientras se usa (al elegir profesional, al reservar otra persona).
func (v *DeskView) rebuildCalendar(occ []calendarslider.OccupationDay) {
	if v.calendar == nil {
		v.calendar = calendarslider.New(v.zone, calendarslider.Options{
			NumMonths:  calendarMonths,
			AlwaysOpen: true,
			OnSelect: func(day string) {
				if v.move.kind.Get() == crudfooter.ModeEdit { // elegir el día de destino del traslado, no ver otro día
					v.proposeMoveTo(day)
					return
				}
				v.selectedDay = day
				v.block.mode.Clear() // las marcas eran horas del día anterior
				v.reloadDayReservations()
				v.reloadBlocked()
				v.rebuildDayView()
			},
		})
	}
	v.calendar.Holidays, v.calendar.Occupation = v.holidays, occ
	v.calendar.Init(nil) // pone al día «hoy»: la pantalla puede quedar abierta de un día para otro
	v.calSlot.Set([]*Element{v.calendar.Render()})
}

func (v *DeskView) dayOccupation() []calendarslider.OccupationDay {
	type dayLoad struct {
		day         string
		free, taken int
	}
	var loads []*dayLoad
	days := dayIndex{zone: v.zone}
	find := func(day string) *dayLoad {
		if n := len(loads); n > 0 && loads[n-1].day == day { // las horas llegan en orden: casi siempre es el último día
			return loads[n-1]
		}
		for _, l := range loads {
			if l.day == day {
				return l
			}
		}
		l := &dayLoad{day: day}
		loads = append(loads, l)
		return l
	}
	for _, sl := range v.slots {
		l := find(days.of(sl.StartUtc))
		if sl.Taken {
			l.taken++
		} else {
			l.free++
		}
	}
	out := make([]calendarslider.OccupationDay, 0, len(loads))
	for _, l := range loads {
		out = append(out, calendarslider.OccupationDay{Date: l.day, Percent: l.taken * 100 / (l.taken + l.free)})
	}
	return out
}

func (v *DeskView) rebuildDayView() {
	if v.move.stage == moveReview { // la propuesta ocupa la columna hasta confirmar o cancelar
		v.rebuildReview()
		return
	}
	v.syncFooter()
	// El título del día no se repite aquí: el calendario y los filtros ya dicen el día, el profesional y el servicio.
	v.slotsHead.Set("")
	offer, hasOffer := v.currentOffer()

	// Línea de tiempo cronológica estricta: fusiona reservas tomadas y horas libres por timestamp ascendente
	// para que al guardar una hora nunca salte de posición en el listado.
	type timelineRow struct {
		ts int64
		el *Element
	}
	var entries []timelineRow
	for _, r := range v.dayRes {
		res := r
		if v.undo.has(res.Id) {
			// se ve el cambio al instante; se guarda al pasar el plazo de «Deshacer»
			if v.undo.status != "" {
				res.Status = v.undo.status
			}
			if v.undo.reply != "" {
				res.LastReply = v.undo.reply
			}
		}
		if removedWithoutNote(res) || res.Status == ab.StatusRescheduled {
			// una reserva quitada sin motivo, o la original de una que se movió (la nueva está en su día y hora), no
			// deja rastro en la agenda del día; queda en la base para auditoría
			continue
		}
		entries = append(entries, timelineRow{ts: res.ReservationTime, el: v.buildBookedSlotRow(res)})
	}
	if hasOffer {
		for _, slot := range v.dayFreeSlots() {
			entries = append(entries, timelineRow{ts: int64(slot.StartUtc), el: v.buildFreeSlotRow(slot, offer)})
		}
	}
	for _, x := range v.block.rows {
		if start, err := v.zone.At(v.selectedDay, int(x.StartTime)); err == nil {
			entries = append(entries, timelineRow{ts: int64(start), el: v.buildBlockedRow(x, start)})
		}
	}
	for i := 1; i < len(entries); i++ {
		cur := entries[i]
		j := i - 1
		for j >= 0 && entries[j].ts > cur.ts {
			entries[j+1] = entries[j]
			j--
		}
		entries[j+1] = cur
	}
	rows := make([]*Element, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, e.el)
	}
	if len(rows) == 0 {
		rows = []*Element{P().Set(clsAsideEmpty.AsAttr()).Text(lang.Translate(textDeskNoDaySlots).String())}
	}
	v.slotsList.Set(rows)
}

// minuteMillis es cada cuánto se redibujan los minutos de espera.
const minuteMillis = 60000

func statusTagClass(status string) widget.Class {
	switch status {
	case ab.StatusWaiting:
		return clsAsideTagWarn
	case ab.StatusNoShow, ab.StatusCancelled:
		return clsAsideTagDanger
	case ab.StatusCompleted:
		return clsAsideTagDone
	default:
		return clsAsideTag
	}
}

// isLaterDay dice si la reserva es de un día que todavía no llega: ahí importa si el paciente viene, no dónde está.
func (v *DeskView) isLaterDay(r ab.DeskReservation) bool {
	return v.zone.Date(time.Unix(r.ReservationTime)) > v.zone.Date(time.NowUnix())
}

// rowStatus es la única palabra de la fila: la de la pregunta que importa ese día.
func (v *DeskView) rowStatus(r ab.DeskReservation) (widget.Class, lang.Text) {
	if r.Status != ab.StatusBooked {
		return statusTagClass(r.Status), statusText(r.Status)
	}
	if !v.isLaterDay(r) {
		return clsAsideTag, textDeskNotArrived
	}
	switch r.LastReply {
	case ab.ReplyComing:
		return clsAsideTagOk, textDeskComing
	case ab.ReplyNoAnswer:
		return clsAsideTagWarn, textDeskNoAnswer
	}
	return clsAsideTag, textDeskNotConfirmed
}

// statusTag es el estado de la fila: al tocarlo se abren los cambios de la cita (quién y a qué hora).
func (v *DeskView) statusTag(r ab.DeskReservation) *Element {
	class, label := v.rowStatus(r)
	word := lang.Translate(label).String()
	trigger := Button().Attr("type", "button").Set(class.AsAttr())
	if r.Status == ab.StatusWaiting && r.StatusSince > 0 {
		since := time.Unix(r.StatusSince)
		trigger.BindText(DeriveString(func() string {
			v.tick.Get()
			return word + " · " + time.ElapsedText(since) + " ▾"
		}))
	} else {
		trigger.Text(word + " ▾")
	}
	trigger.Attr("aria-haspopup", "dialog").OnClick(func(Event) { v.openChanges(r.Id) })
	// Tocar el estado no abre la reserva.
	return Div().OnClick(func(e Event) { e.StopPropagation() }).Child(trigger)
}

// openChanges abre el panel con los cambios de una cita. Es uno solo, fuera de la lista: la etiqueta vive en el borde de
// la fila, donde un panel colgado de ella queda angosto y tapado por la fila de abajo.
func (v *DeskView) openChanges(id string) {
	v.changes.Set(nil)
	v.loadChanges(id, v.changes)
	v.changesPanel.Open()
}

func (v *DeskView) loadChanges(id string, into *SignalNodes) {
	list := ab.ReservationHistoryList{}
	readFiltered(v.caller, &ab.ReservationHistory{}, &ab.ReservationHistory{ReservationId: id}, &list, func(err error) {
		if err != nil {
			v.notifyErr(err)
			return
		}
		nodes := make([]*Element, 0, len(list))
		for _, c := range list {
			nodes = append(nodes, v.changeRow(*c))
		}
		into.Set(nodes)
	})
}

func (v *DeskView) changeRow(c ab.ReservationHistory) *Element {
	at := c.ChangedAt.Unix()
	what := lang.Translate(historyText(c)).String()
	switch c.Channel {
	case ab.ByPhone:
		what += " · " + lang.Translate(textByPhone).String()
	case ab.ByWhatsApp:
		what += " · " + lang.Translate(textByWhatsApp).String()
	case ab.ByEmail:
		what += " · " + lang.Translate(textByEmail).String()
	}
	who := input.FormatName(c.ByName)
	if c.Automatic {
		who = lang.Translate(textDeskAutomatic).String()
	}
	return Div().Set(clsAsideChange.AsAttr()).Key(c.Id).Child(
		Span().Set(clsAsideSlotMeta.AsAttr()).Text(v.zone.DayText(at)+" "+formatClock(v.zone.Clock(at), v.steps.Use12HourClock)),
		Strong().Text(what),
		Span().Set(clsAsideSlotMeta.AsAttr()).Text(who),
	)
}

// historyText es lo que pasó en una línea de los cambios: una respuesta del paciente o el estado en que quedó.
func historyText(c ab.ReservationHistory) lang.Text {
	switch c.Reply {
	case ab.ReplyComing:
		return textDeskComing
	case ab.ReplyNoAnswer:
		return textDeskNoAnswer
	case ab.ReplyNotComing:
		return textDeskNotComing
	}
	if c.Status == ab.StatusWaiting {
		return textDeskArrived
	}
	return statusText(c.Status)
}

func (v *DeskView) buildBookedSlotRow(r ab.DeskReservation) *Element {
	tags := Div().Set(clsAsideSlotEdge.AsAttr())
	if r.Origin == ab.OriginOnline {
		tags.Child(Span().Set(clsAsideTag.AsAttr()).Text(lang.Translate(textDeskOnlineTag).String()))
	}
	if r.Paid {
		tags.Child(Span().Set(clsAsideTagOk.AsAttr()).Text(lang.Translate(textDeskPaidTag).String()))
	}
	if r.Overbooked {
		tags.Child(Span().Set(clsAsideTagWarn.AsAttr()).Text(lang.Translate(textDeskOverbookedTag).String()))
	}
	tags.Child(v.statusTag(r))

	// Sin RUT: está en el comprobante y en la cabecera del paciente.
	meta := r.ServiceName
	if v.staffID == "" && r.StaffName != "" {
		if meta != "" {
			meta += " · "
		}
		meta += input.FormatName(r.StaffName)
	}

	selKey := "res:" + r.Id
	movable := movableStatus(r.Status)
	// Abrir la reserva (o marcarla, si el modo «varias» está activo): lo mismo toque el nombre o la observación.
	blocking := v.blocking() // marcando horas libres para bloquear: una reserva no se abre ni se marca
	open := func() {
		if blocking {
			return
		}
		if !v.move.mode.On().Get() {
			v.selectExistingReservation(r)
		} else if movable && v.move.stage == moveIdle && !v.move.single {
			v.move.mode.Toggle(r.Id)
		}
	}
	// La fila es un contenedor: la zona que abre la reserva y el ⋮ son vecinos (un botón dentro de un botón no existe).
	hit := Button().Attr("type", "button").Set(clsAsideSlotHit.AsAttr()).
		Attr("title", input.FormatName(r.PatientName)).
		Child(
			Div().Set(clsAsideSlotBody.AsAttr()).Child(
				Span().Set(clsAsideSlotName.AsAttr()).Text(input.FormatName(r.PatientName)),
				Span().Set(clsAsideSlotMeta.AsAttr()).Text(meta),
			),
		)
	selecting := DeriveBool(func() bool { return !v.move.mode.On().Get() && !v.blocking() })
	// En el modo «varias» la casilla ocupa el lugar del ⋮: el menú se oculta mientras se marca.
	main := Div().Set(clsAsideSlotMain.AsAttr()).Child(hit)
	// La hora va sola, centrada en la altura de la tarjeta; el texto y la observación empiezan en la misma columna.
	timeCol := Strong().Set(clsAsideSlotTime.AsAttr()).Text(formatClock(r.TimeLabel, v.steps.Use12HourClock))
	// El ⋮ y su menú no abren la reserva: se detiene el clic antes de que suba a la fila.
	menu := Div().OnClick(func(e Event) { e.StopPropagation() }).
		Child(Show(selecting, func() *Element { return v.reservationMenu(r).Render() }))

	// 3.ª línea, de alto fijo: el icono de observación (líneas de texto) y, si la hay, su texto. No responde al clic (no
	// interrumpe el de la fila); la observación se agrega o edita desde el ⋮.
	editing := DeriveBool(func() bool { return v.noteEditing.Get() == r.Id })
	notEditing := DeriveBool(func() bool { return v.noteEditing.Get() != r.Id })
	noteRow := Div().Child(
		Show(editing, func() *Element { return v.noteField(r) }),
		Show(notEditing, func() *Element {
			return Div().Set(clsAsideSlotNote.AsAttr()).Child(
				note.Ref.Render(string(clsAsideSlotNoteIcon)),
				Span().Set(clsAsideSlotNoteText.AsAttr()).Text(noteText(r.Notes)),
			)
		}),
	)
	// Un clic en cualquier parte de la tarjeta (menos el ⋮) abre la reserva, o la marca en el modo «varias».
	row := Div().Set(clsAsideSlotRow.AsAttr()).OnClick(func(Event) { open() }).
		Key("res:"+r.Id+":"+r.Status+":"+r.LastReply+":"+fmt.Convert(r.ReplyCount).String()+":"+r.Notes+":"+fmt.Convert(v.move.single).String()+":"+fmt.Convert(blocking).String()). // al mover una sola o bloquear horas, las demás se dibujan sin casilla
		Child(timeCol, Div().Set(clsAsideSlotCard.AsAttr()).Child(main, noteRow), menu, tags)
	// Sin casilla: no se puede pasar a otro día (o se está moviendo otra sola); en el modo se ve atenuada para que se
	// entienda por qué.
	if blocking || !movable || (v.move.single && !v.move.mode.IsChecked(r.Id)) {
		row.BindStateFunc(widget.Selected, func() bool { return v.selectedSlot.Get() == selKey })
		return row.BindStateFunc(widget.Receded, func() bool { return v.move.mode.On().Get() || v.blocking() })
	}
	// La casilla del modo «cambiar de día»: la misma pieza (listselect) que usa la lista de servicios.
	check := listselect.RowOf(&v.move.mode, r.Id, NameDeskAside)
	// Elegida (abierta) o marcada en el modo: un solo enlace al estado, dos enlaces al mismo estado se pisan.
	return row.Child(check.Check).BindStateFunc(widget.Selected, func() bool { return check.Edit.Get() || v.selectedSlot.Get() == selKey })
}

// noteField es el campo de la observación en la fila elegida: se guarda al salir de él, sin ✔ ni confirmación.
func (v *DeskView) noteField(r ab.DeskReservation) *Element {
	text := NewString(r.Notes)
	saved := fmt.Convert(r.Notes).TrimSpace().String()
	save := func() {
		n := fmt.Convert(text.Get()).TrimSpace().String()
		if n == saved {
			return
		}
		saved = n
		v.saveNote(r.Id, n)
	}
	f := Input("text").Set(clsAsideSlotNoteInput.AsAttr()).
		Attr("name", "slot-note").
		Attr("placeholder", lang.Translate(textDeskNotePlaceholder).String()).
		Bind(text).
		OnClick(func(e Event) { e.StopPropagation() }). // escribir no reabre la reserva
		OnBlur(func(Event) { save(); v.noteEditing.Set("") }).
		OnKeyDown(func(e KeyEvent) {
			if e.Key() == KeyEnter {
				save()
				v.noteEditing.Set("")
			}
		})
	v.noteInput = f
	return f
}

// noteLabel es el texto del ítem del ⋮ y del icono: agregar si no hay observación, editar si ya hay.
func (v *DeskView) noteLabel(r ab.DeskReservation) lang.Text {
	if fmt.Convert(r.Notes).TrimSpace().String() == "" {
		return textDeskNoteAdd
	}
	return textDeskNoteEdit
}

// editNote abre el campo de la observación de esa reserva, solo cuando el usuario lo pide (no al tocar la fila).
func (v *DeskView) editNote(r ab.DeskReservation) {
	v.noteEditing.Set(r.Id) // dibuja el campo (Show) en este mismo momento
	v.focusNote()
}

// focusNote pone el cursor en el campo de la observación. El ⋮ ejecuta su opción después de cerrarse (rowmenu), así
// el navegador ya no devuelve el foco al ⋮ tras esto. No sirve Autofocus(): solo enfoca si nada más tiene el foco, y el
// botón recién pulsado lo tiene.
func (v *DeskView) focusNote() {
	if v.noteInput == nil {
		return
	}
	if ref, ok := v.noteInput.Ref(); ok {
		ref.Focus()
	}
}

// saveNote guarda solo la observación de una reserva.
func (v *DeskView) saveNote(id, notes string) {
	rec := &ab.Reservation{Id: id, Notes: notes}
	v.caller.Call(operation(rec, model.Update),
		&crud.UpdateArgs{IDs: []string{id}, Fields: []string{ab.Reservation_.Notes}, Record: rec},
		nil, func(err error) {
			if err != nil {
				v.notifyErr(err)
			}
			v.reloadAgenda()
		})
}

// noteText es el texto de la 3.ª línea (solo existe si hay observación; sin ella queda el icono solo).
func noteText(notes string) string {
	return fmt.Convert(notes).TrimSpace().String()
}

// reservationMenu es el ⋮ de la fila: la condición a un clic, lo propio del módulo y la base del framework.
func (v *DeskView) reservationMenu(r ab.DeskReservation) *rowmenu.RowMenu {
	m := &rowmenu.RowMenu{
		Items: []rowmenu.Item{{Label: v.noteLabel(r), Pick: func() { v.editNote(r) }}},
	}
	if movableStatus(r.Status) {
		m.Items = append(m.Items, rowmenu.Item{Label: textMoveOne, Pick: func() { v.startMoveOne(r.Id) }})
	}
	// Solo se ofrece lo que la máquina de estados permite: una reserva ya atendida o anulada no se elimina.
	if _, err := ab.Transition(r.Status, ab.EventCancel); err == nil {
		m.Delete = func() { v.cancelOne(r.Id) }
	}
	m.Choice = v.rowChoice(r)
	if movableStatus(r.Status) {
		m.Select = func() { v.startMode(crudfooter.ModeEdit, []string{r.Id}) }
	}
	return m
}

// rowChoice es lo que se marca en 2 clics según el día: antes, lo que contestó al llamarlo; el mismo día, que llegó.
// Atendiendo y Atendida no se ofrecen: los pone la ficha del profesional.
func (v *DeskView) rowChoice(r ab.DeskReservation) *rowmenu.Choice {
	later := v.isLaterDay(r)
	switch {
	case later && (r.Status == ab.StatusBooked || r.Status == ab.StatusConflicted):
		return &rowmenu.Choice{
			Title: textDeskCalled,
			Options: []rowmenu.ChoiceOption{
				{Key: ab.ReplyComing, Label: textDeskComing},
				{Key: ab.ReplyNoAnswer, Label: textDeskNoAnswer},
				{Key: ab.ReplyNotComing, Label: textDeskNotComing},
			},
			Current: func() string { return r.LastReply },
			Pick:    func(key string) { v.replyOf(r.Id, key) },
		}
	case !later && (r.Status == ab.StatusBooked || r.Status == ab.StatusNoShow):
		return &rowmenu.Choice{
			Title:   textDeskPatient,
			Options: []rowmenu.ChoiceOption{{Key: ab.StatusWaiting, Label: textDeskArrived}},
			Current: func() string { return r.Status },
			Pick:    func(key string) { v.setStatusOf(r.Id, key) },
		}
	}
	return nil
}

func statusText(status string) lang.Text {
	switch status {
	case ab.StatusBooked:
		return textResStatusBooked
	case ab.StatusWaiting:
		return textResStatusWaiting
	case ab.StatusInCare:
		return textResStatusInCare
	case ab.StatusCompleted:
		return textResStatusCompleted
	case ab.StatusNoShow:
		return textResStatusNoShow
	case ab.StatusCancelled:
		return textResStatusCancelled
	case ab.StatusConflicted:
		return textResStatusConflict
	case ab.StatusRescheduled:
		return textResStatusMoved
	case ab.StatusExpired:
		return textResStatusExpired
	}
	return lang.Text(status) // un estado nuevo sin texto aún: se ve su código, nunca un vacío
}

// removedWithoutNote: una reserva anulada sin observación no se dibuja; con observación queda atenuada con su motivo.
func removedWithoutNote(r ab.DeskReservation) bool {
	return r.Status == ab.StatusCancelled && fmt.Convert(r.Notes).TrimSpace().String() == ""
}

// pendingChange es el único cambio de estado esperando su plazo de «Deshacer» (undobar): se ve al instante y solo se
// envía al vencer, porque la máquina de estados no devuelve una reserva anulada o atendida a su estado anterior.
type pendingChange struct {
	ids    []string
	status string // el estado que se verá
	reply  string // con respuesta se guarda un patient_reply y el estado lo decide el servidor
}

func (c pendingChange) has(id string) bool {
	for _, x := range c.ids {
		if x == id {
			return true
		}
	}
	return false
}

// setStatusOf cambia la condición de una reserva con un clic: se ve ya, se guarda sola, y «Deshacer» la devuelve.
func (v *DeskView) setStatusOf(id, status string) {
	v.queueChange(pendingChange{ids: []string{id}, status: status}, textUndoChanged)
}

// replyOf anota lo que contestó el paciente al llamarlo; «No viene» anula la hora, con «Deshacer» unos segundos.
func (v *DeskView) replyOf(id, reply string) {
	c := pendingChange{ids: []string{id}, reply: reply}
	if reply == ab.ReplyNotComing {
		c.status = ab.StatusCancelled
	}
	v.queueChange(c, textUndoChanged)
}

// cancelOne quita una reserva desde su ⋮, sin diálogo: «Deshacer» la devuelve durante unos segundos.
func (v *DeskView) cancelOne(id string) {
	v.queueChange(pendingChange{ids: []string{id}, status: ab.StatusCancelled}, textUndoRemoved)
}

// queueChange muestra el cambio y abre el plazo de «Deshacer». Un segundo cambio antes de que venza guarda el primero.
func (v *DeskView) queueChange(c pendingChange, said lang.Text) {
	v.undoBar.Queue(said, func() { v.sendChange(c) }, func() { v.undo = pendingChange{}; v.rebuildDayView() })
	v.undo = c
	v.rebuildDayView()
}

// sendChange guarda un cambio cuyo plazo venció (o al que siguió otro).
func (v *DeskView) sendChange(c pendingChange) {
	if v.undo.has(c.ids[0]) {
		v.undo = pendingChange{}
	}
	if c.reply != "" {
		createOne(v.caller, &ab.PatientReply{Id: v.ids.NewID(), ReservationId: c.ids[0], Channel: ab.ByPhone, Reply: c.reply},
			&ab.PatientReply{}, func(err error) {
				if err != nil {
					v.notifyErr(err)
				}
				v.reloadAgenda()
			})
		return
	}
	rec := &ab.Reservation{Status: c.status}
	v.caller.Call(operation(rec, model.Update),
		&crud.UpdateArgs{IDs: c.ids, Fields: []string{ab.Reservation_.Status}, Record: rec},
		nil, func(err error) {
			if err != nil {
				v.notifyErr(err)
			}
			v.reloadAgenda() // con el error, la lista vuelve a mostrar lo que el servidor tiene
		})
}

// buildFreeSlotRow es una hora libre: tocarla empieza una reserva; su ⋮ la bloquea, sola o con otras.
func (v *DeskView) buildFreeSlotRow(sl ab.BookableSlot, offer ab.BookableService) *Element {
	clock := v.zone.Clock(sl.StartUtc)
	meta := offer.ServiceName + " · " + fmt.Convert(offer.DurationMin).String() + " min"
	selKey := freeSlotKey(sl)
	blocking := v.blocking()
	idle := DeriveBool(func() bool { return !v.move.mode.On().Get() && !v.blocking() })
	// Como en una reserva: la zona que se toca y el ⋮ son vecinos, y el clic del ⋮ no llega a la fila.
	row := Div().Set(clsAsideSlotFree.AsAttr()).
		Key(selKey+":"+fmt.Convert(blocking).String()).
		OnClick(func(Event) {
			if v.move.single { // moviendo una reserva: una hora libre del día visto es su destino
				v.moveOneTo(int64(sl.StartUtc))
				return
			}
			if blocking {
				v.block.mode.Toggle(selKey)
				return
			}
			v.selectFreeSlot(sl)
		}).
		Child(
			Strong().Set(clsAsideSlotTime.AsAttr()).Text(formatClock(clock, v.steps.Use12HourClock)),
			Button().Attr("type", "button").Set(clsAsideSlotHit.AsAttr()).Child(
				Div().Set(clsAsideSlotBody.AsAttr()).Child(
					Span().Set(clsAsideSlotName.AsAttr()).Text(lang.Translate(textDeskAvailable).String()),
					Span().Set(clsAsideSlotMeta.AsAttr()).Text(meta),
				),
			),
			Div().OnClick(func(e Event) { e.StopPropagation() }).
				Child(Show(idle, func() *Element { return v.freeSlotMenu(sl).Render() })),
		)
	if !blocking {
		return row.BindStateFunc(widget.Selected, func() bool { return v.selectedSlot.Get() == selKey })
	}
	check := listselect.RowOf(&v.block.mode, selKey, NameDeskAside)
	return row.Child(check.Check).BindState(widget.Selected, check.Edit)
}

func (v *DeskView) selectFreeSlot(sl ab.BookableSlot) {
	if v.move.mode.On().Get() { // en el modo «cambiar de día» una hora libre no abre una reserva nueva
		return
	}
	v.editingID = ""
	v.editingPaid = false
	v.editingOrigin = ab.OriginCounter
	v.slotUTC = sl.StartUtc
	v.overbook = false
	v.selectedSlot.Set(freeSlotKey(sl))
	v.condition.Set(ab.StatusBooked)
	v.autoCashier.Set(v.steps.CashierEnabled)
	v.syncFooter()
	v.renderVoucher()
	if pf, ok := v.steps.Patient.(PatientStepFocusable); ok {
		pf.Focus()
	}
}

func (v *DeskView) selectExistingReservation(r ab.DeskReservation) {
	v.editingID = r.Id
	v.editingPaid = r.Paid
	v.editingOrigin = r.Origin
	v.slotUTC = time.Unix(r.ReservationTime)
	v.overbook = r.Overbooked
	v.selectedSlot.Set("res:" + r.Id)
	v.condition.Set(r.Status)
	v.autoCashier.Set(v.steps.CashierEnabled && !r.Paid)
	v.syncFooter()
	v.setPatient(r.ClientId, r.PatientName, r.PatientDocument, r.PatientPhone, r.PatientEmail)
}

func (v *DeskView) startOverbookAtCurrentSlot() {
	if v.slotUTC == 0 {
		return
	}
	v.editingID = ""
	v.editingPaid = false
	v.editingOrigin = ab.OriginCounter
	v.overbook = true
	v.condition.Set(ab.StatusBooked)
	v.rebuildDayView()
	v.renderVoucher()
}

func (v *DeskView) clearSelection() {
	v.editingID = ""
	v.editingPaid = false
	v.slotUTC = 0
	v.overbook = false
	v.selectedSlot.Set("")
	v.condition.Set(ab.StatusBooked)
	v.rebuildDayView()
	v.renderVoucher()
}

func (v *DeskView) reloadPatientHistory() {
	if v.patientID == "" {
		v.patientHist = nil
		v.histCount.Set("0")
		v.rebuildHistoryView()
		return
	}
	list := ab.PatientReservationList{}
	readFiltered(v.caller, &ab.PatientReservation{}, &ab.PatientReservation{ClientId: v.patientID}, &list, func(err error) {
		if err != nil {
			v.notifyErr(err)
			return
		}
		v.patientHist = make([]ab.PatientReservation, 0, len(list))
		for _, it := range list {
			v.patientHist = append(v.patientHist, *it)
		}
		if len(v.patientHist) > 0 {
			first := v.patientHist[0]
			changed := false
			if v.patientDoc == "" && first.PatientDocument != "" {
				v.patientDoc = first.PatientDocument
				changed = true
			}
			if v.patientPhone == "" && first.PatientPhone != "" {
				v.patientPhone = first.PatientPhone
				changed = true
			}
			if v.patientEmail == "" && first.PatientEmail != "" {
				v.patientEmail = first.PatientEmail
				v.autoEmail.Set(v.steps.EmailEnabled && v.patientEmail != "")
				changed = true
			}
			if changed {
				v.rebuildPatientBar()
				v.renderVoucher()
			}
		}
		v.histCount.Set(fmt.Convert(len(v.patientHist)).String())
		v.rebuildHistoryView()
	})
}

func (v *DeskView) rebuildHistoryView() {
	if v.patientID == "" {
		v.histBar.Set(nil)
		v.histList.Set([]*Element{P().Set(clsAsideEmpty.AsAttr()).Text(lang.Translate(textDeskNoHistory).String())})
		return
	}
	var filtered []ab.PatientReservation
	filtering := !v.histFilterOff && (v.specialty != "" || v.serviceID != "" || v.staffID != "")
	for _, r := range v.patientHist {
		if filtering {
			if v.specialty != "" && r.Specialty != v.specialty {
				continue
			}
			if v.serviceID != "" && r.ServiceId != v.serviceID {
				continue
			}
			if v.staffID != "" && r.StaffId != v.staffID {
				continue
			}
		}
		filtered = append(filtered, r)
	}

	if filtering {
		pillText := v.specialty
		if pillText == "" {
			pillText = lang.Translate(textDeskClearFilters).String()
		}
		v.histBar.Set([]*Element{
			Button().Attr("type", "button").Set(clsAsideSpecChip.AsAttr()).
				BindState(widget.Selected, NewBool(true)).
				Text(pillText + " ×").
				OnClick(func(Event) {
					v.histFilterOff = true
					v.rebuildHistoryView()
				}),
		})
	} else {
		v.histBar.Set(nil)
	}

	if len(filtered) == 0 {
		v.histList.Set([]*Element{P().Set(clsAsideEmpty.AsAttr()).Text(lang.Translate(textDeskHistoryEmpty).String())})
		return
	}
	nodes := make([]*Element, 0, len(filtered))
	for _, r := range filtered {
		item := r
		tags := Div().Set(clsAsideSlotTags.AsAttr())
		if item.Origin == ab.OriginOnline {
			tags.Child(Span().Set(clsAsideTag.AsAttr()).Text(lang.Translate(textDeskOnlineTag).String()))
		}
		tags.Child(Span().Set(statusTagClass(item.Status).AsAttr()).Text(reservationStatusLabel(item.Status)))

		row := Button().Attr("type", "button").
			Set(clsAsideHistRow.AsAttr()).
			Key("hist:"+item.Id).
			Child(
				Div().Set(clsAsideHistTop.AsAttr()).Child(
					Strong().Text(formatDateHuman(item.DateLabel)+" · "+item.TimeLabel),
					tags,
				),
				Span().Set(clsAsideSlotName.AsAttr()).Text(item.ServiceName+" · "+fmt.Convert(item.DurationMin).String()+" min"),
				Span().Set(clsAsideSlotMeta.AsAttr()).Text(input.FormatName(item.StaffName)+" · "+item.Specialty),
				Div().Set(clsAsideHistFoot.AsAttr()).Child(
					Span().Text(item.Notes),
					Span().Set(clsAsideHistCTA.AsAttr()).Text(lang.Translate(textDeskBookAgain).String()),
				),
			).
			OnClick(func(Event) { v.bookAgainFromHistory(item) })
		nodes = append(nodes, row)
	}
	v.histList.Set(nodes)
}

// bookAgainFromHistory aplica los 3 filtros cooperativos desde una visita anterior y vuelve a Agenda (D7).
func (v *DeskView) bookAgainFromHistory(r ab.PatientReservation) {
	v.specialty = r.Specialty
	v.serviceID = r.ServiceId
	v.staffID = r.StaffId
	v.histFilterOff = false
	v.syncCooperativeFilters()
	if v.histPopover != nil {
		v.histPopover.Close()
	}
	v.reloadAgenda()
}

func (v *DeskView) currentVoucherData() VoucherData {
	d := VoucherData{
		PatientName:  v.patientName,
		PatientDoc:   v.patientDoc,
		PatientPhone: v.patientPhone,
		PatientEmail: v.patientEmail,
		DateLabel:    formatDateHuman(v.selectedDay),
		StatusLabel:  reservationStatusLabel(v.condition.Get()),
	}
	if v.slotUTC > 0 {
		d.DateLabel = formatDateHuman(v.zone.Date(v.slotUTC))
		d.TimeLabel = formatClock(v.zone.Clock(v.slotUTC), v.steps.Use12HourClock)
	}
	if offer, ok := v.currentOffer(); ok {
		d.ServiceName = offer.ServiceName
		d.DurationMin = offer.DurationMin
		d.PriceLabel = priceLabel(offer.Price, offer.Currency)
		d.StaffName = offer.StaffName
		d.Specialty = offer.Specialty
	} else if v.editingID != "" {
		for _, r := range v.dayRes {
			if r.Id == v.editingID {
				d.ServiceName = r.ServiceName
				d.DurationMin = r.DurationMin
				d.PriceLabel = priceLabel(r.Price, r.Currency)
				d.StaffName = r.StaffName
				d.Specialty = r.Specialty
				break
			}
		}
	}
	return d
}

func (v *DeskView) renderVoucher() {
	v.voucher.Render(v.currentVoucherData().Document(), func(out document.Rendered, err error) {
		if err != nil {
			v.notifyErr(err)
			return
		}
		switch out.Format {
		case document.FormatHTML:
			v.viewer.Show(mediaviewer.HTML("", out.Bytes))
		case document.FormatPDF:
			v.viewer.Show(mediaviewer.PDF("", out.Bytes))
		}
	})
}

func (v *DeskView) save() {
	if v.editingID != "" {
		v.updateExisting()
		return
	}
	offer, ok := v.currentOffer()
	if !ok || v.patientID == "" || v.slotUTC == 0 {
		v.notifyText(msgtype.Warning, textDeskSelectPatient)
		return
	}
	v.busy.Set(true)
	id := v.ids.NewID()
	// Nace «Reservada» y sin observación: ambas se cambian después desde el ⋮ de su fila (D5).

	var in model.Model
	var out model.Decodable
	if v.overbook {
		saved := &ab.ReservationOverbooking{}
		in = &ab.ReservationOverbooking{
			Id: id, ClientId: v.patientID, EmployeeServiceConfigId: offer.OfferId,
			SlotTimeUtc: v.slotUTC,
		}
		out = saved
	} else {
		saved := &ab.Reservation{}
		in = &ab.Reservation{
			Id: id, ClientId: v.patientID, EmployeeServiceConfigId: offer.OfferId,
			ReservationTime: int64(v.slotUTC), Status: ab.StatusBooked,
		}
		out = saved
	}
	createOne(v.caller, in, out, func(err error) {
		v.busy.Set(false)
		if err != nil {
			if errMatches(err, ab.ErrSlotTaken) {
				v.notifyText(msgtype.Warning, textTimeJustTaken)
				v.reloadAgenda()
				return
			}
			v.notifyErr(err)
			return
		}
		v.afterSaved(id)
	})
}

func (v *DeskView) updateExisting() {
	v.busy.Set(true)
	rec := &ab.Reservation{Id: v.editingID, Status: v.condition.Get()}
	v.caller.Call(operation(rec, model.Update),
		&crud.UpdateArgs{IDs: []string{v.editingID}, Fields: []string{ab.Reservation_.Status}, Record: rec},
		nil, func(err error) {
			v.busy.Set(false)
			if err != nil {
				v.notifyErr(err)
				return
			}
			v.afterSaved("")
		})
}

// afterSaved deja a la vista lo recién guardado. newID es la reserva nueva ("" al actualizar una existente): queda
// abierta en el visor y marcada en el listado, y el paciente sigue cargado con su historial; limpiar es decisión de quien
// atiende (la × o buscar a otro), nunca un efecto de guardar.
func (v *DeskView) afterSaved(newID string) {
	v.notifyText(msgtype.Success, textDeskSaved)
	if v.autoPrint.Get() {
		_ = v.viewer.Print()
	}
	if newID != "" {
		v.editingID = newID
		v.selectedSlot.Set("res:" + newID)
		v.syncFooter()
		v.renderVoucher()
	}
	v.reloadAgenda()
	if v.patientID != "" {
		v.reloadPatientHistory()
	}
}
