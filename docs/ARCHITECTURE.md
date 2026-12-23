# Arquitectura de appointment-booking

> `AGENTS.md` (raíz del repositorio) es la autoridad sobre qué puede importar este módulo.

## 1. Alcance del Dominio

El módulo `appointment-booking` gestiona el ciclo de vida completo de una cita de servicio agendada. Es responsable de:
- Configurar qué servicios ofrece cada miembro del personal (duración, precio, tiempo de amortiguación o buffer).
- Definir la disponibilidad del personal mediante **bloques** (semanales y datados) y excepciones puntuales (feriados, horarios especiales, intervalos bloqueados), delimitados por la ventana utilizable del establecimiento.
- Calcular horas libres y crear reservas sin doble reserva (la regla corre dentro de la transacción).
- Aplicar las transiciones de estado de las reservas mediante una Máquina de Estados Finitos (FSM), incluyendo un estado `CONFLICTED` para citas que el horario actual ya no cubre.

## 2. Entidades Principales

- **`EmployeeServiceConfig` (`EmployeeServiceConfigModel`):** Mapea a un miembro del personal con un ítem de servicio, definiendo duración, tiempo de amortiguación (buffer) y anulación de precio. Es la fuente de verdad para la granularidad de los huecos. A diferencia de `Reservation`, esta tabla no contiene campos de auditoría ni instantáneas internas no editables; cada columna excepto `id` y `tenant_id` es legítimamente editable por un usuario, por lo que lleva widgets `input.*` directamente en `EmployeeServiceConfigModel` sin requerir un tipo separado de proyección de formulario.
- **`Reservation`:** La cita en sí (fila persistida en BD). Almacena instantáneas (snapshots) de personal, servicio, precio y moneda al momento de la creación para auditabilidad financiera — estos nunca cambian incluso si los datos de origen se modifican posteriormente. También rastrea `StatusBeforeConflict` para que una cita en conflicto pueda ser restaurada exactamente al estado que tenía antes del conflicto.
- **`ReservationForm` (`ReservationFormModel`):** La proyección de formulario de una reserva distinta de `Reservation`. `Reservation` contiene 22 campos (instantáneas, revisión, auditoría) con tipos base; `ReservationForm` expone los 6 campos visibles al mostrador (`id`, `client_id`, `day`, `hour`, `notes`, `status`) utilizando widgets `input.*` para que los generadores de formularios UI puedan construir formularios de creación sin exponer campos internos o de auditoría.
- **`WorkCalendarConfig`:** Una fila por miembro del personal. Única fuente de verdad para la zona horaria IANA del calendario del personal. Debe existir antes de que se puedan guardar bloques.
- **`WorkCalendarBlock`:** Una fila por bloque de tiempo de trabajo. Un día puede contener varios — "mañana 09:00–13:00, tarde 15:00–19:00" son dos filas, y el descanso para almorzar es la **brecha entre ellos** (deliberadamente no hay columna de descanso). `specific_date == 0` significa que el bloque es SEMANAL (aplica a `day_of_week`); `specific_date > 0` significa que el bloque es DATADO (aplica solo a esa fecha y **abre** el día incluso si ningún bloque semanal cubre ese día de la semana — cómo un profesional irregular marca los días que trabaja). No contiene zona horaria — la hereda de `WorkCalendarConfig`.
- **`WorkCalendarException`:** Anulaciones puntuales para una fecha específica: `HOLIDAY` (sin disponibilidad), `SPECIAL_HOURS` (estrecha un día que cubre un bloque), o `BLOCKED` (intervalo restado de las ventanas disponibles).

Este módulo posee el esquema de sus diez tablas (las cinco anteriores más `reservation_overbooking`, `reservation_move`, `online_reservation`,
`reservation_expiry` y `conflict_recompute`, las órdenes de §3). La migración es el subpaquete `migrate` (`migrate.Migrate`),
un paso de despliegue y no del constructor.

## 3. Quién decide qué: reglas del módulo, persistencia del framework

