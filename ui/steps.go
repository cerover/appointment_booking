package ui

import (
	. "webtyp.com/dom"
	"webtyp.com/fmt"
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

// PatientStepCreatable es una capacidad opcional de PatientStep: cuando se busca un paciente que no existe y se toca
// «+ Añadir», el paso entrega su módulo y los campos ya escritos (el RUT) para abrir con OpenForm el formulario oficial
// de alta (ARCHITECTURE D96). Este módulo no conoce esos campos.
type PatientStepCreatable interface {
	SetOnCreate(fn func(module string, start []fmt.KeyValue))
}

// PatientStepDetail es una capacidad opcional de PatientStep: entrega lo que va junto al nombre del paciente elegido
// (su edad), que este módulo no conoce. El RUT y el teléfono no van en la cabecera: ya están en el comprobante.
type PatientStepDetail interface {
	Detail(id string, done func(detail string))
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

// patientModule es el módulo dueño de los pacientes, el que OpenForm y OpenRecord abren cuando el paso no lo dice (Definition.Name de
// client_directory; este módulo no lo importa).
const patientModule = "client_directory"

// Steps son las integraciones de otros módulos y capacidades de la estación que necesita la reserva de mesón.
// Patient es obligatorio (o OpenForm); Payment, CashierEnabled, PrinterEnabled y EmailEnabled son opcionales.
type Steps struct {
	Patient        PatientStep
	Payment        PaymentStep
	OpenForm       func(module string, start []fmt.KeyValue, onSaved func(view.RecordResult), onCancel func()) Component
	OpenRecord     func(module, id string, onSaved func(view.RecordResult), onCancel func()) Component // «Editar» la ficha del paciente elegido (d.OpenRecord); nil = sin «Editar»
	CashierEnabled bool                                                                                // habilita el check «Caja» para notificar cobro sin papelito
	PrinterEnabled bool                                                                                // habilita el check «Imprimir» automático al guardar
	EmailEnabled   bool                                                                                // habilita el check «Correo» cuando el paciente tiene email
	Use12HourClock bool                                                                                // false = formato 24h (09:00, 15:00 — defecto); true = 12h (09:00 AM, 03:00 PM)
}
