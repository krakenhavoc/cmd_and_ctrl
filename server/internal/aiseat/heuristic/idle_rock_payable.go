package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// idle_rock_payable.go is #7632's Config.IdleRockKeepsPayable: an idle rock
// in the first main phase keeps mana only for the instants this turn's mana
// could still pay for.
//
// IdleRockFirstMain (idle_rock_first_main.go) leaves the summed cost of every
// instant and flash card in hand untapped. It counted an instant the bot could
// not cast either way: in judged-bac9e9cc-1405-s0, with two Swamps open and
// Prismari Command ({1}{U}{R}) in hand, Arcane Signet stayed in hand for the
// Command's three mana, and both Swamps went unused.
//
// With the switch on, a held instant keeps its mana only when the window
// offers its cast, or when its mana value is at most the mana the bot can
// make now plus one for a land it still can play. Its colours are not read,
// so the count errs on the side of keeping the mana. Several instants, each
// payable alone, still keep their sum, as before.

// payableInstantMana is heldInstantMana less the instants this turn's mana
// cannot pay for.
func (p *Policy) payableInstantMana(st *state, moves []legal.Move) int {
	keep := st.heldInstantMana(-1)
	if keep == 0 || !p.cfg.IdleRockKeepsPayable {
		return keep
	}
	mana := len(st.manaAvailable(p.manaModel(st)))
	if indexOfKind(moves, legal.KindLand) >= 0 {
		mana++
	}
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if isLand(c) || !(isType(c, "instant") || hasKeyword(c, "flash")) {
			continue
		}
		if mv := manaValue(c.ManaCost, 0); mv > mana && !castOnOffer(moves, c.InstanceID) {
			keep -= mv
		}
	}
	return keep
}

// castOnOffer reports whether moves casts the card id.
func castOnOffer(moves []legal.Move, id string) bool {
	for i := range moves {
		if moves[i].Kind == legal.KindCast && decode[castParams](moves[i].Params).InstanceID == id {
			return true
		}
	}
	return false
}
