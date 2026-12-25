package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_8039_test.go — #8039: a flicker's delayed "return
// the exiled card to the battlefield under its owner's control at the
// beginning of the next end step" declares an entry footprint, so it is
// compared with the rest of its batch instead of always asking.

// exiledCard8039 puts a card owned by owner into exile, as a flicker
// leaves it.
func exiledCard8039(g *game.Game, owner uuid.UUID, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), owner, owner
	g.Exile.PushTop(c)
	return c.InstanceID
}

func exiledBear(g *game.Game, owner uuid.UUID) uuid.UUID {
	return exiledCard8039(g, owner, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
}

func exiledForest(g *game.Game, owner uuid.UUID) uuid.UUID {
	return exiledCard8039(g, owner, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
}

func pushStatue(g *game.Game, controller uuid.UUID) {
	effectstest.PushCatalogPermanent(g, controller, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
}

// The issue's repro: Flickerwisp's return of a vanilla creature beside
// God-Pharaoh's Statue's drain. No prompt, the Bear is back under its
// owner and the opponent lost 1.
func TestFlickerReturnOfAVanillaCreatureBesideStatueDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	pushStatue(g, me.ID)
	scheduleAtEndStep(g, me.ID, "Flickerwisp — return the exiled card", effects.ReturnExiledToOwnersBody, exiledBear(g, me.ID))
	life := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	bears := effectstest.BattlefieldIDsNamed(g, "Bear")
	if len(bears) != 1 {
		t.Fatalf("%d Bears on the battlefield, want the returned one", len(bears))
	}
	if c, _ := g.LookupCardForEffect(bears[0]); c.Controller != me.ID {
		t.Errorf("the Bear returned under %s, want its owner", c.Controller)
	}
	if opp.Life != life-1 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-1)
	}
}

func TestFlickerReturnsThatCannotShowDoNotAsk(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me, opp *game.Player)
	}{
		{"an opponent's creature returns under its owner beside the Statue", func(g *game.Game, me, opp *game.Player) {
			pushStatue(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Flickerwisp — return the exiled card", effects.ReturnExiledToOwnersBody, exiledBear(g, opp.ID))
		}},
		{"Semester's End's return with counters beside the Statue", func(g *game.Game, me, opp *game.Player) {
			pushStatue(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Semester's End — return the exiled cards", effects.ReturnExiledWithAdditionalCountersBody, exiledBear(g, me.ID))
		}},
		{"Morningtide's Light's tapped return beside the Statue", func(g *game.Game, me, opp *game.Player) {
			pushStatue(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Morningtide's Light — return the exiled cards", effects.ReturnExiledToOwnersTappedBody, exiledBear(g, me.ID))
		}},
		{"a land returning beside the Statue", func(g *game.Game, me, opp *game.Player) {
			pushStatue(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Silver Surfer, Cosmic Voyager — return the exiled cards", effects.ReturnExiledLandsTappedBody, exiledForest(g, me.ID))
		}},
		{"Tatyova beside an opponent's land returning under its owner", func(g *game.Game, me, opp *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid", effectstest.TatyovaOracle, false)
			scheduleAtEndStep(g, me.ID, "Flickerwisp — return the exiled card", effects.ReturnExiledToOwnersBody, exiledForest(g, opp.ID))
			scheduleAtEndStep(g, me.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
		}},
		{"a return beside a sacrifice of a token", func(g *game.Game, me, opp *game.Player) {
			scheduleAtEndStep(g, me.ID, "Flickerwisp — return the exiled card", effects.ReturnExiledToOwnersBody, exiledBear(g, me.ID))
			scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice the token", effects.SacrificeListedCardsBody, vanillaToken(g, me.ID))
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		c.setup(g, me, opp)
		effectstest.AdvanceTo(t, g, game.StepEnd)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Errorf("%s: asked for an order: %q", c.name, ch.TriggerOrderWhy)
		}
	}
}

// What can show keeps the prompt: Soul Warden sees the creature enter
// (reactor), Tatyova sees my land enter, Platoon Dispenser's "if you
// control two or more other creatures" counts the returned creature
// (condition), a returning card with a triggered ability of its own, and
// a legendary card whose owner already controls one by its name.
func TestFlickerReturnStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"Soul Warden sees the creature enter", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
			pushStatue(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Flickerwisp — return the exiled card", effects.ReturnExiledToOwnersBody, exiledBear(g, me.ID))
		}},
		{"Tatyova sees my land enter", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid", effectstest.TatyovaOracle, false)
			scheduleAtEndStep(g, me.ID, "Flickerwisp — return the exiled card", effects.ReturnExiledToOwnersBody, exiledForest(g, me.ID))
			scheduleAtEndStep(g, me.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
		}},
		{"Platoon Dispenser's if counts the creature", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Platoon Dispenser", "Artifact Creature — Construct", platoonDispenserOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
			scheduleAtEndStep(g, me.ID, "Flickerwisp — return the exiled card", effects.ReturnExiledToOwnersBody, exiledBear(g, me.ID))
		}},
		{"the returning card has a trigger of its own", func(g *game.Game, me *game.Player) {
			pushStatue(g, me.ID)
			warden := exiledCard8039(g, me.ID, game.Card{Name: "Soul Warden", TypeLine: "Creature — Human Cleric",
				OracleID: effectstest.B04SoulWardenOracle, Power: 1, Toughness: 1})
			scheduleAtEndStep(g, me.ID, "Flickerwisp — return the exiled card", effects.ReturnExiledToOwnersBody, warden)
		}},
		{"a legend its owner controls one of", func(g *game.Game, me *game.Player) {
			pushStatue(g, me.ID)
			effectstest.PushCatalogPermanent(g, me.ID, "Legend", "Legendary Creature — Human", "", false)
			legend := exiledCard8039(g, me.ID, game.Card{Name: "Legend", TypeLine: "Legendary Creature — Human", Power: 2, Toughness: 2})
			scheduleAtEndStep(g, me.ID, "Flickerwisp — return the exiled card", effects.ReturnExiledToOwnersBody, legend)
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		c.setup(g, me)
		effectstest.AdvanceTo(t, g, game.StepEnd)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
			t.Errorf("%s: no prompt, want one", c.name)
		} else {
			t.Logf("%s: %q", c.name, ch.TriggerOrderWhy)
		}
	}
}
