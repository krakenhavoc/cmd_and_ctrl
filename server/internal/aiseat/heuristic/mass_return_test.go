package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mass_return_test.go — #6923: Living Death priced by whose creatures
// come back, and what their entries deal the bot.

// livingDeath is Living Death as the catalog declares it.
func livingDeath(id string) protocol.CardView {
	c := spell(id, 0, "Living Death", "{3}{B}{B}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creature", How: "sacrifice"}, ReturnsGraveyardCreatures: true}
	return c
}

// enterPinger is a permanent of controller's whose creature_enters row
// deals each opponent n.
func enterPinger(c protocol.CardView, n int) protocol.CardView {
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "damage each opponent", Purpose: &protocol.PurposeView{
		CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: n}}}}
	return c
}

// A 13012 sw R7: the bot at 7, its own graveyard two small creatures;
// seat 1's graveyard six creatures, Witty Roastmaster among them, and
// Purphoros (not a creature) on its battlefield. The returns deal the bot
// 6×2 + 5×1: Living Death is refused.
func TestLivingDeathIntoAnOpponentsEntryEngineIsRefused(t *testing.T) {
	purphoros := enterPinger(creature(cardID(1), 1, "Purphoros, God of the Forge", 6, 5), 2)
	purphoros.TypeLine = "Legendary Enchantment — God"
	theirs := []protocol.CardView{enterPinger(creature(cardID(10), 1, "Witty Roastmaster", 3, 2), 1)}
	for i := range 5 {
		theirs = append(theirs, creature(cardID(11+i), 1, "Hellrider", 3, 3))
	}
	mine := []protocol.CardView{creature(cardID(30), 0, "Doomed Traveler", 1, 1), creature(cardID(31), 0, "Bloodghast", 2, 1)}
	in := livingDeathTable(t, 7, mine, theirs, purphoros)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Cast Living Death" {
		t.Fatalf("cast Living Death into 17 damage at 7 life")
	}
	// Undeclared, as before #6923, it was cast at its flat price.
	in.View.Seats[0].Hand.Cards[0].Purpose = nil
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "Cast Living Death" {
		t.Fatalf("undeclared, chose %q (%s); the test no longer shows the difference", chose(t, in, d), d.Reason)
	}
}

// The other way round: the bot's graveyard holds the creatures and the
// opponents' are empty, so the swap is worth casting.
func TestLivingDeathThatReturnsTheBotsCreaturesIsCast(t *testing.T) {
	var mine []protocol.CardView
	for i := range 4 {
		mine = append(mine, creature(cardID(30+i), 0, "Grave Titan", 6, 6))
	}
	in := livingDeathTable(t, 30, mine, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Living Death" {
		t.Fatalf("chose %q, want Living Death returning four 6/6s", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceMassReturns = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "Cast Living Death" {
		t.Logf("without the price Living Death is also cast")
	}
}

func livingDeathTable(t *testing.T, life int, mine, theirs []protocol.CardView, bf ...protocol.CardView) aiseat.Input {
	t.Helper()
	bf = append(bf, creature(cardID(40), 1, "Beetleback Chief", 2, 2))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withHand(livingDeath(cardID(20))), withGraveyard(mine...)),
			newSeat(1, withLife(30), withGraveyard(theirs...)), newSeat(2, withLife(30))},
		withBattlefield(append(bf, manaLands(5, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), "Cast Living Death"))
}

// #6923's leftover: a graveyard card carries no ability rows, so a
// returning Witty Roastmaster counted nothing. With RememberEnterPayoffs
// the policy reads the rows it saw on the battlefield earlier in the
// game: at 6 life, Roastmaster and five other creatures coming back are
// 5 damage, and Living Death is refused.
func TestLivingDeathRemembersAReturningRoastmaster(t *testing.T) {
	var mine []protocol.CardView
	for i := range 4 {
		mine = append(mine, creature(cardID(30+i), 0, "Grave Titan", 6, 6))
	}
	theirs := []protocol.CardView{creature(cardID(10), 1, "Witty Roastmaster", 3, 2)}
	for i := range 5 {
		theirs = append(theirs, creature(cardID(11+i), 1, "Hellrider", 3, 3))
	}
	in := livingDeathTable(t, 6, mine, theirs)

	// Earlier this game: Roastmaster on seat 1's battlefield, rows shown.
	seen := livingDeathTable(t, 30, nil, nil, enterPinger(creature(cardID(50), 1, "Witty Roastmaster", 3, 2), 1))
	seen.View.ID = in.View.ID

	p := heuristic.New()
	decide(t, p, seen)
	if got := chose(t, in, decide(t, p, in)); got == "Cast Living Death" {
		t.Fatalf("cast Living Death at 6 life into a returning Roastmaster and five creatures")
	}
	// A policy that never saw Roastmaster's rows casts it.
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Living Death" {
		t.Fatalf("a fresh policy chose %q; the test no longer shows the difference", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.RememberEnterPayoffs = false
	q := heuristic.NewWithConfig(cfg)
	decide(t, q, seen)
	if got := chose(t, in, decide(t, q, in)); got != "Cast Living Death" {
		t.Fatalf("with RememberEnterPayoffs off the policy chose %q; the switch no longer shows the difference", got)
	}
}
