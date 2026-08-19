# hammer-moc

Method-of-characteristics (MOC) water hammer solver for a single constant-area
pipe. Given pipe length, wave speed, initial velocity, reservoir head and a
valve closing law, it marches the C+ / C- characteristic grid in time and along
the pipe, reports the valve-head history summary, the peak valve head and its
ratio to the Joukowski surge `a V0 / g`.

The grid is matched: `a dt / dx = 1` (Courant), enforced by construction and
rejected otherwise. Friction is the steady quadratic term linearized on the
characteristics: `R v|v| Δx/(2gD)` added with the correct sign on C+ and the
downstream boundary, subtracted on C-. Upstream is a fixed reservoir head;
downstream is the valve orifice equation `V = Cd(τ) √(2gH)` solved in closed
form with the C+ characteristic.

## Build

```bash
go build .
go test ./...
```

## Usage

```bash
go run . run example/instant.json
go run . run example/slow.json
cat example/instant.json | go run . run
```

Input JSON:

```json
{
  "length": 1000,
  "diameter": 0.5,
  "wave_speed": 1000,
  "friction": 0.02,
  "reservoir_head": 50,
  "initial_velocity": 1.5,
  "close_time": 0.1,
  "segments": 20
}
```

The valve closes linearly from its steady-state opening (derived from
`V0^2/(2gH)` unless `initial_opening` is given) to zero over `close_time`.
Output lists peak valve head, time of peak, Joukowski reference, the
peak/Joukowski ratio, wave period `4L/a`, second-peak time and final valve
state.

## Validation

Non-positive length/diameter/wave speed, negative close time, missing
reservoir head or initial velocity, a non-matched grid, and exceeding the step
limit are all rejected with a message on stderr and a non-zero exit code.
