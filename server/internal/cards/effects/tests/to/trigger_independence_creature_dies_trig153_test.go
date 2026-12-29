package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_creature_dies_trig153_test.go — #10017 (trig151's
// audit): "whenever a creature you control dies" rows declared no
// LeaveWatch, so the trigger-order check read Crowded Crypt, Skullclamp and
// Tributary Instructor as watching every permanent that leaves. A land
// returning to hand, a dead card going from a graveyard to a library and a
// noncreature sacrifice are no creature dying (CR 700.4), so the order of
// such a batch can't change the game (CR 603.3b).

func orderPromptsTrig153(g *game.Game) {
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
}

func TestTheCreatureDiesRowsDeclareALeaveWatch(t *testing.T) {
	for _, name := range []string{"Crowded Crypt", "Skullclamp", "Original Skullclamp", "Tributary Instructor", "Zulaport Cutthroat"} {
		oracle := effectstest.OracleByName(name)
		if oracle == "" {
			t.Fatalf("%s is not in the catalog", name)
		}
		found := false
		for _, r := range game.CatalogTriggers(oracle) {
			found = found || r.LeaveWatch.Creature
		}
		if !found {
			t.Errorf("%s: no row declares a creature leave watch", name)
		}
	}
}

// landfallGainTrig153 is "whenever a land you control enters, you gain 1
// life", so a bounce land's entry triggers it beside the bounce.
const landfallGainTrig153 = "test-trig153-landfall-gain"

func registerLandfallGainTrig153(t *testing.T) {
	t.Helper()
	effectstest.RegisterForTest(t, effects.Spec{OracleID: landfallGainTrig153, Name: "Landfall Gainer", Triggered: []game.TriggeredAbility{
		effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			c, ok := g.LookupCardForEffect(ev.CardID)
			return ok && c.Controller == source.Controller && c.IsLand()
		}, "Landfall Gainer — gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
	}})
}

// Simic Growth Chamber's bounce beside a landfall life gain, with Crowded
// Crypt on the battlefield. No land of mine is a creature, so the bounce
// takes none. On develop it asked "Crowded Crypt watches permanents leaving
// the battlefield."
func TestABounceLandBesideCrowdedCryptDoesNotAsk(t *testing.T) {
	registerLandfallGainTrig153(t)
	g := effectstest.NewCatalogGame(t)
	orderPromptsTrig153(g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Crowded Crypt", "Artifact", effectstest.OracleByName("Crowded Crypt"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Landfall Gainer", "Enchantment", landfallGainTrig153, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	effectstest.B13PlayAs(t, g, g.Turn.ActiveSeat, "Simic Growth Chamber", "Land", effectstest.OracleByName("Simic Growth Chamber"))
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}

// 151100 turn 9's own batch: Simic Growth Chamber enters tapped under
// Amulet of Vigor, so the Amulet's untap and the bounce trigger together.
// The order does matter there (untapped first, the Chamber can tap for
// mana before it goes back), so it still asks, but no longer for Crowded
// Crypt.
func TestABounceLandUnderAmuletOfVigorAsksForTheLandNotTheCrypt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	orderPromptsTrig153(g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Crowded Crypt", "Artifact", effectstest.OracleByName("Crowded Crypt"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Amulet of Vigor", "Artifact", effectstest.OracleByName("Amulet of Vigor"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	effectstest.B13PlayAs(t, g, g.Turn.ActiveSeat, "Simic Growth Chamber", "Land", effectstest.OracleByName("Simic Growth Chamber"))
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("the Amulet's untap beside the bounce of the land it untaps did not ask")
	}
	if crypt := "Crowded Crypt watches permanents leaving the battlefield."; ch.TriggerOrderWhy == crypt {
		t.Errorf("why %q", ch.TriggerOrderWhy)
	}
}

// The same batch where one of my lands is a creature (Dryad Arbor): the
// bounce can take a creature off the battlefield. The Crypt doesn't see a
// return to hand as a death, but its filter says only "a creature", so the
// order still shows.
func TestABounceLandBesideALandCreatureStillAsks(t *testing.T) {
	registerLandfallGainTrig153(t)
	g := effectstest.NewCatalogGame(t)
	orderPromptsTrig153(g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Crowded Crypt", "Artifact", effectstest.OracleByName("Crowded Crypt"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Landfall Gainer", "Enchantment", landfallGainTrig153, false)
	effectstest.B12Creature(g, me.ID, "Dryad Arbor", "Land Creature — Forest Dryad", 1, 1)
	effectstest.B13PlayAs(t, g, g.Turn.ActiveSeat, "Simic Growth Chamber", "Land", effectstest.OracleByName("Simic Growth Chamber"))
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("a bounce that can take a creature did not ask")
	}
	if want := "Crowded Crypt watches permanents leaving the battlefield."; ch.TriggerOrderWhy != want {
		t.Errorf("why %q, want %q", ch.TriggerOrderWhy, want)
	}
}

