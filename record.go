package redstone

// The change recorder: an engine's debug tools can ask a System to keep, for its last
// evaluation, which components changed and in which order. It is off unless Record turned it
// on, and then costs one append into a buffer made once per changed component.

// Phase is the part of an evaluation a recorded change happened in.
type Phase uint8

const (
	// PhaseProducer is the second phase: producers and capacitors (torches, repeaters,
	// comparators, pulses) take their new strength.
	PhaseProducer Phase = iota + 1
	// PhaseOther is the third phase: everything else (wire, consumers, rails) takes its
	// new strength.
	PhaseOther
	// PhaseLock is the last phase: repeaters lock or unlock by their side inputs.
	PhaseLock
)

// String is the phase's name: "producer", "other" or "lock".
func (p Phase) String() string {
	switch p {
	case PhaseProducer:
		return "producer"
	case PhaseOther:
		return "other"
	case PhaseLock:
		return "lock"
	}
	return "none"
}

// Change is one component that changed in an evaluation.
type Change struct {
	// Pos is where the component is.
	Pos Pos
	// Phase is the phase it changed in.
	Phase Phase
	// Strength is its strength right after the change, as Component.Strength gives it.
	Strength int16
}

// recorder is a System's record of its last evaluation's changes.
type recorder struct {
	// on says the System records.
	on bool
	// changes are the last evaluation's changes in the order they happened, at most
	// cap(changes) of them; the buffer is made by Record and reused.
	changes []Change
	// dropped is how many changes of the last evaluation did not fit.
	dropped int
	// round counts the evaluations recorded since Record turned recording on.
	round uint64
}

// Record makes the System keep up to limit changes of each evaluation from the next one on
// (Changes), replacing the ones before; 0 or less stops recording and drops what was kept.
// Asking again with the same limit changes nothing. While it records, EvaluateParallel
// evaluates on the calling goroutine, so the order kept is Evaluate's; the result is the same
// either way. Recording does not follow components through Merge or SplitOff: the System
// asked keeps recording what it holds.
func (g *System) Record(limit int) {
	if limit <= 0 {
		g.rec = recorder{}
		return
	}
	if g.rec.on && cap(g.rec.changes) == limit {
		return
	}
	g.rec = recorder{on: true, changes: make([]Change, 0, limit)}
}

// Recording reports whether Record turned recording on.
func (g *System) Recording() bool { return g.rec.on }

// Changes returns the components that changed in the last evaluation, in the order they did:
// a component whose evaluation told its block, whose strength changed, or a repeater whose
// lock changed. A source the engine set between evaluations (a lever, a button) changed
// outside the evaluation and is not listed; what it feeds is. dropped is how many more changed than Record's limit kept, and round counts
// the evaluations recorded so far, so a caller can tell a new one. The slice is the System's
// own and is overwritten by the next evaluation. Nothing is returned while recording is off.
func (g *System) Changes() (changes []Change, dropped int, round uint64) {
	return g.rec.changes, g.rec.dropped, g.rec.round
}

// begin starts the record of a new evaluation.
func (r *recorder) begin() {
	r.changes, r.dropped = r.changes[:0], 0
	r.round++
}

// add records that c changed in the phase with the bit phase, if there is room.
func (r *recorder) add(c *Component, phase uint8) {
	if len(r.changes) == cap(r.changes) {
		r.dropped++
		return
	}
	p := PhaseOther
	switch phase {
	case phaseProducer:
		p = PhaseProducer
	case phaseLock:
		p = PhaseLock
	}
	r.changes = append(r.changes, Change{Pos: c.pos, Phase: p, Strength: c.Strength()})
}
