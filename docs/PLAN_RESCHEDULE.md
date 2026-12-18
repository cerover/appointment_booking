# Plan — Cambiar de día una o varias reservas

Estado: **ejecutado, pendiente de aprobación en la vista** (nada publicado: `appointment_booking` y `components` van con `replace` locales). Decisiones D1-A y D2-A tomadas y refinadas (ver «Decisiones»).

## Historias de usuario

1. **Una reserva.** Como recepcionista, si un paciente no puede venir, o el profesional pide otro día, cambio la reserva a otro día y hora sin perder el historial ni el pago.
2. **Varias a la vez.** Como recepcionista, si un profesional cambia su horario de atención o no vino un día, veo todas las reservas afectadas de ese día y las paso a otro día. Puedo moverlas todas o elegir algunas.
3. **No vino el profesional.** Las que no se pueden mover todavía (el paciente no contesta) quedan marcadas, no desaparecen.

## Principio: reutilizar lo que el framework ya tiene

La lista de servicios (`crudview` → `targetlist` → `listselect`) ya resuelve la selección múltiple: casilla por fila, contador «k / N», «seleccionar todo» y pie de acciones. **No se escribe lógica de selección nueva**: la columna de horas del mesón (`deskaside__slots-col`, hoy filas armadas a mano en `ui/deskview.go`) pasa a usar `listselect.Mode`, `RowOf` y `Header`. Solo se amplía `listselect` donde falta algo (etapa 1).

## Lo que ya existe (verificado en el código)

| Pieza | Dónde | Qué falta |
|---|---|---|
| Estados `RESCHEDULED` y `CONFLICTED`, evento `RESCHEDULE` | `fsm.go` | — |
| Crear una reserva que reemplaza a otra: `RescheduledFromId`; la original pasa a `RESCHEDULED` en la misma transacción y se publica `EventReservationRescheduled` | `rule_reservation_create.go`, `service.go` (`rescheduleOriginal`) | La pantalla nunca lo usa para reagendar: solo «Reservar de nuevo» desde el historial |
| Recomputación de conflictos: al cambiar el horario del profesional, las reservas que ya no caben pasan a `CONFLICTED` | `rule_conflict_recompute_create.go`, `rule_work_calendar_*` | — |
| Lectura de las reservas en conflicto de un profesional | `rule_conflicting_reservation_read.go` | La pantalla solo muestra la etiqueta «Conflicto» |
| Columna de horas del mesón: reservas del día y horas libres, con profesional y día ya elegidos | `ui/deskview.go` (`buildBookedSlotRow`, `buildFreeSlotRow`) | Filas a mano, sin casilla ni contador |
| Modo de selección múltiple (casilla, «k / N», seleccionar todo) | `webtyp/components/listselect` | Sin ícono de acción neutra ni filas no seleccionables |
| Cambio de otro campo de una reserva | `rule_reservation_update.go` rechaza todo salvo `status` (`ErrOnlyStatusChanges`) | Es a propósito: **mover = crear la nueva y marcar la original**, no editar la hora |

Conclusión: el modelo ya sabe reagendar; falta la **selección en el mesón** y la **acción en lote**.

## Decisiones

**Dónde vive la selección.** En la columna de horas del mesón, con profesional y día ya elegidos. La pantalla «Reservas» no cambia.

**Un solo camino (refina D1-A y D2-A).** Una reserva es un lote de 1: se marca, se elige el día destino en el calendario del mesón y se revisa la propuesta (hora antigua → hora nueva). Para otra hora se toca un horario libre de esa columna. No hay formulario aparte de día y hora ni lógica de disponibilidad duplicada.

**Qué filas se pueden marcar.** Solo `PENDING`, `CONFIRMED` y `CONFLICTED`. Las demás se ven sin casilla y «seleccionar todo» las salta; el contador «k / N» cuenta solo las movibles.

**Sin operación con nombre** (regla de `AGENTS.md`):
- *Proponer* = modelo de lectura `ReservationMoveProposal` (solo `Read`, sin tabla): recibe ids y día destino, devuelve para cada reserva la hora propuesta o el motivo por el que no cabe. No escribe nada.
- *Confirmar* = **crear** un registro `ReservationMove` (ids + horas aceptadas). Su regla crea las nuevas reservas con `RescheduledFromId` y marca las originales `RESCHEDULED` en una sola transacción; si una falla, ninguna cambia. Las que no caben siguen `CONFLICTED` y aparecen en la lista «sin hora».

