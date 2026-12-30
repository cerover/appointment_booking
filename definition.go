package appointmentbooking

import (
	"webtyp.com/input"
	"webtyp.com/model"
	"webtyp.com/time"
)

// Origin dice por qué vía se confirma una reserva, y por lo tanto de quién es
// el turno mientras está PENDING. No se deduce de creator_user_id: una
// inferencia miente en silencio el día que una reserva se cree sin usuario por
// otro motivo.
const (
	OriginCounter = "COUNTER" // la crea y la confirma el personal, en el mostrador
	OriginOnline  = "ONLINE"  // la crea el paciente y la confirma él mismo por su vía
)
const (
	OnlineHoldSeconds    time.Unix = 900  // la hora online queda retenida 15 min
	OnlineReceiptSeconds time.Unix = 3600 // el comprobante de la vuelta del pago se puede pedir durante 1 h desde la reserva
	PaymentWindowSeconds time.Unix = 600  // mínimo de retención restante para empezar a pagar
	MaxOnlineHolds                 = 2    // retenciones online activas por paciente
)

// Estados de una reserva online (OnlineReservation.Status).
const (
	OnlinePending = "pending" // la hora está retenida; falta resolver al paciente y el cobro
	OnlineDone    = "done"    // paciente resuelto y, si hay pasarela, el cobro iniciado
)

// Definition es lo que el módulo declara: sus tablas y modelos de lectura. La app lo lista en App.Modules.
var Definition = model.ModuleDefinition{
	Name: "appointment_booking",
	Entities: []model.Definition{
		EmployeeServiceConfigModel, WorkCalendarConfigModel, WorkCalendarBlockModel, WorkCalendarExceptionModel,
		ReservationModel, ReservationChangeModel, PatientReplyModel, ReservationOverbookingModel, ReservationMoveModel, OnlineReservationModel, OnlineReceiptModel, ReservationExpiryModel, ConflictRecomputeModel,
		BookableServiceModel, BookableSlotModel, TimeSlotModel, DayLimitsModel, ConflictingReservationModel,
		DeskReservationModel, ReservationHistoryModel, PatientReservationModel, ReservationMoveProposalModel, StaffOptionModel, ServiceOptionModel, ClosureOptionModel,
	},
}

// EmployeeServiceConfigModel: que servicios realiza un profesional, durante cuanto
// tiempo y a que precio. Cada columna excepto id/tenant_id es legítimamente
// orientada al usuario, por lo que los widgets van directamente en el modelo persistido.
var EmployeeServiceConfigModel = model.Definition{
	Name:  "employee_service_config",
	Allow: model.Create | model.Read | model.Update,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule, Update: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "staff_id", Type: model.Text(), Label: "Staff", NotNull: true},
		{Name: "service_id", Type: input.Select(), Label: "Service", NotNull: true, Item: model.ItemLabel, Options: &ServiceOptionModel},
		{Name: "duration_min", Type: input.Number(), Label: "Duration (minutes)"},
		{Name: "buffer_min", Type: input.Number(), Label: "Buffer (minutes)"},
		{Name: "price_override", Type: input.Decimal(), Label: "Price override"},
		{Name: "payment_required", Type: input.Checkbox(), Label: "Payment required"},
		{Name: "is_active", Type: input.Checkbox(), Label: "Active"},
	},
}

var WorkCalendarConfigModel = model.Definition{
	Name:  "work_calendar_config",
	Allow: model.Create | model.Read | model.Update,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule, Update: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "staff_id", Type: model.Text(), NotNull: true},
		{Name: "is_active", Type: model.Bool()},
		{Name: "max_overbook_per_day", Type: model.Int(), OmitEmpty: true},
	},
}

