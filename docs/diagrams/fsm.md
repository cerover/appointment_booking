# FSM Diagram — appointment-booking

Finite State Machine for `Reservation.Status`. All transitions are enforced by `fsm.go`.
Terminal states (double circle) have no outgoing transitions.

```mermaid
flowchart TD
    START([●]) --> BOOKED[BOOKED]

    BOOKED -->|ARRIVE| WAITING[WAITING]
    BOOKED -->|START| IN_CARE[IN_CARE]
    BOOKED -->|COMPLETE| COMPLETED((COMPLETED))
    BOOKED -->|CANCEL| CANCELLED((CANCELLED))
    BOOKED -->|NO_SHOW| NO_SHOW[NO_SHOW]
    BOOKED -->|EXPIRE| EXPIRED((EXPIRED))
    BOOKED -->|RESCHEDULE| RESCHEDULED((RESCHEDULED))
    BOOKED -->|CONFLICT| CONFLICTED[CONFLICTED]

    WAITING -->|START| IN_CARE
    WAITING -->|COMPLETE| COMPLETED
    WAITING -->|CANCEL| CANCELLED
    WAITING -->|RESCHEDULE| RESCHEDULED

    IN_CARE -->|COMPLETE| COMPLETED
    NO_SHOW -->|ARRIVE| WAITING
    NO_SHOW -->|START| IN_CARE
    CONFLICTED -->|RESOLVE| BOOKED
    CONFLICTED -->|CANCEL| CANCELLED
```

## State descriptions

| State | Meaning | Terminal |
|---|---|---|
| `BOOKED` | Has the slot, not here yet | No |
| `WAITING` | Arrived and waiting | No |
| `IN_CARE` | Being attended | No |
| `COMPLETED` | Attended | Yes |
| `NO_SHOW` | Did not come; reception can correct it by marking the arrival | No |
| `CANCELLED` | Cancelled by staff or patient | Yes |
| `EXPIRED` | Online booking not paid before its hold ran out | Yes |
| `RESCHEDULED` | Superseded by a new reservation, distinct from `CANCELLED` for audit | Yes |
| `CONFLICTED` | The current schedule no longer covers this appointment; only a recomputation marks or clears it | No |

Whether the patient is coming (`patient_reply`) and whether they paid (`PaymentId`) are separate questions and never
change the state. Every change writes a `reservation_change` line. The day close (`CloseElapsedReservations`) writes
`EXPIRE`, `NO_SHOW` and `COMPLETE` as the system actor.
