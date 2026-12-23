//go:build !wasm

package stories

import (
	"time"

	"webtyp.com/apptest"
)

// TakenSlotNotOfferedAndRaceOneWins: dos sesiones reservan la misma hora a la vez; una gana y la otra recibe el aviso
// de hora tomada y ya no ve esa hora disponible.
var TakenSlotNotOfferedAndRaceOneWins = apptest.Story[Given]{
	ID:   "H-BOOKING-02",
	Says: "Una hora ya tomada no se ofrece (2 sesiones reservando la misma hora: una gana)",
	Run: func(app *apptest.RunningApp, g Given) {
		s1 := app.NewSession()
		g.SetUpAdmin(s1)

		nextMon := nextWeekday(time.Monday)
		dateStr := nextMon.Format("2006-01-02")
		g.OpenDay(s1, int(time.Monday), "08:00", "18:00")
		g.AddSpecialty(s1, "md", "Medicina general")
		g.AddService(s1, "MD001", "Consulta médica", "25000")
		g.AddProfessional(s1, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		g.AddPatient(s1, "11222333-9", "Camila Soto")
		EnableServiceForStaff(s1, "Consulta médica", "30")
		EnableStaffDay(s1, int(time.Monday))

		s2 := app.NewSession()
		g.SignInAdmin(s2)

		// Ambas sesiones eligen la misma hora libre (09:00) antes de elegir paciente.
		OpenBookingToSlots(s1, "Medicina general", "Consulta médica", "Dra. Ana Rojas")
		PickCalendarDate(s1, dateStr)
		s1.Find(clsAsideSlotFree).WithText("09:00").Click()

		OpenBookingToSlots(s2, "Medicina general", "Consulta médica", "Dra. Ana Rojas")
		PickCalendarDate(s2, dateStr)
		s2.Find(clsAsideSlotFree).WithText("09:00").Click()

		// Sesión 1 elige paciente primero: se guarda sola (RECEPTION_DESK D5) y gana.
		g.PickExistingPatientInStep(s1, "11222333-9", "Camila Soto")
		s1.Find(clsAsideSlotRow).WithText("Camila Soto").ExpectVisible()

		// Sesión 2 intenta guardar la misma hora al elegir paciente: recibe el aviso y 09:00 ya no está libre.
		g.PickExistingPatientInStep(s2, "11222333-9", "Camila Soto")
		s2.ExpectPageText(textTimeJustTaken())
		PickCalendarDate(s2, dateStr)
		s2.Find(clsAsideSlotFree).WithText("09:30").ExpectVisible()
		s2.Find(clsAsideSlotFree).WithText("09:00").ExpectGone()
	},
}