// WorkCalendarBlockModel: one row per block of working time. A day may hold
// several — "morning 09:00–13:00, afternoon 15:00–19:00" is two rows, and the
// lunch break is the GAP between them. There is deliberately no break field:
// a break that is a column can only ever describe one interruption, and the
// gap describes any number.
//
// specific_date == 0 → the block is WEEKLY and applies to day_of_week.
// specific_date  > 0 → the block is DATED and applies to that date only,
//
//	and day_of_week carries no meaning.
//
// A dated block OPENS its day whether or not a weekly block covers that
// weekday. That is what lets an irregular professional mark the days they
// work with no weekly template at all.
var WorkCalendarBlockModel = model.Definition{
	Name:  "work_calendar_block",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule, Update: model.AddMyBusinessRule, Delete: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "staff_id", Type: model.Text(), NotNull: true},
		{Name: "day_of_week", Type: model.Int(), OmitEmpty: true},        // 0..6, meaningful when specific_date == 0
		{Name: "specific_date", Type: model.UnixTime(), OmitEmpty: true}, // 0 = weekly; else midnight UTC seconds
		{Name: "start_min", Type: model.Int(), OmitEmpty: true},          // minutes from midnight
		{Name: "end_min", Type: model.Int(), NotNull: true},
		{Name: "is_active", Type: model.Bool(), OmitEmpty: true},
	},
}

var WorkCalendarExceptionModel = model.Definition{
	Name:  "work_calendar_exception",
	Allow: model.Create | model.Read | model.Delete,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule, Delete: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "staff_id", Type: model.Text(), NotNull: true},
		{Name: "specific_date", Type: model.UnixTime()},
		{Name: "exception_type", Type: model.Text()},
		{Name: "start_time", Type: model.Int()},
		{Name: "end_time", Type: model.Int()},
		{Name: "notes", Type: model.Text()},
	},
}

// NOTA: "staff_idsnapshot" / "service_idsnapshot" preservan EXACTAMENTE el nombre de columna
// actual (irregularidad histórica, sin guión bajo) — NO renombrar la columna, la tabla ya existe
// con ese nombre en producción.
//
// La persona que reserva envía el cliente, el servicio, la hora y las notas; todo lo demás lo pone
// el servidor (ServerOnly): quién la creó, las instantáneas de precio y duración, las marcas de auditoría. El estado solo cambia por la máquina de estados (Update).
var ReservationModel = model.Definition{
	Name:  "reservation",
	Allow: model.Create | model.Read | model.Update,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.HaveNoBusinessRule, Update: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "client_id", Type: model.Text(), NotNull: true, Item: model.ItemLabel},
		{Name: "creator_user_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "employee_service_config_id", Type: model.Text(), NotNull: true, Ref: &EmployeeServiceConfigModel, DB: &model.FieldDB{RefColumn: "id"}},
		{Name: "staff_idsnapshot", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "service_idsnapshot", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "duration_min_snapshot", Type: model.Int(), Label: "Duration at booking", OmitEmpty: true, ServerOnly: true},
		{Name: "price_snapshot", Type: model.Float(), OmitEmpty: true, ServerOnly: true},
		{Name: "currency_snapshot", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "reservation_time", Type: model.Int(), Item: model.ItemBadge},
		// status: valores válidos = las constantes FSM exportadas de fsm.go — los
		// literales viven SOLO en esas constantes (regla anti magic-string, ver service_catalog).
		// En Create la regla lo fija (BOOKED, o WAITING si el paciente ya está ahí); en Update es el único campo que cambia.
		{Name: "status", Type: model.Text(), OmitEmpty: true},
		{Name: "origin", Type: model.Text(), OmitEmpty: true},
		{Name: "rescheduled_from_id", Type: model.Text(), OmitEmpty: true, DB: &model.FieldDB{RefColumn: "id"}},
		{Name: "payment_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "hold_until", Type: model.UnixTime(), OmitEmpty: true, ServerOnly: true},
		{Name: "notes", Type: model.Text(), OmitEmpty: true},
		{Name: "overbooked", Type: model.Bool(), ServerOnly: true},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
		{Name: "updated_by", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "revision", Type: model.Int(), OmitEmpty: true},
	},
}

