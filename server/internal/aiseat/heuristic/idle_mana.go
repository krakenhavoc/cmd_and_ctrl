package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_mana.go is #7150: a cost nothing else of the bot's can use is no
// cost, in any window, not only in ADR 0126 §5's leftover ones.
//
// §5 lowers the bar where the mana is about to be lost: the bot's last
// main phase and the end step before its turn. But mana that no card in
// hand and no ability on the battlefield could spend before the bot's
// untap step is just as idle a window earlier. idleAfter is that test.
//
// Config.IdleManaNow:
//
//   - a one-shot source (one_shot.go) that only draws, scries or surveils,
//     a Clue, is cracked with idle mana in any opponent's end step, not
//     only the last one: the card comes sooner, and an instant drawn can
//     still use what is left (judged-085b0d3c-1107-s0). Wayfarer's Bauble
//     gains nothing by going early and waits. One whose row is sorcery-speed is
//     cracked in the first main phase as in the second, so what it does to
//     a creature counts in this turn's combat (judged-87b64a34-2335-s1).
//     An instant-speed one still waits past the bot's own turn;
//   - mana already in the pool empties at the end of the step, so it is
//     not a Treasure's kept mana to leftover_treasure.go: a floating {C}
//     and a Swamp cast Thought Vessel (judged-ebfa960f-1337-s1). There the
//     first main phase's idle rock (idle_rock_first_main.go) also stops
//     keeping mana for an instant the open mana cannot pay for.
//
// Config.CopyIdleTriggers: a copy of the bot's own triggered ability whose
// row declares nothing (copy_value.go) keeps its flat price, but the copy
// is made while the trigger is on the stack or not at all. With idle mana
// it gets LeftoverThreshold, as a priced one does, when the trigger's text
// makes a creature token, or destroys an opponent's creature and another
// is left for the copy (judged-22e86ecc-1700-s0, judged-01f683dd-1704-s1).
//
// Config.IdleEnergyFree: the energy a sorcery-speed row spends costs
// nothing when no other row of the bot's, on the battlefield or on a card
// in hand, spends energy.
// Stone Idol Generator's six {E} at Weights.Energy outweighed the 6/12
// they buy (judged-6a6f3947-1512-s3).

// idleAfter reports whether the bot could pay for m and still pay for
// everything else its mana could go to before it untaps: every instant and
// flash card in hand together, the dearest other activation on its
// battlefield, and on its own turn the biggest card it could cast. A card
// or a row the open mana does not reach is not counted, since that mana
// does not grow before the untap step; on the bot's own turn a land still
// to play would grow it, so nothing is idle until the land drop is made.
func (p *Policy) idleAfter(st *state, m legal.Move) bool {
	if st.seat == nil || p.leftoverCracksTreasure(st, m) {
		return false
	}
	open := st.myMana + protocol.ManaPoolTotal(st.seat.ManaPool)
	if st.myTurn && st.seat.LandsPlayedThisTurn < st.seat.LandDropsPerTurn {
		for i := range st.seat.Hand.Cards {
			if isLand(&st.seat.Hand.Cards[i]) {
				return false
			}
		}
	}
	held := st.heldInstantMana(open)
	if st.myTurn {
		held = max(held, st.biggestCastWithin(open))
	}
	from := ""
	if m.Kind == legal.KindActivate {
		from = decode[activateParams](m.Params).SourceCardID
	}
	row := 0
	for id, c := range st.bf {
		if c.Controller != st.me || id == from || st.oneShotSource(c) {
			continue
		}
		for i := range c.ActivatedAbilities {
			r := &c.ActivatedAbilities[i]
			if (r.TapCost && c.Tapped) || (r.SorcerySpeed && !st.myTurn) {
				continue
			}
			if mv := manaValue(r.ManaCost, 0); mv <= open {
				row = max(row, mv)
			}
		}
	}
	return open-st.manaSpentBy(m) >= held+row
}

// idleCrack reports whether cracking the one-shot source src costs nothing
// in this window because its mana is idle (Config.IdleManaNow).
func (p *Policy) idleCrack(st *state, src *protocol.CardView) bool {
	if !p.cfg.IdleManaNow || src == nil || len(src.ActivatedAbilities) != 1 ||
		len(st.view.Stack.Cards) > 0 || len(st.view.StackItems) > 0 {
		return false
	}
	row := &src.ActivatedAbilities[0]
	switch {
	case row.SorcerySpeed:
		if !st.sorcerySpeed {
			return false
		}
	case st.myTurn || st.step != "end" || !cardFlowEffect(row):
		return false
	}
	return p.idleAfter(st, legal.Move{Kind: legal.KindActivate, Cost: &legal.MoveCost{Mana: row.ManaCost}})
}

