package ui

import (
	ab "github.com/veltylabs/appointment_booking"
	"webtyp.com/components/anchorpopover"
	"webtyp.com/components/calendarslider"
	"webtyp.com/components/crudfooter"
	"webtyp.com/components/listselect"
	"webtyp.com/components/mediaviewer"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/tapinfotip"
	"webtyp.com/crud"
	"webtyp.com/document"
	. "webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/fmt"
	. "webtyp.com/html"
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
	PartDeskInternal    = widget.Part("internal")
	PartDeskLabelRow    = widget.Part("label-row")
	PartDeskInput       = widget.Part("input")
	PartDeskChips       = widget.Part("chips")
	PartDeskChip        = widget.Part("chip")
	PartDeskActions     = widget.Part("actions")
	PartDeskToggle      = widget.Part("toggle")
	PartDeskPrimary     = widget.Part("primary")
	PartDeskSubtle      = widget.Part("subtle")
	PartDeskOpenForm    = widget.Part("openform")
	PartDeskHistLink    = widget.Part("hist-link")
	PartDeskSearch      = widget.Part("search")
	PartDeskChipTop     = widget.Part("chip-top")

	PartAsideFilters   = widget.Part("filters")
	PartAsideFilterTop = widget.Part("filter-top")
	PartAsideSpecChips = widget.Part("spec-chips")
	PartAsideSpecChip  = widget.Part("spec-chip")
	PartAsideCoopGrid  = widget.Part("coop-grid")
	PartAsideAgenda    = widget.Part("agenda")
	PartAsideCalendar  = widget.Part("calendar")
	PartAsideSlotsCol  = widget.Part("slots-col")
	PartAsideSlotsHead = widget.Part("slots-head")
	PartAsideSlotsList = widget.Part("slots-list")
	PartAsideSlotRow   = widget.Part("slot-row")
	PartAsideSlotFree  = widget.Part("slot-free")
	PartAsideSlotTime  = widget.Part("slot-time")
	PartAsideSlotBody  = widget.Part("slot-body")
	PartAsideSlotName  = widget.Part("slot-name")
	PartAsideSlotMeta  = widget.Part("slot-meta")
	PartAsideSlotTags  = widget.Part("slot-tags")
	PartAsideTag       = widget.Part("tag")
	PartAsideTagOk     = widget.Part("tag-ok")
	PartAsideTagWarn   = widget.Part("tag-warn")
	PartAsideTagDanger = widget.Part("tag-danger")
	PartAsideTagDone   = widget.Part("tag-done")
	PartAsideHistBar   = widget.Part("hist-bar")
	PartAsideHistList  = widget.Part("hist-list")
	PartAsideHistRow   = widget.Part("hist-row")
	PartAsideHistTop   = widget.Part("hist-top")
	PartAsideHistFoot  = widget.Part("hist-foot")
	PartAsideHistCTA   = widget.Part("hist-cta")
	PartAsideEmpty     = widget.Part("empty")
)

