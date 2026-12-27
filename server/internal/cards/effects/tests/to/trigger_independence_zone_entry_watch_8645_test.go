package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_zone_entry_watch_8645_test.go — #8645 (the trig93
// audit of token and death triggers). Two entry watchers read as reactors
// to entries their printed filter can't see:
//
//   - Bloodghast's landfall watches from the graveyard, and the check read
//     a graveyard row by its watched kinds alone, never its declared
//     EntryWatch. Wurmcoil Engine's Wurms beside Syr Konrad and Bastion of
//     Remembrance asked "Bloodghast watches permanents entering the
//     battlefield" (seeds 9300003 and 9300004, T12).
//   - Pyrogoyf's "this creature or another Lhurgoyf creature you control
//     enters" was a closure with no EntryWatch, so Pitiless Plunderer's
//     Treasure beside Zulaport Cutthroat asked (9300200, T7–T9).

// t8645BloodghastInGraveyard seeds Bloodghast in owner's graveyard.
func t8645BloodghastInGraveyard(owner *game.Player) uuid.UUID {
	id := uuid.New()
	owner.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Bloodghast", TypeLine: "Creature — Vampire Spirit",
		OracleID: effectstest.BloodghastOracle, ManaCost: "{B}{B}", Power: 2, Toughness: 1, Owner: owner.ID})
	return id
}

// t8645WurmcoilBoard is the issue's board: Wurmcoil Engine and Blood
// Artist under me, Bloodghast in my graveyard, and setup's extras.
func t8645WurmcoilBoard(t *testing.T, setup func(g *game.Game, me *game.Player)) *game.Game {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	pushByName(t, g, me, "Wurmcoil Engine", "Artifact Creature — Phyrexian Wurm")
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	t8645BloodghastInGraveyard(me)
	if setup != nil {
		setup(g, me)
	}
	return g
}

// The Wurms are creatures, not lands: Bloodghast in the graveyard sees
// neither enter, so a wipe over Wurmcoil and Blood Artist goes on with no
// prompt, as it does with no Bloodghast (#8410), and Bloodghast stays put.
func TestBloodghastInTheGraveyardDoesNotSeeWurmcoilsWurms(t *testing.T) {
	g := t8645WurmcoilBoard(t, nil)
	if ch := wrath(t, g); ch != nil {
		t.Fatalf("an order prompt: %q", ch.TriggerOrderWhy)
	}
	if n := len(effectstest.BattlefieldIDsNamed(g, "Phyrexian Wurm")); n != 2 {
		t.Errorf("%d Phyrexian Wurms, want 2", n)
	}
	if effectstest.OnBattlefieldByName(g, "Bloodghast") {
		t.Error("Bloodghast returned without a land entering")
	}
}

// Under Life and Limb a static on the board could make an entering token
// a land (the check reads any type-changing static that way), so
// Bloodghast's landfall may see a Wurm, and the batch asks, naming it.
func TestBloodghastInTheGraveyardStillAsksBesideATypeChangingStatic(t *testing.T) {
	g := t8645WurmcoilBoard(t, func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, "Life and Limb", "Enchantment", lifeAndLimbOracle, false)
	})
	ch := wrath(t, g)
	if ch == nil {
		t.Fatal("a type-changing static on the board must keep the prompt")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "Bloodghast") {
		t.Errorf("asked %q, want Bloodghast named", ch.TriggerOrderWhy)
	}
}

// A land entering under Bloodghast's owner is what it sees. Uro's two
// rows (its sacrifice and its draw and land drop) go on with no prompt
// when nothing watches lands (#8572); with Bloodghast in the graveyard the
// land drop may set off its landfall, so the pair asks, naming it.
func TestBloodghastInTheGraveyardStillAsksBesideALandDrop(t *testing.T) {
	for _, ghast := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.ToMain(t, g)
		effectstest.HandCardForTest(me, "Forest", "Basic Land — Forest", "")
		if ghast {
			t8645BloodghastInGraveyard(me)
		}
		uro := effectstest.SeedGraveyardCard(t, g, "Uro, Titan of Nature's Wrath", "Legendary Creature — Elder Giant", uroOracle)
		g.WithWriteLock(func() {
			if err := g.ReturnFromGraveyardForEffect(uro, game.ZoneBattlefield); err != nil {
				t.Fatalf("ReturnFromGraveyardForEffect: %v", err)
			}
		})
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		switch {
		case !ghast && ch != nil:
			t.Fatalf("Uro's pair asked with nothing watching lands: %q", ch.TriggerOrderWhy)
		case ghast && ch == nil:
			t.Fatal("Uro's land drop beside a graveyard Bloodghast did not ask")
		case ghast && !strings.Contains(ch.TriggerOrderWhy, "Bloodghast"):
			t.Errorf("asked %q, want Bloodghast named", ch.TriggerOrderWhy)
		}
	}
}

// Pyrogoyf's row declares its filter, and the probe in
// TestEntryWatchSubtypeRowsMatchOnlyTheirFilter holds it to it.
func TestPyrogoyfDeclaresItsLhurgoyfEntryWatch(t *testing.T) {
	d := effects.Defs[effectstest.OracleByName("Pyrogoyf")]
	if d == nil {
		t.Fatal("no catalog definition for Pyrogoyf")
	}
	for _, r := range d.Triggered {
		w := r.EntryWatch
		if w.Creature && w.YourControl && len(w.Subtypes) == 1 && w.Subtypes[0] == "Lhurgoyf" {
			return
		}
	}
	t.Error("Pyrogoyf declares no Lhurgoyf-creature-you-control entry watch")
}

// The issue's batch: Pitiless Plunderer's Treasure beside Blood Artist's
// drain, with Pyrogoyf on the battlefield. A Treasure is no Lhurgoyf
// creature, so every order is the same game.
func TestATreasureBesidePyrogoyfDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", effectstest.BloodArtistOracle, false)
	pushByName(t, g, me, "Pyrogoyf", "Creature — Lhurgoyf")
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.ToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, bear)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Plunderer's Treasure and Blood Artist's drain beside Pyrogoyf asked: %q", ch.TriggerOrderWhy)
	}
	if n := treasuresOf(g, me.ID); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}
