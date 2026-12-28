# Status

## Status as of 2026-12-15

Written from BDS 1.26.60's code and not fully tested. Basic wire, repeaters, torches, lamps and comparators have been tried in game through Helix; nothing has been compared with BDS side by side.

**Built:** wire, torches with burn out and torch rings, repeaters with delay and locking, comparators,
producers, directional producers, pulse capacitors, consumers, powered blocks, path finding, and
evaluation every 2 game ticks in BDS's four phases.

**Rails:** `KindRail` is BDS's rail transporter: a reach of nine from a source, carried only along rails of the same group and direction. Its strength is that reach, not a signal strength.

A piston is a consumer with one blocked face (`SetBlockedFace`).

**Observers** are pulse capacitors, as in BDS; nothing new was needed for them here.

**Numbers:** `Rules` holds signal reach, torch burn out, rail reach and load radius, with `DefaultRules` giving BDS's; `System.SetRules` and `System.Interval` change them while running.

**Also here:** comparators restored from their saved output (`LoadSignal`), `SignalTick` for block
actors that read on BDS's ticks, and `Merge` and `SplitOff` to move circuits between Systems without
rebuilding them. Removal queues what BDS 1.26.60 queues.

**Recording:** `System.Record(limit)` (off by default) keeps which components changed in the last evaluation, in order, with the phase and the new strength (`Changes`, `Change`, `Phase`); no allocations while it runs, and a recorded evaluation runs on one goroutine with the same result.

**Inspecting:** `EachSource` and `EachDest` give each link's source part (`Link.Pos`) and the place its entry names (`Link.Entry`); they differ for an entry BDS handed on to another source as power was carried along rails.
