package redstone

import "testing"

// clockRing makes a loop of 8 repeaters on two rows joined by wire, with a comparator, a torch
// pair around a block and a pulse running in it, in the chunk at 0,0 and the next one.
func clockRing(g *System, w *testWorld) []Pos {
	var parts []Pos
	add := func(p Pos, k Kind, d Face) *Component {
		parts = append(parts, p)
		return g.Create(p, k, d)
	}
	row := func(z int32, dir Face, xs ...int32) {
		for i, x := range xs {
			p := Pos{x, 0, z}
			switch i {
			case 2:
				c := add(p, KindComparator, dir)
				c.SetAttach(true)
				c.SetRearSignal(-1)
			case 3, 6:
				w.power[p] = PowerConductor
			case 4, 7:
				add(p, KindTorch, dir).SetTorchOn(i == 4)
			default:
				c := add(p, KindRepeater, dir)
				c.SetAttach(true)
				c.SetDelay(3)
			}
		}
	}
	row(0, West, 11, 12, 13, 14, 15, 16, 17, 18, 19)
	row(2, East, 19, 18, 17, 16, 15, 14, 13, 12, 11)
	for z := int32(0); z <= 2; z++ {
		add(Pos{20, 0, z}, KindWire, Down)
		add(Pos{10, 0, z}, KindWire, Down)
	}
	return parts
}

// strengths are the strengths of the components at parts.
func strengths(g *System, parts []Pos) []int16 {
	out := make([]int16, len(parts))
	for i, p := range parts {
		out[i] = g.Strength(p)
	}
	return out
}

// TestStateGoesOn takes a running clock out of the graph, one chunk or both, makes it again
// from its kinds alone and gives each part its State back: from then on it does what a clock
// left alone does, round for round.
func TestStateGoesOn(t *testing.T) {
	for name, in := range map[string]func(Pos) bool{
		"both chunks": func(Pos) bool { return true },
		"one chunk":   func(o Pos) bool { return o.X == 16 },
	} {
		t.Run(name, func(t *testing.T) {
			a, b := New(), New()
			wa, wb := newTestWorld(), newTestWorld()
			parts := clockRing(a, wa)
			clockRing(b, wb)
			step := func(n int) {
				run(a, wa, n)
				run(b, wb, n)
			}
			for _, g := range []*System{a, b} {
				g.Create(Pos{10, 0, 1}, KindWire, Down).SetStrength(15)
				lever(g, Pos{9, 0, 1}, true)
			}
			step(6)
			a.Remove(Pos{9, 0, 1})
			b.Remove(Pos{9, 0, 1})
			step(9)
			flips := 0
			last := strengths(b, parts)
			for round := range 60 {
				var states []State
				b.EachChunk(func(o Pos, _ int) {
					if in(o) {
						states = b.ChunkStates(o, states)
					}
				})
				b.DropChunks(in)
				for _, s := range states {
					if b.At(s.Pos) != nil {
						t.Fatalf("round %d: %v is still there", round, s.Pos)
					}
					c := b.Create(s.Pos, s.Kind, s.Direction)
					c.SetAttach(s.Kind != KindTorch)
					if s.Kind == KindRepeater {
						c.SetDelay(3)
					}
					if !c.Restore(s) {
						t.Fatalf("round %d: %v did not take its state", round, s.Pos)
					}
				}
				b.ChunkLoaded(Pos{})
				b.ChunkLoaded(Pos{X: 16})
				step(1 + round%5)
				got, want := strengths(b, parts), strengths(a, parts)
				for i := range parts {
					if got[i] != want[i] {
						t.Fatalf("round %d: %v has %d, want %d", round, parts[i], got[i], want[i])
					}
					if got[i] != last[i] {
						flips++
					}
				}
				last = got
			}
			if flips < 50 {
				t.Fatalf("only %d changes: the clock stood still", flips)
			}
		})
	}
}

// TestRestoreOtherBlock keeps a state from a component of another kind or direction.
func TestRestoreOtherBlock(t *testing.T) {
	g := New()
	s := g.Create(Pos{1, 0, 0}, KindRepeater, North).State()
	if g.Create(Pos{2, 0, 0}, KindRepeater, North).Restore(s) {
		t.Fatal("took the state of another place")
	}
	h := New()
	if h.Create(Pos{1, 0, 0}, KindRepeater, South).Restore(s) || New().Create(Pos{1, 0, 0}, KindTorch, North).Restore(s) {
		t.Fatal("took the state of another block")
	}
}