// 151100 turn 15: Murderous Rider dies beside Crowded Crypt and Tributary
// Instructor, so its tuck and the Crypt's corpse counter trigger together.
func TestMurderousRidersTuckBesideTributaryInstructorDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	orderPromptsTrig153(g)
	me := g.Seats[g.Turn.ActiveSeat]
	crypt := effectstest.PushCatalogPermanent(g, me.ID, "Crowded Crypt", "Artifact", effectstest.OracleByName("Crowded Crypt"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Tributary Instructor", "Creature — Merfolk Shaman", effectstest.OracleByName("Tributary Instructor"), false)
	rider := effectstest.PushCatalogPermanent(g, me.ID, "Murderous Rider", "Creature — Zombie Knight", effectstest.OracleByName("Murderous Rider"), false)
	destroyTrig153(t, g, rider)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if c, ok := effectstest.BattlefieldCard(g, crypt); !ok || c.Counters["corpse"] != 1 {
		t.Errorf("the Crypt has counters %v, want one corpse", c.Counters)
	}
	if z := g.FindCardZoneForEffect(rider); z == nil || z.Kind != game.ZoneLibrary {
		t.Errorf("the Rider is in %v, want the library", z)
	}
}

// 151401 turn 9: Arvinox's end-step exile beside Demonic Covenant's Demon,
// mill and self-sacrifice, with a Skullclamp on my creature. The Covenant
// isn't a creature.
func TestArvinoxAndDemonicCovenantBesideSkullclampDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	orderPromptsTrig153(g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Arvinox, the Mind Flail", "Legendary Enchantment Creature — Horror", effectstest.OracleByName("Arvinox, the Mind Flail"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Demonic Covenant", "Kindred Enchantment — Demon", effectstest.OracleByName("Demonic Covenant"), false)
	clamp := effectstest.PushCatalogPermanent(g, me.ID, "Skullclamp", "Artifact — Equipment", effectstest.OracleByName("Skullclamp"), false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	attachTrig153(t, g, clamp, bear)
	for _, p := range g.Seats {
		for i := 0; i < 4; i++ {
			effectstest.B02TopOfLibrary(p, "Stacked", "Creature — Bear")
		}
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	for i := 0; i < 16; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
		}
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, p.Chooser, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if len(g.PendingTriggers) == 0 && len(g.StackMeta) > 0 {
			break
		}
		_ = g.PassPriority()
	}
	if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
}

// A batch that can kill a creature beside Crowded Crypt still asks: at my
// upkeep a creature of mine sacrifices itself beside a life gain.
func TestACreatureSacrificeBesideCrowdedCryptStillAsks(t *testing.T) {
	const sac = "test-trig153-sacrifice-self"
	effectstest.RegisterForTest(t, effects.Spec{OracleID: sac, Name: "Upkeep Sacrificer", Triggered: []game.TriggeredAbility{
		effects.AtYourUpkeep("Upkeep Sacrificer — sacrifice it", effects.Do(effects.SacrificeThisPermanent{})),
	}})
	const gain = "test-trig153-upkeep-gain"
	effectstest.RegisterForTest(t, effects.Spec{OracleID: gain, Name: "Upkeep Gainer", Triggered: []game.TriggeredAbility{
		effects.AtYourUpkeep("Upkeep Gainer — gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
	}})
	g := effectstest.NewCatalogGame(t)
	orderPromptsTrig153(g)
	seat := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	me := g.Seats[seat]
	effectstest.PushCatalogPermanent(g, me.ID, "Crowded Crypt", "Artifact", effectstest.OracleByName("Crowded Crypt"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Upkeep Sacrificer", "Creature — Bear", sac, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Upkeep Gainer", "Enchantment", gain, false)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("a creature's sacrifice beside Crowded Crypt did not ask")
	}
	if want := "Crowded Crypt watches permanents leaving the battlefield."; ch.TriggerOrderWhy != want {
		t.Errorf("why %q, want %q", ch.TriggerOrderWhy, want)
	}
}

func destroyTrig153(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatal(err)
		}
	})
}

func attachTrig153(t *testing.T, g *game.Game, equipment, host uuid.UUID) {
	t.Helper()
	effectstest.AttachForTest(t, g, equipment, host)
}
