package redstone

import "slices"

// State is what one component remembers from one evaluation to the next, with what tells which
// component it is: an engine that takes a chunk's circuits out of the graph (TakeChunks) keeps
// it, and gives it back when it makes the components again from the blocks (Component.Restore),
// so they go on where they stopped. The links are not in it: they are found again.
type State struct {
	// Pos, Kind and Direction are the component's own.
	Pos       Pos
	Kind      Kind
	Direction Face

	strength, previous, next int16
	cached, flips            int8
	burn                     int16
	rear, left, right        int8
	rearSignal, sideSignal   int8
	inputs                   [5]uint8
	flags                    uint16
}

// stateFlags are the fields State.flags holds, bit i the i-th.
func (c *Component) stateFlags() [16]*bool {
	return [...]*bool{
		&c.first, &c.needsUpdate, &c.directlyPowered, &c.viaDirect, &c.pulseOn, &c.on, &c.half, &c.changed,
		&c.nextOn, &c.nextHalf, &c.burned, &c.input, &c.locked, &c.lastIn, &c.alt, &c.dirty,
	}
}

// State returns what the component remembers now.
func (c *Component) State() State {
	s := State{
		Pos: c.pos, Kind: c.kind, Direction: c.dir,
		strength: c.strength, previous: c.previous, next: int16(c.next), //nolint:gosec // strengths are small
		cached: small(c.cached), burn: int16(min(c.burn, 1<<14)), flips: small(c.flips),
		rear: small(c.rear), left: small(c.left), right: small(c.right),
		rearSignal: small(c.rearSignal), sideSignal: small(c.sideSignal),
	}
	for i, v := range c.inputs {
		s.inputs[i] = uint8(v) //nolint:gosec // 0 to 3
	}
	for i, f := range c.stateFlags() {
		if *f {
			s.flags |= 1 << i
		}
	}
	return s
}

// small is v kept in a byte: strengths are 0 to 15, -1 for none, and a repeater compares its
// flips with its delay, at most 3.
func small(v int32) int8 {
	return int8(max(-128, min(v, 127))) //nolint:gosec // clamped
}

// Restore gives the component what an earlier one at its place remembered, and reports whether
// it did: one of another kind or direction is another block and keeps its own.
func (c *Component) Restore(s State) bool {
	if c.kind != s.Kind || c.dir != s.Direction || c.pos != s.Pos {
		return false
	}
	c.strength, c.previous, c.next = s.strength, s.previous, int32(s.next)
	c.cached, c.burn, c.flips = int32(s.cached), int32(s.burn), int32(s.flips)
	c.rear, c.left, c.right = int32(s.rear), int32(s.left), int32(s.right)
	c.rearSignal, c.sideSignal = int32(s.rearSignal), int32(s.sideSignal)
	for i, v := range s.inputs {
		c.inputs[i] = int32(v)
	}
	for i, f := range c.stateFlags() {
		*f = s.flags&(1<<i) != 0
	}
	return true
}

// EachChunk calls fn with the origin of each chunk that has components, and how many.
func (g *System) EachChunk(fn func(origin Pos, components int)) {
	for _, l := range g.chunks {
		fn(l.origin, len(l.entries))
	}
}

// ChunkStates appends to dst the states of the components of the chunk at origin, in the order
// they evaluate.
func (g *System) ChunkStates(origin Pos, dst []State) []State {
	if l := g.byChunk[origin]; l != nil {
		for i := range l.entries {
			if c := l.entries[i].c; !c.removed {
				dst = append(dst, c.State())
			}
		}
	}
	for i := range g.adds {
		if c := g.adds[i].c; c.chunk == origin && c.kind != KindPowered {
			dst = append(dst, c.State())
		}
	}
	return dst
}

// DropChunks takes the components of the chunks in says out of the graph, as when their chunks
// unload. What stays loses its links to them, and finds them again after ChunkLoaded says the
// chunk is back. Call it
// between ticks' evaluations.
func (g *System) DropChunks(in func(origin Pos) bool) {
	gone := New()
	// Whatever sends a signal into one of the chunks searches again once it is back; what
	// reads one from there is queued by SplitOff.
	for _, c := range g.order {
		if !in(c.chunk) {
			continue
		}
		for i := range c.sources {
			if s := c.sources[i].c; !in(s.chunk) {
				g.wait(c.chunk, s.pos)
			}
		}
		for i := range c.side {
			if s := c.side[i].c; !in(s.chunk) {
				g.wait(c.chunk, s.pos)
			}
		}
	}
	kept := g.waiting
	g.waiting = map[Pos]*waitList{}
	g.SplitOff(gone, in)
	g.waiting = kept
	// What is gone waits for nothing: made again, it searches again.
	for origin, l := range kept {
		l.order = slices.DeleteFunc(l.order, func(pos Pos) bool {
			if !in(pos.Chunk()) {
				return false
			}
			delete(l.has, pos)
			return true
		})
		if len(l.order) == 0 {
			delete(kept, origin)
		}
	}
}
