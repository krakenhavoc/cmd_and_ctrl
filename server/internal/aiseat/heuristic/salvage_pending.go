package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// salvage_pending.go is #10085's Config.SalvageReadsOwnSalvage: a
// salvage at a permanent the bot's own salvage on the stack already
// takes.
//
// #7206's salvage (net_removal.go) prices removal with a declared return
// at the bot's own doomed permanent at the return: Pongify at its own
// creature under an opponent's Murder leaves it a 3/3 Ape. stackHarmTo
// reads only the items of seats other than the permanent's controller,
// so the bot's own Pongify, once cast, changes nothing for the next
// offer, and the same window priced Rapid Hybridization at the same
// creature as the same salvage. Cast above the Pongify it destroys the
// creature first and fizzles the Pongify: one 3/3 either way, a card
// spent for nothing. Seed 16101016 turn 6, simic-ramp's own end step:
// Pongify, then Rapid Hybridization, at its Acidic Slime under Murder.
//
// With the switch on, a removal pick of the bot's own permanent that a
// spell of the bot's on the stack already removes with a declared return
// is worth nothing.

// ownSalvagePending reports whether an instant or sorcery of the bot's on
// the stack removes its own permanent c with a declared return for that
// pick (Pongify, Rapid Hybridization, Beast Within).
func (st *state) ownSalvagePending(c *protocol.CardView) bool {
	if c == nil || c.Controller != st.me {
		return false
	}
	items := st.view.StackItems
	for i := range items {
		it := &items[i]
		if it.Kind != "spell" || it.Controller != st.me {
			continue
		}
		card := st.stack[it.SourceCardID]
		if !declaresRemoval(card) {
			continue
		}
		for _, ref := range it.Targets {
			if ref.ID != c.InstanceID {
				continue
			}
			cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
			if e := castEntryFor(card, cp, targetRef{Slot: ref.Slot, Mode: ref.Mode}); e != nil && e.Returns != nil {
				return true
			}
		}
	}
	return false
}

// ownItemDooms reports whether stackHarmTo counts the bot's own items at
// permanent c (Config.DoomReadsOwnPasser): c is one it holds now whose
// control passes on (passesAway), so removal it has already cast at c is
// harm the next removal need not repeat. Seed 16105023 turn 6 (data161):
// dimir-ninjas cast Path to Exile at the Alexios it held, then Swords to
// Plowshares at it above the Path; seed 16105025 turn 10, Reality Shift
// then Infernal Grasp.
//
// data199 (passer_holder_doom.go): the same for whoever holds c, so an
// opponent's removal at the Alexios it holds dooms it for the bot too.
func (st *state) ownItemDooms(c *protocol.CardView) bool {
	return st.doomReadsOwnPasser && st.holderPasses(c)
}
