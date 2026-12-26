package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_return_owed.go is Config.CommanderAwaitsReturn (#7784): CR
// 903.9a's "put it into the command zone?" is answered no when the
// commander is already owed a return to the battlefield.
//
// ADR 0115 owner decision 2 sends a commander home unless its owner could
// cast it where it is. Two more cases bring it back for nothing, and a
// "yes" loses both: the card goes home as a new object (CR 400.7), the
// return finds nothing, and the commander comes back only by a cast from
// the command zone at {2} more (CR 903.8).
//
//   - A delayed return (CR 603.7): Disorder in the Court, Otherworldly
//     Journey, Flickerwisp, Eerie Interlude, Obzedat. The view lists it in
//     delayed_triggers, naming the exiled card by the id the prompt asks
//     about. In seed 544007 (#7784) one Disorder in the Court exiled two
//     opposing commanders, Mirko and Nelly Borca, and both owners sent
//     them home.
//   - A dies trigger that returns the card, still waiting (CR 704.3 asks
//     before it goes on the stack): Supernatural Stamina, Malakir
//     Rebirth, undying, persist. It is in pending_triggers with the
//     commander as its source, labelled "… — return it …" or
//     "Undying — return <name>".
//
// A return that puts the card under an opponent's control ("under your
// control" on an opponent's delayed trigger) is not a reason to wait.

// commanderReturnOwed reports whether the commander card id, named
// `name`, is owed a return to the battlefield by a delayed or a waiting
// trigger. skipLeaves is Config.CommanderSkipsLeavesReturns (#8481): an
// opponent's "until it leaves the battlefield" exile is not owed.
func (st *state) commanderReturnOwed(id, name string, skipLeaves bool) bool {
	if id == "" {
		return false
	}
	for i := range st.view.DelayedTriggers {
		d := &st.view.DelayedTriggers[i]
		label := strings.ToLower(d.Label)
		if !strings.Contains(label, "return") {
			continue
		}
		if d.Controller != st.me && strings.Contains(label, "under your control") {
			continue
		}
		// #8481: an opponent's "until it leaves the battlefield" exile.
		if skipLeaves && st.leavesReturnStuck(d) {
			continue
		}
		for _, c := range d.Cards {
			if c == id {
				return true
			}
		}
	}
	for i := range st.view.PendingTriggers {
		t := &st.view.PendingTriggers[i]
		if t.SourceCardID == id && returnsItself(t.Label, name) {
			return true
		}
	}
	return false
}

// returnsItself reports whether a trigger label from a card says it returns
// that card: "Supernatural Stamina — return it to the battlefield tapped",
// "Undying — return Mikaeus, the Unhallowed".
func returnsItself(label, name string) bool {
	_, rest, ok := strings.Cut(label, " — ")
	if !ok {
		return false
	}
	rest = strings.ToLower(rest)
	if strings.HasPrefix(rest, "return it") {
		return true
	}
	return name != "" && strings.HasPrefix(rest, "return "+strings.ToLower(name))
}

// commanderReturnName is the name of the card a commander_return prompt
// asks about, read from the exile or graveyard it is in.
func (st *state) commanderReturnName(id string) string {
	zones := []*protocol.ZoneView{&st.view.Exile}
	for i := range st.view.Seats {
		zones = append(zones, &st.view.Seats[i].Graveyard)
	}
	for _, z := range zones {
		for i := range z.Cards {
			if z.Cards[i].InstanceID == id {
				return z.Cards[i].Name
			}
		}
	}
	return ""
}
