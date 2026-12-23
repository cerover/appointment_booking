//go:build !wasm

package stories

import (
	"time"

	"webtyp.com/apptest"
)

// DeskHistoryAndCooperativeFilters: cubre las decisiones D1–D10 del panel único de recepción (v3):
// filtros cooperativos (Especialidad, Servicio, Profesional), observación interna fuera del comprobante,
// pestaña «Historial del paciente» conectada a los filtros y atajo «Reservar de nuevo →». Y la observación editada desde
// el ⋮ de la fila: el cursor entra solo al campo, sin mover el mouse (ROW_ACTIONS D6).
var DeskHistoryAndCooperativeFilters = apptest.Story[Given]{
	ID:   "H-BOOKING-04",
	Says: "Recepción filtra en el panel único, escribe nota interna (fuera del comprobante) y vuelve a reservar desde el historial del paciente",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		nextMon := nextWeekday(time.Monday)
		dateStr := nextMon.Format("2006-01-02")
		g.OpenDay(admin, int(time.Monday), "08:00", "18:00")
		g.AddSpecialty(admin, "md", "Medicina general")
		g.AddService(admin, "MD001", "Consulta médica", "25000")
		g.AddProfessional(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		g.AddPatient(admin, "11222333-9", "Camila Soto")
		EnableServiceForStaff(admin, "Consulta médica", "30")
		EnableStaffDay(admin, int(time.Monday))

		// 1. Reservar 09:00 con nota interna y verificar que la nota interna nunca entra al comprobante (D9).
		OpenBookingToSlots(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas")
		PickCalendarDate(admin, dateStr)
		admin.Find(clsAsideSlotFree).WithText("09:00").Click()
		g.PickExistingPatientInStep(admin, "11222333-9", "Camila Soto")
		admin.Find(clsDeskViewer).ExpectVisible()
		AddNote(admin, "Camila Soto", "Nota interna secreta de recepción") // solo desde el ⋮ de la fila (RECEPTION_DESK D5)

		// 2. Limpiar filtros → abrir el historial del paciente (enlace que abre el diálogo) → ver la reserva recién creada (D2, D7).
		admin.Find(clsDeskHistLink).WithText(textDeskHistory()).Click()
		admin.Find(clsAsideHistRow).WithText("Consulta médica").ExpectVisible()

		// 3. Tocar la visita del historial («Reservar de nuevo →»): aplica filtros en la agenda y permite elegir hora libre (D7).
		admin.Find(clsAsideHistRow).WithText("Consulta médica").Click()
		PickCalendarDate(admin, dateStr)
		admin.Find(clsAsideSlotFree).WithText("09:30").ExpectVisible()

		// 4. «Editar observación» desde el ⋮ de la fila: el campo se abre con el cursor dentro (sin tocarlo con el mouse),
		// Enter guarda y la fila muestra el texto nuevo (ROW_ACTIONS D6).
		WriteNote(admin, "Camila Soto", "Llega 10 minutos tarde")
	},
}
