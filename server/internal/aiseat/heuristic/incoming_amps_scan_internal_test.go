package heuristic

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// incomingAmpsByScan is incomingAmps as it was before data160: ampsOf
// asked once per pair of seats, a battlefield scan each. The one-pass
// version must answer exactly as it did.
func incomingAmpsByScan(st *state) map[string][]*protocol.DamageBonusView {
	out := map[string][]*protocol.DamageBonusView{}
	for i := range st.view.Seats {
		src := st.view.Seats[i].ID
		if src == st.me {
			continue
		}
		amps := damageOnlyAmps(st.ampsOf(src))
		for j := range st.view.Seats {
			ctrl := st.view.Seats[j].ID
			if ctrl == st.me || ctrl == src || st.sameTeam(ctrl, st.me) {
				continue
			}
			for _, a := range damageOnlyAmps(st.ampsOf(ctrl)) {
				if a.AnySource {
					amps = append(amps[:len(amps):len(amps)], a)
				}
			}
		}
		if len(amps) > 0 {
			out[src] = amps
		}
	}
	return out
}

// An Emperor table (two teams of three) with amplifiers on every kind of
// seat: the bot's own and its teammate's Gisela (never read), a third
// seat's Gisela and a second AnySource, an attacker's Torbran, an
// own-turn life bonus that only its controller's turn turns on, and an
// unimplemented card. Every seat's entry, in order, is what the
// per-pair scans gave, and so is each one cmdrHit asks for alone.
func TestIncomingAmpsOnePassMatchesTheScans(t *testing.T) {
	gisela := func(id, ctrl string) protocol.CardView {
		return protocol.CardView{InstanceID: id, Controller: ctrl,
			Purpose: &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 2, HalvesTaken: true, AnySource: true}}}
	}
	torbran := protocol.CardView{InstanceID: "torbran", Controller: "e2",
		Purpose: &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Plus: 2, Colors: "R"}}}
	city := protocol.CardView{InstanceID: "city", Controller: "e2",
		Purpose: &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 3}}}
	bloodletter := protocol.CardView{InstanceID: "bl", Controller: "g3",
		Purpose: &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 2, OpponentsLifeOnOwnTurn: true}}}
	broken := gisela("broken", "g4")
	broken.Unimplemented = true
	seats := []protocol.PlayerView{
		{ID: "me", Seat: 0, Team: 1}, {ID: "emp", Seat: 1, Team: 1}, {ID: "g2", Seat: 2, Team: 1},
		{ID: "g3", Seat: 3, Team: 2}, {ID: "e2", Seat: 4, Team: 2}, {ID: "g4", Seat: 5, Team: 2},
	}
	view := &protocol.GameView{Seats: seats}
	view.Battlefield.Cards = []protocol.CardView{
		gisela("mine", "me"), torbran, gisela("mate", "emp"), bloodletter,
		{InstanceID: "bear", Controller: "g3", Power: 2}, gisela("third", "g4"), broken, city,
		gisela("third2", "g3"),
	}
	for active := range seats {
		view.Turn.ActiveSeat = active
		for _, on := range []bool{true, false} {
			st := &state{me: "me", view: view, damageAmps: on, lifeAmps: true, teams: seatTeams(view)}
			want := incomingAmpsByScan(st)
			got := st.incomingAmps()
			if len(got) != len(want) {
				t.Fatalf("active %d, amps %v: %d seats with amps, want %d", active, on, len(got), len(want))
			}
			for _, s := range seats {
				if !slices.Equal(got[s.ID], want[s.ID]) {
					t.Errorf("active %d, amps %v, seat %s: %v, want %v", active, on, s.ID, got[s.ID], want[s.ID])
				}
				if one := st.incomingAmpsOf(s.ID); !slices.Equal(one, want[s.ID]) {
					t.Errorf("active %d, amps %v, incomingAmpsOf(%s): %v, want %v", active, on, s.ID, one, want[s.ID])
				}
				if by := st.ampsByController()[s.ID]; !slices.Equal(by, st.ampsOf(s.ID)) {
					t.Errorf("active %d, amps %v, ampsByController()[%s]: %v, want ampsOf's %v", active, on, s.ID, by, st.ampsOf(s.ID))
				}
			}
		}
	}
	// The case that matters: the attacker's own Torbran and City first,
	// then the third seats' Giselas, never the bot's or its emperor's.
	view.Turn.ActiveSeat = 4
	st := &state{me: "me", view: view, damageAmps: true, lifeAmps: true, teams: seatTeams(view)}
	if got := len(st.incomingAmpsOf("e2")); got != 4 {
		t.Errorf("e2's attackers carry %d amplifiers, want 4 (Torbran, City, g3's and g4's Gisela)", got)
	}
}