El módulo **declara** en [definition.go](../definition.go) (`Allow`, `Rules`, `ExternalCalls` por entidad) y escribe solo
**reglas de dominio** (`rule_<entidad>_<verbo>.go`). `crud` hace lo demás.

| Lo hace `crud` (el módulo no lo escribe) | Lo decide el módulo (una regla) |
|---|---|
| id, `tenant_id`, `revision`, `updated_at`; la transacción; cuerpos de crear/actualizar/borrar; «no existe»; lectura paginada; permisos y eventos `*crud.Change` | Hora libre dentro de la transacción: sin doble reserva ([rule_reservation_create.go](../rule_reservation_create.go)) |
| Validar esquema, campos `ServerOnly` y límites antes de llamar a la regla | Quién crea es quien llama; precio y duración congelados (snapshots) |
| Registrar y ejecutar una llamada externa (`WaitForReply`, reintentos) | Qué transición de estado permite la [FSM](diagrams/fsm.md) |
| | Recalcular conflictos al crear o borrar un bloque o una excepción |

Una acción con permiso propio es un **registro creado** en su tabla (`reservation_overbooking`, `reservation_move`, `reservation_expiry`,
`conflict_recompute`, `online_reservation`) o un **modelo de lectura** (`bookable_slot`, `reservation_move_proposal`…): no hay operaciones por verbo.

- **Lectura de tabla:** `Search(a, filter, m)` solo agrega condiciones (`staff_id` del filtro). El filtro es la propia entidad (D52).
- **Reserva online:** `online_reservation.Create` retiene la hora (PENDING, `HoldUntil`) y pide la llamada `Process`, que resuelve al paciente
  y empieza el cobro en la misma petición; si falla, la reserva sigue retenida y el registro sigue `pending`. El id del pago es aleatorio
  (`PaymentIdBytes`): vuelve en la URL de la pasarela y abre el comprobante `online_receipt` una sola vez, como la página de éxito de Stripe o
  el comprobante de Webpay. Nada del visitante se guarda en el navegador.
- **Conflictos:** `recomputeConflictsFor` ([service.go](../service.go)) reevalúa las reservas futuras del rango contra la agenda **actual**, con la
  misma `availableRanges` que la disponibilidad (anti-deriva). Las reglas de bloque y excepción lo corren dentro de su transacción sumando el cambio
  que `crud` todavía no escribió (`scheduleChange`). Los eventos de dominio se publican desde la regla, antes del commit (decisión conocida).
- **Datos de otros módulos:** solo por las [interfaces](../interfaces.go) de `Deps` (`StaffReader`, `CatalogReader`, `PatientDirectory`, `OpeningHours`,
  `PaymentGateway`), con tipos simples; ningún import de otro módulo, ni en `ui/` ni en `seed/` ni en las pruebas.
- **Pantallas:** `ui.Screens(deps, ui.Steps{...})`. Los pasos «paciente» y «cobro» los implementa la app con la `ui` de cada módulo ([steps.go](../ui/steps.go)).
- **Instante UTC único + zona inyectada:** `reservation_time` es un instante UTC; los bloques son minutos locales (`540 = 09:00`) que `Deps.Zone`
  convierte con `zone.At(fecha, minutos)`; así el horario de verano no duplica campos ([TIEMPO.md](TIEMPO.md)).
- **Sin RBAC aquí:** `crud` comprueba el permiso de cada entidad; el módulo solo guarda quién actuó (`creator_user_id`, `updated_by`).

## 4. Máquina de Estados Finitos (FSM)

Las transiciones se aplican en código ([fsm.go](../fsm.go)), sin tabla `reservation_status`. Ver [diagrama FSM](diagrams/fsm.md).

- `RESCHEDULED` es un estado terminal distinto de `CANCELLED`: conserva la traza de auditoría.
- Recepción puede crear la reserva ya confirmada (`CONFIRMED`); la reserva en línea siempre entra pendiente (`PENDING`).
- `EXPIRED` lo escribe la orden `reservation_expiry` (un programador externo la crea); el módulo no lanza goroutines.
- `CONFLICTED` **no** es terminal: un recálculo entra a él desde `PENDING`/`CONFIRMED` cuando la agenda ya no cubre la cita y sale
  restaurando lo que guardó `StatusBeforeConflict`. Por qué un día está cerrado no es asunto del módulo (neutralidad heredada de `time.DayLimits`).

