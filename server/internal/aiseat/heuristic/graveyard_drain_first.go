package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_drain_first.go is Config.GraveyardDrainFirst (#7631): a cast
// that takes a creature card out of the bot's graveyard waits for the
// second main phase when an attack this turn counts that card.
//
// Black Widow, Daring Operative's hit makes each opponent lose life equal
// to the creature cards in the bot's graveyard. In judged-83f374c6-1536-s0
// nobody could block her, and the bot cast Morbid Bloom first, exiling one
// of the three: a drain of 2 where it could be 3, for Saprolings that
// could not attack that turn anyway. The hit now declares what it counts
// (Purpose.LoseLifeEachOpponentCounted). A creature whose size is that
// count (Purpose.SizeCounts, Old Stickfingers) hits for less the same way.
//
// The cast is offered again after combat at the same price, so waiting
// costs nothing the bot can see. It is made now all the same when:
//
//   - no attacker that counts the graveyard is both sent by the attack
//     planner's dry run (attack_dry_run.go) and expected to connect;
//   - it may help the attack (helpsSwing: a pump, a removal, an opposing
//     pick), or puts the card onto the battlefield or casts it, since what
//     comes back may;
//   - no second main phase is left this turn.
//
// What takes its place is the turn plan's next other cast, else the best
// land drop, else the attack.

// The two declared names of the count: the creature cards in their
// controller's graveyard.
const (
	drainCountsGraveyardCreatures = "creature_cards_in_your_graveyard"
	sizeCountsGraveyardCreatures  = "graveyard_creature"
)

// graveyardDrainFirst is the move that replaces d, a cast that would shrink
// what this turn's attack does, and whether there is one.
func (p *Policy) graveyardDrainFirst(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.GraveyardDrainFirst || st.view == nil || !st.myTurn || !st.sorcerySpeed || st.step != "precombat_main" ||
		d.Index < 0 || d.Index >= len(moves) || !st.secondMainAhead() {
		return d, false
	}
	taken := st.takesOwnCreatureCards(moves[d.Index])
	if taken == 0 || !st.countsGraveyard() || p.helpsSwing(st, d.Index, moves[d.Index], p.lethalBoardOf(st)) {
		return d, false
	}
	src, life := p.graveyardHit(st, taken)
	if src == nil {
		return d, false
	}
	why := fmt.Sprintf("%s hits for %d more life first: %s waits for the second main phase", src.Name, life, moves[d.Index].Label)
	for _, pm := range plan {
		// The plan pays for all of its casts, so another one leaves the
		// mana for this one after combat.
		if !pm.Held && pm.Index != d.Index && pm.Index >= 0 && pm.Index < len(moves) && st.takesOwnCreatureCards(moves[pm.Index]) == 0 {
			return aiseat.Decision{Index: pm.Index, Reason: why}, true
		}
	}
	return p.landOrCombat(st, moves, d, why)
}

// secondMainAhead reports whether this turn still has a second main phase.
func (st *state) secondMainAhead() bool {
	for _, u := range st.view.Turn.Upcoming {
		if u.Step == "postcombat_main" {
			return true
		}
	}
	return false
}

// takesOwnCreatureCards is how many creature cards cast m takes out of the
// bot's graveyard by targeting them. A spell that aims at such a card
// moves it whatever it declares; one that puts it onto the battlefield, or
// casts it, is not counted (see the file comment).
func (st *state) takesOwnCreatureCards(m legal.Move) int {
	if m.Kind != legal.KindCast {
		return 0
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil {
		return 0
	}
	for _, pv := range castPurposeViews(card, cp) {
		if pv == nil || pv.Targets == nil {
			continue
		}
		for _, e := range *pv.Targets {
			if e.Reanimates || e.CastsFree || e.CastsThisTurn {
				return 0
			}
		}
	}
	n := 0
	for _, t := range cp.Targets {
		if c := st.graveyard[t.ID]; t.Kind == "card" && c != nil && c.Owner == st.me && isCreature(c) {
			n++
		}
	}
	return n
}

// countsGraveyard reports whether the bot controls a creature whose attack
// counts the creature cards in its graveyard.
func (st *state) countsGraveyard() bool {
	for _, c := range st.bfCards() {
		if c.Controller == st.me && isCreature(c) && (graveyardDrains(c) > 0 || graveyardSized(c)) {
			return true
		}
	}
	return false
}

// graveyardDrains is how many of c's combat damage triggers make each
// opponent lose life equal to those cards.
func graveyardDrains(c *protocol.CardView) int {
	n := 0
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "combat_damage_to_player" &&
			r.Purpose.LoseLifeEachOpponentCounted == drainCountsGraveyardCreatures {
			n++
		}
	}
	return n
}

// graveyardSized reports whether c's power is that count.
func graveyardSized(c *protocol.CardView) bool {
	return c.Purpose != nil && c.Purpose.SizeCounts == sizeCountsGraveyardCreatures
}

// graveyardHit is the life the opponents keep when taken creature cards
// leave the bot's graveyard before this turn's attack, and an attacker that
// counts them. Nil when none that does is sent and connects.
func (p *Policy) graveyardHit(st *state, taken int) (*protocol.CardView, int) {
	live := 0
	for _, o := range st.opps {
		if !o.Eliminated && !o.CantLoseLife {
			live++
		}
	}
	var src *protocol.CardView
	life := 0
	p.dryRunAttack(st, *st.view, p.spareMana(st), func(q *Policy, qs *state, _ []legal.Move, ap attackParams) {
		atk, def := qs.bf[ap.Attacker], qs.evals[ap.Target]
		if atk == nil || def == nil || def.NoDamage || combatPower(atk) <= 0 {
			return
		}
		per := graveyardDrains(atk) * live
		if graveyardSized(atk) {
			per++
		}
		if per == 0 {
			return
		}
		declared, power := declaredAgainst(qs, ap.Target, q.cfg.FocusNeedsValue)
		if _, reason := q.attackValue(qs, atk, def, declared, power); !attackConnects(reason) {
			return
		}
		if src == nil {
			src = st.bf[ap.Attacker]
		}
		life += per * taken
	})
	return src, life
}
