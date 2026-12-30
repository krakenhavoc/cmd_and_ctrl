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
//
// Config.LeftoverTreasureBuysMana (#7360, #3615 data34) is the exception: a
// cast that is itself a repeatable mana source, or that puts lands onto
// the battlefield, turns the Treasure's one mana into mana every turn,
// so the Treasure it cracks does not keep anything to the next turn
// that the cast does not replace. Such a cast is leftover again when it
// makes at least the mana the Treasures pay. data34's precon run lost
// three deals on roll-up 38 to this: Arcane Signet (otc 840022 A, turn
// 7), Perception Bobblehead (otc 840042 A, turn 8) and Rampant Growth
// (m3c 840033 B, turn 5) stayed in hand with a Treasure untapped.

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
	// #7150 (idle_mana.go): mana already floating pays first.
	repeatable := p.floatingMana(st)
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Tapped || c.InstanceID == tapped {
			continue
		}
		repeatable += repeatableMana(c)
	}
	if need <= repeatable {
		return false
	}
	if p.cfg.LeftoverTreasureBuysMana && castMakesMana(st, m) >= need-repeatable {
		if !p.cfg.LeftoverRampSparesCreatures || st.oneShotNoncreatureMana() >= need-repeatable {
			return false
		}
	}
	return true
}

// oneShotNoncreatureMana is the mana the bot's untapped self-sacrificing
// sources that are not creatures make (a Treasure, a Gold, Lotus Petal):
// what Config.LeftoverRampSparesCreatures (#7443) lets a leftover rock or
// ramp cast spend. An Eldrazi Scion or Spawn is left out. data47 (otc
// 7470003 A, m3c 7470024 A) sacrificed a Scion for Thought Vessel and two
// beside Drowner of Hope for Conversion Apparatus at the leftover bar,
// and the pin won both deals that roll-up 44 had won.
func (st *state) oneShotNoncreatureMana() int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || isCreature(c) {
			continue
		}
		best := 0
		for i := range c.ManaAbilities {
			ab := &c.ManaAbilities[i]
			if !ab.SacrificeCost || ab.AddsNoMana || (ab.TapCost && c.Tapped) {
				continue
			}
			if k := manaAmount(ab.Produced) - manaValue(ab.ManaCost, 0); k > best {
				best = k
			}
		}
		n += best
	}
	return n
}

// castMakesMana is the mana a cast adds every turn after it resolves:
// the card's own repeatable mana (a rock, a dork) or the lands its
// purpose puts onto the battlefield (Rampant Growth), whichever is more.
// Zero for any other move.
func castMakesMana(st *state, m legal.Move) int {
	if m.Kind != legal.KindCast {
		return 0
	}
	cp := decode[castParams](m.Params)
	c := st.castSource(cp.InstanceID)
	if c == nil || isLand(c) {
		return 0
	}
	n := repeatableMana(c)
	if l := castPurpose(c, cp).lands; l > n {
		n = l
	}
	return n
}
