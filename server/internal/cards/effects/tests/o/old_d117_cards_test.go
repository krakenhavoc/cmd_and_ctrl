package testso

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_d117_cards_test.go — Champions of Kamigawa, gap batch d117 (#5603). Each
// test plays the real catalog entry and asserts what its text says.

const (
	oldD117Rootrunner = "9c83c32e-798e-40aa-9bb6-6ef5500d273b"
	oldD117Sachi      = "0d7969b0-193b-4da0-a9eb-bd1c98016ee1"
	oldD117Samurai    = "6df6e834-1917-4bf4-b0b7-09834bf90fb2"
	oldD117Scuttling  = "f9927216-edf2-4ef7-90eb-447b9e08f7b3"
	oldD117Sensei     = "63305fd4-068f-498b-a01e-0b375c592797"
	oldD117Serpent    = "bc606d13-6c01-4f22-a514-1d0a16ec4cf6"
	oldD117Shell      = "a8b24b38-019c-45e7-a5f4-a1bc3014f7a2"
	oldD117Shimatsu   = "af24dc1c-6726-4788-8be8-609ee19ad2c8"
	oldD117Shisato    = "8658cd14-6826-4308-b6ce-fcfd8f2e17ed"
	oldD117Sideswipe  = "07180afc-5c63-42e0-907b-0ed52f777165"
)

// oldD117Activate activates row 0 of source with its target, and declines a Soulshift return.
func oldD117Activate(t *testing.T, g *game.Game, who, source, target uuid.UUID) {
	t.Helper()
	if err := g.ActivateCatalogAbility(who, source, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(target)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	// A Soulshift creature that sacrificed itself asks for its own trigger's
	// target first: the sacrificed card itself is a legal Spirit card.
	if effectstest.LatestPickTarget(g, who) != nil {
		effectstest.PickCard(t, g, who, source)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestTriggerPrompt(g, who) != nil {
		effectstest.AnswerLatestTriggerPrompt(t, g, who, false)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldD117EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD117Rootrunner: "Rootrunner",
		oldD117Sachi:      "Sachi, Daughter of Seshiro",
		oldD117Samurai:    "Samurai of the Pale Curtain",
		oldD117Scuttling:  "Scuttling Death",
		oldD117Sensei:     "Sensei Golden-Tail",
		oldD117Serpent:    "Serpent Skin",
		oldD117Shell:      "Shell of the Last Kappa",
		oldD117Shimatsu:   "Shimatsu the Bloodcloaked",
		oldD117Shisato:    "Shisato, Whispering Hunter",
		oldD117Sideswipe:  "Sideswipe",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD117RootrunnerSacrificesToTuckALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	runner := effectstest.B12Push(g, me.ID, "Rootrunner", "Creature — Spirit", oldD117Rootrunner, 3, 3)
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Their Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.Acrb1AddMana(t, g, me.ID, "{G}{G}")
	lib := opp.Library.Size()
	oldD117Activate(t, g, me.ID, runner, land)
	if g.Battlefield.Contains(runner) {
		t.Error("Rootrunner was not sacrificed")
	}
	if g.Battlefield.Contains(land) || opp.Library.Size() != lib+1 {
		t.Errorf("the land is on the battlefield %v, library %d → %d, want it tucked on top", g.Battlefield.Contains(land), lib, opp.Library.Size())
	}
}

func TestOldD117ScuttlingDeathShrinksATargetByOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	crab := effectstest.B12Push(g, me.ID, "Scuttling Death", "Creature — Spirit", oldD117Scuttling, 4, 2)
	bear := effectstest.AuraBear(g, opp.ID)
	oldD117Activate(t, g, me.ID, crab, bear)
	if g.Battlefield.Contains(crab) {
		t.Error("Scuttling Death was not sacrificed")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 1 || tough != 1 {
		t.Errorf("the target is %d/%d, want 1/1", p, tough)
	}
}

func TestOldD117SachiPumpsOtherSnakesAndGivesShamansMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sachi := effectstest.B12Push(g, me.ID, "Sachi, Daughter of Seshiro", "Legendary Creature — Snake Shaman", oldD117Sachi, 1, 3)
	snake := effectstest.B12Creature(g, me.ID, "My Snake", "Creature — Snake", 1, 1)
	shaman := effectstest.B12Creature(g, me.ID, "My Shaman", "Creature — Human Shaman", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Snake", "Creature — Snake Shaman", 1, 1)
	for _, tc := range []struct {
		id           uuid.UUID
		power, tough int
		what         string
	}{
		{sachi, 1, 3, "Sachi"}, {snake, 1, 2, "your other Snake"}, {shaman, 1, 1, "your Shaman"}, {theirs, 1, 1, "an opponent's Snake"},
	} {
		if p, tough := effectstest.EffectivePTOf(t, g, tc.id); p != tc.power || tough != tc.tough {
			t.Errorf("%s is %d/%d, want %d/%d", tc.what, p, tough, tc.power, tc.tough)
		}
	}
	grants := func(id uuid.UUID) int {
		c, _ := effectstest.BattlefieldCard(g, id)
		return len(c.Effective().GrantedAbilities)
	}
	if grants(shaman) == 0 || grants(sachi) == 0 {
		t.Error("your Shamans (Sachi included) did not get the mana ability")
	}
	if grants(snake) != 0 || grants(theirs) != 0 {
		t.Error("a non-Shaman or an opponent's Shaman got the mana ability")
	}
}

func TestOldD117SamuraiExilesPermanentsInsteadOfTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Samurai of the Pale Curtain", "Creature — Fox Samurai", oldD117Samurai, 2, 2)
	bear := effectstest.AuraBear(g, opp.ID)
	effectstest.DestroyIt(t, g, bear)
	if g.Battlefield.Contains(bear) {
		t.Fatal("the bear is still on the battlefield")
	}
	if opp.Graveyard.Contains(bear) {
		t.Error("the bear went to the graveyard")
	}
	if z := g.FindCardZoneForEffect(bear); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the bear is in %v, want exile", z)
	}
	// A card that is not a permanent is untouched: a discarded card still
	// reaches the graveyard.
	card := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: card, Name: "Spare", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	g.WithWriteLock(func() {
		if err := g.DiscardCardsKeyedForEffect(opp.ID, []uuid.UUID{card}, uuid.Nil, game.KeyedTail{}); err != nil {
			t.Fatalf("discard: %v", err)
		}
	})
	if !opp.Graveyard.Contains(card) {
		t.Error("a discarded card was exiled; it is not a permanent")
	}
}

func TestOldD117SenseiGivesBushidoAndSamuraiAndATrainingCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	sensei := effectstest.B12Push(g, me.ID, "Sensei Golden-Tail", "Legendary Creature — Fox Samurai", oldD117Sensei, 2, 1)
	bear := effectstest.AuraBear(g, me.ID)
	effectstest.Acrb1AddMana(t, g, me.ID, "{W}{W}")
	oldD117Activate(t, g, me.ID, sensei, bear)
	c, _ := effectstest.BattlefieldCard(g, bear)
	if c.Counters["training"] != 1 {
		t.Errorf("training counters %d, want 1", c.Counters["training"])
	}
	if !slices.Contains(c.Effective().Subtypes, "Samurai") {
		t.Error("the creature did not become a Samurai")
	}
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBecomesBlocked, Actor: g.Seats[1].ID, Source: bear, CardID: bear, Target: bear})
	})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("the creature is %d/%d after becoming blocked, want 3/3 from the granted bushido", p, tough)
	}
	// The ability is sorcery-speed: a second try with the creature tapped
	// is refused (the Sensei is tapped by its own cost).
	if err := g.ActivateCatalogAbility(me.ID, sensei, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)}); err == nil {
		t.Error("a tapped Sensei activated again")
	}
}

