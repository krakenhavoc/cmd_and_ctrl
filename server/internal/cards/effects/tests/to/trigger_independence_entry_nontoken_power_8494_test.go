package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_entry_nontoken_power_8494_test.go — #8494:
// Guardian Project's "nontoken creature" and Garruk's Uprising's "creature
// with power 4 or greater" sat in closures the trigger-order check
// couldn't read, so a batch that made a 0/1 Plant or a 3/3 Golem asked
// "X watches permanents entering the battlefield" (trig74's seeds
// 7474101 t16, 7474103 t7 and t13). Here Beskir Shieldmate's 1/1 Human
// Warrior is the token, and Blood Artist's drain the other item.

const (
	t75GuardianProjectOracle = "4f9e07ae-6341-4b46-9f77-f17ab659d266"
	t75GarruksUprisingOracle = "3127ae9b-a7a7-43ec-89d7-688f8445b33d"
	t75BeskirShieldmate      = "a1090a50-2347-48d0-bb67-379accb8e02d"
	t75GloriousAnthemOracle  = "e3886fe8-9b76-4613-8891-4ec74657c087"
)

// t75ShieldmateDies is Blood Artist, the watchers named and Beskir
// Shieldmate under the active player, and the Shieldmate dying: its
// Warrior token beside Blood Artist's drain.
func t75ShieldmateDies(t *testing.T, watchers ...[3]string) *game.Game {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", effectstest.BloodArtistOracle, false)
	for _, w := range watchers {
		effectstest.PushCatalogPermanent(g, me.ID, w[0], w[1], w[2], false)
	}
	mate := effectstest.PushCatalogPermanent(g, me.ID, "Beskir Shieldmate", "Creature — Human Warrior", t75BeskirShieldmate, false)
	effectstest.ToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, mate)
	return g
}

var (
	t75GuardianProject = [3]string{"Guardian Project", "Enchantment", t75GuardianProjectOracle}
	t75GarruksUprising = [3]string{"Garruk's Uprising", "Enchantment", t75GarruksUprisingOracle}
	t75GloriousAnthem  = [3]string{"Glorious Anthem", "Enchantment", t75GloriousAnthemOracle}
)

// The Warrior is a token and a 1/1, so neither watcher can see it enter:
// every order is the same game.
func TestATokenTooWeakOrNotACardBesideAFilteredEntryWatcherDoesNotAsk(t *testing.T) {
	for name, ws := range map[string][][3]string{
		"none":              nil,
		"Guardian Project":  {t75GuardianProject},
		"Garruk's Uprising": {t75GarruksUprising},
		"both":              {t75GuardianProject, t75GarruksUprising},
	} {
		t.Run(name, func(t *testing.T) {
			g := t75ShieldmateDies(t, ws...)
			me, opp := g.Seats[0], g.Seats[1]
			life, oppLife, hand := me.Life, opp.Life, len(me.Hand.Cards)
			if ch := t61Settle(t, g); ch != nil {
				t.Fatalf("Beskir Shieldmate's Warrior and Blood Artist's drain beside %s asked: %q", name, ch.TriggerOrderWhy)
			}
			if me.Life != life+1 || opp.Life != oppLife-1 {
				t.Errorf("life %d → %d and %d → %d, want +1 and -1", life, me.Life, oppLife, opp.Life)
			}
			if len(me.Hand.Cards) != hand {
				t.Errorf("hand %d → %d: a watcher drew for a 1/1 token", hand, len(me.Hand.Cards))
			}
		})
	}
}

// An anthem could change the token's power as it enters, so the printed
// 1 is not read and the order still shows. (Glorious Anthem makes it a
// 2/2, which still doesn't reach 4: the check is blunt on purpose.)
func TestAPowerFilterIsNotReadBesideAnAnthem(t *testing.T) {
	g := t75ShieldmateDies(t, t75GarruksUprising, t75GloriousAnthem)
	if ch := t61Settle(t, g); ch == nil {
		t.Fatal("Beskir Shieldmate's Warrior beside Garruk's Uprising and Glorious Anthem did not ask")
	}
}

// Guardian Project still sees a nontoken creature, and Garruk's Uprising
// one of power 4 or more: TestEntryWatchRowsMatchOnlyTheirFilter probes
// both rows, and this holds the declarations to the issue.
func TestGuardianProjectAndGarruksUprisingDeclareTheirEntryFilters(t *testing.T) {
	for oracle, want := range map[string]game.EntryWatch{
		t75GuardianProjectOracle: {Creature: true, YourControl: true, Nontoken: true},
		t75GarruksUprisingOracle: {Creature: true, YourControl: true, MinPower: 4},
	} {
		d := effects.Defs[oracle]
		if d == nil {
			t.Fatalf("%s: no catalog definition", oracle)
		}
		found := false
		for _, r := range d.Triggered {
			if r.EntryWatch.Creature == want.Creature && r.EntryWatch.YourControl == want.YourControl &&
				r.EntryWatch.Nontoken == want.Nontoken && r.EntryWatch.MinPower == want.MinPower {
				found = true
			}
		}
		if !found {
			t.Errorf("%s declares no entry watch %+v", oracle, want)
		}
	}
}
