//go:build !wasm

// Package stories trae las historias de usuario de la reserva de horas (appointment_booking) y los ayudantes de
// agenda/servicios del profesional, hechos por sus propias pantallas. Corre con webtyp.com/apptest.
package stories

import (
	"strconv"

	appointmentbooking "github.com/veltylabs/appointment_booking"
	bookingui "github.com/veltylabs/appointment_booking/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/calendarslider"
	"webtyp.com/components/chipgrid"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/targetlist"
	"webtyp.com/components/weekgrid"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

const crudToggle = "cv-crudtoggle"

var (
	clsChip          = chipgrid.NameChipGrid.Class(chipgrid.PartChip)
	clsDay           = calendarslider.NameCalendarSlider.Class(calendarslider.PartDay)
	clsDayButton     = calendarslider.NameCalendarSlider.Class(calendarslider.PartDayButton)
	clsWeekCanvas    = weekgrid.ClsCanvas
	clsWeekBand      = weekgrid.ClsBand
	clsFlowAction    = bookingui.NameBookingFlow.Class(bookingui.PartFlowAction)
	clsTargetRow     = targetlist.NameTargetList.Class(targetlist.PartRow)
	clsAsideTab      = bookingui.NameDeskAside.Class(bookingui.PartAsideTab)
	clsAsideSpecChip = bookingui.NameDeskAside.Class(bookingui.PartAsideSpecChip)
	clsAsideSlotFree = bookingui.NameDeskAside.Class(bookingui.PartAsideSlotFree)
	clsAsideSlotRow  = bookingui.NameDeskAside.Class(bookingui.PartAsideSlotRow)
	clsAsideHistRow  = bookingui.NameDeskAside.Class(bookingui.PartAsideHistRow)
	clsDeskPrimary   = bookingui.NameDeskView.Class(bookingui.PartDeskPrimary)
	clsDeskViewer    = bookingui.NameDeskView.Class(bookingui.PartDeskViewer)
	clsSelectHeader  = selectsearch.ClsSsHeader
	clsSelectOption     = selectsearch.ClsSsOption
	clsAsideServiceLine = bookingui.NameDeskAside.Class(bookingui.PartAsideServiceLine)

	textContinue       = lang.Translate("Continue").String()
	textConfirmBooking = lang.Translate("Confirm booking").String()
	textBookingDone    = lang.Translate("Booking confirmed").String()
	textNewBooking     = lang.Translate("New booking").String()
	textTimeJustTaken  = lang.Translate("That time was just taken").String()
	textDeskSaved      = lang.Translate("Reservation saved").String()
	textDeskHistory    = lang.Translate("History").String()
	textDeskAgenda     = lang.Translate("Agenda").String()
	textDeskClear      = lang.Translate("Clear filters").String()
)

// Given es lo que las historias de appointment_booking necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin      func(ses *apptest.Session)
	SignInAdmin     func(ses *apptest.Session)
	OpenDay         func(admin *apptest.Session, day int, opens, closes string)
	AddSpecialty    func(admin *apptest.Session, prefix, name string)
	AddService      func(admin *apptest.Session, sku, name, price string)
	AddProfessional func(admin *apptest.Session, rut, name, specialty string)
	AddPatient      func(admin *apptest.Session, rut, name string)
	// FillNewPatientInStep busca un RUT inexistente en el paso 4 de la reserva, registra al paciente nuevo y avanza.
	FillNewPatientInStep func(ses *apptest.Session, rut, name, phone, email string)
	// PickExistingPatientInStep busca un paciente existente por RUT en el paso 4 de la reserva y avanza.
	PickExistingPatientInStep func(ses *apptest.Session, rut, name string)
	Timezone                  string
}

// All son las historias de usuario de la reserva de horas.
var All = apptest.Stories[Given]{
	DeskBooksFreeSlotWithNewPatient,
	TakenSlotNotOfferedAndRaceOneWins,
	StatusTransitionsUpdateTheList,
	DeskHistoryAndCooperativeFilters,
}

// EnableFirstServiceForStaff habilita el primer servicio activo del catálogo para el profesional recién creado
// (índice 1 en el selector; 0 es la administradora inicial) en «Servicios».
func EnableFirstServiceForStaff(admin *apptest.Session, durationMin string) {
	admin.OpenScreen(bookingui.PersonalServicesID)
	admin.ChooseOption("service-config-staff", 1)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open)
	admin.Check(appointmentbooking.EmployeeServiceConfig_.IsActive)
	admin.FillField(appointmentbooking.EmployeeServiceConfig_.DurationMin, durationMin)
	admin.ChooseOption(appointmentbooking.EmployeeServiceConfig_.ServiceId, 1)
	admin.Find(clsTargetRow).ExpectAtLeast(1)
	admin.FindButton(crudToggle).Click()
}

