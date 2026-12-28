package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_board.go is Config.TutorReadsBoard (#7411): a card named out of a
// library look or search is priced by what the board needs now, not only
// by its flat worth.
//
// valueTakenFromLibrary priced every candidate by cardValue (a search) or
// libraryPickValue (a look into hand). Neither reads the table, so judged38
// saw three tutors take the wrong card:
//
//   - Diabolic Tutor took Utter End while both live opponents had empty
//     boards, over the Exsanguinate that, with 15 lands and Y'shtola's cast
//     trigger, kills a seat at 14 (judged-2e1b3885-3335-s0).
//   - Transmute took Ornithopter of Paradise with mana to spare, over Mana
//     Drain (judged-152dd73e-834-s2).
//   - Dragonlord Ojutai took Rapid Hybridization, which leaves the
//     opponent a 3/3, over Swords to Plowshares (judged-07d9ad78-896-s1).
//
// With the switch on, four corrections apply to a candidate's price:
//
//   - Removal with nothing to hit: an instant or sorcery that declares
//     AnswerRemove and targets a permanent keeps TutorIdleRemovalShare of
//     its price when no live opponent controls a permanent of the class its
//     target mode names (a creature for "creature"; a creature or
//     planeswalker for "any"; any nonland permanent otherwise). A library
//     card carries no legal_targets (those are stamped on hand cards
//     alone), so the class is the mode's, and a narrower filter (Disenchant's
//     artifact or enchantment) is read as the wider class: the discount
//     errs toward the card's old price.
//   - Spare ramp: a mana creature of power tutorDorkPower or less (a dork;
//     cardValue prices Ornithopter of Paradise as a 2/2 flier, 4.40, and
//     Mana Drain at 1.20) or a rock whose only use is its mana (isPureRock)
//     keeps TutorSpareRampShare of its price once the hand holds the next
//     land drops or the bot has RampWantCap sources (rampSpare, the test
//     libraryPickValue already reads). A pure rock taken into hand is
//     already capped there and is not discounted twice.
//   - A returned body: removal whose target entry declares a return
//     (Rapid Hybridization's 3/3, Beast Within's, Assassin's Trophy's
//     land) gives back up to half its price, the return priced as
//     returnValue does, times RemovalConfidence.
//   - A kill: an X drain (Purpose.LoseLifeEachOpponentX) whose X at the
//     bot's mana sources, plus what the bot's cast payoffs deal each
//     opponent on that cast, reaches a live opponent's life is credited
//     TutorLethalShare of LethalBonus for each seat it kills. It is cast
//     next turn at the earliest, so the credit is a share, not the bonus.

// Defaults for the corrections above.
const (
	tutorIdleRemovalShare = 0.3
	tutorSpareRampShare   = 0.25
	// tutorDorkPower is the most power a mana creature has and still
	// counts as ramp: a bigger body is a threat that also taps for mana.
	tutorDorkPower   = 2
	tutorLethalShare = 0.5
	tutorReturnCap   = 0.5
)

// tutorBoardValue is Config.TutorReadsBoard's price of naming c out of a
// library, from base, the price before the board is read. handPriced says
// base came from libraryPickValue, which caps a spare rock itself.
func (st *state) tutorBoardValue(cfg Config, c *protocol.CardView, base float64, handPriced bool) float64 {
	if !cfg.TutorReadsBoard || c == nil {
		return base
	}
	v := base
	switch {
	case st.idleRemoval(c):
		v *= cfg.TutorIdleRemovalShare
	case st.spareRamp(cfg, c, handPriced):
		v *= cfg.TutorSpareRampShare
	}
	if r := st.removalReturnPrice(cfg, c); r > 0 {
		v -= min(r, v*tutorReturnCap)
	}
	// #6610: and a wipe that kills through the bot's death drains
	// (tutor_wipe_kill.go).
	if kills := st.tutoredDrainKills(c) + st.tutoredWipeKills(cfg, c); kills > 0 {
		v += cfg.TutorLethalShare * cfg.LethalBonus * float64(kills)
	}
	return v
}

// isRemovalSpell reports whether c is an instant or sorcery that declares
// AnswerRemove.
func isRemovalSpell(c *protocol.CardView) bool {
	return !isLand(c) && !isPermanentSpell(c) && c.Purpose != nil && c.Purpose.Answers != nil && slices.Contains(*c.Purpose.Answers, "remove")
}

// idleRemoval reports whether c is removal that no live opponent's
// permanent could be the target of now (see the file comment).
func (st *state) idleRemoval(c *protocol.CardView) bool {
	if !isRemovalSpell(c) {
		return false
	}
	mode := c.TargetMode
	switch mode {
	case "", "player", "stack_spell", "stack_ability", "stack_item", "card_in_graveyard":
		// No target, or not a permanent's: nothing here to read.
		return false
	}
	live := make(map[string]bool, len(st.opps))
	for _, o := range st.opps {
		if !o.Eliminated {
			live[o.ID] = true
		}
	}
	for i := range st.view.Battlefield.Cards {
		p := &st.view.Battlefield.Cards[i]
		if !live[p.Controller] {
			continue
		}
		switch mode {
		case "creature":
			if isCreature(p) {
				return false
			}
		case "any":
			if isCreature(p) || isType(p, "planeswalker") {
				return false
			}
		default:
			if !isLand(p) {
				return false
			}
		}
	}
	return true
}

// rampSpare reports whether one more mana source is a spare: the bot has
// RampWantCap sources, or the hand holds its next two land drops, or one
// with surplusLandSources sources out.
func (st *state) rampSpare(cfg Config, sources int) bool {
	lands := 0
	for _, h := range st.seatHand() {
		if isLand(&h) {
			lands++
		}
	}
	return sources >= cfg.RampWantCap || lands >= 2 || lands == 1 && sources >= surplusLandSources
}

// spareRamp reports whether c is a mana creature or a pure rock the bot
// does not need (see the file comment).
func (st *state) spareRamp(cfg Config, c *protocol.CardView, handPriced bool) bool {
	if isLand(c) || repeatableMana(c) <= 0 {
		return false
	}
	switch {
	case isCreature(c) && c.Power <= tutorDorkPower:
	case isPureRock(c) && !handPriced:
	default:
		return false
	}
	return st.rampSpare(cfg, st.manaSources())
}

// removalReturnPrice is what removal c's declared returns give the
// removed permanent's controller, on the removal's scale.
func (st *state) removalReturnPrice(cfg Config, c *protocol.CardView) float64 {
	if !isRemovalSpell(c) || c.Purpose.Targets == nil {
		return 0
	}
	var v float64
	for _, t := range *c.Purpose.Targets {
		if t.Returns == nil {
			continue
		}
		r := t.Returns
		if r.CreatureTokens > 0 {
			token := protocol.CardView{Power: r.TokenPower, Toughness: r.TokenToughness, IsToken: true}
			v += float64(r.CreatureTokens) * st.w.CreatureValue(&token)
		}
		v += float64(r.Lands+r.FaceDown) * st.w.ManaSource
	}
	return v * cfg.RemovalConfidence
}

// tutoredDrainKills is how many live opponents X drain c kills when cast
// with every mana source the bot has: X is the sources less its fixed
// cost, and each of the bot's cast payoffs that pays on it adds its damage
// or life loss to each opponent (Y'shtola's 2).
func (st *state) tutoredDrainKills(c *protocol.CardView) int {
	if c.Purpose == nil || !c.Purpose.LoseLifeEachOpponentX {
		return 0
	}
	fixed := manaValue(c.ManaCost, 0)
	x := st.manaSources() - fixed
	if x <= 0 {
		return 0
	}
	mv := fixed + x
	each := x
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller != st.me {
			continue
		}
		for _, r := range b.AbilityRows {
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.CastPayoff == nil {
				continue
			}
			pay := r.Purpose.CastPayoff
			if mv < pay.MinManaValue || pay.Spells == "noncreature" && isCreature(c) || pay.Spells == "instant_or_sorcery" && !isType(c, "instant") && !isType(c, "sorcery") {
				continue
			}
			each += pay.DamageEachOpponent + pay.LoseLifeEachOpponent
		}
	}
	kills := 0
	for _, o := range st.oneLifeEach(st.opps) {
		if !o.Eliminated && !o.CantLoseLife && o.Life > 0 && each*st.eachLossOn(o.ID, true) >= o.Life {
			kills++
		}
	}
	return kills
}
