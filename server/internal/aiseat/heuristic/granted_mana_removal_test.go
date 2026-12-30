package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// granted_mana_removal_test.go is #9899's Config.RemovalReadsGrantedMana
// (granted_mana_removal.go).

// opposingRingTable is seat 1's Ring of Unity with two Signets carrying
// its grant, and the bot's Disenchant offered at the Ring and at a Signet.
func opposingRingTable(t *testing.T, signets int) aiseat.Input {
	t.Helper()
	opp := func(c protocol.CardView) protocol.CardView {
		c.Owner, c.Controller = seatID(1).String(), seatID(1).String()
		return c
	}
	ring := opp(protocol.CardView{InstanceID: cardID(30), Name: "Ring of Unity", TypeLine: "Artifact", ManaCost: "{7}", KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{ringGrant(cardID(30))}})
	board := []protocol.CardView{ring}
	for i := range signets {
		board = append(board, opp(ringSignet(cardID(31+i), cardID(30))))
	}
	// A lone Signet of seat 2's, with no grant on it.
	lone := ringSignet(cardID(40), cardID(30))
	lone.Owner, lone.Controller = seatID(2).String(), seatID(2).String()
	lone.ManaAbilities = lone.ManaAbilities[:1]
	board = append(board, lone)
	kill := spell(cardID(1), 0, "Disenchant", "{1}{W}")
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(append(manaLands(3, 0, 100), board...)...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Disenchant the Ring", cardTarget(cardID(30))),
		castMove(t, 0, kill.InstanceID, "Disenchant the lone Signet", cardTarget(cardID(40))),
		castMove(t, 0, kill.InstanceID, "Disenchant a Signet under the Ring", cardTarget(cardID(31))))
}

func grantedRemovalPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.RemovalReadsGrantedMana = on
	return heuristic.NewWithConfig(c)
}

// Destroying the Ring takes its own {C}{C} and each Signet's granted
// {C}{C}, six mana a turn; destroying a Signet under it takes that
// Signet's three. With the switch off the Signet's removal was priced
// over the Ring's; with it the Ring goes, and a Signet carrying no grant
// is priced as before.
func TestRemovingAnOpposingManaGrantorCountsTheGrants(t *testing.T) {
	in := opposingRingTable(t, 2)
	price := func(on bool, label string) float64 { return rankValue(t, grantedRemovalPolicy(on), in, label) }
	const ring, under, lone = "Disenchant the Ring", "Disenchant a Signet under the Ring", "Disenchant the lone Signet"
	if price(false, ring) > price(false, under) {
		t.Fatalf("switch off: the Ring %.2f, a Signet under it %.2f; the test no longer shows the old pick", price(false, ring), price(false, under))
	}
	if price(true, ring) <= price(true, under) {
		t.Errorf("the Ring's removal %.2f, a Signet under it %.2f: want the Ring higher by its grants", price(true, ring), price(true, under))
	}
	if !nearly(price(true, lone), price(false, lone)) || !nearly(price(true, under), price(false, under)) {
		t.Errorf("a Signet granting nothing: %.2f/%.2f on, %.2f/%.2f off; want the same", price(true, lone), price(true, under), price(false, lone), price(false, under))
	}
	if got := chose(t, in, decide(t, grantedRemovalPolicy(true), in)); got != ring {
		t.Errorf("chose %q, want the Ring", got)
	}
}

// With nothing carrying its grant, the Ring is priced as before.
func TestRemovingALoneOpposingGrantorIsUnchanged(t *testing.T) {
	in := opposingRingTable(t, 0)
	if on, off := rankValue(t, grantedRemovalPolicy(true), in, "Disenchant the Ring"),
		rankValue(t, grantedRemovalPolicy(false), in, "Disenchant the Ring"); !nearly(on, off) {
		t.Errorf("%.2f on, %.2f off; want the same with no Signet under the Ring", on, off)
	}
}