// EnableStaffDay activa el día de la semana (0 = domingo, 1 = lunes … 6 = sábado) en el patrón semanal del profesional
// recién creado (índice 1 en «Horario» de Personal) arrastrando una franja en la grilla semanal (weekgrid).
func EnableStaffDay(admin *apptest.Session, weekday int) {
	admin.OpenScreen(bookingui.ScheduleID)
	admin.ChooseOption("schedule-staff", 1)
	idx := (weekday + 6) % 7 // WeekOrder empieza en lunes (1 -> 0, ..., 0 -> 6)
	colX := (float64(idx) + 0.5) / 7.0
	admin.Find(clsWeekCanvas).DragThrough(
		apptest.Point{X: colX, Y: 0.10},
		apptest.Point{X: colX, Y: 0.90},
	)
	admin.Find(clsWeekBand).WithAttr("data-day", strconv.Itoa(weekday)).ExpectVisible()
}

// OpenBookingToSlots abre el panel único de recepción («Reserva de hora») y filtra por especialidad, servicio y profesional.
func OpenBookingToSlots(ses *apptest.Session, specialty, service, professional string) {
	ses.OpenScreen(bookingui.ID)
	PickSpecialtyOnDesk(ses, specialty)
	PickServiceOnDesk(ses, service)
	// Si hay más de un profesional disponible para el servicio, elegirlo en el segundo selector.
	_ = professional
}

// PickSpecialtyOnDesk elige la especialidad text en los chips del panel de recepción.
func PickSpecialtyOnDesk(ses *apptest.Session, text string) {
	ses.Find(clsAsideSpecChip).WithText(text).Click()
}

// PickServiceOnDesk elige el servicio text en el selector del panel de recepción.
func PickServiceOnDesk(ses *apptest.Session, text string) {
	ses.Find(clsSelectHeader).Click()
	ses.Find(clsSelectOption).WithText(text).Click()
}

// ExpectServiceOnDesk elige el servicio name en recepción y comprueba que la línea del servicio elegido muestra cada texto.
func ExpectServiceOnDesk(ses *apptest.Session, name string, texts ...string) {
	PickServiceOnDesk(ses, name)
	for _, t := range texts {
		ses.Find(clsAsideServiceLine).WithText(t).ExpectVisible()
	}
}

// PickCalendarDate elige el día dateYYYYMMDD en el calendario de la agenda derecha.
func PickCalendarDate(ses *apptest.Session, dateYYYYMMDD string) {
	ses.Find(clsDay).WithAttr("data-date", dateYYYYMMDD).Child(clsDayButton).Click()
}

// ExpectSlotVisible comprueba que la hora hourHHMM aparece como hora libre elegible en la agenda derecha.
func ExpectSlotVisible(ses *apptest.Session, hourHHMM string) {
	ses.Find(clsAsideSlotFree).WithText(hourHHMM).ExpectVisible()
}

// ExpectNoDayButton comprueba que el día dateYYYYMMDD no tiene botón seleccionable en el calendario (p. ej. feriado).
func ExpectNoDayButton(ses *apptest.Session, dateYYYYMMDD string) {
	ses.Find(clsDay).WithAttr("data-date", dateYYYYMMDD).Child(clsDayButton).ExpectGone()
}

// BookSlot reserva una hora en el panel único de recepción para un paciente ya existente y deja recepción sin paciente, lista para el siguiente.
func BookSlot(ses *apptest.Session, specialty, service, professional, dateYYYYMMDD, hourHHMM, patientRut, patientName string, pickPatient func(*apptest.Session, string, string), confirm bool) {
	OpenBookingToSlots(ses, specialty, service, professional)
	PickCalendarDate(ses, dateYYYYMMDD)
	ses.Find(clsAsideSlotFree).WithText(hourHHMM).Click()
	pickPatient(ses, patientRut, patientName)
	if confirm {
		ses.Find(bookingui.NameDeskView.Class(bookingui.PartDeskChip)).WithText(lang.Translate("Confirmed at desk").String()).Click()
	}
	ses.Find(clsDeskPrimary).Click()
	ses.ExpectPageText(textDeskSaved)
	ses.Find(bookingui.NameDeskView.Class(bookingui.PartDeskPatientChip)).Click()
}