// ReservationChangeModel es la historia de estados de una reserva (D7): una fila por cada cambio, escrita en la misma
// transacción que el cambio. status es el estado en que quedó, by_user_id quién lo hizo (un usuario, ActorSystem o
// ActorPayments; vacío si el paciente reservó en línea sin cuenta) y changed_at cuándo. Nunca se edita ni se borra:
// corregir un estado agrega otra fila. Una reserva importada no trae historia.
// reservation_id no es clave foránea: al crear, la regla anota antes de que crud inserte la reserva.
var ReservationChangeModel = model.Definition{
	Name:  "reservation_change",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "reservation_id", Type: model.Text(), NotNull: true},
		{Name: "status", Type: model.Text(), NotNull: true},
		{Name: "by_user_id", Type: model.Text(), OmitEmpty: true},
		{Name: "changed_at", Type: model.NanoTime(), NotNull: true},
	},
}

// Medios por los que se le pregunta a un paciente si viene (PatientReply.Channel).
const (
	ByPhone    = "PHONE"
	ByWhatsApp = "WHATSAPP"
	ByEmail    = "EMAIL"
)

// Lo que contestó (PatientReply.Reply). «No viene» anula la reserva y libera la hora (D3).
const (
	ReplyComing    = "COMING"
	ReplyNoAnswer  = "NO_ANSWER"
	ReplyNotComing = "NOT_COMING"
)

// PatientReplyModel es un intento de saber si el paciente viene (D2): una fila por llamada o mensaje, con quién y
// cuándo. No cambia el estado de la reserva, salvo ReplyNotComing. El aviso automático escribirá estas mismas filas.
//
//	&PatientReply{ReservationId: id, Channel: ByPhone, Reply: ReplyComing}
var PatientReplyModel = model.Definition{
	Name:  "patient_reply",
	Allow: model.Create | model.Read,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "reservation_id", Type: model.Text(), NotNull: true, Ref: &ReservationModel, DB: &model.FieldDB{RefColumn: "id"}},
		{Name: "channel", Type: model.Text(), NotNull: true},
		{Name: "reply", Type: model.Text(), NotNull: true},
		{Name: "by_user_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "replied_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// ReservationFormModel es la PROYECCIÓN DE FORMULARIO de una reserva: los valores que una persona
// completa o lee al reservar en un mostrador. No es tabla ni se lista en Entities: la pantalla la
// convierte a Reservation. Existe porque los campos de ReservationModel usan tipos base
// (model.Text()) a propósito —es una fila de BD— y webtyp/form omite cualquier campo que no sea
// input.Input. Se mantiene separada para que los campos de auditoría nunca salgan como entradas editables.
var ReservationFormModel = model.Definition{
	Name: "reservation_form",
	Fields: model.Fields{
		{Name: "id", Type: input.Text(), NotNull: true, DB: &model.FieldDB{PK: true}},
		{Name: "client_id", Type: input.Text(), NotNull: true, Item: model.ItemLabel},
		{Name: "day", Type: input.Date(), NotNull: true, Item: model.ItemDescription},
		{Name: "hour", Type: input.Hour(), NotNull: true, Item: model.ItemDescription},
		{Name: "notes", Type: input.Textarea()},
		{Name: "status", Type: model.Text()},
		{Name: "origin", Type: model.Text()},
		{Name: "overbooked", Type: model.Bool()},
	},
}

// ReservationOverbookingModel es el sobrecupo: una reserva sobre un horario ya ocupado. Tiene su
// propio permiso (antes ResourceOverbooking): quien puede reservar no puede sobrecupar por eso.
// Crearlo escribe la Reservation y guarda su id en reservation_id.
var ReservationOverbookingModel = model.Definition{
	Name:  "reservation_overbooking",
	Allow: model.Create | model.Read,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.HaveNoBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "client_id", Type: model.Text(), NotNull: true},
		{Name: "employee_service_config_id", Type: model.Text(), NotNull: true, Ref: &EmployeeServiceConfigModel, DB: &model.FieldDB{RefColumn: "id"}},
		{Name: "slot_time_utc", Type: model.UnixTime(), NotNull: true},
		{Name: "notes", Type: model.Text(), OmitEmpty: true},
		{Name: "reservation_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "actor_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// OnlineReservationModel es el pedido del visitante: es público (la app lo abre en Backend.Public con
// Create). Crearlo retiene la hora; la llamada externa Process resuelve al paciente por su documento y
// empieza el cobro, todo en la misma petición. No se lee por la red: tiene nombre, documento y contacto
// de la persona; lo que el visitante ve al volver del pago es online_receipt.
var OnlineReservationModel = model.Definition{
	Name:  "online_reservation",
	Allow: model.Create,
	Rules: model.Rules{Create: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "employee_service_config_id", Type: model.Text(), NotNull: true, Ref: &EmployeeServiceConfigModel, DB: &model.FieldDB{RefColumn: "id"}},
		{Name: "slot_time_utc", Type: model.UnixTime(), NotNull: true},
		{Name: "document_number", Type: input.Text(), Label: "RUT or document", NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '.'}}},
		{Name: "name", Type: input.Text(), Label: "Full name", NotNull: true},
		{Name: "phone", Type: input.Text(), Label: "Phone", OmitEmpty: true, Permitted: model.Permitted{Numbers: true, Spaces: true, Extra: []rune{'+', '-', '(', ')'}}},
		{Name: "email", Type: input.Email(), Label: "Email", OmitEmpty: true},
		{Name: "notes", Type: model.Text(), OmitEmpty: true},
		{Name: "return_to", Type: model.Text(), OmitEmpty: true},
		{Name: "reservation_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "patient_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "payment_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "payment_url", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "pay_field", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "pay_token", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "status", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "failure", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "receipt_shown", Type: model.Bool(), OmitEmpty: true, ServerOnly: true},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
	ExternalCalls: []model.ExternalCallDefinition{
		{Name: "Process", Mode: model.WaitForReply, MaxWaitSeconds: 10},
	},
}

// OnlineReceiptModel es el comprobante que ve el visitante al volver de la pasarela, como la página de éxito de
// Stripe o el comprobante de Webpay: se pide con el id del pago que trae la URL (aleatorio, PaymentIdBytes), sirve una
// sola vez y solo durante OnlineReceiptSeconds, y no lleva nada de la persona (nombre, documento, contacto). Es
// público: la app lo abre en Backend.Public con Read, junto a online_reservation.
var OnlineReceiptModel = model.Definition{
	Name:  "online_receipt",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "payment_id", Type: model.Text(), OmitEmpty: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}, Maximum: 26}},
		{Name: "staff_name", Type: model.Text(), OmitEmpty: true},
		{Name: "service_name", Type: model.Text(), OmitEmpty: true},
		{Name: "slot_time_utc", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "price", Type: model.Float(), OmitEmpty: true},
		{Name: "currency", Type: model.Text(), OmitEmpty: true},
	},
}

