package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// minus_x_pick.go is Config.PriceMinusXPumps (#10157): a "+X/-X" pick
// (TargetPurpose.PumpToughnessIsMinusX) that the -X kills is a kill.
//
// Chatterfang, Squirrel General's "{B}, Sacrifice X Squirrels: Target
// creature gets +X/-X until end of turn" declared a plain benefit with no
// amount. #6809 (plus_minus_x.go) prices the activation from its label,
// but every reader of a move's kills (killedPicks: kill drains, an
// attacker's removal, the crack-back relief of #10143) saw a pump. In
// seed 2929302 Chatterfang at Falkenrath Noble with X=3 was the one move
// that left mardu-vampires' crack-back short of blc-squirreled-away's
// life, and no decision could find it.
//
// The row now declares +X/-X: PowerXUntilEOT beside PumpToughnessIsMinusX.
// It stays a benefit, as its +X side is. entryAtX, when it resolves the X
// of a pump, takes that X off the pick's toughness, and with the switch
// on killedPicks reads a benefit that takes toughness as the shrink it is:
// an opposing pick whose toughness the X reaches dies (shrinkKills, CR
// 704.5f). Off (the baseline and `heuristic-without:PriceMinusXPumps`)
// only a harm is a shrink, as before.

// minusXShrink reports whether e, an entry with its X resolved, is a
// benefit that takes toughness, read as a shrink under PriceMinusXPumps.
func (p *Policy) minusXShrink(e *protocol.TargetPurposeView) bool {
	return p.cfg.PriceMinusXPumps && e != nil && e.UntilEndOfTurn == targetBenefit && e.Pump != nil && e.Pump.Toughness < 0
}