// floatingMana is the mana in the bot's pool, which empties at the end of
// the step whatever it does (Config.IdleManaNow).
func (p *Policy) floatingMana(st *state) int {
	if !p.cfg.IdleManaNow || st.seat == nil {
		return 0
	}
	return protocol.ManaPoolTotal(st.seat.ManaPool)
}

// opponentsShrink reads Elesh Norn's "Creatures your opponents control get
// -2/-2." off a static row.
var opponentsShrink = regexp.MustCompile(`(?i)^creatures your opponents control get [-\x{2212}]\d+/[-\x{2212}](\d+)\.?$`)

// entersUnderShrink reports whether creature card c would die as it enters,
// to the opponents' static shrinks: a mana dork cast with idle mana is then
// a card thrown away (judged-052c330a-1621-s3).
func (st *state) entersUnderShrink(c *protocol.CardView) bool {
	if c == nil || !isCreature(c) {
		return false
	}
	n := 0
	for _, b := range st.bf {
		if b.Controller == st.me {
			continue
		}
		for i := range b.AbilityRows {
			if r := &b.AbilityRows[i]; r.Kind == "static" {
				if m := opponentsShrink.FindStringSubmatch(r.Label); m != nil {
					k, _ := strconv.Atoi(m[1])
					n += k
				}
			}
		}
	}
	return n > 0 && n >= c.Toughness
}

// copiesIdleTrigger reports whether m is an activation that copies a
// triggered ability of the bot's own worth having twice, with idle mana
// (Config.CopyIdleTriggers).
func (p *Policy) copiesIdleTrigger(st *state, m legal.Move) bool {
	if !p.cfg.CopyIdleTriggers || !p.cfg.PriceCopies || m.Kind != legal.KindActivate || !p.costsOnlyManaAndTaps(st, m) {
		return false
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || len(cp.Targets) != 1 {
		return false
	}
	if e := rowEntryFor(src, cp.AbilityIndex, cp.Targets[0]); e == nil || !e.Copies {
		return false
	}
	it := st.stackItem(cp.Targets[0].ID)
	return it != nil && it.Kind == "triggered" && it.Controller == st.me && st.worthTwice(it) && p.idleAfter(st, m)
}

// worthTwice reads a triggered item's text for the two effects a second
// copy is sure to add to. A text that also costs its controller something
// is left alone.
func (st *state) worthTwice(it *protocol.StackItemView) bool {
	text := strings.ToLower(it.AbilityText)
	for _, bad := range []string{"you lose", "sacrifice", "discard", "pay ", "each player", "that player", "opponent creates", "only once"} {
		if strings.Contains(text, bad) {
			return false
		}
	}
	if len(it.Targets) == 0 {
		return strings.Contains(text, "create") && strings.Contains(text, "creature token")
	}
	if !strings.Contains(text, "destroy target creature an opponent controls") {
		return false
	}
	for id, c := range st.bf {
		if c.Controller == st.me || !isCreature(c) || hasKeyword(c, "hexproof") || hasKeyword(c, "shroud") || hasKeyword(c, "indestructible") {
			continue
		}
		if id != it.Targets[0].ID {
			return true
		}
	}
	return false
}

// idleEnergy reports whether the energy src's row spends has no other use:
// the row is sorcery-speed and no other row of the bot's, on the
// battlefield or on a card in hand, spends any (Config.IdleEnergyFree). A
// row that only gives energy, the source's own among them, is not a use.
func (p *Policy) idleEnergy(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if !p.cfg.IdleEnergyFree || !st.sorcerySpeed || src == nil || row == nil || src.Controller != st.me || !row.SorcerySpeed || row.EnergyCostX || st.seat == nil {
		return false
	}
	pays := func(text string) bool {
		text = strings.ToLower(text)
		return strings.Contains(text, "{e}") && (strings.Contains(text, "pay") || strings.Contains(text, "spend"))
	}
	uses := func(c *protocol.CardView) bool {
		for i := range c.ActivatedAbilities {
			r := &c.ActivatedAbilities[i]
			if (c.InstanceID != src.InstanceID || r.Index != row.Index) && (r.EnergyCost > 0 || r.EnergyCostX || pays(r.Label)) {
				return true
			}
		}
		for i := range c.ManaAbilities {
			if pays(c.ManaAbilities[i].Label) {
				return true
			}
		}
		for i := range c.AbilityRows {
			// The row itself is listed here too, as "activated".
			if (c.InstanceID != src.InstanceID || c.AbilityRows[i].Kind != "activated") && pays(c.AbilityRows[i].Label) {
				return true
			}
		}
		return false
	}
	for _, c := range st.bf {
		if c.Controller == st.me && uses(c) {
			return false
		}
	}
	for i := range st.seat.Hand.Cards {
		if uses(&st.seat.Hand.Cards[i]) {
			return false
		}
	}
	return true
}