## Etapas (cada una deja `gotest` verde)

Antes de cada etapa: commit de respaldo de los repos que se tocan (`appointment_booking`, y `webtyp` en la etapa 1). Cambios con reemplazos pequeños, revisados en vivo con el MCP.

1. **`listselect` (repo `webtyp/components`).** (a) Modo «acción neutra» con ícono de calendario en la casilla, junto a tacho y lápiz. (b) Filas no seleccionables: sin casilla, saltadas por «seleccionar todo» y fuera del contador. Pruebas de comportamiento (conteo, seleccionar todo, orden de `CheckedIDs`). Publicar con `gopush`.
2. **Selección en el mesón.** La columna de horas usa `listselect.Mode`, `RowOf` y `Header`; entrada al modo de selección; pie con «Cambiar de día (N)» con el estilo del pie de servicios; las horas libres siguen funcionando fuera del modo. Revisar en el navegador (escritorio y teléfono).
3. **Proponer.** Modelo de lectura `ReservationMoveProposal`. Pruebas: respeta duración, descanso, bloqueos y sobrecupo; primera hora libre más cercana a la original; nunca dos reservas en la misma hora; motivo claro cuando no cabe.
4. **Confirmar.** Registro `ReservationMove` y su regla. Pruebas: atomicidad (una falla, ninguna cambia); la original queda `RESCHEDULED`, la nueva `PENDING`/`CONFIRMED`; precio y pago se conservan; las que no caben siguen `CONFLICTED`.
5. **Flujo en pantalla.** Tras «Cambiar de día (N)»: elegir día destino en el calendario del mesón → ver propuesta (hora antigua → nueva, tocar un horario libre para cambiarla) → confirmar. Entradas extra: desde «Hay N reservas que ya no caben» (conflictos del profesional) y desde «No vino hoy». Revisar en el navegador (escritorio y teléfono).
6. **Aviso al paciente** de cada cambio. Revisado: ningún evento de reserva tiene hoy un consumidor que avise al paciente (solo `agenda_watch`, que refresca la agenda del profesional). Cada reserva movida publica `EventReservationRescheduled`, igual que un cambio individual; el canal de avisos al paciente es un tema aparte y no se creó aquí.

## Fuera de alcance

Editar la hora «en el lugar» de una reserva; pagos y devoluciones al cambiar de servicio; reagendar desde la reserva en línea del paciente.

## Ajuste tras la revisión en la vista

El pie de la columna de horas ya no es propio del mesón: es `crudfooter` (`webtyp/components`), la misma pieza que dibuja el pie de `crudview`. El mesón solo dice qué significa cada pulsación.

| Botón | Significado en el mesón |
|---|---|
| 🗑 | Cancelar reservas: con una reserva abierta la deja marcada en rojo (segundo toque = confirmar); en modo borrar cancela las marcadas (`Update` de estado a `CANCELLED`, un solo llamado). |
| ＋ / ↺ | Sin reserva abierta está apagado (las reservas nuevas nacen al tocar una hora libre); con una abierta o en un modo es ↺ (deshacer / salir). |
| ✏ | Cambiar de día: se marcan reservas, se elige el día en el calendario (propuesta) y ✏ confirma. Se enciende solo cuando la propuesta tiene al menos una hora. |
| ✔ | Guardar la reserva abierta (antes «Guardar reserva» en la tarjeta izquierda). Ocupa el lugar de ✏ mientras hay una reserva abierta. |

La selección queda fija desde que se pide la propuesta hasta confirmar o salir. Al pasar el cursor cada botón dice qué hace en ese momento.

## Cambio de profesional en el traslado (2026-12-18)

La propuesta y la orden aceptan `target_staff_id` (vacío = cada reserva sigue con su profesional). **Todo o nada:** si el profesional destino no ofrece el servicio de alguna reserva del lote, la lectura se rechaza entera con `ErrStaffLacksService`; no hay propuestas a medias. En el mesón el selector «Mismo profesional» aparece al revisar la propuesta y lista solo a quienes ofrecen todos los servicios del lote; si el servidor rechaza uno, la propuesta vuelve a como estaba. La reserva nueva queda con la oferta del profesional destino y conserva precio y pago de la original. Historia: `H-BOOKING-05` (pendiente, `appointment_booking/stories`).
