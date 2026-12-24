package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_graveyard_kill.go is Config.AnswerGraveyardKill (#6767): an
// opposing permanent that kills the bot as the stack resolves is removed
// now, in response.
//
// In judged-b172030a-1662-s1 the bot was at 1 life. Its own Bojuka Bog
// trigger was on the stack at the graveyard of the seat with Syr Konrad,
// the Grim, whose creature card Bloodghast lay there: "whenever ... a
// creature card leaves your graveyard, Syr Konrad deals 1 damage to each
// opponent." The trigger could not be stopped, only what it sets off. The
// bot held four answers and cast one at a Sol Ring. (That refusal was a
// second fault, ExilesSetOffNoDeaths in kill_drains.go; this file is the
// price and the timing when a bigger target competes.)
//
// The catalog declares both halves: the row that exiles the whole
// graveyard of its target player (exiles_target_graveyard) and the row
// that hurts each opponent for it (graveyard_leave_payoff). When what
// they do together reaches the bot's life, removing the source is priced
// as tokenEngineLethal's is (token_engine_lethal.go), and instant removal
// at it is not held (hold_removal.go): a spell cast now resolves first
// (CR 405.5), and a source that has left the battlefield sees nothing
// leave the graveyard. Several such sources are all priced so: any may be
// the one that matters, and a bot about to die saves no card by waiting.
//
// Only a whole graveyard is counted, off a triggered or an activated row.
// A spell that exiles one, a single card picked out of one, and what
// deaths on the stack set off (sweep_drains.go and kill_drains.go price
// those for the bot's own casts) are not.

// graveyardKills reports whether opposing permanent c deals the bot its
// whole life when the graveyards the stack empties are exiled.
func (st *state) graveyardKills(cfg Config, c *protocol.CardView) bool {
	if !cfg.AnswerGraveyardKill || c == nil || c.Controller == st.me || c.Unimplemented || st.seat == nil || st.seat.Life <= 0 ||
		(st.myEval != nil && st.myEval.CantLoseLife) {
		return false
	}
	return st.graveyardLeaveLoss(c) > 0 && st.graveyardLeaveLossAll() >= st.seat.Life
}

// graveyardLeaveLossAll is graveyardLeaveLoss over every opposing permanent.
func (st *state) graveyardLeaveLossAll() int {
	loss := 0
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller != st.me && !c.Unimplemented {
			loss += st.graveyardLeaveLoss(c)
		}
	}
	return loss
}

// graveyardLeaveLoss is what c's declared graveyard_leave_payoff rows take
// from each opponent as the stack exiles its controller's graveyard.
func (st *state) graveyardLeaveLoss(c *protocol.CardView) int {
	loss, all, creatures, read := 0, 0, 0, false
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.GraveyardLeavePayoff == nil {
			continue
		}
		if !read {
			all, creatures = st.graveyardLeaving(c.Controller)
			read = true
		}
		pay := r.Purpose.GraveyardLeavePayoff
		n := all
		if pay.CreatureCards {
			n = creatures
		}
		if pay.OncePerBatch {
			n = min(n, 1)
		}
		loss += n * (pay.DamageEachOpponent + pay.LoseLifeEachOpponent)
	}
	return loss
}

// graveyardLeaving is how many cards, and how many creature cards, leave
// seat's graveyard as the stack resolves: all of them once an item exiles
// that graveyard, whoever controls the item, and none otherwise.
func (st *state) graveyardLeaving(seat string) (all, creatures int) {
	emptied := false
	for i := range st.view.StackItems {
		emptied = emptied || st.exilesGraveyardOf(&st.view.StackItems[i], seat)
	}
	if !emptied {
		return 0, 0
	}
	for i := range st.view.Seats {
		if st.view.Seats[i].ID != seat {
			continue
		}
		for j := range st.view.Seats[i].Graveyard.Cards {
			all++
			if isCreature(&st.view.Seats[i].Graveyard.Cards[j]) {
				creatures++
			}
		}
	}
	return all, creatures
}

// exilesGraveyardOf reports whether stack item it is an ability whose
// source declares a row of its kind that exiles its target player's whole
// graveyard, aimed at seat. The source may have been sacrificed for it
// (Tormod's Crypt).
func (st *state) exilesGraveyardOf(it *protocol.StackItemView, seat string) bool {
	if it.Kind != "triggered" && it.Kind != "activated" {
		return false
	}
	aimed := false
	for _, t := range it.Targets {
		aimed = aimed || (t.Kind == "player" && t.ID == seat)
	}
	if !aimed {
		return false
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil || src.Unimplemented {
		return false
	}
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == it.Kind && r.Purpose != nil && r.Purpose.ExilesTargetGraveyard {
			return true
		}
	}
	return false
}

// answersGraveyardKill reports whether m is a cast that removes a
// permanent graveyardKills names, so it is not held.
func (p *Policy) answersGraveyardKill(st *state, m legal.Move) bool {
	if !p.cfg.AnswerGraveyardKill || m.Kind != legal.KindCast || len(st.view.StackItems) == 0 {
		return false
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil {
		return false
	}
	for _, t := range spellTargets(card, cp) {
		if t.Kind == "card" && removalPick(card, cp, t) && st.graveyardKills(p.cfg, st.bf[t.ID]) {
			return true
		}
	}
	return false
}