var (
	clsDeskRoot        = NameDeskView.Root()
	clsDeskBody        = NameDeskView.Class(PartDeskBody)
	clsDeskTopBar      = NameDeskView.Class(PartDeskTopBar)
	clsDeskPatientBar  = NameDeskView.Class(PartDeskPatientBar)
	clsDeskPatientChip = NameDeskView.Class(PartDeskPatientChip)
	clsDeskPatientBtn  = NameDeskView.Class(PartDeskPatientBtn)
	clsDeskViewer      = NameDeskView.Class(PartDeskViewer)
	clsDeskInternal    = NameDeskView.Class(PartDeskInternal)
	clsDeskLabelRow    = NameDeskView.Class(PartDeskLabelRow)
	clsDeskInput       = NameDeskView.Class(PartDeskInput)
	clsDeskChips       = NameDeskView.Class(PartDeskChips)
	clsDeskChip        = NameDeskView.Class(PartDeskChip)
	clsDeskActions     = NameDeskView.Class(PartDeskActions)
	clsDeskToggle      = NameDeskView.Class(PartDeskToggle)
	clsDeskSubtle      = NameDeskView.Class(PartDeskSubtle)
	clsDeskOpenForm    = NameDeskView.Class(PartDeskOpenForm)
	clsDeskHistLink    = NameDeskView.Class(PartDeskHistLink)
	clsDeskSearch      = NameDeskView.Class(PartDeskSearch)
	clsDeskChipTop     = NameDeskView.Class(PartDeskChipTop)

	clsAsideRoot      = NameDeskAside.Root()
	clsAsideFilters   = NameDeskAside.Class(PartAsideFilters)
	clsAsideFilterTop = NameDeskAside.Class(PartAsideFilterTop)
	clsAsideSpecChips = NameDeskAside.Class(PartAsideSpecChips)
	clsAsideSpecChip  = NameDeskAside.Class(PartAsideSpecChip)
	clsAsideCoopGrid  = NameDeskAside.Class(PartAsideCoopGrid)
	clsAsideAgenda    = NameDeskAside.Class(PartAsideAgenda)
	clsAsideCalendar  = NameDeskAside.Class(PartAsideCalendar)
	clsAsideSlotsCol  = NameDeskAside.Class(PartAsideSlotsCol)
	clsAsideSlotsHead = NameDeskAside.Class(PartAsideSlotsHead)
	clsAsideSlotsList = NameDeskAside.Class(PartAsideSlotsList)
	clsAsideSlotRow   = NameDeskAside.Class(PartAsideSlotRow)
	clsAsideSlotFree  = NameDeskAside.Class(PartAsideSlotFree)
	clsAsideSlotTime  = NameDeskAside.Class(PartAsideSlotTime)
	clsAsideSlotBody  = NameDeskAside.Class(PartAsideSlotBody)
	clsAsideSlotName  = NameDeskAside.Class(PartAsideSlotName)
	clsAsideSlotMeta  = NameDeskAside.Class(PartAsideSlotMeta)
	clsAsideSlotTags  = NameDeskAside.Class(PartAsideSlotTags)
	clsAsideTag       = NameDeskAside.Class(PartAsideTag)
	clsAsideTagOk     = NameDeskAside.Class(PartAsideTagOk)
	clsAsideTagWarn   = NameDeskAside.Class(PartAsideTagWarn)
	clsAsideTagDanger = NameDeskAside.Class(PartAsideTagDanger)
	clsAsideTagDone   = NameDeskAside.Class(PartAsideTagDone)
	clsAsideHistBar   = NameDeskAside.Class(PartAsideHistBar)
	clsAsideHistList  = NameDeskAside.Class(PartAsideHistList)
	clsAsideHistRow   = NameDeskAside.Class(PartAsideHistRow)
	clsAsideHistTop   = NameDeskAside.Class(PartAsideHistTop)
	clsAsideHistFoot  = NameDeskAside.Class(PartAsideHistFoot)
	clsAsideHistCTA   = NameDeskAside.Class(PartAsideHistCTA)
	clsAsideEmpty     = NameDeskAside.Class(PartAsideEmpty)
)

