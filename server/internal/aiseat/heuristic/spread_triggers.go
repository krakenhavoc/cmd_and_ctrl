package heuristic

import (
	"encoding/json"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spread_triggers.go is #7025's Config.SpreadTriggerPicks: a trigger of
// the bot's own does not aim at a pick one of its other triggers already
// takes.
//
// #6750 stopped an activation from stacking on a pick its pending
// activation already takes. Triggers still did it. When several of the
// bot's triggers went on the stack together it aimed each at the same
// best pick, and every one after the first fizzled (CR 608.2b):
//
//   - three Hullbreaker Horror bounces at one Mondrak, Glory Dominus while
//     Meren and Gray Merchant attacked it (53010 B, turn 28);
//   - three Omnath, Locus of Rage pings of 3 at a 1-loyalty The Eternal
//     Wanderer, with Elspeth and the 47-life leader open (53106 A, turn 47);
//   - two Coercive Recruiter steals at Thassa, God of the Sea, below
//     devotion and so no creature, while Hakbal and Alandra attacked
//     (54106 A, turn 29).
//
// A trigger's targets are chosen as it is put on the stack (CR 603.3d), so
// a batch-mate already announced waits in `pending_triggers` with its
// picks, not in `stack_items`. With the switch on:
//
//   - a pick that an item of the bot's own on the stack or in the pending
//     batch already targets, with an effect a second resolution adds
//     nothing to (a bounce, a steal, an exile, a destroy: restackPick), is
//     dropped from the answer's price and charged repeatedPickPrice, so the
//     next-best pick wins;
//   - stack_doom.go's read of what the stack does to a permanent counts
//     the pending batch too, and a planeswalker the stack's damage already
//     kills is worth nothing more to a ping (damageCardValue), so Omnath's
//     second 3 goes elsewhere once the first is enough.
//
// Damage, a pump and a change until end of turn still stack, and a pick of
// a player is never dropped.
//
// #10230: a card in a graveyard that an item of the bot's own already
// targets is dropped too, whether the pick helps or harms it: the first
// resolution takes the card out of the graveyard, so a repeat is
// countered (CR 608.2b). The next trigger takes another card, or none
// when it may ("up to one"), and keeps the rest of its effect.

// repeatedPickPrice is what each dropped repeat costs the answer: below
// any fresh pick, so an answer that repeats is taken only when nothing
// else is legal.
const repeatedPickPrice = -0.5

// dropOwnRepeatedPicks is targets without the card picks an item of the
// bot's own already takes, and how many it dropped. Zero when the Config
// is off or the prompt is not the bot's own pick. A pick whose clause
// helps what it picks drops only a graveyard card (#10230).
func (p *Policy) dropOwnRepeatedPicks(st *state, ch *protocol.PendingChoiceView, targets []targetRef) ([]targetRef, int) {
	if !p.cfg.SpreadTriggerPicks || ch == nil || ch.PickTarget == nil || len(targets) == 0 {
		return targets, 0
	}
	if ch.PickTarget.ChosenFor != "" && ch.PickTarget.ChosenFor != st.me {
		return targets, 0
	}
	beneficial := ch.PickTarget.Beneficial
	var rest []targetRef
	n := 0
	for _, t := range targets {
		if t.Kind == "card" && ((!beneficial && st.ownItemTakes(t.ID)) || st.ownItemTakesFromGraveyard(t.ID)) {
			n++
			continue
		}
		rest = append(rest, t)
	}
	if n == 0 {
		return targets, 0
	}
	return rest, n
}

// ownItemTakes reports whether an item the bot controls, on the stack or
// announced in the pending batch, targets the opposing permanent id with
// an effect a second resolution adds nothing to.
func (st *state) ownItemTakes(id string) bool {
	c := st.bf[id]
	if c == nil || c.Controller == st.me {
		return false
	}
	for _, items := range [][]protocol.StackItemView{st.view.StackItems, st.view.PendingTriggers} {
		for i := range items {
			it := &items[i]
			if it.Controller != st.me {
				continue
			}
			for _, ref := range it.Targets {
				if ref.ID == id && restackPick(st.ownItemEntry(it, ref)) {
					return true
				}
			}
		}
	}
	return false
}

// ownItemTakesFromGraveyard reports whether an item the bot controls, on
// the stack or announced in the pending batch, already targets the card
// id in a graveyard (#10230). Whatever that item does to the card, a
// return, a reanimation or an exile, moves it out of the graveyard when
// it resolves, so a second pick of it has no legal target left and its
// item is countered by game rules (CR 608.2b), everything else it does
// with it: three Spawnbed Protector triggers at one Hideous Taskmaster
// returned it once and lost four Eldrazi Scions (seed 17710003, T11).
func (st *state) ownItemTakesFromGraveyard(id string) bool {
	if st.graveyard[id] == nil {
		return false
	}
	for _, items := range [][]protocol.StackItemView{st.view.StackItems, st.view.PendingTriggers} {
		for i := range items {
			it := &items[i]
			if it.Controller != st.me {
				continue
			}
			for _, ref := range it.Targets {
				if ref.ID == id {
					return true
				}
			}
		}
	}
	return false
}

// ownItemEntry is the declared entry for one pick of a stack item: a
// trigger's row, an activation's row or a spell's cast. Nil when none is
// declared.
func (st *state) ownItemEntry(it *protocol.StackItemView, ref protocol.TargetRefView) *protocol.TargetPurposeView {
	switch it.Kind {
	case "triggered":
		if _, pu := st.stackItemTrigger(it); pu != nil {
			return entryAt(pu, ref.Slot)
		}
	case "activated":
		if _, row := st.stackItemRow(it); row != nil {
			return rowTargetEntry(row, ref.Slot)
		}
	case "spell":
		if card := st.stack[it.SourceCardID]; card != nil {
			return castEntryFor(card, castParams{AlternativeCost: it.AltCost, Modes: it.Modes}, targetRef{Slot: ref.Slot, Mode: ref.Mode})
		}
	}
	return nil
}

// repeatedPicksValue prices answer m as the same answer without its n
// repeated picks, less repeatedPickPrice for each.
func (p *Policy) repeatedPicksValue(st *state, m legal.Move, rest []targetRef, n int) (float64, string) {
	var params map[string]json.RawMessage
	if err := json.Unmarshal(m.Params, &params); err != nil {
		return 0, "pick target"
	}
	delete(params, "target")
	if rest == nil {
		rest = []targetRef{}
	}
	raw, err := json.Marshal(rest)
	if err != nil {
		return 0, "pick target"
	}
	params["targets"] = raw
	if m.Params, err = json.Marshal(params); err != nil {
		return 0, "pick target"
	}
	v, why := p.valueOfChoice(st, m)
	return v + repeatedPickPrice*float64(n), why + ", not a pick its own item already takes"
}
