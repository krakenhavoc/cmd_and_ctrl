package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f050_cards_test.go — S82 gap batch f050 (#6479). Every test plays the
// real catalog entry through the engine.

const (
	f050Car       = "58e7e904-a925-48fb-998a-17c647a2c448"
	f050Squirrel  = "4cdea12f-f221-4afa-9a41-21007bbbacc8"
	f050Goblin    = "29dd5665-ebd9-4034-a8ad-962f12a63e6a"
	f050Toggle    = "7a50327b-c742-47ef-917d-2b712c47ad50"
	f050Kong      = "e2438ff9-f260-454d-a256-e38c22446f49"
	f050Cicadas   = "dcbf8d0d-a5a8-4dc2-828f-25ccfe87fe0f"
	f050SpellCost = "{2}{R}"
)

func TestF050EveryCardIsRegisteredFull(t *testing.T) {
	for id, name := range map[string]string{
		f050Car: "Aetherflux Car", f050Squirrel: "Form of the Squirrel", f050Goblin: "Goblin Secret Agent",
		f050Toggle: "Togglodyte", f050Kong: "Uktabi Kong", f050Cicadas: "17-Year Cicadas",
	} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// f050CastFiller casts a spell with the given mana cost for free as `p`.
func f050CastFiller(t *testing.T, g *game.Game, p *game.Player, cost string) {
	t.Helper()
	id := effectstest.HandCardFull(p, "Filler", "Instant", cost, "", nil)
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast filler: %v", err)
	}
}

func TestF050AetherfluxCarChargesFourPerManaValueAndTakesAnExtraTurnAt121(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	car := effectstest.PushCatalogPermanent(g, me.ID, "Aetherflux Car", "Artifact — Vehicle", f050Car, false)
	f050CastFiller(t, g, me, f050SpellCost)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.BattlefieldCountersOf(g, car, game.CounterCharge); got != 12 {
		t.Fatalf("charge counters = %d, want 12 (four times a mana value of 3)", got)
	}
	if err := g.ActivateCatalogAbility(me.ID, car, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("took an extra turn with 12 counters")
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(car, game.CounterCharge, 109); err != nil {
			t.Fatal(err)
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, car, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate with 121: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ExtraTurns) != 1 {
		t.Errorf("extra turns queued = %d, want 1", len(g.ExtraTurns))
	}
	if got := effectstest.BattlefieldCountersOf(g, car, game.CounterCharge); got != 0 {
		t.Errorf("charge counters left = %d, want 0", got)
	}
}

func TestF050GoblinSecretAgentRevealsARandomCardEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, next.ID, "Goblin Secret Agent", "Creature — Goblin Rogue", f050Goblin, false)
	for _, n := range []string{"One", "Two", "Three"} {
		effectstest.HandCardFull(next, n, "Sorcery", "{1}", "", nil)
	}
	from := len(g.Events)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	revealed := map[uuid.UUID]bool{}
	for _, ev := range g.Events[from:] {
		if ev.Kind == game.EventRevealCards {
			revealed[ev.CardID] = true
		}
	}
	if len(revealed) != 1 {
		t.Fatalf("revealed %d cards, want exactly 1", len(revealed))
	}
	for id := range revealed {
		if !next.Hand.Contains(id) {
			t.Error("the revealed card is not in the hand it came from")
		}
	}
}

func TestF050TogglodyteStartsOnAndTogglesOnEverySpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	tog := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: tog, Name: "Togglodyte", TypeLine: "Artifact Creature — Golem", ManaCost: "{3}", OracleID: f050Toggle, Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, tog, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.ChosenNumberOf(tog); got != 1 {
		t.Fatalf("switch = %d after entering, want 1 (on)", got)
	}
	f050CastFiller(t, g, opp, "{1}")
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.ChosenNumberOf(tog); got != 0 {
		t.Fatalf("switch = %d after a spell, want 0 (off)", got)
	}
	// Off: it can't attack or block.
	if r := effectstest.GaLayered(t, g, tog).Effective().Restrictions; r&(game.CantAttack|game.CantBlock) != game.CantAttack|game.CantBlock {
		t.Errorf("restrictions %v while off, want can't attack or block", r)
	}
	f050CastFiller(t, g, me, "{1}")
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.ChosenNumberOf(tog); got != 1 {
		t.Errorf("switch = %d after a second spell, want 1 (on again)", got)
	}
	if r := effectstest.GaLayered(t, g, tog).Effective().Restrictions; r&(game.CantAttack|game.CantBlock) != 0 {
		t.Errorf("restrictions %v while on, want none", r)
	}
}

