package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activated_removal_doom.go is #9574: removal by an activated ability,
// read while it is on the stack.
//
// stackHarmTo (stack_doom.go) counted an activation's declared damage or
// exile entry (AbilitiesOnStack) and a loyalty row's destroys_target
// (StackDestroyRows). Soul Snare's "{W}, Sacrifice this enchantment: Exile
// target creature that's attacking you" declared only `remove`, so its
// pick stayed a live permanent: at a Two-Headed Giant table (seed 9510070,
// turn 7) one head sacrificed Soul Snare to exile Patron of the Vein and
// the other then paid {4} for Labyrinth of Skophos at the same Patron. On
// seed 9510010, turn 6, a Path to Exile followed Stalking Leonin's exile at
// one Goldspan Dragon. Nothing in it needs a team.
//
// `remove` alone does not say the pick goes: a targeted activated row
// declares it for damage, a bounce, a tap, a steal, a counter, counters
// taken off and a removal from combat too. So with
// Config.StackActivatedRemoval the row must also declare how it removes its
// target: removes_by_exile, or destroys_target, which an indestructible
// pick survives. The catalog's rows that open by exiling or destroying
// their target declare one (TestActivatedRemovalDeclaresHow).
//
// Stalking Leonin exiles its pick only "if it's controlled by the chosen
// player", and is read all the same: the choice is the activator's own, who
// knows it when picking.
//
// An activated item goes on the stack once its costs are paid
// (game/activated.go), so an ability read here is a paid one. Like the rest
// of stack_doom.go this bets on the item resolving.
//
// Config.MateCombatRemoval is the issue's other half: #8380's
// leavesCombat (combat_removal_pending.go) reads a teammate's pending
// Labyrinth of Skophos as it reads the bot's own.

// stackItemPurpose is the declared purpose of an activated stack item's
// row. The row is read off the source's activations, or off its ability
// rows when those are gone: a source sacrificed as a cost is in the
// graveyard, whose view lists its rows but no activations.
func (st *state) stackItemPurpose(it *protocol.StackItemView) *protocol.PurposeView {
	if _, row := st.stackItemRow(it); row != nil {
		return row.Purpose
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil || it.Label == "" {
		return nil
	}
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == "activated" && r.Label == it.Label {
			return r.Purpose
		}
	}
	return nil
}

// activationRemoves reports whether activated stack item it destroys or
// exiles c, one of its targets (Config.StackActivatedRemoval).
func (st *state) activationRemoves(it *protocol.StackItemView, c *protocol.CardView) bool {
	if !st.stackActivatedRemoval || it.Kind != "activated" || c == nil {
		return false
	}
	if st.elkDooms(it, c) {
		// elk_doom.go (data201): Oko's +1 at an opponent's permanent.
		return true
	}
	if st.treasureDooms(it, c) {
		// treasure_doom.go (data203): Vraska's −2 at an opponent's creature.
		return true
	}
	pv := st.stackItemPurpose(it)
	if !purposeRemoves(pv) || !pv.RemovesByExile && (!pv.DestroysTarget || hasKeyword(c, "indestructible")) {
		return false
	}
	return slices.ContainsFunc(it.Targets, func(ref protocol.TargetRefView) bool {
		return ref.ID == c.InstanceID && plainPick(entryAt(pv, ref.Slot))
	})
}