// ReservationExpiryModel es la orden de «vencer las reservas pendientes que pasaron su plazo»: crearla
// las vence y guarda cuántas fueron.
var ReservationExpiryModel = model.Definition{
	Name:  "reservation_expiry",
	Allow: model.Create | model.Read,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.HaveNoBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "expired", Type: model.Int(), OmitEmpty: true, ServerOnly: true},
		{Name: "actor_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// ConflictRecomputeModel es la orden de «revisar qué reservas dejaron de caber en la agenda»: crearla
// recalcula los conflictos entre from y to (to = 0 es todo el horizonte) y guarda cuántas reservas quedaron en conflicto.
// Es manual: nada la corre sola al guardar un bloque o una excepción.
var ConflictRecomputeModel = model.Definition{
	Name:  "conflict_recompute",
	Allow: model.Create | model.Read,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.HaveNoBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "from", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "to", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "recomputed", Type: model.Int(), OmitEmpty: true, ServerOnly: true},
		{Name: "actor_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// Los modelos de abajo no tienen tabla: son lecturas (D18). Cada uno es su propio filtro (D52): los
// campos que la persona envía (OmitEmpty) acotan la lectura y los demás son la respuesta.

// TimeSlotModel: los horarios libres de un profesional; filtra por staff_id, config_id, from y to.
var TimeSlotModel = model.Definition{
	Name:  "time_slot",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "start_utc", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "end_utc", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "staff_id", Type: model.Text(), OmitEmpty: true},
		{Name: "offer_id", Type: model.Text(), OmitEmpty: true},
		{Name: "from", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "to", Type: model.UnixTime(), OmitEmpty: true},
	},
}

