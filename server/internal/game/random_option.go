package game

import "github.com/google/uuid"

// random_option.go — "choose one of <options> at random" as the answer to an
// "as this enters, choose …" clause (Camato Scout, S82 gap7 f091).
//
// The word is drawn from the keyed pick stream (ADR 0054), so a restore and an
// undo replay the same draw, and it is stored where an anchor-word answer is
// kept (Card.ChosenOption): per instance, in the snapshot, cleared when the
// permanent leaves the battlefield. Nothing is a player's choice, so nothing is
// asked.

// ChooseRandomOptionForEffect stores one of options on the battlefield
// permanent source, on behalf of player, announces it as an option chosen and
// returns it. A source that is not on the battlefield, or no options, choose
// nothing and the result is "". Caller must hold g.mu in write mode.
func (g *Game) ChooseRandomOptionForEffect(player, source uuid.UUID, options []string) string {
	if len(options) == 0 || findCardOnBattlefield(g, source) < 0 {
		return ""
	}
	r := g.randForLocked(rngStream{kind: rngStreamPick, player: player, source: source})
	option := options[r.IntN(len(options))]
	_ = g.setChosenOptionLocked(source, player, option)
	g.layerVersion.Add(1)
	return option
}
