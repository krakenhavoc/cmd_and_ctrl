package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_self_keyword_8724_test.go — #8724: a landfall row
// whose whole effect is "this creature gains <keyword> until end of turn"
// (or "loses defender", or Baloth Woodcrasher's "+4/+4 and trample") was
// a closure, so beside every other trigger in its batch the prompt asked
// "The game can't yet compare X's trigger with the others" (trig101's
// audit: 728 landfall prompts from 64 cards). Its footprint is a write
// of its source alone.

var t8724SelfGrants = []struct {
	card    [3]string
	keyword string
	lose    bool
}{
	{[3]string{"Snapping Creeper", "Creature — Plant", "bb4e1340-da63-46b8-a5e3-79dfedec3e78"}, "vigilance", false},
	{[3]string{"Fledgling Griffin", "Creature — Griffin", "314748a6-4e7f-4afb-b77e-5ef366e02b90"}, "flying", false},
	{[3]string{"Geyser Glider", "Creature — Elemental Beast", "840d1002-abf4-4d05-945a-05c3fe9a2ebd"}, "flying", false},
	{[3]string{"Belligerent Whiptail", "Creature — Wurm", "cf0a15f5-5f41-4eea-81f7-02059b9586a2"}, "first strike", false},
	{[3]string{"Surrakar Marauder", "Creature — Surrakar", "23c52252-1e65-4e04-98d3-0ac06a565016"}, "intimidate", false},
	{[3]string{"Baloth Woodcrasher", "Creature — Beast", "faaf9975-74df-4e9d-be0c-19a446cd507c"}, "trample", false},
	{[3]string{"Shoal Serpent", "Creature — Serpent", "8a1d14c2-ca31-4711-b385-f4af0c1c0b04"}, "defender", true},
}

// Beside Courser of Kruphix's gain, or beside Rampaging Baloths' Beast,
// the grant touches nothing the other item does: no prompt, and the
// keyword changes.
func TestALandfallSelfKeywordBesideAGainOrATokenDoesNotAsk(t *testing.T) {
	for _, c := range t8724SelfGrants {
		for _, other := range [][3]string{t83Courser, t83Baloths} {
			t.Run(c.card[0]+" beside "+other[0], func(t *testing.T) {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[0]
				src := effectstest.PushCatalogPermanent(g, me.ID, c.card[0], c.card[1], c.card[2], false)
				effectstest.PushCatalogPermanent(g, me.ID, other[0], other[1], other[2], false)
				if c.lose {
					g.WithWriteLock(func() {
						for i := range g.Battlefield.Cards {
							if g.Battlefield.Cards[i].InstanceID == src {
								g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, c.keyword)
							}
						}
					})
				}
				effectstest.ToMain(t, g)
				had := effectstest.HasKeywordOf(g, src, c.keyword)
				effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
				if ch := t61Settle(t, g); ch != nil {
					t.Fatalf("asked: %q", ch.TriggerOrderWhy)
				}
				if got := effectstest.HasKeywordOf(g, src, c.keyword); got != !c.lose {
					t.Errorf("%s: %v → %v after the landfall, want %v", c.keyword, had, got, !c.lose)
				}
			})
		}
	}
}

// Snapping Creeper is a Plant: Avenger of Zendikar's landfall puts a
// counter on it, so the two items write one creature and the batch still
// asks.
func TestSnappingCreeperBesideAvengerOfZendikarStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Snapping Creeper", "Creature — Plant", "bb4e1340-da63-46b8-a5e3-79dfedec3e78", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Avenger of Zendikar", "Creature — Elemental", effectstest.AvengerOfZendikarOracle, false)
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Snapping Creeper's vigilance beside Avenger's counter on each Plant did not ask")
	}
}