// DayLimitsModel: el horario del establecimiento en un día; filtra por date (medianoche UTC) para que el
// editor de bloques acote sus controles.
var DayLimitsModel = model.Definition{
	Name:  "day_limits",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "date", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "open", Type: model.Bool(), OmitEmpty: true},
		{Name: "open_min", Type: model.Int(), OmitEmpty: true},
		{Name: "close_min", Type: model.Int(), OmitEmpty: true},
	},
}

// ConflictingReservationModel: las reservas que la agenda actual ya no cubre; filtra por staff_id y from.
var ConflictingReservationModel = model.Definition{
	Name:  "conflicting_reservation",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "reservation_id", Type: model.Text(), OmitEmpty: true},
		{Name: "starts_at", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "client_id", Type: model.Text(), OmitEmpty: true},
		{Name: "reason", Type: model.Text(), OmitEmpty: true}, // "OUTSIDE_BLOCKS" | "DAY_CLOSED" | "OUTSIDE_BUSINESS_HOURS"
		{Name: "staff_id", Type: model.Text(), OmitEmpty: true},
		{Name: "from", Type: model.UnixTime(), OmitEmpty: true},
	},
}

// BookableServiceModel: los servicios que un visitante puede reservar (público); filtra por specialty.
var BookableServiceModel = model.Definition{
	Name:  "bookable_service",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "offer_id", Type: model.Text(), OmitEmpty: true},
		{Name: "staff_id", Type: model.Text(), OmitEmpty: true},
		{Name: "staff_name", Type: model.Text(), OmitEmpty: true},
		{Name: "specialty", Type: model.Text(), OmitEmpty: true},
		{Name: "service_id", Type: model.Text(), OmitEmpty: true},
		{Name: "service_name", Type: model.Text(), OmitEmpty: true},
		{Name: "duration_min", Type: model.Int(), OmitEmpty: true},
		{Name: "price", Type: model.Float(), OmitEmpty: true},
		{Name: "currency", Type: model.Text(), OmitEmpty: true},
		{Name: "payment_required", Type: model.Bool(), OmitEmpty: true},
	},
}

// BookableSlotModel: las horas de un servicio o de un profesional (público); filtra por service_id, staff_id, from, to e include_taken.
var BookableSlotModel = model.Definition{
	Name:  "bookable_slot",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "start_utc", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "end_utc", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "staff_id", Type: model.Text(), OmitEmpty: true},
		{Name: "offer_id", Type: model.Text(), OmitEmpty: true},
		{Name: "taken", Type: model.Bool(), OmitEmpty: true},
		{Name: "service_id", Type: model.Text(), OmitEmpty: true},
		{Name: "from", Type: model.Int(), OmitEmpty: true},
		{Name: "to", Type: model.Int(), OmitEmpty: true},
		{Name: "include_taken", Type: model.Bool(), OmitEmpty: true},
	},
}

// StaffOptionModel: los profesionales para elegir en una lista.
var StaffOptionModel = model.Definition{
	Name:  "staff_option",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true},
		{Name: "name", Type: model.Text(), OmitEmpty: true},
	},
}

