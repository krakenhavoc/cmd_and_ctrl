package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// landfall_combat.go is Config.LandfallCombatPayoffFirst (#8300): a
// landfall row that adds a combat phase is a landfall payoff the bot casts
// before its land drop.
//
// Moraug, Fury of Akoum's "Landfall — Whenever a land you control enters,
// if it's your main phase, there's an additional combat phase after this
// phase. At the beginning of that combat, untap all creatures you
// control" declared no landfall_payoff, so landfallPayoffFirst did not
// count it. In judged117's seed 11710103, round 9, the jund-landfall seat
// had ten lands up and Moraug castable, played two Forests from its
// graveyard first (+8.02 each) and cast Moraug after (+9.73): both lands'
// combats were lost.
//
// The row now declares ExtraCombat 1 with every creature untapped as that
// combat begins (ExtraCombatUntapped), and the server marks it as a
// landfall row (ability_rows[i].landfall). With the switch on,
// paysOnLandfall and landfallFiresFor read such a row as a payoff that
// costs nothing and fires for any land, so the cast goes first under
// landfallPayoffFirst's usual guards (the turn's biggest other cast still
// paid for). The land drop itself is priced as before: a land is already
// played before any cast, and the combat changes nothing about that.
// Off, the row is no payoff, as before.

// landfallCombatRow reports whether r is a landfall row that adds a combat
// phase and declares who attacks in it, read under
// Config.LandfallCombatPayoffFirst.
func landfallCombatRow(cfg Config, r *protocol.AbilityRowView) bool {
	return cfg.LandfallCombatPayoffFirst && r.Kind == "triggered" && r.Landfall && r.Purpose != nil &&
		r.Purpose.ExtraCombat > 0 && r.Purpose.ExtraCombatAttackers != ""
}
