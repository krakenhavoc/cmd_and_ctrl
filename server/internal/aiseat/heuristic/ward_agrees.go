package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_agrees.go is #9414: a ward that asks for life is answered as the move
// that met it was priced.
//
// In seed 9400001, turn 9, the bot on 6 life cast Kenrith's Transformation at
// Valgavoth, Harrower of Souls ("Ward—Pay 2 life"), priced as removing it, and
// then let it be countered: accepting was priced at the life alone, -2.54
// against the decline's 0.5. WardPaysForRemoval (ward_own_removal.go) pays
// only for a card that declares `remove`, and an Aura declares nothing.
//
// Config.WardPaysForHarm gives the same price, the pick's worth, to two more
// of the bot's own items on the stack:
//   - an Aura spell on the ward's source, unless it declares `benefit`. The
//     cast was priced as answering the permanent it enchants (aura_host.go);
//   - an enters trigger of a permanent that declares enters_destroys or
//     enters_removes_creature for that kind of permanent (Spine of Ish Sah).
//
// Config.CastReadsWardAnswer is the other half: a cast whose ward's life the
// bot would then decline is worth what a countered cast is (ward_cast.go).
// It asks the confirm's own price, so the two can't disagree: a bounce at
// Valgavoth on 6 life, which no rule pays for, is not cast.
//
// Neither pays the bot's last life.

// answersHost reports an Aura spell that is not there for its host's good.
func answersHost(card *protocol.CardView) bool {
	return card != nil && hasSubtypeWord(card, "aura") && auraPurposeOf(card) != auraBenefit
}

// myHarmTargets reports whether an Aura spell, an enters trigger or a
// trigger whose row takes its pick (#10224) of the bot's on the stack
// answers permanent src, as the file comment says.
func (st *state) myHarmTargets(src *protocol.CardView) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			continue
		}
		hit := false
		for _, ref := range it.Targets {
			hit = hit || ref.ID == src.InstanceID
		}
		if !hit {
			continue
		}
		switch it.Kind {
		case "spell":
			if answersHost(st.stack[it.SourceCardID]) {
				return true
			}
		case "triggered":
			if by := st.bf[it.SourceCardID]; by != nil && by.Purpose != nil && st.entersItem(it, by) &&
				(entersAnswer(by.Purpose, src) || st.cfgWardEntersExile && entersExilesAnswer(by.Purpose, src)) {
				return true
			}
			// #10224 (ward_trigger_answer.go): a row that declares its own
			// removal or exile (Summon: Ixion's chapter I).
			if triggerItemAnswers(st.bf[it.SourceCardID], it) {
				return true
			}
		}
	}
	return false
}

// entersAnswer reports whether pv's enters trigger removes a permanent like c.
func entersAnswer(pv *protocol.PurposeView, c *protocol.CardView) bool {
	if pv.EntersRemovesCreature > 0 && isCreature(c) {
		return true
	}
	if hasKeyword(c, "indestructible") {
		return false
	}
	for _, t := range strings.Split(pv.EntersDestroys, ",") {
		if t = strings.TrimSpace(t); t != "" && isType(c, t) {
			return true
		}
	}
	return false
}

// wardLife is the life c's ward asks the bot for, 0 when it asks for none.
func (st *state) wardLife(c *protocol.CardView) int {
	if c == nil || c.Controller == st.me || st.mate(c.Controller) {
		return 0
	}
	cost, ok := wardCost(c, st.wardReadsRow)
	if (!ok || cost == "") && st.wardReadsAttached {
		cost, _ = st.attachedWardCost(c)
	}
	m := wardLifeRe.FindStringSubmatch(cost)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// castWardDeclined reports whether cast m picks an opposing permanent whose
// ward's life the bot would decline to pay once the spell is on the stack.
func (p *Policy) castWardDeclined(st *state, m legal.Move, card *protocol.CardView, targets []targetRef) bool {
	if !p.cfg.CastReadsWardAnswer || st.myEval == nil || card == nil || card.CantBeCountered {
		return false
	}
	removes := p.cfg.WardPaysForRemoval && (card.Purpose.Declares("remove") || p.cfg.WardPaysForHarm && answersHost(card))
	return p.wardLifeDeclined(st, m, targets, removes)
}

// wardLifeDeclined reports whether one of m's picks is an opposing permanent
// whose ward asks for life the bot's confirm would then decline (choices.go):
// removes says the item on the stack would be priced as the bot's own
// removal there (wardOwnRemovalValue), so the pick's worth is on the accept
// side.
func (p *Policy) wardLifeDeclined(st *state, m legal.Move, targets []targetRef, removes bool) bool {
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		c := st.bf[t.ID]
		n := st.wardLife(c)
		if n <= 0 {
			continue
		}
		life := st.punishedLife(m)
		if life-n < p.cfg.LifeFloor {
			return true
		}
		accept := 1 + p.cfg.LifePayoff*float64(n) - st.w.LifeCostValue(life, n)
		if removes {
			accept += max(p.wardedPickValue(st, c.InstanceID), 0)
		} else {
			// #9036 (confirm_life_attack.go): the ward's plain confirm
			// reads the attack coming (choices.go), so the cast does too.
			// The removal confirm above (wardOwnRemovalValue) doesn't.
			accept += p.confirmLifeAttack(st, n)
		}
		if accept <= wardDecline {
			return true
		}
	}
	return false
}

// wardDecline is what declining a confirm is worth (choices.go).
const wardDecline = 0.5

// wardedPickValue is what the bot's own answer to permanent id is worth once
// its ward is paid. The answer on the stack is the one the ward would counter,
// so the pick is priced as though nothing dooms it yet.
func (p *Policy) wardedPickValue(st *state, id string) float64 {
	cfg := p.cfg
	cfg.PriceStackDoom = false
	return st.cardTargetValue(cfg, id)
}