const (
	textDeskHistory       lang.Text = "History"
	textDeskAll           lang.Text = "All"
	textDeskClearFilters  lang.Text = "Clear filters"
	textDeskAllServices   lang.Text = "All services…"
	textDeskAllStaff      lang.Text = "All professionals…"
	textDeskNewPatient    lang.Text = "+ New"
	textDeskInternalNote  lang.Text = "Internal note"
	textDeskInternalHelp  lang.Text = "Only visible to clinic staff. Never printed on the voucher or emailed to the patient."
	textDeskCondition     lang.Text = "Condition"
	textDeskCondPending   lang.Text = "Pending"
	textDeskCondConfirmed lang.Text = "Confirmed at desk"
	textDeskCondCompleted lang.Text = "Attended"
	textDeskSave          lang.Text = "Save reservation"
	textDeskSaveChanges   lang.Text = "Save changes"
	textDeskSaved         lang.Text = "Reservation saved"
	textDeskCashier       lang.Text = "Cashier"
	textDeskCashierHelp   lang.Text = "Sends the payment notice to the Cashier module automatically on save. Disabled if Cashier is not enabled or already paid."
	textDeskPrint         lang.Text = "Print"
	textDeskEmail         lang.Text = "Email"
	textDeskEmailHelp     lang.Text = "Sends the voucher and preparation instructions to the patient's email on save. Disabled when the patient has no email."
	textDeskOverbookBtn   lang.Text = "+ Overbook"
	textDeskAvailable     lang.Text = "Available"
	textDeskOnlineTag     lang.Text = "Online"
	textDeskPaidTag       lang.Text = "Paid"
	textDeskOverbookedTag lang.Text = "Overbooking"
	textDeskBookAgain     lang.Text = "Book again →"
	textDeskNoHistory     lang.Text = "Select a patient to view their reservation history"
	textDeskHistoryEmpty  lang.Text = "No reservations found for this patient"
	textDeskNoDaySlots    lang.Text = "No reservations or free slots for this date"
	textDeskSelectPatient lang.Text = "Select a patient and a time slot first"
	textDeskPatientFound  lang.Text = "Patient found"
	textDeskBackToVoucher lang.Text = "Back"
	textDeskClinicAllDay  lang.Text = "All clinic reservations"
)

// DeskView es la pantalla única de recepción (v3):
//   - Tarjeta izquierda (PrimaryCard): buscador compacto de paciente (+ OpenForm), visor PDF en vivo del comprobante
//     (resumen único, sin duplicación), observación interna ⓘ, condición y barra de 1 clic (Guardar · Caja · Imprimir · Correo).
//   - Tarjeta derecha (SecondaryCard): agenda directa sin pestañas (el historial del paciente es un enlace que abre un diálogo), 3 filtros cooperativos arriba
//     y Calendario | Lista de horas lado a lado abajo.
type DeskView struct {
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
	patientEmail  string

	// Señales reactivas
	histPopover  *anchorpopover.AnchorPopover
	notes        *SignalString
	condition    *SignalString
	busy         *SignalBool
	showOpenForm *SignalBool
	histCount    *SignalString
	move         deskMove
	slotsHead    *SignalString
	selectedSlot *SignalString

	// Toggles automáticos (Caja / Imprimir / Correo)
	autoCashier *SignalBool
	autoPrint   *SignalBool
	autoEmail   *SignalBool

	// Subárboles dinámicos
	patientSlot  *SignalNodes
	openFormSlot *SignalNodes
	specChips    *SignalNodes
	calSlot      *SignalNodes
	slotsList    *SignalNodes
	histBar      *SignalNodes
	histList     *SignalNodes

	// Controles cooperativos y visor único (mediaviewer)
	svcPicker *selectsearch.SelectSearch
	proPicker *selectsearch.SelectSearch
	viewer    *mediaviewer.MediaViewer
	voucher   document.Renderer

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
		notes:        NewString(""),
		condition:    NewString(ab.StatusPending),
		busy:         NewBool(false),
		showOpenForm: NewBool(false),
		histCount:    NewString("0"),
		slotsHead:    NewString(""),
		selectedSlot: NewString(""),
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
	v.aside = &DeskAside{desk: v}
	v.svcPicker = &selectsearch.SelectSearch{
		Placeholder: textDeskAllServices,
		Clearable:   true,
		OnSelect: func(id, _ string) {
			v.serviceID = id
			v.syncCooperativeFilters()
			v.reloadAgenda()
		},
	}
	v.svcPicker.Init(nil)
	v.proPicker = &selectsearch.SelectSearch{
		Placeholder: textDeskAllStaff,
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
	v.loadOffers()
	v.rebuildPatientBar()
	v.renderVoucher()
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

	noteTip := &tapinfotip.TapInfotip{Help: textDeskInternalHelp}
	cashTip := &tapinfotip.TapInfotip{Help: textDeskCashierHelp}
	mailTip := &tapinfotip.TapInfotip{Help: textDeskEmailHelp}

	noteInput := Input("text").Set(clsDeskInput.AsAttr()).Attr("name", "desk-internal-note").Bind(v.notes)
	condTitle := Span().Text(lang.Translate(textDeskCondition).String())

	voucherPane := Div().Set(clsDeskBody.AsAttr()).Child(
		Div().Set(clsDeskViewer.AsAttr()).Child(v.viewer.Render()),
		Div().Set(clsDeskInternal.AsAttr()).Child(
			Div().Child(
				Div().Set(clsDeskLabelRow.AsAttr()).Child(
					Label().For(noteInput).Text(lang.Translate(textDeskInternalNote).String()),
					noteTip.Button(),
				),
				noteTip.Panel(),
				noteInput,
			),
			Div().Child(
				condTitle,
				Div().Set(clsDeskChips.AsAttr()).Attr("role", "radiogroup").Attr("aria-labelledby", condTitle.GetID()).Child(
					v.condChip(ab.StatusPending, textDeskCondPending),
					v.condChip(ab.StatusConfirmed, textDeskCondConfirmed),
					v.condChip(ab.StatusCompleted, textDeskCondCompleted),
				),
			),
		),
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

func (v *DeskView) condChip(status string, label lang.Text) *Element {
	return Button().Attr("type", "button").
		Set(clsDeskChip.AsAttr()).
		BindStateFunc(widget.Selected, func() bool { return v.condition.Get() == status }).
		Text(lang.Translate(label).String()).
		OnClick(func(Event) {
			v.condition.Set(status)
			v.renderVoucher()
		})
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
		BindStateFunc(widget.Open, func() bool { return v.move.mode.On().Get() }).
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
					Div().Set(clsAsideSlotsList.AsAttr()).BindChildren(v.slotsList),
					v.footer(),
				),
				Div().Set(clsAsideCalendar.AsAttr()).Child(
					filters,
					Div().BindChildren(v.calSlot),
				),
			),
		)
}

