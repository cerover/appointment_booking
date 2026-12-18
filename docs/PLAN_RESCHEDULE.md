# Plan — Cambiar de día una o varias reservas

Estado: **borrador para revisión del dueño** (no ejecutado). Pendiente de decidir D1 y D2.

## Historias de usuario

1. **Una reserva.** Como recepcionista, si un paciente no puede venir, o el profesional pide otro día, cambio la reserva a otro día y hora sin perder el historial ni el pago.
2. **Varias a la vez.** Como recepcionista, si un profesional cambia su horario de atención o no vino un día, veo todas las reservas afectadas de ese día y las paso a otro día. Puedo moverlas todas o elegir algunas.
3. **No vino el profesional.** Las que no se pueden mover todavía (el paciente no contesta) quedan marcadas, no desaparecen.

## Lo que ya existe (verificado en el código)

| Pieza | Dónde | Qué falta |
|---|---|---|
| Estados `RESCHEDULED` y `CONFLICTED`, evento `RESCHEDULE` | `fsm.go` | — |
| Crear una reserva que reemplaza a otra: `RescheduledFromId`; la original pasa a `RESCHEDULED` en la misma transacción y se publica `EventReservationRescheduled` | `rule_reservation_create.go`, `service.go` (`rescheduleOriginal`) | La pantalla nunca lo usa para reagendar: solo «Reservar de nuevo» desde el historial |
| Recomputación de conflictos: al cambiar el horario del profesional, las reservas que ya no caben pasan a `CONFLICTED` | `rule_conflict_recompute_create.go`, `rule_work_calendar_*` | — |
| Lectura de las reservas en conflicto de un profesional | `rule_conflicting_reservation_read.go` | La pantalla de reservas solo muestra la etiqueta «Conflicto» |
| Pantalla de reservas: solo botones de estado (confirmar, cancelar, completar, no vino) | `ui/reservationsview.go` | Sin acción «Cambiar de día» |
| Cambio de otro campo de una reserva | `rule_reservation_update.go` rechaza todo salvo `status` (`ErrOnlyStatusChanges`) | Es a propósito: **mover = crear la nueva y marcar la original**, no editar la hora |

Conclusión: el modelo ya sabe reagendar; lo que falta es la **pantalla** y la **acción en lote**.

## Decisiones del dueño

**D1 — Cómo se elige el nuevo día en el caso de una reserva.**
- A) Se reutiliza el flujo de reservar del mostrador (profesional → día → hora) precargado con paciente y servicio; al confirmar se crea con `RescheduledFromId`. **Recomendado**: cero pantalla nueva, mismas reglas de disponibilidad y de sobrecupo, una sola forma de elegir hora.
- B) Un formulario propio solo de día y hora. Duplica la lógica de disponibilidad.

**D2 — Cómo se mueven varias.**
- A) **Asistente por lote** (recomendado): se elige profesional y día (o rango) → lista de reservas con casilla → se elige día destino → el sistema propone para cada una la primera hora libre más cercana a la original, se revisa y se confirma todo en una transacción; las que no caben quedan en una lista «sin hora» y siguen `CONFLICTED`.
- B) Mover de a una con la acción de D1, repetida. Sin trabajo nuevo, pero con 20 reservas es inviable.

## Etapas (cada una deja `gotest` verde)

1. **Acción «Cambiar de día» en una reserva** (D1-A). La pantalla de reservas abre el flujo con `RescheduledFromId`; solo para `PENDING`, `CONFIRMED` y `CONFLICTED`. Prueba de comportamiento: la original queda `RESCHEDULED`, la nueva `PENDING`/`CONFIRMED`, el precio y el pago se conservan y se avisa al paciente.
2. **Regla de lote** en el módulo: operación `reservation_move` (lista de ids + día destino) → devuelve para cada reserva la hora propuesta o el motivo por el que no cabe. Sin escribir nada (solo propone). Pruebas: respeta duración, descanso, bloqueos y sobrecupo; no propone dos reservas en la misma hora.
3. **Confirmación del lote**: crea las nuevas y marca las originales en una sola transacción; si una falla, ninguna cambia. Prueba: atomicidad.
4. **Pantalla del asistente** (D2-A): entrada desde la lista de conflictos del profesional («Hay N reservas que ya no caben») y desde «No vino hoy». Revisar el resultado en el navegador (escritorio y teléfono).
5. **Aviso al paciente** de cada cambio. Revisar primero qué canal ya existe (`EventReservationRescheduled` ya se publica) antes de crear nada.

## Fuera de alcance

Editar la hora «en el lugar» de una reserva; pagos y devoluciones al cambiar de servicio; reagendar desde la reserva en línea del paciente.
