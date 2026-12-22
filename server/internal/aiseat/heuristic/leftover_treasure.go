package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// leftover_treasure.go is #3615 judged24's Config.LeftoverKeepsTreasures.
//
// ADR 0126 §5's leftover window (the end step before the bot's untap,
// its last main phase) lowers the bar to LeftoverThreshold because the
// mana a move spends there would empty unused. That is true of a land
// or a rock, which untap next turn. It is not true of a Treasure, a
// Gold or a Lotus Petal: paying with one sacrifices it, and it would
// otherwise keep to the next turn. judged-8537368e-2470-s1: in the end
// step before its turn, with every land but Tocasia's Dig Site tapped
// and three Treasures untapped, the bot activated the Dig Site ({3},
// {T}: surveil 1) at the leftover bar and cracked all three Treasures
// for a surveil.
//
// With the switch on, a move whose mana is more than the bot's untapped
// repeatable sources make (the source a row taps left out, since it
// cannot pay too) is not leftover: it would crack a self-sacrificing
// mana source, as paymentSacrificePoison (sacrifice_punisher.go) counts
// it, since the auto-tapper spends those last. It keeps the normal
// threshold. Off (the baseline and the arena's
// `heuristic-leftovertreasures`), such a move is leftover too.

// leftoverCracksTreasure reports whether m's mana exceeds what the bot's
// untapped repeatable sources make.
func (p *Policy) leftoverCracksTreasure(st *state, m legal.Move) bool {
	if !p.cfg.LeftoverKeepsTreasures {
		return false
	}
	need := st.manaSpentBy(m)
	if need <= 0 {
		return false
	}
	tapped := ""
	if m.Kind == legal.KindActivate {
		cp := decode[activateParams](m.Params)
		if src := st.bf[cp.SourceCardID]; src != nil {
			if row := activatedRow(src, cp.AbilityIndex); row != nil && row.TapCost {
				tapped = cp.SourceCardID
			}
		}
	}
	repeatable := 0
	for _, c := range st.bf {
		if c.Controller != st.me || c.Tapped || c.InstanceID == tapped {
			continue
		}
		repeatable += repeatableMana(c)
	}
	return need > repeatable
}
