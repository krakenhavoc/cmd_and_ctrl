package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_halvers.go is Config.BlockKillsHalvers (#7725,
// judged-fbaba31b-1270-s1): the kill of an attacker whose hit halves a
// life total.
//
// The bot on 30, Shredder, Shadow Master (6/4, "whenever it deals combat
// damage to a player, that player loses half their life, rounded up")
// attacking it, and Selfless Squire (6/6) free to block and trade.
// BlockHalvingHits (block_halving.go) prices this combat's halving, but
// the kill was credited only with Shredder's body: opposingYield read
// nothing from a `combat_damage_to_player` row with `halves_life`, so
// the halvings it stops later counted for nothing and the bot took 19.
// With the switch on:
//
//   - such a row yields, each time it fires, half the mean life of its
//     controller's live opponents, rounded up, at DamageToOpponent a
//     point, over the same window and combat share as any combat row;
//   - a kill is charged the cards its controller's clamps attached to the
//     attacker draw as it dies (Skullclamp's two: clampRows), at
//     Weights.Hand each, so the block is not tuned to the position: a
//     killed creature can pay its controller back.

// halvingFiring is what one firing of pp yields seat when pp halves a
// life total: half its opponents' mean life, rounded up, as damage.
func (st *state) halvingFiring(cfg Config, pp *protocol.PurposeView, seat string) float64 {
	if !cfg.BlockKillsHalvers || !pp.HalvesLife {
		return 0
	}
	sum, n := 0, 0
	for id, e := range st.evals {
		if id != seat && e != nil && !e.Eliminated && e.Life > 0 {
			sum += e.Life
			n++
		}
	}
	if n == 0 {
		return 0
	}
	mean := sum / n
	return cfg.DamageToOpponent * float64((mean+1)/2)
}

// killDrawsCharge is what killing atk gives its controller in cards: the
// draws of the clamps its controller has attached to it.
func (p *Policy) killDrawsCharge(st *state, atk *protocol.CardView) float64 {
	if !p.cfg.BlockKillsHalvers || atk == nil {
		return 0
	}
	n := 0
	for _, e := range st.bfCards() {
		// #9921: what it is attached to first, and its type line last.
		// The kill search asks this for every attacker of every block it
		// tries, and reading each permanent's type line first was a fifth
		// of a curated table's turn-6 decision.
		if e.AttachedTo == nil || e.AttachedTo.ID != atk.InstanceID || e.AttachedTo.Kind == "player" || e.Controller != atk.Controller || !isEquipment(e) {
			continue
		}
		if _, draws, ok := clampRows(e); ok {
			n += draws
		}
	}
	return float64(n) * st.w.Hand
}