func TestOldD117SerpentSkinPumpsAndRegenerates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.AuraBear(g, me.ID)
	aura := effectstest.AuraCast(t, g, "Serpent Skin", oldD117Serpent, bear)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("enchanted bear is %d/%d, want 3/3", p, tough)
	}
	effectstest.Acrb1AddMana(t, g, me.ID, "{G}")
	effectstest.Pr7Activate(t, g, me.ID, aura, 0, game.ActivateAbilityParams{})
	effectstest.DestroyIt(t, g, bear)
	if !g.Battlefield.Contains(bear) {
		t.Error("the regeneration shield did not save the creature")
	}
}

func TestOldD117ShimatsuEntersWithACounterPerSacrificedPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.PushDevourFodder(g, me.ID, "Goblin")
	b := effectstest.B12Permanent(g, me.ID, "Trinket", "Artifact")
	keep := effectstest.PushDevourFodder(g, me.ID, "Kept Goblin")
	id := effectstest.CastDevourer(t, g, "Shimatsu the Bloodcloaked", oldD117Shimatsu)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntrySacrifice, me.ID, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DevourPlusOnes(g, id); got != 2 {
		t.Fatalf("+1/+1 counters %d, want 2", got)
	}
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !g.Battlefield.Contains(keep) {
		t.Error("exactly the two chosen permanents should have been sacrificed")
	}
}

func TestOldD117ShisatoSacrificesASnakeEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	shisato := effectstest.B12Push(g, me.ID, "Shisato, Whispering Hunter", "Legendary Creature — Snake Warrior", oldD117Shisato, 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other Snake", "Creature — Snake", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.Cmdr2WaitForChooseCards(t, g, me.ID)
	cands := p.ChooseCards
	if !effectstest.HasID(cands, other) || !effectstest.HasID(cands, shisato) || effectstest.HasID(cands, bear) {
		t.Errorf("the sacrifice offers %v, want only the two Snakes", cands)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, other)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(other) || !g.Battlefield.Contains(shisato) || !g.Battlefield.Contains(bear) {
		t.Error("only the chosen Snake should have been sacrificed")
	}
}

func TestOldD117ShisatoSkipsTheDamagedPlayersNextUntap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	shisato := effectstest.B12Push(g, me.ID, "Shisato, Whispering Hunter", "Legendary Creature — Snake Warrior", oldD117Shisato, 2, 2)
	land := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: opp.ID, Controller: opp.ID, Tapped: true,
	})
	effectstest.DealCombatDamageToPlayer(g, shisato, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	if !effectstest.PermanentTapped(g, land) {
		t.Error("the damaged player's land untapped; the untap step should have been skipped")
	}
}

func TestOldD117SideswipeOnlyTargetsAnArcaneSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.AuraBear(g, me.ID)
	if err := effectstest.CastCatalogSpellErr(t, g, "Sideswipe", "Instant", oldD117Sideswipe, effectstest.CardTarget(bear)); err == nil {
		t.Error("Sideswipe targeted a permanent that is not an Arcane spell")
	}
}

func TestOldD117ShellExilesASpellAimedAtYouAndLetsYouCastIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	shell := effectstest.B12Push(g, me.ID, "Shell of the Last Kappa", "Legendary Artifact", oldD117Shell, 0, 0)
	// A refusal: a card that is not a spell on the stack is no target.
	spare := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: spare, Name: "Jolt", TypeLine: "Instant", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
	effectstest.Acrb1AddMana(t, g, me.ID, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, shell, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(spare)}); err == nil && effectstest.LatestPickTarget(g, me.ID) == nil {
		t.Error("the Shell targeted a card that is not a spell on the stack")
	}
	g.PendingChoices = nil
	// A Lava Spike aimed at you is exiled, and the life total is untouched.
	life := me.Life
	spike := effectstest.CastCatalogSpell(t, g, "Lava Spike", "Sorcery — Arcane", "2837888c-bfa8-4955-9334-0605ad409f7e", []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}})
	oldD117Activate(t, g, me.ID, shell, spike)
	if z := g.FindCardZoneForEffect(spike); z == nil || z.Kind != game.ZoneExile {
		t.Fatalf("the spell is in %v, want exile", z)
	}
	if me.Life != life {
		t.Errorf("life %d → %d: the exiled spell still had an effect", life, me.Life)
	}
	// The Shell untaps for the test, then pays its second ability: a free cast
	// of the exiled spell is offered.
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == shell {
				g.Battlefield.Cards[i].Tapped = false
			}
		}
	})
	effectstest.Acrb1AddMana(t, g, me.ID, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, shell, 1, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("second ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(shell) {
		t.Error("the Shell was not sacrificed")
	}
	offered := false
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == me.ID {
			offered = true
		}
	}
	if !offered {
		t.Error("no free-cast offer for the exiled spell")
	}
}
