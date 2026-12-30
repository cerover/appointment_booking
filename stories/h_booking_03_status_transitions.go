//go:build !wasm

package stories

import (
	"time"

	bookingui "github.com/cerover/appointment_booking/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/droppanel"
	"webtyp.com/lang"
)

var (
	clsAsideTag   = bookingui.NameDeskAside.Class(bookingui.PartAsideTag)
	clsResRow     = bookingui.NameReservationsView.Class(bookingui.PartResRow)
	clsResStatus  = bookingui.NameReservationsView.Class(bookingui.PartResStatus)
	clsResAction  = bookingui.NameReservationsView.Class(bookingui.PartResAction)
	textArrived   = func() string { return lang.Translate("Arrived").String() }
	textCancel    = func() string { return lang.Translate("Cancel").String() }
	textNoShow    = func() string { return lang.Translate("No show").String() }
	textBooked    = func() string { return lang.Translate("Booked").String() }
	textWaiting   = func() string { return lang.Translate("Waiting").String() }
	textCancelled = func() string { return lang.Translate("Cancelled").String() }
)

// StatusTransitionsUpdateTheList: marcar la llegada, cancelar y «no asistió» cambian el estado visible en «Reservas».
var StatusTransitionsUpdateTheList = apptest.Story[Given]{
	ID:   "H-BOOKING-03",
	Says: "Marcar la llegada, cancelar y «no asistió» cambian el estado que se ve en la lista",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)

		loc, err := time.LoadLocation(g.Timezone)
		if err != nil {
			loc = time.UTC
		}
		now := time.Now().In(loc)
		today := now.Format("2006-01-02")
		todayWD := int(now.Weekday())

		g.OpenDay(admin, todayWD, "08:00", "20:00")
		g.AddSpecialty(admin, "md", "Medicina general")
		g.AddService(admin, "MD001", "Consulta médica", "25000")
		g.AddProfessional(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
		EnableServiceForStaff(admin, "Consulta médica", "30")
		EnableStaffDay(admin, todayWD)
		g.AddPatient(admin, "11222333-9", "Camila Soto")
		g.AddPatient(admin, "22222222-2", "Pedro Lagos")

		// Dos reservas hoy, todavía sin llegar.
		BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:00", "11222333-9", "Camila Soto", g.PickExistingPatientInStep, false)
		BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:30", "22222222-2", "Pedro Lagos", g.PickExistingPatientInStep, false)

		// Tocar el estado despliega junto a él los cambios de la cita: quién la dio y cuándo, o que nadie la ha tocado.
		row := Reservation(admin, "Camila Soto")
		panel := row.Child(droppanel.NameDropPanel.Class(droppanel.PartPanel))
		row.Child(clsAsideTag).Click()
		panel.ExpectVisible()
		row.Child(droppanel.NameDropPanel.Class(droppanel.PartBody)).ExpectSomeText()
		admin.Keyboard().Press("Escape")
		panel.ExpectGone()

		// En «Reservas»: ambas aparecen reservadas; una no asiste y después llega; la otra se cancela.
		admin.OpenScreen(bookingui.ReservationsID)

		camila := admin.Find(clsResRow).WithText("Camila Soto")
		camila.ExpectVisible()
		camila.Child(clsResStatus).WithText(textBooked()).ExpectVisible()

		// «No asistió», y recepción lo corrige cuando aparece.
		camila.Child(clsResAction).WithText(textNoShow()).Click()
		camila.Child(clsResStatus).WithText(textNoShow()).ExpectVisible()
		camila.Child(clsResAction).WithText(textArrived()).Click()
		camila.Child(clsResStatus).WithText(textWaiting()).ExpectVisible()

		// Cancelar a Pedro Lagos.
		pedro := admin.Find(clsResRow).WithText("Pedro Lagos")
		pedro.ExpectVisible()
		pedro.Child(clsResStatus).WithText(textBooked()).ExpectVisible()
		pedro.Child(clsResAction).WithText(textCancel()).Click()
		pedro.Child(clsResStatus).WithText(textCancelled()).ExpectVisible()
	},
}
