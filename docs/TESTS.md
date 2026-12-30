# Pruebas de appointment-booking

Se corren con `gotest` (vet, estilo, carrera, pruebas y wasm). Los tests viven en [tests/](../tests) y llaman al módulo como
lo hace una pantalla: por `crud.LoopbackActingAsWithQueue(nil, "u1", &callQueue{}, mod)` y `router.Operation`, nunca por
funciones internas. El doble de la cola de llamadas externas es [queue_double_test.go](../tests/queue_double_test.go).

| Test | Rule |
|---|---|
| [TestMount_MatchesDefinition](../tests/reservation_test.go) | Lo declarado en `Definition` coincide con lo implementado (`crud.Mount` devuelve `nil`) |
| [TestReservation_PublishesChange](../tests/reservation_test.go) | Una escritura permitida publica un `*crud.Change` en su tópico |
| [TestReservation_NoDoubleBooking](../tests/reservation_test.go) | Dos reservas de la misma hora: la segunda se rechaza y queda una fila |
| [TestReservation_CreatorFromCaller](../tests/reservation_test.go) | Un `creator_user_id` del cliente se rechaza; sin él, el creador es quien llama |
| [TestReservation_StatusTransitions](../tests/reservation_test.go) | Una transición inválida se rechaza y el estado no cambia; una válida se aplica |
| [TestReservation_NoteEditedAlone](../tests/reservation_test.go) | La observación se edita sola o junto al estado sin tocar el resto; cualquier otro campo se rechaza |
| [TestMoveProposal_KeepsTheTimeOfDayAndNeverOffersTheSameHourTwice](../tests/reservation_move_test.go) | Al pasar varias reservas a otro día, cada una recibe la hora libre más cercana a la suya y nunca dos la misma |
| [TestMoveProposal_SaysWhyAReservationDoesNotFit](../tests/reservation_move_test.go) | Si el profesional no atiende ese día, la propuesta no trae hora y dice el motivo |
| [TestMoveProposal_RefusesReservationsThatCannotBeMoved](../tests/reservation_move_test.go) | Una reserva cancelada (o terminada) no se puede mover: la propuesta lo dice |
| [TestMoveConfirm_CreatesTheNewOnesAndMarksTheOriginals](../tests/reservation_move_test.go) | Confirmar crea las reservas nuevas, deja las originales en `RESCHEDULED`, conserva paciente y precio y avisa |
| [TestMoveConfirm_IsAllOrNothing](../tests/reservation_move_test.go) | Si una de las horas no cabe, no cambia ninguna reserva ni se crea ninguna |
| [TestMoveConfirm_AllowsAnotherHourOfTheSameDay](../tests/reservation_move_test.go) | Se puede pasar una reserva a otra hora del mismo día |
| [TestMoveProposal_ToAnotherProfessionalUsesTheirSchedule](../tests/reservation_move_test.go) | Pasar a otro profesional propone horas de la agenda de ese profesional |
| [TestMoveProposal_RefusesAWholeBatchWhenTheProfessionalLacksTheService](../tests/reservation_move_test.go) | Si el profesional destino no ofrece el servicio de alguna reserva, se rechaza todo el lote (no hay propuesta a medias) |
| [TestMoveConfirm_ToAnotherProfessionalCreatesTheReservationOnTheirOffer](../tests/reservation_move_test.go) | Confirmar el traslado a otro profesional deja la reserva nueva con la oferta de ese profesional y la original RESCHEDULED |
| [TestOverbooking_OwnPermission](../tests/reservation_test.go) | El sobrecupo pasa por `reservation_overbooking` hasta el tope del día; por `reservation` no |
| [TestOnline_HoldThenProcess](../tests/online_test.go) | La reserva online retiene la hora y `Process` resuelve paciente y pago en la petición |
| [TestOnline_WithoutPaymentsPort](../tests/online_test.go) | Sin puerto de pagos el registro queda `done`, con paciente y sin `payment_url` |
| [TestOnline_PaymentFailureKeepsHold](../tests/online_test.go) | Si el pago falla, la cola guarda la causa, el registro sigue `pending` y la hora sigue retenida |
| [TestOnline_NotReadableOverTheNetwork](../tests/online_test.go) | `online_reservation` (nombre, documento, contacto) no se lee por la red |
| [TestOnline_PaymentIdCannotBeGuessed](../tests/online_test.go) | El id del pago online es aleatorio (128 bits, cabe en la orden de Webpay) y no es el id de la cola |
| [TestOnlineReceipt_ShownOnceWithoutThePerson](../tests/online_test.go) | El comprobante de la vuelta del pago responde la hora reservada una sola vez y no lleva datos de la persona |
| [TestOnlineReceipt_UnknownIdAnswersNothing](../tests/online_test.go) | Un id vacío, el de la reserva o uno adivinado no abren ningún comprobante |
| [TestForwardingOperationsGone](../tests/reservation_test.go) | `booking_patient` ya no está montada |
| [TestExpiry_RecordsCount](../tests/reservation_test.go) | `reservation_expiry` vence las `PENDING` pasadas y guarda cuántas |
| [TestBlockDelete_ConflictsTheReservation](../tests/schedule_test.go) | Borrar el bloque que cubría una reserva la deja en `CONFLICTED` |
| [TestBlockCreate_ReleasesTheConflict](../tests/schedule_test.go) | Crear un bloque que la cubre la devuelve a su estado anterior |
| [TestExceptionCreate_ConflictsAndDeleteReleases](../tests/schedule_test.go) | Una excepción `HOLIDAY` la pone en conflicto; borrarla la libera |
| [TestConflictRecompute_CountsChanges](../tests/schedule_test.go) | La orden `conflict_recompute` cuenta lo que cambió |
| [TestAvailability_ExcludesBookedSlot](../tests/service_test.go) | Una hora reservada deja de ofrecerse |
| [TestBookableSlot_StaffWithoutServiceJoinsAllServices](../tests/service_test.go) | Con solo el profesional se unen las horas de todos sus servicios sin repetir un inicio y la reservada sale tomada; sin servicio ni profesional se rechaza |
| [TestBlockCreate_RejectsOverlap](../tests/service_test.go) | Un bloque que se solapa con otro del día se rechaza |
| [TestBookableServices_PriceOverrideWins](../tests/service_test.go) | El precio de la configuración gana al de lista |
| [TestCharge_PendingReservationIsPayable](../tests/service_test.go) | Una reserva `PENDING` con precio es cobrable |
| [TestConfirmPaidReservation_IsIdempotent](../tests/service_test.go) | Confirmar dos veces el mismo pago es seguro; otro pago se rechaza |
| [TestImportReservation_TwiceLeavesOneRow](../tests/service_test.go) | Importar dos veces deja una fila; un `PENDING` se rechaza |
| [TestTenantIsolation_OtherTenantRejected](../tests/service_test.go) | Otro tenant no puede leer la reserva |
| [TestFSM](../tests/fsm_test.go) | La máquina de estados y sus transiciones |
| [TestErrorStrings](../tests/errors_test.go) | Los textos de error no cambian sin aviso |
| [TestSlotsAcrossDST](../tests/timezone_test.go) | Las horas se mantienen a través del cambio de horario de verano |
| [TestNightBookingInItsDay](../tests/timezone_test.go) | Una reserva de noche cae en su día local |
| [TestSeed_LoadPopulatesServicesAndReservations](../tests/seed_test.go) | La semilla crea servicios y reservas |
| [TestDemo_EveryCaseOpens](../tests/demo_test.go) | Cada caso de la demo (`seed.Demo`) abre en el navegador y muestra sus pantallas |
| [TestMigrate_CreatesEveryTableInOrder](../migrate/migrate_test.go) | Las nueve tablas, en orden de dependencia |
| [TestMigrate_NoCompilerIsAnError](../migrate/migrate_test.go) | Sin compilador de SQL, `Migrate` devuelve un error y no termina en silencio. |
| [TestActiveByStaff_StatusesWithoutCancelled](../tests/agenda_watch_test.go) | La agenda activa por profesional excluye reservas canceladas. |
| [TestWatchStaffAgenda_ReportsCreateAndStatusChange](../tests/agenda_watch_test.go) | El observador de agenda notifica creaciones y cambios de estado. |
| [TestDeskCSSValidates](../tests/desk_test.go) | Las hojas `widgetstyle` del panel único de recepción (`DeskView` y `DeskAside`) validan sin errores. |
| [TestPatientReservationHistoryAndDeskOrigin](../tests/desk_test.go) | El historial del paciente devuelve sus reservas más recientes primero sin datos clínicos y `DeskReservation` expone origen (`ONLINE`/`COUNTER`), especialidad y servicio. |
| [H-BOOKING-04](../stories/h_booking_04_desk_history_and_filters.go) | Recepción filtra en el panel único v3, escribe nota interna (fuera del comprobante), vuelve a reservar desde el historial del paciente («Reservar de nuevo →») y edita la observación desde el ⋮ de la fila con el cursor ya dentro del campo. 🔴 pendiente de aprobación de usabilidad: cae en el paso 1 en `fill desk-internal-note` (tras elegir el paciente la reserva queda «Pendiente» y la nota interna ya no se muestra). Los pasos de piezas (selector de servicio, calendario, paciente) ya pasan con los conductores de `components/drive`. |
| [TestSync_ReservationsAreTodaysOfTheProfessional](../tests/sync_test.go) | baja la agenda de hoy del profesional y sus pacientes son los de esas reservas |
| [TestVoucher_TimeHasItsOwnLine](../tests/desk_test.go) | El comprobante muestra la hora en su propia línea, debajo de la fecha, y sin hora elegida dice que falta elegirla |
| [TestDeskView_ActivateRendersVoucher](../tests/desk_test.go) | `DeskView.Activate` renderiza el comprobante en el `mediaviewer` embebido (`<iframe>`). |
| [TestDeskView_ClearPatientCallsReset](../ui/desk_wasm_test.go) | «Limpiar paciente» en recepción vacía el paso del paciente (`PatientStep.Reset`) una sola vez. |
| [TestDeskView_SaveSlotTakenShowsTranslatedWarning](../ui/desk_wasm_test.go) | Guardar un horario que otro ya tomó muestra el aviso traducido, no el error crudo. |
| [TestDayIndex_SameDateAsTheZoneAcrossDaylightChange](../ui/dayindex_wasm_test.go) | El índice de días da la misma fecha que la zona horaria para cada instante de 4 meses, incluido el cambio de hora. |
| [TestReservation_CreateHonorsDeskStatus](../tests/reservation_test.go) | recepción puede crear la reserva ya confirmada (`CONFIRMED`), rechaza transiciones inválidas desde `PENDING` y la reserva en línea siempre entra `PENDING`. |
| [TestOnlineBookingTemplate_DrawsBookingLinkWhenConfigured](../tests/section_template_test.go) | OnlineBookingTemplate dibuja el enlace público de reservas y el texto Markdown en el sitio público cuando hay dirección configurada. |
| [TestDeskView_CalendarStaysOnTheMonthWhenHoursArrive](../ui/desk_wasm_test.go) | Al llegar horas nuevas, el calendario de recepción sigue en el mes que se estaba mirando y no vuelve al de hoy. |