// DeskReservationModel es la fila enriquecida de la pantalla de recepción:
// resuelve paciente, profesional, servicio, origen y pago en el servidor sin acoplar la UI a otros módulos.
var DeskReservationModel = model.Definition{
	Name:  "desk_reservation",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true},
		{Name: "date", Type: model.Text(), OmitEmpty: true},
		{Name: "client_id", Type: model.Text(), OmitEmpty: true},
		{Name: "staff_id", Type: model.Text(), OmitEmpty: true},
		{Name: "service_id", Type: model.Text(), OmitEmpty: true},
		{Name: "specialty", Type: model.Text(), OmitEmpty: true},
		{Name: "status", Type: model.Text(), OmitEmpty: true},
		{Name: "origin", Type: model.Text(), OmitEmpty: true},
		{Name: "overbooked", Type: model.Bool(), OmitEmpty: true},
		{Name: "paid", Type: model.Bool(), OmitEmpty: true},
		{Name: "creator_user_id", Type: model.Text(), OmitEmpty: true},
		{Name: "reservation_time", Type: model.Int(), OmitEmpty: true},
		{Name: "time_label", Type: model.Text(), OmitEmpty: true},
		{Name: "duration_min", Type: model.Int(), OmitEmpty: true},
		{Name: "price", Type: model.Float(), OmitEmpty: true},
		{Name: "currency", Type: model.Text(), OmitEmpty: true},
		{Name: "patient_name", Type: model.Text(), OmitEmpty: true},
		{Name: "patient_document", Type: model.Text(), OmitEmpty: true},
		{Name: "patient_phone", Type: model.Text(), OmitEmpty: true},
		{Name: "patient_email", Type: model.Text(), OmitEmpty: true},
		{Name: "staff_name", Type: model.Text(), OmitEmpty: true},
		{Name: "service_name", Type: model.Text(), OmitEmpty: true},
		{Name: "notes", Type: model.Text(), OmitEmpty: true},
		// ¿viene?: la última respuesta y cuántos intentos van.
		{Name: "last_reply", Type: model.Text(), OmitEmpty: true},
		{Name: "reply_count", Type: model.Int(), OmitEmpty: true},
		// status_since: desde cuándo está en su estado actual (Unix). Cero en una reserva importada, sin historia.
		{Name: "status_since", Type: model.Int(), OmitEmpty: true},
	},
}

// ReservationHistoryModel es «Cambios de esta cita»: los estados y las respuestas de una reserva, del más reciente al
// más antiguo, con el nombre de quien los hizo resuelto en el servidor. Filtra por reservation_id.
var ReservationHistoryModel = model.Definition{
	Name:  "reservation_history",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true},
		{Name: "reservation_id", Type: model.Text(), OmitEmpty: true},
		{Name: "status", Type: model.Text(), OmitEmpty: true}, // el estado en que quedó; vacío en una respuesta
		{Name: "reply", Type: model.Text(), OmitEmpty: true},  // lo que contestó; vacío en un cambio de estado
		{Name: "channel", Type: model.Text(), OmitEmpty: true},
		{Name: "changed_at", Type: model.NanoTime(), OmitEmpty: true},
		{Name: "by_name", Type: model.Text(), OmitEmpty: true},
		{Name: "automatic", Type: model.Bool(), OmitEmpty: true}, // lo hizo el sistema, no una persona
	},
}

// PatientReservationModel es el historial de reservas de un paciente (más reciente primero, sin datos clínicos).
// Filtra por client_id y opcionalmente por specialty, service_id o staff_id.
var PatientReservationModel = model.Definition{
	Name:  "patient_reservation",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true},
		{Name: "client_id", Type: model.Text(), OmitEmpty: true},
		{Name: "patient_name", Type: model.Text(), OmitEmpty: true},
		{Name: "patient_document", Type: model.Text(), OmitEmpty: true},
		{Name: "patient_phone", Type: model.Text(), OmitEmpty: true},
		{Name: "patient_email", Type: model.Text(), OmitEmpty: true},
		{Name: "reservation_time", Type: model.Int(), OmitEmpty: true},
		{Name: "date_label", Type: model.Text(), OmitEmpty: true},
		{Name: "time_label", Type: model.Text(), OmitEmpty: true},
		{Name: "service_id", Type: model.Text(), OmitEmpty: true},
		{Name: "service_name", Type: model.Text(), OmitEmpty: true},
		{Name: "specialty", Type: model.Text(), OmitEmpty: true},
		{Name: "duration_min", Type: model.Int(), OmitEmpty: true},
		{Name: "staff_id", Type: model.Text(), OmitEmpty: true},
		{Name: "staff_name", Type: model.Text(), OmitEmpty: true},
		{Name: "status", Type: model.Text(), OmitEmpty: true},
		{Name: "origin", Type: model.Text(), OmitEmpty: true},
		{Name: "overbooked", Type: model.Bool(), OmitEmpty: true},
		{Name: "paid", Type: model.Bool(), OmitEmpty: true},
		{Name: "creator_user_id", Type: model.Text(), OmitEmpty: true},
		{Name: "notes", Type: model.Text(), OmitEmpty: true},
	},
}

