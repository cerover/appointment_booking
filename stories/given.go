//go:build !wasm

// Package stories trae las historias de usuario de la reserva de horas (appointment_booking) y los ayudantes de
// agenda/servicios del profesional, hechos por sus propias pantallas. Corre con webtyp.com/apptest.
package stories

import (
	appointmentbooking "github.com/cerover/appointment_booking"
	bookingui "github.com/cerover/appointment_booking/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/drive/calendarslider"
	"webtyp.com/components/drive/rowmenu"
	"webtyp.com/components/drive/selectsearch"
	"webtyp.com/components/drive/targetlist"
	"webtyp.com/components/drive/weekgrid"
	"webtyp.com/components/undobar"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

const crudToggle = "cv-crudtoggle"

var (
	clsFlowAction    = bookingui.NameBookingFlow.Class(bookingui.PartFlowAction)
	clsDeskHistLink  = bookingui.NameDeskView.Class(bookingui.PartDeskHistLink)
	clsAsideSpecChip = bookingui.NameDeskAside.Class(bookingui.PartAsideSpecChip)
	clsAsideSlotFree = bookingui.NameDeskAside.Class(bookingui.PartAsideSlotFree)
	clsAsideSlotRow  = bookingui.NameDeskAside.Class(bookingui.PartAsideSlotRow)
	clsAsideHistRow  = bookingui.NameDeskAside.Class(bookingui.PartAsideHistRow)
	clsDeskPrimary   = bookingui.NameDeskView.Class(bookingui.PartDeskPrimary)
	clsDeskViewer    = bookingui.NameDeskView.Class(bookingui.PartDeskViewer)

	textContinue       = lang.Translate("Continue").String()
	textConfirmBooking = lang.Translate("Confirm booking").String()
	textBookingDone    = lang.Translate("Booking confirmed").String()
	textNewBooking     = lang.Translate("New booking").String()
	textTimeJustTaken  = lang.Translate("That time was just taken").String()
	textDeskSaved      = lang.Translate("Reservation saved").String()
	textDeskHistory    = lang.Translate("History").String()
	textAddNote        = lang.Translate("Add a note").String()
	textEditNote       = lang.Translate("Edit note").String()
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

// EnableServiceForStaff habilita el servicio service para el profesional recién creado
// (índice 1 en el selector; 0 es la administradora inicial) en «Servicios».
func EnableServiceForStaff(admin *apptest.Session, service, durationMin string) {
	admin.OpenScreen(bookingui.PersonalServicesID)
	admin.ChooseOption("service-config-staff", 1)
	admin.FindButton(crudToggle).Click()
	admin.FindButton(crudToggle).ExpectState(widget.Open)
	admin.Check(appointmentbooking.EmployeeServiceConfig_.IsActive)
	admin.FillField(appointmentbooking.EmployeeServiceConfig_.DurationMin, durationMin)
	admin.ChooseOptionWithText(appointmentbooking.EmployeeServiceConfig_.ServiceId, service)
	targetlist.Drive(admin).ExpectRows(1)
	admin.FindButton(crudToggle).Click()
}

// EnableStaffDay activa el día de la semana (0 = domingo, 1 = lunes … 6 = sábado) en el patrón semanal del profesional
// recién creado (índice 1 en «Horario» de Personal) dibujando una franja que cubre casi todo el día.
func EnableStaffDay(admin *apptest.Session, weekday int) {
	admin.OpenScreen(bookingui.ScheduleID)
	admin.ChooseOption("schedule-staff", 1)
	week := weekgrid.Drive(admin)
	week.Draw(weekday, 0.10, 0.90)
	week.ExpectBand(weekday)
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

// PickServiceOnDesk elige el servicio text en el selector de servicios del panel de recepción.
func PickServiceOnDesk(ses *apptest.Session, text string) {
	selectsearch.Drive(ses, bookingui.TextAllServices).Choose(text)
}

// ExpectServiceOnDesk elige el servicio name en recepción y comprueba que el selector de servicio muestra cada texto.
func ExpectServiceOnDesk(ses *apptest.Session, name string, texts ...string) {
	services := selectsearch.Drive(ses, bookingui.TextAllServices)
	services.Choose(name)
	for _, t := range texts {
		services.ExpectChosen(t)
	}
}

// PickCalendarDate elige el día dateYYYYMMDD en el calendario de la agenda derecha.
func PickCalendarDate(ses *apptest.Session, dateYYYYMMDD string) {
	calendarslider.Drive(ses).Pick(dateYYYYMMDD)
}

// ExpectSlotVisible comprueba que la hora hourHHMM aparece como hora libre elegible en la agenda derecha.
func ExpectSlotVisible(ses *apptest.Session, hourHHMM string) {
	ses.Find(clsAsideSlotFree).WithText(hourHHMM).ExpectVisible()
}

// ExpectNoDayButton comprueba que el día dateYYYYMMDD no tiene botón seleccionable en el calendario (p. ej. feriado).
func ExpectNoDayButton(ses *apptest.Session, dateYYYYMMDD string) {
	calendarslider.Drive(ses).ExpectNotPickable(dateYYYYMMDD)
}

// BookSlot reserva una hora en el panel único de recepción para un paciente ya existente y deja recepción sin paciente, lista para el siguiente.
func BookSlot(ses *apptest.Session, specialty, service, professional, dateYYYYMMDD, hourHHMM, patientRut, patientName string, pickPatient func(*apptest.Session, string, string), confirm bool) {
	OpenBookingToSlots(ses, specialty, service, professional)
	PickCalendarDate(ses, dateYYYYMMDD)
	ses.Find(clsAsideSlotFree).WithText(hourHHMM).Click()
	pickPatient(ses, patientRut, patientName)
	Reservation(ses, patientName).ExpectVisible()
	if confirm { // nace «Pendiente»: la condición se cambia solo desde el ⋮ de su fila (RECEPTION_DESK D5)
		rowmenu.Drive(Reservation(ses, patientName)).Choose(textConfirmed)
		ses.Find(undobar.NameUndoBar.Root()).ExpectVisible()
		ses.Find(undobar.NameUndoBar.Root()).ExpectGone() // el cambio se guarda al vencer el plazo de «Deshacer» (6 s)
	}
	ses.Find(bookingui.NameDeskView.Class(bookingui.PartDeskPatientChip)).Click()
}

// Reservation es la fila de la reserva del paciente patient en la agenda del día.
func Reservation(ses *apptest.Session, patient string) *apptest.Element {
	return ses.Find(clsAsideSlotRow).WithText(patient)
}

// AddNote deja la primera observación note en la reserva del paciente patient desde su ⋮.
func AddNote(ses *apptest.Session, patient, note string) {
	noteFromMenu(ses, patient, textAddNote, note)
}

// WriteNote edita la observación note en la reserva del paciente patient desde su ⋮, solo con el teclado: el campo
// tiene que abrirse con el cursor dentro, y Enter la guarda.
func WriteNote(ses *apptest.Session, patient, note string) {
	noteFromMenu(ses, patient, textEditNote, note)
}

func noteFromMenu(ses *apptest.Session, patient, action, note string) {
	rowmenu.Drive(Reservation(ses, patient)).Choose(action)
	ses.FindField("slot-note").ExpectVisible()
	ses.FillField("slot-note", note)
	ses.Keyboard().Press("Enter")
	Reservation(ses, note).ExpectVisible()
}