func (v *DeskView) rebuildPatientBar() {
	// Si el PatientStep soporta sincronización (SelectSearch con Clearable), se mantiene montado
	// siempre: un clic sobre el paciente ya elegido abre el buscador en 1 paso sin resetear,
	// y solo el botón × limpia la selección.
	if ps, ok := v.steps.Patient.(PatientStepSync); ok {
		creatable := false
		if pc, ok := v.steps.Patient.(PatientStepCreatable); ok && v.steps.OpenForm != nil {
			pc.SetOnCreate(func(_ string) { v.openNewPatientForm() })
			creatable = true
		}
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
		meta := ""
		if v.patientPhone != "" {
			meta = v.patientPhone
		}
		if v.patientEmail != "" {
			if meta != "" {
				meta += " · "
			}
			meta += v.patientEmail
		}
		title := input.FormatName(v.patientName)
		if v.patientDoc != "" {
			title = input.FormatRUT(v.patientDoc) + " · " + title
		}
		clearPatient := func() {
			v.patientID, v.patientName, v.patientDoc, v.patientPhone, v.patientEmail = "", "", "", "", ""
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
					Button().Attr("type", "button").Set(clsDeskSubtle.AsAttr()).Text("×").OnClick(func(e Event) {
						e.StopPropagation()
						clearPatient()
					}),
				),
				v.historyLink(),
			)
		bar := Div().Set(clsDeskPatientBar.AsAttr()).Child(chip)
		if v.steps.OpenForm != nil {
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
		if v.steps.OpenForm != nil {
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

func (v *DeskView) newPatientButton() *Element {
	return Button().Attr("type", "button").
		Set(clsDeskPatientBtn.AsAttr()).
		Text(lang.Translate(textDeskNewPatient).String()).
		OnClick(func(Event) { v.openNewPatientForm() })
}

func (v *DeskView) openNewPatientForm() {
	if v.steps.OpenForm == nil {
		return
	}
	comp := v.steps.OpenForm("client_directory", func(res view.RecordResult) {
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
	back := Button().Attr("type", "button").Set(clsDeskSubtle.AsAttr()).
		Text(lang.Translate(textDeskBackToVoucher).String()).
		OnClick(func(Event) {
			v.showOpenForm.Set(false)
			v.openFormSlot.Set(nil)
		})
	v.openFormSlot.Set([]*Element{Div().Child(back, comp)})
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

	offer, ok := v.currentOffer()
	if !ok {
		v.rebuildCalendar(nil)
		return
	}
	from, err := time.ParseDateUTC(v.zone.Date(time.NowUnix()))
	if err != nil {
		from = time.MidnightUTC(time.NowUnix())
	}
	filter := &ab.BookableSlot{
		ServiceId:    offer.ServiceId,
		StaffId:      offer.StaffId,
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
	if v.move.stage == moveIdle {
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

func (v *DeskView) rebuildCalendar(occ []calendarslider.OccupationDay) {
	cal := calendarslider.New(v.zone, calendarslider.Options{
		NumMonths:  calendarMonths,
		Occupation: occ,
		AlwaysOpen: true,
		OnSelect: func(day string) {
			if v.move.kind.Get() == crudfooter.ModeEdit { // elegir el día de destino del traslado, no ver otro día
				v.proposeMoveTo(day)
				return
			}
			v.selectedDay = day
			v.reloadDayReservations()
			v.rebuildDayView()
		},
	})
	cal.Init(nil)
	v.calSlot.Set([]*Element{cal.Render()})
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
		entries = append(entries, timelineRow{ts: res.ReservationTime, el: v.buildBookedSlotRow(res)})
	}
	if hasOffer {
		dayFrom, dayTo, dayErr := v.zone.Day(v.selectedDay)
		for _, sl := range v.slots {
			if sl.Taken || dayErr != nil || sl.StartUtc < dayFrom || sl.StartUtc >= dayTo {
				continue
			}
			slot := sl
			entries = append(entries, timelineRow{ts: int64(slot.StartUtc), el: v.buildFreeSlotRow(slot, offer)})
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

func statusTagClass(status string) widget.Class {
	switch status {
	case ab.StatusConfirmed:
		return clsAsideTagOk
	case ab.StatusPending:
		return clsAsideTagWarn
	case ab.StatusNoShow, ab.StatusCancelled:
		return clsAsideTagDanger
	case ab.StatusCompleted:
		return clsAsideTagDone
	default:
		return clsAsideTag
	}
}

func (v *DeskView) buildBookedSlotRow(r ab.DeskReservation) *Element {
	tags := Div().Set(clsAsideSlotTags.AsAttr())
	if r.Origin == ab.OriginOnline {
		tags.Child(Span().Set(clsAsideTag.AsAttr()).Text(lang.Translate(textDeskOnlineTag).String()))
	}
	if r.Paid {
		tags.Child(Span().Set(clsAsideTagOk.AsAttr()).Text(lang.Translate(textDeskPaidTag).String()))
	}
	if r.Overbooked {
		tags.Child(Span().Set(clsAsideTagWarn.AsAttr()).Text(lang.Translate(textDeskOverbookedTag).String()))
	}
	tags.Child(Span().Set(statusTagClass(r.Status).AsAttr()).Text(reservationStatusLabel(r.Status)))

	meta := input.FormatRUT(r.PatientDocument)
	if r.ServiceName != "" {
		if meta != "" {
			meta += " · "
		}
		meta += r.ServiceName
	}
	if v.staffID == "" && r.StaffName != "" {
		meta += " · " + input.FormatName(r.StaffName)
	}

	selKey := "res:" + r.Id
	row := Button().Attr("type", "button").
		Set(clsAsideSlotRow.AsAttr()).
		Key("res:"+r.Id+":"+r.Status).
		BindStateFunc(widget.Selected, func() bool { return v.selectedSlot.Get() == selKey }).
		Child(
			Strong().Set(clsAsideSlotTime.AsAttr()).Text(formatClock(r.TimeLabel, v.steps.Use12HourClock)),
			Div().Set(clsAsideSlotBody.AsAttr()).Child(
				Span().Set(clsAsideSlotName.AsAttr()).Text(input.FormatName(r.PatientName)),
				Span().Set(clsAsideSlotMeta.AsAttr()).Text(meta),
			),
			tags,
		)
	if !movableStatus(r.Status) { // sin casilla: no se puede pasar a otro día
		return row.OnClick(func(Event) {
			if !v.move.mode.On().Get() {
				v.selectExistingReservation(r)
			}
		})
	}
	// La casilla del modo «cambiar de día»: la misma pieza (listselect) que usa la lista de servicios.
	check := listselect.RowOf(&v.move.mode, r.Id, NameDeskAside)
	return row.Child(check.Check).
		BindState(widget.Selected, check.Edit).
		OnClick(func(Event) {
			if !v.move.mode.On().Get() {
				v.selectExistingReservation(r)
			} else if v.move.stage == moveIdle {
				v.move.mode.Toggle(r.Id)
			}
		})
}

func (v *DeskView) buildFreeSlotRow(sl ab.BookableSlot, offer ab.BookableService) *Element {
	clock := v.zone.Clock(sl.StartUtc)
	meta := offer.ServiceName + " · " + fmt.Convert(offer.DurationMin).String() + " min"
	selKey := "free:" + fmt.Convert(int64(sl.StartUtc)).String()
	return Button().Attr("type", "button").
		Set(clsAsideSlotFree.AsAttr()).
		Key(selKey).
		BindStateFunc(widget.Selected, func() bool { return v.selectedSlot.Get() == selKey }).
		Child(
			Strong().Set(clsAsideSlotTime.AsAttr()).Text(formatClock(clock, v.steps.Use12HourClock)),
			Div().Set(clsAsideSlotBody.AsAttr()).Child(
				Span().Set(clsAsideSlotName.AsAttr()).Text(lang.Translate(textDeskAvailable).String()),
				Span().Set(clsAsideSlotMeta.AsAttr()).Text(meta),
			),
			Span().Set(clsAsideTag.AsAttr()).Text("+"),
		).
		OnClick(func(Event) { v.selectFreeSlot(sl) })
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
	v.selectedSlot.Set("free:" + fmt.Convert(int64(sl.StartUtc)).String())
	v.condition.Set(ab.StatusPending)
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
	v.notes.Set(r.Notes)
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
	v.notes.Set("")
	v.condition.Set(ab.StatusPending)
	v.rebuildDayView()
	v.renderVoucher()
}

func (v *DeskView) clearSelection() {
	v.editingID = ""
	v.editingPaid = false
	v.slotUTC = 0
	v.overbook = false
	v.selectedSlot.Set("")
	v.notes.Set("")
	v.condition.Set(ab.StatusPending)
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
	notes := fmt.Convert(v.notes.Get()).TrimSpace().String()

	var in model.Model
	var out model.Decodable
	if v.overbook {
		saved := &ab.ReservationOverbooking{}
		in = &ab.ReservationOverbooking{
			Id: id, ClientId: v.patientID, EmployeeServiceConfigId: offer.OfferId,
			SlotTimeUtc: v.slotUTC, Notes: notes,
		}
		out = saved
	} else {
		saved := &ab.Reservation{}
		in = &ab.Reservation{
			Id: id, ClientId: v.patientID, EmployeeServiceConfigId: offer.OfferId,
			ReservationTime: int64(v.slotUTC), Status: v.condition.Get(), Notes: notes,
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
