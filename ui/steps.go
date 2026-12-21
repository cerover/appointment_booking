package ui

import (
	. "webtyp.com/dom"
	"webtyp.com/view"
)

// PatientStep es el paso «paciente» de la reserva de mesón: buscar o registrar a quien se atiende. Este módulo no
// conoce pacientes; la app lo implementa con la pantalla de patient_directory y lo pasa en Steps.
type PatientStep interface {
	// Render devuelve el paso. Cuando el personal elige a un paciente, llama a choose con su id y su nombre.
	Render(choose func(id, name string)) *Element
	// Reset deja el paso limpio para una reserva nueva.
	Reset()
}

// PatientStepSync es una capacidad opcional de PatientStep: permite sincronizar el paciente seleccionado
// (p. ej. al hacer clic en una reserva existente) manteniendo montado el buscador para cambiar en 1 clic.
type PatientStepSync interface {
	Select(id string)
}

// PatientStepCreatable es una capacidad opcional de PatientStep: conecta el flujo de alta rápida
// cuando el usuario busca un paciente inexistente y pulsa Enter o «+ Añadir».
type PatientStepCreatable interface {
	SetOnCreate(fn func(term string))
}

// PatientStepFocusable es una capacidad opcional de PatientStep: enfoca el buscador de pacientes
// (p. ej. al seleccionar una hora libre para iniciar una reserva nueva).
type PatientStepFocusable interface {
	Focus()
}

// PaymentStep es el paso «cobro» de la reserva de mesón con pago requerido. Este módulo no conoce pagos; la app lo
// implementa con la pantalla de payment_manager y lo pasa en Steps.
type PaymentStep interface {
	// Render devuelve el cobro de una reserva (el monto lo responde el módulo al gestor de pagos). Cuando el pago
	// queda registrado, llama a paid con su id.
	Render(reservationID string, paid func(paymentID string)) *Element
}

// Steps son las integraciones de otros módulos y capacidades de la estación que necesita la reserva de mesón.
// Patient es obligatorio (o OpenForm); Payment, CashierEnabled, PrinterEnabled y EmailEnabled son opcionales.
type Steps struct {
	Patient        PatientStep
	Payment        PaymentStep
	OpenForm       func(module string, onSaved func(view.RecordResult), onCancel func()) Component
	CashierEnabled bool // habilita el check «Caja» para notificar cobro sin papelito
	PrinterEnabled bool // habilita el check «Imprimir» automático al guardar
	EmailEnabled   bool // habilita el check «Correo» cuando el paciente tiene email
	Use12HourClock bool // false = formato 24h (09:00, 15:00 — defecto); true = 12h (09:00 AM, 03:00 PM)
}
