# redstone

[![Discord](https://img.shields.io/discord/1568071670097518763?label=discord&logo=discord&logoColor=white&color=5865F2)](https://discord.gg/Fbmc69Gqr7)

Vanilla Minecraft: Bedrock Edition redstone circuits for any Go server: which
components feed which, how strong each signal is and in what order they update.

It is part of [Helix](https://github.com/helix-bedrock), but it is its own library. It knows no
block IDs or names. An engine creates a component for each redstone block, answers the questions in
`World`, and turns `PowerChanged` into block changes.

Status: see [STATUS.md](STATUS.md).

## How it is checked

Behaviour is read from Bedrock Dedicated Server 1.26.60. The decompiled code is **not** in this repo.
It was only used to learn how the game works.

## Quick start

```go
sys := redstone.New()

// When a block is placed:
wire := sys.Create(redstone.Pos{X: 1}, redstone.KindWire, redstone.Down)
_ = wire

// Every game tick, for w implementing redstone.World:
sys.UpdateDependencies(w)
if sys.Tick() {
	sys.Evaluate(w)
}
sys.UpdateChunk(chunkOrigin, w) // for each chunk, after its block ticks
```

A `System` is used from one goroutine. Give each unit that ticks on its own its own `System`.

## License

Noncommercial use only: [PolyForm Noncommercial 1.0.0](LICENSE) with Helix's
[extra permissions](ADDITIONAL-PERMISSIONS.md). Anyone may use it, run servers with it
(even ones that make money) and sell their own plugins, but nobody may sell Helix or its
code. Helix's game behaviour is re-engineered from Minecraft's Bedrock Dedicated Server;
see [NOTICE.md](NOTICE.md). Not an official Minecraft product. Not approved by or
associated with Mojang or Microsoft.