func TestF050UktabiKongDestroysEveryArtifactWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.PushCatalogPermanent(g, me.ID, "My Rock", "Artifact", "", false)
	theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Their Rock", "Artifact", "", false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	kong := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: kong, Name: "Uktabi Kong", TypeLine: "Creature — Ape", ManaCost: "{5}{G}{G}{G}", OracleID: f050Kong, Power: 8, Toughness: 8, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, kong, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.OnBattlefieldByID(g, mine) || effectstest.OnBattlefieldByID(g, theirs) {
		t.Error("an artifact survived")
	}
	if !effectstest.OnBattlefieldByID(g, bear) || !effectstest.OnBattlefieldByID(g, kong) {
		t.Error("a non-artifact was destroyed")
	}
}

func TestF050UktabiKongTapsTwoApesForAnApeToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	kong := effectstest.PushCatalogPermanent(g, me.ID, "Uktabi Kong", "Creature — Ape", f050Kong, true)
	ape := effectstest.B12Creature(g, me.ID, "Little Ape", "Creature — Ape", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, kong, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{ape, bear}}); err == nil {
		t.Error("tapped a non-Ape for the cost")
	}
	before := len(g.Battlefield.Cards)
	if err := g.ActivateCatalogAbility(me.ID, kong, 0, game.ActivateAbilityParams{Strict: true, TapIDs: []uuid.UUID{kong, ape}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.Battlefield.Cards) != before+1 {
		t.Errorf("battlefield %d → %d, want one new token", before, len(g.Battlefield.Cards))
	}
}

func TestF050SeventeenYearCicadasMakesTenInsectsThenSuspendsAndLosesCountersPerSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	card := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: card, Name: "17-Year Cicadas", TypeLine: "Sorcery", ManaCost: "{7}{W}", OracleID: f050Cicadas, Colors: []string{"W"}, Owner: me.ID, Controller: me.ID})
	before := len(g.Battlefield.Cards)
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.Battlefield.Cards) != before+10 {
		t.Errorf("battlefield %d → %d, want ten Insects", before, len(g.Battlefield.Cards))
	}
	c := effectstest.GaLayered(t, g, card)
	if !game.CardIsSuspended(c) || c.Counters[game.CounterTime] != 17 {
		t.Fatalf("card not exiled suspended with 17 time counters: %+v", c)
	}
	f050CastFiller(t, g, me, "{1}")
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.GaLayered(t, g, card); c.Counters[game.CounterTime] != 16 {
		t.Errorf("time counters = %d after a spell, want 16", c.Counters[game.CounterTime])
	}
}

func TestF050FormOfTheSquirrelMakesASquirrelAndLosesWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	form := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: form, Name: "Form of the Squirrel", TypeLine: "Enchantment", ManaCost: "{G}", OracleID: f050Squirrel, Colors: []string{"G"}, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, form, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var squirrel uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Squirrel" && c.Controller == me.ID {
			squirrel = c.InstanceID
		}
	}
	if squirrel == uuid.Nil {
		t.Fatal("no Squirrel token")
	}
	// You can't cast spells.
	id := effectstest.HandCardFull(me, "Filler", "Sorcery", "{1}", "", nil)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("cast a spell under Form of the Squirrel")
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(squirrel); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Eliminated {
		t.Error("the controller did not lose when the Squirrel left")
	}
}
