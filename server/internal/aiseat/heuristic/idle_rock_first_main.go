package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// idle_rock_first_main.go is #6835's Config.IdleRockFirstMain: idleRock
// (rocknow.go) casts a late mana rock in the turn's first main phase too.
//
// idleRock waited for the turn's last main-phase window, so in the first
// one the rock, priced below passing, was passed with the mana that pays
// for it open. Round 11's judged study had mono-blue-artifacts pass with
// Fellwar Stone in hand and seven mana open, Sai, Master Thopterist and
// Thopter Fabricator on the battlefield (seed 24205, round 7,
// `judged-9aa47bd8-1220-s1`): the rock makes two Thopters and still
// leaves the mana for Aetherize and Swan Song. Cast now its mana and the
// Thopters are on hand for the rest of the turn; nothing in the second
// main phase has a better use for that mana than the first.
//
// With the switch on, the first main phase is an idle-rock window too,
// under the same vetoes, plus one: the rock leaves untapped mana, net of
// what it makes at once, for every instant and flash card in hand
// together and for the dearest activation on offer that needs no sorcery
// timing and costs only mana and taps, so nothing combat or the
// opponents' turns might want the mana for is spent. ADR 0126's
// amendment of 2026-10-09 left the first main phase out because combat
// and the draw may still give the mana a use; in the bot's own first main
// phase its draw step has passed, and this keep is combat's share.

// idleRockFirstMain reports whether this window is the bot's first main
// phase with the stack empty, and the switch on.
func (p *Policy) idleRockFirstMain(st *state) bool {
	return p.cfg.IdleRockFirstMain && st.sorcerySpeed && !st.leftover
}

// rockLeavesInstants reports whether casting the rock m leaves the mana,
// counted by the turn plan's mana model, that the hand's instant and
// flash cards cost together, plus the dearest instant-speed activation
// on offer that costs only mana and taps: what combat could still want.
func (p *Policy) rockLeavesInstants(st *state, moves []legal.Move, m legal.Move) bool {
	open := len(st.manaAvailable(p.manaModel(st)))
	within := -1
	if p.cfg.IdleManaNow {
		// #7150 (idle_mana.go): an instant the open mana does not reach is
		// not castable before the untap step, rock or no rock.
		within = open
	}
	keep := st.heldInstantMana(within)
	row := 0
	for i, mv := range moves {
		if i < len(st.generalVals) && p.feedsTheTable(st, mv, st.generalVals[i]) {
			// #7276 (hand_rock_next.go): no use in combat.
			continue
		}
		if mv.Kind == legal.KindActivate && p.instantSpeed(st, mv) && p.costsOnlyManaAndTaps(st, mv) {
			row = max(row, st.moveManaCost(mv))
		}
	}
	keep += row
	if keep == 0 {
		return true
	}
	c := st.castSource(decode[castParams](m.Params).InstanceID)
	return open-st.moveManaCost(m)+repeatableMana(c) >= keep
}

// heldInstantMana is the summed mana value of the instant and flash
// cards in the bot's hand, each at most `within` (-1 for any).
func (st *state) heldInstantMana(within int) int {
	if st.seat == nil {
		return 0
	}
	n := 0
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if isLand(c) || !(isType(c, "instant") || hasKeyword(c, "flash")) {
			continue
		}
		if mv := manaValue(c.ManaCost, 0); within < 0 || mv <= within {
			n += mv
		}
	}
	return n
}