// ReservationMoveItemModel es una fila de un traslado: una reserva y la hora a la que pasa. No es tabla ni
// se pide sola: viaja dentro de reservation_move_proposal (respuesta) y reservation_move (orden).
var ReservationMoveItemModel = model.Definition{
	Name: "reservation_move_item",
	Fields: model.Fields{
		{Name: "reservation_id", Type: model.Text(), OmitEmpty: true},
		{Name: "new_id", Type: model.Text(), OmitEmpty: true},  // solo en la orden: el id de la reserva nueva (lo genera quien llama, como en reservation)
		{Name: "new_time", Type: model.Int(), OmitEmpty: true}, // en la propuesta: la hora que se ofrece; en la orden: la hora aceptada
		{Name: "reason", Type: model.Text(), OmitEmpty: true},  // solo en la propuesta: por qué no cabe ("" si cabe)
	},
}

// ReservationMoveProposalModel es la lectura «¿a qué hora pasaría cada reserva si las muevo a este día?»: se envía
// target_day y reservation_ids y responde, para cada una, la hora libre más cercana a la
// original o el motivo por el que no cabe. No escribe nada.
var ReservationMoveProposalModel = model.Definition{
	Name:  "reservation_move_proposal",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "target_day", Type: model.Text(), OmitEmpty: true},
		// reservation_ids es el filtro: los ids de las reservas separados por MoveIDSeparator. Una lectura viaja en la
		// consulta de la URL y ahí no cabe una lista; la respuesta (items) sí.
		{Name: "reservation_ids", Type: model.Text(), OmitEmpty: true},
		// target_staff_id: el profesional al que pasan. Vacío = cada reserva sigue con el suyo. Si no ofrece el servicio
		// de alguna de las reservas, la lectura se rechaza entera con ErrStaffLacksService: no hay propuestas a medias.
		{Name: "target_staff_id", Type: model.Text(), OmitEmpty: true},
		{Name: "items", Type: model.StructSlice(&ReservationMoveItemModel), OmitEmpty: true},
	},
}

// ReservationMoveModel es la orden «pasar esta reserva a esta hora», una fila por reserva movida (una entidad con
// tabla no lleva listas: ARCHITECTURE D95). Crearla crea la reserva nueva (new_id, con rescheduled_from_id) y marca la
// original RESCHEDULED. Varias se envían en una sola llamada y crud las crea en una transacción: si una no cabe,
// ninguna cambia. La fila queda como registro de quién movió qué y cuándo.
var ReservationMoveModel = model.Definition{
	Name:  "reservation_move",
	Allow: model.Create | model.Read,
	Rules: model.Rules{Create: model.AddMyBusinessRule, Read: model.HaveNoBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "reservation_id", Type: model.Text(), NotNull: true},    // la reserva que se mueve
		{Name: "new_id", Type: model.Text(), NotNull: true},            // el id de la reserva nueva, lo pone quien mueve
		{Name: "new_time", Type: model.UnixTime(), NotNull: true},      // su hora nueva
		{Name: "target_staff_id", Type: model.Text(), OmitEmpty: true}, // el profesional al que pasa; vacío = el mismo
		{Name: "actor_id", Type: model.Text(), OmitEmpty: true, ServerOnly: true},
		{Name: "created_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

// ServiceOptionModel: los servicios activos del catálogo para elegir en «Personal → Servicios».
var ServiceOptionModel = model.Definition{
	Name:  "service_option",
	Wire:  true,
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true, DB: &model.FieldDB{PK: true}},
		{Name: "name", Type: model.Text(), OmitEmpty: true, Item: model.ItemLabel},
	},
}

// ClosureOptionModel: los días cerrados del establecimiento entre from y to (feriados y cierres).
var ClosureOptionModel = model.Definition{
	Name:  "closure_option",
	Allow: model.Read,
	Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "date", Type: model.Text(), OmitEmpty: true},
		{Name: "is_holiday", Type: model.Bool(), OmitEmpty: true},
		{Name: "from", Type: model.Int(), OmitEmpty: true},
		{Name: "to", Type: model.Int(), OmitEmpty: true},
	},
}

func init() {
	for i := range ReservationModel.Fields {
		if ReservationModel.Fields[i].Name == "rescheduled_from_id" {
			ReservationModel.Fields[i].Ref = &ReservationModel
		}
	}
}
