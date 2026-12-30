package heuristic

// kill_sink.go is Config.KillSinkFirst (#7848, judged59): a mana sink
// priced at a kill is not taken last.
//
// SinkManaLast (mana_sink.go, #4559) takes a repeatable mana-only
// activation only when no other move in the window clears its bar, and
// leaves it out of the best single move the turn plan must beat. That is
// right for what #4559 found it on: a graveyard exile or a pump worth a
// little per activation, which should spend what the turn's casts leave.
// It is wrong for a sink whose one activation decides the game. Thassa,
// God of the Sea's "{1}{U}: target creature you control can't be
// blocked this turn" on a 12/12 Hakbal facing a player at 12 was priced
// +50.00 and lost to a Genesis Hydra at +5.01 that spent all six lands;
// in 32 judged59 games Thassa's row was never activated. Captivating
// Crew's "{3}{R}: gain control of target creature" (priced 25 to 80)
// waited behind a Swamp, an Arcane Signet and a Harrow twelve times, and
// Deepfathom Skulker's unblockable twice.
//
// With the switch on, a sink priced at Config.LethalBonus or more is
// treated as any other move in decideGeneral: it is in best, so a plan of
// casts must beat it, and it is take when it is the window's best move.
// LethalBonus is the price of a line that finishes a seat, which no
// per-activation exile or pump reaches. The sink's own price and bar are
// unchanged, and so are the stack waits before it (sinkWaitsForStack,
// the upkeep wait): a sink that waits for the stack still waits.
//
// The switch also covers judged145's sink below a kill (#10204,
// sink_over_line.go): in the bot's own main phase, a sink priced above
// the whole line the decision starts goes first when that line would
// strand its mana.

// killSink reports whether a sink priced at v is worth a kill
// (Config.KillSinkFirst).
func (p *Policy) killSink(v float64) bool {
	return p.cfg.KillSinkFirst && p.cfg.LethalBonus > 0 && v >= p.cfg.LethalBonus
}
