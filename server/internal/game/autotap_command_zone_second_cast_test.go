package game

import (
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// autotap_command_zone_second_cast_test.go — tap90's audit (S75, #3615).
// Casting one command-zone card leaves the colours, and the tax, of the
// other: an Oathbreaker and its signature spell (ADR 0249), and partner
// commanders at an Emperor table's emperor and general seats (ADR 0250).
// Each card is priced at its own tax (CR 903.8). tap67 and tap72 pinned
// an untaxed {U} spell; these pin the taxed ones and the dual land that
// must be kept.

// secondCastBoard puts `lands` (name, type line) on `p`'s battlefield in
// `order`, casts `first` from the command zone auto-tapped, and reports
// whether `second` (at `secondTax` generic) can still be paid, with the
// lands left untapped.
func secondCastBoard(t *testing.T, g *Game, p *Player, first uuid.UUID, second string, secondTax int, lands [][2]string, order []int) (bool, []string) {
	t.Helper()
	ids := make([]uuid.UUID, len(lands))
	for _, k := range order {
		ids[k] = pushBattlefieldForTest(g, p.ID, fmt.Sprintf("%s %d", lands[k][0], k), lands[k][1], "")
	}
	if err := g.CastSpell(p.ID, first, CastSpellParams{Strict: true, AutoTap: true, FromZone: string(ZoneCommand)}); err != nil {
		t.Fatalf("cast from the command zone: %v", err)
	}
	var left []string
	for k, id := range ids {
		if !tappedForTest(g, id) {
			left = append(left, lands[k][0])
		}
	}
	cost, err := ParseCost(second)
	if err != nil {
		t.Fatal(err)
	}
	cost.Generic += secondTax
	return topUpPays(g, p.ID, cost), left
}

// bothOrders is the lands' order as dealt, then reversed.
func bothOrders(n int) [][]int {
	fwd, rev := make([]int, n), make([]int, n)
	for i := range n {
		fwd[i], rev[i] = i, n-1-i
	}
	return [][]int{fwd, rev}
}

var (
	scIsland   = [2]string{"Island", "Basic Land — Island"}
	scMountain = [2]string{"Mountain", "Basic Land — Mountain"}
	scSwamp    = [2]string{"Swamp", "Basic Land — Swamp"}
	scVents    = [2]string{"Vents", "Land — Island Mountain"}
	scCanal    = [2]string{"Canal", "Land — Island Swamp"}
)

func TestAutoTapLeavesATaxedSignatureSpellWhenCastingTheOathbreaker(t *testing.T) {
	cases := []struct {
		name              string
		ob, sig           string
		obCasts, sigCasts int
		lands             [][2]string
		mustKeep          string
	}{
		// {2}{U} after one cast: the dual is the only blue source.
		{"taxed spell", "{1}{R}", "{U}", 0, 1, [][2]string{scVents, scMountain, scMountain, scSwamp, scSwamp}, "Vents"},
		// {3}{R} then {2}{U}{R}: every land is needed, and the Island goes
		// to the Oathbreaker so the dual's red is left for the spell.
		{"both taxed", "{1}{R}", "{U}{R}", 1, 1, [][2]string{scVents, scMountain, scMountain, scMountain, scIsland, scSwamp, scSwamp, scSwamp}, "Vents"},
		// {3}{R} then {U}{B}: an Island and a Swamp, or the Canal, stay.
		{"taxed Oathbreaker", "{R}", "{U}{B}", 1, 0, [][2]string{scMountain, scMountain, scMountain, scIsland, scSwamp, scCanal}, ""},
	}
	for _, tc := range cases {
		for _, order := range bothOrders(len(tc.lands)) {
			g := newOathbreakerTable(t)
			p := g.Seats[0]
			ob, sig := commandCards(t, p)
			for i := range p.Command.Cards {
				switch p.Command.Cards[i].InstanceID {
				case sig.InstanceID:
					p.Command.Cards[i].ManaCost = tc.sig
				case ob.InstanceID:
					p.Command.Cards[i].ManaCost = tc.ob
				}
			}
			p.CommanderCasts[ob.InstanceID] = tc.obCasts
			p.CommanderCasts[sig.InstanceID] = tc.sigCasts
			p.Hand.Cards = nil
			ok, left := secondCastBoard(t, g, p, ob.InstanceID, tc.sig, 2*tc.sigCasts, tc.lands, order)
			if !ok || (tc.mustKeep != "" && !slices.Contains(left, tc.mustKeep)) {
				t.Errorf("%s, order %v: left %v, want the signature spell (%s plus %d) payable", tc.name, order, left, tc.sig, 2*tc.sigCasts)
			}
		}
	}
}

// CR 809: an Emperor table's emperor and general seats each have their own
// command zone, and a partner's tax is its own.
func TestAutoTapLeavesTheTaxedPartnerAtAnEmperorTable(t *testing.T) {
	// {1}{R}, then the partner's {2}{U}{B} after one cast: six of seven
	// lands, with blue and black left.
	lands := [][2]string{scMountain, scMountain, scMountain, scCanal, scIsland, scSwamp, scSwamp}
	for _, role := range []string{"emperor", "general"} {
		for _, order := range bothOrders(len(lands)) {
			g := newEmperorGame(t)
			seat := g.StartingSeat
			if role == "general" {
				seat = (seat + 1) % EmperorSeats
			}
			advanceToStepOfSeat(t, g, seat, StepPrecombatMain)
			p := g.Seats[seat]
			var first *Card
			for i := range p.Command.Cards {
				if p.Command.Cards[i].IsCommander {
					first = &p.Command.Cards[i]
				}
			}
			if first == nil {
				t.Fatalf("%s: no commander in the command zone", role)
			}
			first.ManaCost, first.TypeLine = "{1}{R}", "Legendary Creature — Human"
			partner := *first
			partner.InstanceID, partner.Name, partner.ManaCost = uuid.New(), "Partner", "{U}{B}"
			p.Command.Cards = append(p.Command.Cards, partner)
			firstID := first.InstanceID
			p.CommanderCasts[partner.InstanceID] = 1
			p.Hand.Cards = nil
			var keep []Card
			for _, c := range g.Battlefield.Cards {
				if c.Controller != p.ID {
					keep = append(keep, c)
				}
			}
			g.Battlefield.Cards = keep
			if ok, left := secondCastBoard(t, g, p, firstID, "{U}{B}", 2, lands, order); !ok {
				t.Errorf("%s, order %v: left %v, want the partner's {2}{U}{B} payable", role, order, left)
			}
		}
	}
}
