package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_finality_open_static_10123_test.go — #10123: a
// finality counter on a permanent no item touches made every card-moving
// batch ask while a power/toughness static on the board was "open"
// (staysOnBattlefieldLocked's boardProps.open). Smoldering Stagecoach's
// power, a characteristic-defining ability of its own (CR 604.3), was one:
// its AppliesTo is effects.SelfOnly, but it didn't declare SelfOnly, so the
// check read it as a static that could lower any permanent's toughness. It
// can't touch the finality permanent at all (CR 122.1h's replacement
// applies only to that permanent going to a graveyard). The registry now
// declares SelfOnly on every static whose AppliesTo is effects.SelfOnly,
// and Nighthawk Scavenger declares its own.

func t10123Board(statics ...[2]string) func(g *game.Game, me *game.Player) {
	// A 3/3, so a -1/-1 static leaves it alive before the batch.
	return t10123BoardWith("Creature — Human", 3, 3, 0, statics...)
}

// t10123BoardWith puts the statics' cards on my side, then a bystander of
// the type line and size with a finality counter and damage marked on it.
func t10123BoardWith(typeLine string, power, toughness, damage int, statics ...[2]string) func(g *game.Game, me *game.Player) {
	return func(g *game.Game, me *game.Player) {
		for _, s := range statics {
			effectstest.PushCatalogPermanent(g, me.ID, s[0], s[1], effectstest.OracleByName(s[0]), false)
		}
		id := effectstest.B12Creature(g, me.ID, "Bystander", typeLine, power, toughness)
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
				c.Counters = map[string]int{game.CounterFinality: 1}
				c.DamageMarked = damage
			}
		}
	}
}

// Each static here opened the board on develop: a CDA that sizes its own
// source only.
func TestAFinalityCounterBesideASelfOnlyCDADoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	for _, s := range [][2]string{
		{"Smoldering Stagecoach", "Artifact — Vehicle"},
		{"Nighthawk Scavenger", "Creature — Vampire Rogue"},
	} {
		t.Run(s[0], func(t *testing.T) {
			board := t10123Board(s)
			a, b := uroOrdersAgree(t, "Forest", forest, nil, board)
			if a != b {
				t.Fatalf("the order shows:\n%s\n%s", a, b)
			}
			asked, got := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, board)
			if asked != 0 {
				t.Errorf("Uro's pair beside %s and a finality counter on another permanent asked %d times", s[0], asked)
			}
			if got != a {
				t.Errorf("the unasked game differs:\n%s\n%s", got, a)
			}
		})
	}
}

// The control: a static that lowers every creature's toughness still
// refuses, as before.
func TestAFinalityCounterBesideAStaticThatLowersToughnessStillAsks(t *testing.T) {
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	board := t10123Board([2]string{"Night of Souls' Betrayal", "Legendary Enchantment"})
	if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, board); asked != 1 {
		t.Errorf("asked %d times, want 1", asked)
	}
}

// The registry's declaration: a static whose AppliesTo is effects.SelfOnly
// is SelfOnly in the filed def, and one with another AppliesTo is not.
func TestAStaticThatAppliesToItsSourceByEffectsSelfOnlyIsDeclaredSelfOnly(t *testing.T) {
	for _, c := range []struct {
		name string
		want bool
	}{
		{"Smoldering Stagecoach", true},
		{"Night of Souls' Betrayal", false},
	} {
		key := effectstest.OracleByName(c.name)
		d := effects.Defs[key]
		if d == nil || len(d.Static) == 0 {
			t.Fatalf("%s: no filed def with a static under %q", c.name, key)
		}
		if got := d.Static[0].SelfOnly; got != c.want {
			t.Errorf("%s: SelfOnly %v, want %v", c.name, got, c.want)
		}
	}
	spec, _ := effects.Lookup(effectstest.OracleByName("Smoldering Stagecoach"))
	if spec.Static[0].SelfOnly {
		t.Error("the card file's own static was changed, not a copy")
	}
}

// A lord's "+1/+1" (a declared anthem) only raises toughness: a 1/1 Merfolk
// with a finality counter is 2/2 under Merrow Reejerey and would still be
// alive without it, so the batch doesn't ask. With 1 damage marked it would
// die if the anthem stopped applying, so it still asks.
func TestAFinalityCounterUnderAnAnthemAsksOnlyWhenTheAnthemKeepsItAlive(t *testing.T) {
	parallelUnlessRace(t)
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	lord := [2]string{"Merrow Reejerey", "Creature — Merfolk Soldier"}
	sturdy := t10123BoardWith("Creature — Merfolk", 1, 1, 0, lord)
	a, b := uroOrdersAgree(t, "Forest", forest, nil, sturdy)
	if a != b {
		t.Fatalf("the order shows:\n%s\n%s", a, b)
	}
	if asked, got := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, sturdy); asked != 0 {
		t.Errorf("a finality Merfolk that survives without the anthem asked %d times", asked)
	} else if got != a {
		t.Errorf("the unasked game differs:\n%s\n%s", got, a)
	}
	propped := t10123BoardWith("Creature — Merfolk", 1, 1, 1, lord)
	if asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, propped); asked != 1 {
		t.Errorf("a finality Merfolk the anthem keeps alive asked %d times, want 1", asked)
	}
}