## 5. Cálculo de Disponibilidad

Los horarios libres se derivan en tiempo de consulta de la intersección de:
- La ventana utilizable del establecimiento (`OpeningHours.DayLimits`, resuelta una vez a `time.Unlimited()` cuando `Deps.Hours` es nil). Un edificio cerrado cierra a todos antes de consultar a cualquier profesional.
- Por día, **bloques datados primero** (ABREN su día independientemente de si la plantilla semanal cubre el día de la semana), luego **bloques semanales** activos para ese día de la semana — cada uno recortado a la ventana del establecimiento.
- Excepciones puntuales aplicadas sobre esas ventanas: `HOLIDAY` anula el día, `SPECIAL_HOURS` lo estrecha a una sola ventana, `BLOCKED` resta un intervalo de las ventanas del día.
- Reservas no terminales existentes (bloquean intervalos ocupados incluyendo tiempo de amortiguación o buffer).

Prioridad de excepciones: `HOLIDAY` > `SPECIAL_HOURS` > `BLOCKED`.

`bookable_slot` responde las horas de un servicio (de un profesional o de todos los que lo ofrecen) o, sin servicio y con
profesional, las de **todos** sus servicios unidas sin repetir un inicio; sin servicio ni profesional se rechaza
(`ErrMissingArgs` en `service_id`). Con `include_taken` y un profesional fijo agrega una vez sus horas reservadas; sin
servicio, cada una lleva la oferta de su reserva.

En el panel de recepción el calendario marca la ocupación en cuanto hay profesional, con o sin servicio (sin servicio la
lista del día muestra sus reservas pero no horas libres: reservar pide servicio). Los feriados del establecimiento
(`closure_option`, desde hoy hasta `calendarMonths`) se leen una vez al abrir la pantalla y se pintan en rojo con el
título «Feriado».

## 5b. Panel de recepción: el servicio elegido

En el panel de recepción (`ui/deskview.go`) el servicio se elige en un selector cuyas opciones se cortan a 30 caracteres
(`selectsearch`). Por eso, apenas se elige, el servicio aparece **entero** en una línea propia bajo los selectores:
`nombre · duración · precio` (`offerLine`, parte `service-line` del aside). Las historias lo comprueban con
`stories.ExpectServiceOnDesk` (H-CATALOG-01).

## 5c. Panel de recepción: acciones sobre una reserva

Cada reserva del día es una tarjeta de alto fijo: la hora sola a la izquierda, centrada; a su lado tres líneas (nombre / servicio · profesional / icono `icons/note` y la observación, o solo el icono); el ⋮ a la derecha, centrado; la condición y las etiquetas (online, pagada, sobrecupo) flotan en el borde inferior derecho, como el RUT en Pacientes, sin tapar texto. El texto largo se corta con «…» y el RUT no se muestra (está en el comprobante y la cabecera del paciente). Un clic en cualquier parte de la tarjeta, menos el ⋮, abre la reserva. Todo lo que se hace sobre una reserva existente ocurre en su fila:

- **⋮** (`rowmenu`): la condición (solo los estados a los que la máquina de estados deja pasar), «Agregar/Editar observación» (abre el campo en la tercera línea, con el cursor), «Seleccionar varias…» y «Eliminar» (solo si el estado se puede anular).
- **Cambiar día u hora…** (⋮, solo reservas vivas: pendiente, confirmada, en conflicto): entra al mismo traslado que «varias» con esa reserva sola, resaltada en ámbar; las demás tarjetas pierden la casilla y quedan al 42 % (`widget.Receded`). Los filtros pasan a la especialidad, el servicio y el profesional de la reserva, así el calendario muestra solo los días que ese profesional atiende y su ocupación, y una hora libre del día que se ve es destino directo. Tocar un día del calendario propone la hora y lista las horas libres de ese día con el servicio y el profesional de la reserva (o el elegido en «Mismo profesional»); tocar una hora (también una hora libre del día que se ve) solo la propone: la fila dice «10:30 → 11:00» bajo «Pasar al mié 23…» y el ✔ del pie confirma, igual que con varias. Al confirmar queda 6 s «DESHACER» (`undobar`) y después se envía una fila `reservation_move` por reserva (reserva, id nuevo, hora nueva, profesional) en una sola llamada: `crud` las crea en una transacción, si una no cabe ninguna cambia. Un fallo dice qué no se hizo («No se pudo cambiar la reserva»; «… esa hora se ocupó mientras tanto»), no el texto del servidor. La casilla marcada del modo lleva el calendario (`listselect.Mode.Mark`), no el lápiz.
- **Cambiar la condición o eliminar** se ve al instante y se envía al servidor a los 6 s (la barra `components/undobar` del framework); «Deshacer» descarta el cambio pendiente porque la máquina de estados no devuelve una reserva anulada o atendida a su estado anterior. Un segundo cambio antes del plazo guarda el primero. Una reserva anulada sin observación no se dibuja; con observación queda atenuada como «Anulada». En la base nunca se borra.
- **Observación**: solo desde el ⋮ la tercera línea se vuelve un campo, que se guarda al salir de él o con Enter; `Reservation.Update` acepta `Notes` además de `Status`, nada más.
- **Modo «varias»**: la casilla toma el lugar del ⋮ (`listselect` `ApplyRowInFlow`); se marca una por una o con el «todas» de la cabecera, y la acción en lote (eliminar, cambiar de día) es la del pie, que solo se ve cuando hay algo que confirmar (reserva nueva, propuesta de cambio de día).
- La columna izquierda nunca muestra observación ni condición: una reserva nueva nace «Pendiente» y sin observación, y ambas se cambian desde el ⋮ de su fila, igual que en una existente.
- Paciente elegido: la cabecera muestra solo nombre y edad (la da el paso de pacientes, `PatientStepDetail`) con «Editar» y «×» a la derecha, y al pie, en su propia fila para que su panel use el ancho de la tarjeta, «Historial (N)»; el RUT y el teléfono no se repiten porque están en el comprobante, debajo. «Editar» abre en la columna izquierda la ficha oficial del paciente por `d.OpenRecord(module, id, onSaved, onCancel)`: cada campo se guarda al escribirlo y «Listo» vuelve al comprobante con el nombre y la edad al día.
- Paciente nuevo: «+ Agregar» del buscador (o «Paciente nuevo» sin buscador) abre en la columna izquierda el formulario oficial de alta del módulo de pacientes por `d.OpenForm(module, start, onSaved, onCancel)`, con el RUT escrito; «Cancelar» vuelve al comprobante y «Listo» elige al paciente creado. La demo, sin módulo de pacientes real, usa un formulario de reemplazo en `seed/demo.go`.

## 6. Documentos Relacionados

- [Diagrama de Base de Datos](diagrams/database.md)
- [Diagrama FSM](diagrams/fsm.md)
- [Diagramas de Secuencia](diagrams/sequence.md)
- [Pruebas](TESTS.md)

## Importar historia

`ImportReservation` almacena una reserva de un sistema anterior con su propio id, fecha y estado. Comprueba lo que comprueba `CreateReservation` sobre los datos: el id, el inquilino, un estado y origen conocidos, que el cliente, el profesional y el servicio existen, y que existe la configuración (activa o no: un historial puede ser inactivo). Sin embargo, omite deliberadamente todas las reglas en vivo: no requiere un espacio libre, no obliga a un inicio `PENDING`, no tiene reserva, no emite eventos, y no abre su propia transacción (el importador ya ejecuta dentro de una).

Ejemplo:
```go
r, err := booking.ImportReservation(Reservation{Id: "1650000000000000000", TenantId: t, ClientId: p,
	EmployeeServiceConfigId: cfg, ReservationTime: int64(start), Status: StatusCompleted, Origin: OriginCounter})
```

Cómo se guardan la fecha y la hora (UTC, textos locales, horario de verano): [TIEMPO.md](TIEMPO.md).
