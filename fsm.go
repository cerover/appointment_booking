package appointmentbooking

import "webtyp.com/model"

// Estados: dónde está el paciente de una reserva. Si viene o no (PatientReply) y si pagó (PaymentId) son preguntas
// aparte y no cambian el estado.
const (
	StatusBooked      = "BOOKED"    // tiene la hora y todavía no llega
	StatusWaiting     = "WAITING"   // llegó y espera
	StatusInCare      = "IN_CARE"   // lo están atendiendo
	StatusCompleted   = "COMPLETED" // atendido
	StatusNoShow      = "NO_SHOW"   // no vino; recepción lo puede corregir marcando su llegada
	StatusCancelled   = "CANCELLED"
	StatusExpired     = "EXPIRED"     // reserva en línea que no se pagó a tiempo
	StatusRescheduled = "RESCHEDULED" // reserva original reemplazada por una nueva (registro de auditoría)
	StatusConflicted  = "CONFLICTED"  // la agenda actual ya no cubre esta reserva — NO es terminal
)

// Eventos
const (
	EventArrive     = "ARRIVE"
	EventStart      = "START"
	EventComplete   = "COMPLETE"
	EventCancel     = "CANCEL"
	EventNoShow     = "NO_SHOW_EVENT"
	EventExpire     = "EXPIRE"
	EventReschedule = "RESCHEDULE" // marca la original como RESCHEDULED; la nueva reserva se crea atómicamente
	EventConflict   = "CONFLICT"   // una recomputación pone la reserva en conflicto
	EventResolve    = "RESOLVE"    // una recomputación la saca del conflicto
)

// transition es una fila de la tabla de transiciones FSM: (estado actual, evento) -> estado siguiente.
// Slice, no map — la regla "cero map" de AGENTS.md no tiene excepciones; un scan lineal no cuesta nada medible.
type transition struct {
	From  string
	Event string
	To    string
}

var transitions = []transition{
	{StatusBooked, EventArrive, StatusWaiting},
	{StatusBooked, EventStart, StatusInCare}, // el doctor atiende aunque recepción no haya marcado la llegada
	{StatusBooked, EventComplete, StatusCompleted},
	{StatusBooked, EventCancel, StatusCancelled},
	{StatusBooked, EventNoShow, StatusNoShow},
	{StatusBooked, EventExpire, StatusExpired},
	{StatusBooked, EventReschedule, StatusRescheduled},
	{StatusWaiting, EventStart, StatusInCare},
	{StatusWaiting, EventComplete, StatusCompleted},
	{StatusWaiting, EventCancel, StatusCancelled},
	{StatusWaiting, EventReschedule, StatusRescheduled},
	{StatusInCare, EventComplete, StatusCompleted},
	{StatusNoShow, EventArrive, StatusWaiting},
	{StatusNoShow, EventStart, StatusInCare}, // el profesional lo atiende aunque figure como que no vino
	// CONFLICTED solo se entra y se resuelve por una recomputación de la agenda, nunca por un evento de usuario.
	{StatusBooked, EventConflict, StatusConflicted},
	{StatusConflicted, EventResolve, StatusBooked},
	{StatusConflicted, EventCancel, StatusCancelled},
	// CANCELLED, COMPLETED, EXPIRED y RESCHEDULED son terminales — sin transiciones salientes
}

// ErrInvalidTransition se devuelve cuando una transición no está permitida.
const ErrInvalidTransition model.Invalid = "invalid transition"

// Transition devuelve el siguiente estado, o un error si la transición no es válida.
func Transition(current, event string) (string, error) {
	if IsTerminal(current) {
		return "", ErrInvalidTransition
	}
	for _, t := range transitions {
		if t.From == current && t.Event == event {
			return t.To, nil
		}
	}
	return "", ErrInvalidTransition
}

// IsTerminal devuelve true si el estado no tiene transiciones salientes.
func IsTerminal(status string) bool {
	switch status {
	case StatusCancelled, StatusCompleted, StatusExpired, StatusRescheduled:
		return true
	default:
		return false
	}
}
