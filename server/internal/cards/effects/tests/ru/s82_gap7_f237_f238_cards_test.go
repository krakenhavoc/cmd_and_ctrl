package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f237_f238_cards_test.go — S82 GAP7 batches f237 and f238
// (#6479): the commander-rule variant cards on seam S7-22.

const (
	f23xYoureInCommand = "2234989f-270e-4d4c-9800-4fbf3176939d"
	f23xSol            = "3191ef26-eeeb-419b-acbd-f4b496eea0db"
	f23xLegendOfArena  = "51dddde5-c826-4adc-8fca-0a7f9b6cf17f"
	f23xChampions      = "4e658c56-ebf7-449c-909c-86053f8eaba6"
	f23xWizardBeyond   = "605fb066-5b1b-402a-aece-b2970c80caba"
	f23xOrmacar        = "db957d57-d36d-4d7b-92ae-5a1385a1be97"
	f23xChandra        = "729728c8-24d4-4995-b0d5-abcd49601f4c"
	f23xHuatli         = "f129e01f-cb3b-439d-b1eb-5e253557e814"
	f23xKynaios        = "a56b8c20-c9cc-498a-884f-9f7c1a4cee44"
	f23xTiro           = "025ceb73-5b00-4ac8-a20b-1126505fab68"
	f23xNissa          = "d3f5aa29-6683-4b7e-923f-14c13f6e7125"
	f23xSaheeli        = "70bc4105-674b-4175-8779-af7b9c1e8cfb"
	f23xTomik          = "e116a689-23c4-484e-8df4-4d4041d70b87"
	f23xDetective      = "4e12f860-0fa2-464e-bb51-b4c9c52cad6b"
)

func TestF237F238EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f23xYoureInCommand:   "You're in Command",
		f23xSol:              "Sol, Advocate Eternal",
		f23xLegendOfArena:    "The Legend of Arena",
		f23xChampions:        "Champions of Archery",
		f23xChampions + "#1": "Join the Group",
		f23xWizardBeyond:     "Wizard from Beyond",
		f23xOrmacar:          "Ormacar, Relic Wraith",
		f23xChandra:          "Chandra, Pride of Avishkar",
		f23xHuatli:           "Huatli, Inventor's Inspiration",
		f23xKynaios:          "King Kynaios of Meletis",
		f23xTiro:             "King Tiro of Meletis",
		f23xNissa:            "Nissa, Pride of Zendikar",
		f23xSaheeli:          "Saheeli, Poet's Muse",
		f23xTomik:            "Tomik, Devoted to Chaos",
		f23xDetective:        "Aggressive Detective",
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
	for _, oracle := range []string{f23xSol, f23xWizardBeyond} {
		if spec, _ := effects.Lookup(oracle); !spec.PromotesCommanderPartner {
			t.Errorf("%s does not promote its partner", spec.Name)
		}
	}
}

// f23xSeats is the active seat and the next one.
func f23xSeats(g *game.Game) (*game.Player, *game.Player) {
	return g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// f23xPermanent puts a card on the battlefield under its owner's control.
func f23xPermanent(g *game.Game, owner uuid.UUID, c game.Card) uuid.UUID {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = owner, owner
	return effectstest.PushBattlefieldCardWithTimestamp(g, c)
}

func f23xCard(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.ReadSnapshot(func() {
		for _, b := range g.Battlefield.Cards {
			if b.InstanceID == id {
				c = b
				return
			}
		}
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

// f23xSettle passes priority until the stack is empty, answering each
// sacrifice prompt with its first option and each search prompt with the
// first offered card `pick` accepts.
func f23xSettle(t *testing.T, g *game.Game, pick func(uuid.UUID) bool) {
	t.Helper()
	for i := 0; i < 40; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil {
				open = c
				break
			}
		}
		switch {
		case open != nil && effectstest.IsSacrificePrompt(open):
			effectstest.AnswerSacrifice(t, g, open.Chooser, effectstest.SacrificeOptions(open)[0])
			continue
		case open != nil && open.Kind == game.PendingChoiceSearchLibrary:
			var picks []uuid.UUID
			for _, id := range open.SearchCards {
				if pick(id) {
					picks = []uuid.UUID{id}
					break
				}
			}
			if err := g.ResolveSearchLibrary(open.ID, open.Chooser, picks); err != nil {
				t.Fatalf("ResolveSearchLibrary: %v", err)
			}
			continue
		case open != nil:
			t.Fatalf("unexpected prompt %v %q", open.Kind, open.Reason)
		}
		if effectstest.StackFullyEmpty(g) {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
}

func f23xCommanders(g *game.Game, owner uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.WithWriteLock(func() { out = effects.OwnedCommanders(g, owner) })
	return out
}

func f23xActivate(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, idx int, params game.ActivateAbilityParams) {
	t.Helper()
	params.Strict = true
	if err := g.ActivateCatalogAbility(me.ID, id, idx, params); err != nil {
		t.Fatalf("activate ability %d: %v", idx, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// --- You're in Command -------------------------------------------------

func TestF237YoureInCommandMakesTheTargetYourOnlyCommander(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f23xSeats(g)
	old := f23xPermanent(g, me.ID, game.Card{Name: "Old Commander", TypeLine: "Legendary Creature — Bear", Power: 2, Toughness: 2, IsCommander: true})
	bear := f23xPermanent(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	theirs := f23xPermanent(g, opp.ID, game.Card{Name: "Their Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	g.WithWriteLock(func() { me.CommanderCasts[bear] = 2 })

	spell := effectstest.HandCardFull(me, "You're in Command", "Sorcery", "{1}{W}", f23xYoureInCommand, []string{"W"})
	effectstest.FloatForTest(g, me, "WW")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(theirs)}); err == nil {
		t.Fatal("You're in Command targeted a creature its caster doesn't own")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	got := f23xCommanders(g, me.ID)
	if len(got) != 1 || got[0] != bear {
		t.Fatalf("commanders %v, want only the bear %v", got, bear)
	}
	if f23xCard(g, old).IsCommander {
		t.Error("the old commander is still a commander")
	}
	if n := me.CommanderCasts[bear]; n != 0 {
		t.Errorf("the new commander's tax count is %d, want 0", n)
	}
}

// --- Champions of Archery // Join the Group ----------------------------

func TestF237ChampionsPumpEachCommanderByTheCommanderCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f23xSeats(g)
	f23xPermanent(g, me.ID, game.Card{Name: "Champions of Archery", TypeLine: "Legendary Creature — Human Archer", OracleID: f23xChampions, Power: 1, Toughness: 4})
	a := f23xPermanent(g, me.ID, game.Card{Name: "A", TypeLine: "Legendary Creature — Bear", Power: 2, Toughness: 2, IsCommander: true})
	b := f23xPermanent(g, me.ID, game.Card{Name: "B", TypeLine: "Legendary Creature — Bear", Power: 3, Toughness: 3, IsCommander: true})
	theirs := f23xPermanent(g, opp.ID, game.Card{Name: "C", TypeLine: "Legendary Creature — Bear", Power: 2, Toughness: 2, IsCommander: true})
	plain := f23xPermanent(g, me.ID, game.Card{Name: "D", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	if p := f23xCard(g, a).CurrentPower(); p != 4 {
		t.Errorf("A's power %d, want 2+2", p)
	}
	if p := f23xCard(g, b).CurrentPower(); p != 5 {
		t.Errorf("B's power %d, want 3+2", p)
	}
	if p, tough := f23xCard(g, b).CurrentPower(), f23xCard(g, b).CurrentToughness(); p != 5 || tough != 3 {
		t.Errorf("B is %d/%d, want 5/3", p, tough)
	}
	if p := f23xCard(g, theirs).CurrentPower(); p != 2 {
		t.Errorf("an opponent's commander got the bonus: %d", p)
	}
	if p := f23xCard(g, plain).CurrentPower(); p != 2 {
		t.Errorf("a non-commander got the bonus: %d", p)
	}
}

func TestF237JoinTheGroupPutsALegendFromHandIntoTheCommandZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	legend := effectstest.HandCardFull(me, "Isamaru", "Legendary Creature — Dog", "{W}", "", []string{"W"})
	effectstest.HandCardFull(me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "", []string{"G"})
	card := effectstest.YsAAdventure(me.ID, f23xChampions,
		game.Face{Name: "Champions of Archery", TypeLine: "Legendary Creature — Human Archer", ManaCost: "{3}{R}"},
		game.Face{Name: "Join the Group", TypeLine: "Sorcery — Adventure", ManaCost: "{2}{R}"})
	me.Hand.PushTop(card)
	adventure := card.InstanceID
	effectstest.FloatForTest(g, me, "RRR")
	if err := g.CastSpell(me.ID, adventure, game.CastSpellParams{Strict: true, Face: 1}); err != nil {
		t.Fatalf("cast Join the Group: %v", err)
	}
	effectstest.PassPriorityUntilChoice(t, g)
	ask := effectstest.LatestChooseCardsFor(g, me.ID)
	if ask == nil {
		t.Fatal("no prompt for the legendary creature card")
	}
	if len(ask.ChooseCards) != 1 || ask.ChooseCards[0] != legend {
		t.Fatalf("offered %v, want only the legend %v", ask.ChooseCards, legend)
	}
	if err := g.ResolveChooseCards(ask.ID, me.ID, []uuid.UUID{legend}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Command.Contains(legend) {
		t.Fatal("the legend is not in the command zone")
	}
	if !f23xCard(g, legend).IsCommander {
		t.Fatal("the legend is not a commander")
	}
}

// --- Sol, Advocate Eternal -----------------------------------------------

func TestF237SolTeamworkTriggersOnlyWithItsPartner(t *testing.T) {
	for _, withPartner := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := f23xSeats(g)
		sol := f23xPermanent(g, me.ID, game.Card{Name: "Sol, Advocate Eternal", TypeLine: "Legendary Creature — Dragon Angel", OracleID: f23xSol, Power: 4, Toughness: 4, IsCommander: true})
		partner := f23xPermanent(g, me.ID, game.Card{Name: "Partner", TypeLine: "Legendary Creature — Bear", Power: 2, Toughness: 2, IsCommander: withPartner})
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		for _, a := range []uuid.UUID{sol, partner} {
			if err := g.DeclareAttacker(a, opp.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
		}
		effectstest.LockInAttacks(t, g)
		if ch := effectstest.FirstPendingTarget(g); ch != nil {
			if err := g.ResolvePickTargets(ch.ID, ch.Chooser, effectstest.CardRefs(partner)); err != nil {
				t.Fatalf("ResolvePickTargets: %v", err)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
		clues := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.Name == "Clue" {
				clues++
			}
		}
		counters := f23xCard(g, partner).Counters[game.CounterPlusOne]
		if withPartner && (clues != 4 || counters != 1) {
			t.Errorf("with its partner: %d Clues and %d counters on the partner, want 4 and 1", clues, counters)
		}
		if !withPartner && (clues != 0 || counters != 0) {
			t.Errorf("without a partner it triggered: %d Clues, %d counters", clues, counters)
		}
	}
}

// --- Ormacar, Relic Wraith -----------------------------------------------

func TestF237OrmacarGrowsWithItsPrecious(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	orm := f23xPermanent(g, me.ID, game.Card{Name: "Ormacar, Relic Wraith", TypeLine: "Legendary Creature — Elf Wraith", OracleID: f23xOrmacar, Power: 1, Toughness: 1, IsCommander: true})
	if p := f23xCard(g, orm).CurrentPower(); p != 1 {
		t.Fatalf("Ormacar without a Precious has power %d", p)
	}
	precious := f23xPermanent(g, me.ID, game.Card{Name: "Relic", TypeLine: "Legendary Artifact", ManaCost: "{3}", IsCommander: true})
	c := f23xCard(g, orm)
	if c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
		t.Fatalf("Ormacar with a mana value 3 Precious is %d/%d, want 4/4", c.CurrentPower(), c.CurrentToughness())
	}
	g.WithWriteLock(func() { g.StopBeingCommanderForEffect(me.ID, precious) })
	if p := f23xCard(g, orm).CurrentPower(); p != 1 {
		t.Fatalf("Ormacar kept the bonus after its Precious stopped being a commander: %d", p)
	}
}

// --- Wizard from Beyond and Aggressive Detective -------------------------

func TestF237WizardFromBeyondTypesAndDoublesWithAFullParty(t *testing.T) {
	for _, commander := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, _ := f23xSeats(g)
		f23xPermanent(g, me.ID, game.Card{Name: "Wizard from Beyond", TypeLine: "Legendary Enchantment — Background", OracleID: f23xWizardBeyond})
		hero := f23xPermanent(g, me.ID, game.Card{Name: "Hero", TypeLine: "Legendary Creature — Human", Power: 1, Toughness: 1, IsCommander: commander})
		det := f23xPermanent(g, me.ID, game.Card{Name: "Aggressive Detective", TypeLine: "Creature — Minotaur Detective", OracleID: f23xDetective, Power: 4, Toughness: 4})
		// A Cleric, a Rogue and a Warrior: the commander is the Wizard
		// that completes the party (CR 700.8).
		for _, sub := range []string{"Cleric", "Rogue", "Warrior"} {
			f23xPermanent(g, me.ID, game.Card{Name: sub, TypeLine: "Creature — Human " + sub, Power: 1, Toughness: 1})
		}
		h := f23xCard(g, hero)
		for _, sub := range []string{"Cleric", "Rogue", "Warrior", "Wizard"} {
			if h.HasSubtype(sub) != commander {
				t.Errorf("commander=%v: Hero is a %s: %v", commander, sub, h.HasSubtype(sub))
			}
		}
		before := map[uuid.UUID]int{}
		for _, p := range g.Seats {
			before[p.ID] = p.Life
		}
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		var opp uuid.UUID
		for _, p := range g.Seats {
			if p.ID != me.ID {
				opp = p.ID
				break
			}
		}
		if err := g.DeclareAttacker(det, opp); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		effectstest.LockInAttacks(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		want := 2
		if commander {
			want = 4 // the commander completes a full party, so the trigger doubles
		}
		for _, p := range g.Seats {
			lost := before[p.ID] - p.Life
			if p.ID == me.ID && lost != 0 {
				t.Errorf("the Detective's controller lost %d", lost)
			}
			if p.ID != me.ID && lost != want {
				t.Errorf("commander=%v: an opponent lost %d, want %d", commander, lost, want)
			}
		}
	}
}

// --- King Kynaios and King Tiro --------------------------------------------

func f23xEndStepTrigger(t *testing.T, g *game.Game, me *game.Player, opp uuid.UUID) {
	t.Helper()
	effectstest.AdvanceToEndStep(t, g)
	for i := 0; i < 8; i++ {
		if ch := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePickTarget, me.ID); ch != nil {
			if err := g.ResolvePickTarget(ch.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp}); err != nil {
				t.Fatalf("ResolvePickTarget: %v", err)
			}
			return
		}
		if len(g.Stack.Cards) > 0 || len(g.StackMeta) > 0 {
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
}

func TestF238KynaiosYouAndTargetOpponentEachDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f23xSeats(g)
	f23xPermanent(g, me.ID, game.Card{Name: "King Kynaios of Meletis", TypeLine: "Legendary Creature — Human Soldier", OracleID: f23xKynaios, Power: 3, Toughness: 3})
	mine, theirs := me.Hand.Size(), opp.Hand.Size()
	f23xEndStepTrigger(t, g, me, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != mine+1 || opp.Hand.Size() != theirs+1 {
		t.Fatalf("hands %d→%d and %d→%d, want one card each", mine, me.Hand.Size(), theirs, opp.Hand.Size())
	}
}

func TestF238TiroBothSearchYourLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f23xSeats(g)
	f23xPermanent(g, me.ID, game.Card{Name: "King Tiro of Meletis", TypeLine: "Legendary Creature — Human Soldier", OracleID: f23xTiro, Power: 1, Toughness: 3})
	var forests []uuid.UUID
	for i := 0; i < 2; i++ {
		id := uuid.New()
		me.Library.PushTop(game.Card{InstanceID: id, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		forests = append(forests, id)
	}
	f23xEndStepTrigger(t, g, me, opp.ID)
	f23xSettle(t, g, func(id uuid.UUID) bool { return id == forests[0] || id == forests[1] })
	controllers := map[uuid.UUID]uuid.UUID{}
	for _, id := range forests {
		c := f23xCard(g, id)
		if g.FindCardZoneForEffect(id) != g.Battlefield || !c.Tapped || c.Owner != me.ID {
			t.Fatalf("forest %v: on battlefield %v, tapped %v, owner %v", id, g.FindCardZoneForEffect(id) == g.Battlefield, c.Tapped, c.Owner)
		}
		controllers[c.Controller] = id
	}
	if _, ok := controllers[me.ID]; !ok {
		t.Error("you did not get a Forest")
	}
	if _, ok := controllers[opp.ID]; !ok {
		t.Error("the target opponent did not get a Forest from your library")
	}
}

// --- Tomik, Devoted to Chaos ---------------------------------------------

func TestF238TomikAddsLoyaltyOnlyToRalAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	f23xPermanent(g, me.ID, game.Card{Name: "Tomik, Devoted to Chaos", TypeLine: "Legendary Creature — Human Advisor", OracleID: f23xTomik, Power: 3, Toughness: 1})
	nissa := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Nissa, Pride of Zendikar", "Legendary Planeswalker — Nissa", f23xNissa, 3)
	ral := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Ral", "Legendary Planeswalker — Ral", f23xNissa, 3)
	f23xActivate(t, g, me, ral, 1, game.ActivateAbilityParams{}) // a −1 that is now a 0
	if got := effectstest.LoyaltyCount(g, ral); got != 3 {
		t.Errorf("the Ral's −1 under Tomik left loyalty %d, want 3", got)
	}
	f23xActivate(t, g, me, nissa, 1, game.ActivateAbilityParams{})
	if got := effectstest.LoyaltyCount(g, nissa); got != 2 {
		t.Errorf("Nissa's −1 left loyalty %d, want 2", got)
	}
}

// --- The Legend of Arena ---------------------------------------------------

func TestF237LegendOfArenaChapters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	walker := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: walker, Name: "Nissa, Pride of Zendikar", TypeLine: "Legendary Planeswalker — Nissa", OracleID: f23xNissa, Owner: me.ID, Controller: me.ID})
	saga := effectstest.EnterFromHand(t, g, me.ID, "The Legend of Arena", "Legendary Enchantment — Saga", f23xLegendOfArena)
	effectstest.PassPriorityAroundTable(t, g)
	wizards := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Human Wizard" && c.Power == 2 && c.Toughness == 1 {
			wizards++
		}
	}
	if wizards != 1 {
		t.Fatalf("chapter I made %d Human Wizards", wizards)
	}
	// One Wizard: a {1}{R} spell costs {R}.
	bolt := effectstest.HandCardFull(me, "Shock", "Instant", "{1}{R}", "", []string{"R"})
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.FloatForTest(g, me, "R")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Strict: true, Targets: effectstest.P8Player(opp.ID)}); err != nil {
		t.Fatalf("the reduced spell could not be cast for {R}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// Chapters II and III.
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(me.ID, saga, "lore", 1) })
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(me.ID, saga, "lore", 1) })
	f23xSettle(t, g, func(id uuid.UUID) bool { return id == walker })
	if g.FindCardZoneForEffect(walker) != g.Battlefield {
		t.Fatal("chapter III did not put the planeswalker onto the battlefield")
	}
	if got := effectstest.LoyaltyCount(g, walker); got != 3+2 {
		t.Errorf("the planeswalker entered with %d loyalty, want 3 plus one per Wizard (2)", got)
	}
}

// --- Chandra and Nissa ---------------------------------------------------

func TestF238ChandraPrideOfAvishkar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f23xSeats(g)
	walker := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Chandra, Pride of Avishkar", "Legendary Planeswalker — Chandra", f23xChandra, 4)
	old := f23xPermanent(g, me.ID, game.Card{Name: "Old Elemental", TypeLine: "Creature — Elemental", Power: 1, Toughness: 1})
	f23xActivate(t, g, me, walker, 0, game.ActivateAbilityParams{})
	var token uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Elemental" && c.IsToken() {
			token = c.InstanceID
		}
	}
	if token == uuid.Nil {
		t.Fatal("no Elemental token")
	}
	for _, id := range []uuid.UUID{token, old} {
		if !effectstest.HasEffectiveKeyword(t, g, id, "haste") {
			t.Errorf("%s has no haste", f23xCard(g, id).Name)
		}
	}
	if got := effectstest.LoyaltyCount(g, walker); got != 5 {
		t.Errorf("loyalty %d, want 5", got)
	}
	_ = opp
}

func TestF238ChandraMinusTwoHitsACreatureOrPlaneswalker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f23xSeats(g)
	walker := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Chandra, Pride of Avishkar", "Legendary Planeswalker — Chandra", f23xChandra, 4)
	bear := f23xPermanent(g, opp.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 3})
	rock := f23xPermanent(g, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	if err := g.ActivateCatalogAbility(me.ID, walker, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(rock)}); err == nil {
		t.Error("Chandra's −2 targeted an artifact")
	}
	f23xActivate(t, g, me, walker, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	if g.Battlefield.Contains(bear) {
		t.Error("the 3-toughness creature survived 3 damage")
	}
	if got := effectstest.LoyaltyCount(g, walker); got != 2 {
		t.Errorf("loyalty %d, want 2", got)
	}
}

func TestF238ChandraEmblemCastsOneSpellFreeEachOfYourTurns(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	walker := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Chandra, Pride of Avishkar", "Legendary Planeswalker — Chandra", f23xChandra, 7)
	f23xActivate(t, g, me, walker, 2, game.ActivateAbilityParams{})
	if len(effectstest.EmblemsOf(g, me.ID)) != 1 {
		t.Fatalf("emblems %v", effectstest.EmblemsOf(g, me.ID))
	}
	first := effectstest.HandCardFull(me, "Divination", "Sorcery", "{2}{U}", "", []string{"U"})
	second := effectstest.HandCardFull(me, "Divination", "Sorcery", "{2}{U}", "", []string{"U"})
	if err := g.CastSpell(me.ID, first, game.CastSpellParams{Strict: true, AlternativeCost: effects.GrantedAltCostFreeAnySpellOnceYourTurn}); err != nil {
		t.Fatalf("the free cast was refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, second, game.CastSpellParams{Strict: true, AlternativeCost: effects.GrantedAltCostFreeAnySpellOnceYourTurn}); err == nil {
		t.Fatal("a second free spell was cast the same turn")
	}
}

func TestF238NissaPrideOfZendikar(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	nissa := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Nissa, Pride of Zendikar", "Legendary Planeswalker — Nissa", f23xNissa, 3)
	chandra := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Chandra, Pride of Avishkar", "Legendary Planeswalker — Chandra", f23xChandra, 4)
	elemental := f23xPermanent(g, me.ID, game.Card{Name: "Elemental", TypeLine: "Creature — Elemental", Power: 2, Toughness: 2})
	bear := f23xPermanent(g, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	f23xActivate(t, g, me, nissa, 2, game.ActivateAbilityParams{XValue: 2})
	if got := f23xCard(g, elemental).Counters[game.CounterPlusOne]; got != 2 {
		t.Errorf("the Elemental has %d +1/+1 counters, want 2", got)
	}
	if got := f23xCard(g, bear).Counters[game.CounterPlusOne]; got != 0 {
		t.Errorf("a Bear got %d counters", got)
	}
	if got := effectstest.LoyaltyCount(g, chandra); got != 6 {
		t.Errorf("Chandra's loyalty %d, want 4+2", got)
	}
	if got := effectstest.LoyaltyCount(g, nissa); got != 1 {
		t.Errorf("Nissa's loyalty %d, want 3−2", got)
	}
}

func TestF238NissaMinusOneMakesAnElemental(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	nissa := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Nissa, Pride of Zendikar", "Legendary Planeswalker — Nissa", f23xNissa, 3)
	f23xActivate(t, g, me, nissa, 1, game.ActivateAbilityParams{})
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Elemental" && c.IsToken() && c.Power == 2 && c.Toughness == 2 {
			found = true
		}
	}
	if !found {
		t.Fatal("no 2/2 Elemental token")
	}
}

// --- Huatli and Saheeli ----------------------------------------------------

func f23xNotes(g *game.Game, me uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me && c.Name == "Note" && c.IsToken() {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

func TestF238HuatliPlusOneMakesANote(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	huatli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Huatli, Inventor's Inspiration", "Legendary Planeswalker — Huatli", f23xHuatli, 3)
	f23xActivate(t, g, me, huatli, 0, game.ActivateAbilityParams{})
	notes := f23xNotes(g, me.ID)
	if len(notes) != 1 {
		t.Fatalf("%d Notes after Huatli's +1", len(notes))
	}
	if c := f23xCard(g, notes[0]); !c.HasColor("G") || !c.HasCardType("artifact") {
		t.Errorf("the Note is not a green artifact: %+v", c.Colors)
	}
	_ = huatli
}

func TestF238HuatliSacrificesANoteForALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	huatli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Huatli, Inventor's Inspiration", "Legendary Planeswalker — Huatli", f23xHuatli, 3)
	saheeli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Saheeli, Poet's Muse", "Legendary Planeswalker — Saheeli", f23xSaheeli, 3)
	effectstest.PushToken(g, me.ID, effects.F238HuatliNote())
	forest := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	if err := g.ActivateCatalogAbility(me.ID, huatli, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate −1: %v", err)
	}
	f23xSettle(t, g, func(id uuid.UUID) bool { return id == forest })
	if len(f23xNotes(g, me.ID)) != 0 {
		t.Error("the Note was not sacrificed")
	}
	if g.FindCardZoneForEffect(forest) != g.Battlefield || !f23xCard(g, forest).Tapped {
		t.Error("the Forest is not on the battlefield tapped")
	}
	if got := effectstest.LoyaltyCount(g, saheeli); got != 5 {
		t.Errorf("Saheeli's loyalty %d after the Note left, want 3+2", got)
	}
}

func TestF238HuatliMinusOneWithoutANoteDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	huatli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Huatli, Inventor's Inspiration", "Legendary Planeswalker — Huatli", f23xHuatli, 3)
	forest := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	if err := g.ActivateCatalogAbility(me.ID, huatli, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate −1: %v", err)
	}
	f23xSettle(t, g, func(id uuid.UUID) bool { return id == forest })
	if g.FindCardZoneForEffect(forest) == g.Battlefield {
		t.Error("Huatli searched without sacrificing a Note")
	}
}

func TestF238HuatliMinusSevenCopiesEachToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	huatli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Huatli, Inventor's Inspiration", "Legendary Planeswalker — Huatli", f23xHuatli, 7)
	effectstest.PushToken(g, me.ID, effects.TokenCard("2/2 green Elemental"))
	effectstest.PushToken(g, me.ID, effects.TokenCard("3/1 red Elemental"))
	f23xActivate(t, g, me, huatli, 2, game.ActivateAbilityParams{})
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() {
			n++
		}
	}
	if n != 4 {
		t.Fatalf("%d tokens after the −7, want 4", n)
	}
}

func TestF238SaheeliPoetsMuse(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	saheeli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Saheeli, Poet's Muse", "Legendary Planeswalker — Saheeli", f23xSaheeli, 3)
	huatli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Huatli, Inventor's Inspiration", "Legendary Planeswalker — Huatli", f23xHuatli, 3)
	f23xActivate(t, g, me, saheeli, 0, game.ActivateAbilityParams{})
	if notes := f23xNotes(g, me.ID); len(notes) != 1 || !f23xCard(g, notes[0]).HasColor("U") {
		t.Fatal("no blue Note after Saheeli's +1")
	}
	_ = huatli
}

func TestF238SaheeliSacrificesANoteToDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	saheeli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Saheeli, Poet's Muse", "Legendary Planeswalker — Saheeli", f23xSaheeli, 3)
	huatli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Huatli, Inventor's Inspiration", "Legendary Planeswalker — Huatli", f23xHuatli, 3)
	effectstest.PushToken(g, me.ID, effects.F238SaheeliNote())
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, saheeli, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate −1: %v", err)
	}
	f23xSettle(t, g, func(uuid.UUID) bool { return false })
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("Saheeli's −1 drew %d, want 2", got)
	}
	if got := effectstest.LoyaltyCount(g, huatli); got != 5 {
		t.Errorf("Huatli's loyalty %d after the Note left, want 3+2", got)
	}
}

func TestF238SaheeliMinusEightMakesFiveDinosaurs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, _ := f23xSeats(g)
	saheeli := effectstest.PushCatalogWalkerWithLine(g, me.ID, "Saheeli, Poet's Muse", "Legendary Planeswalker — Saheeli", f23xSaheeli, 8)
	f23xActivate(t, g, me, saheeli, 2, game.ActivateAbilityParams{})
	dinos := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Dinosaur" && c.IsToken() && c.Power == 3 && c.Toughness == 3 {
			dinos++
		}
	}
	if dinos != 5 {
		t.Errorf("%d Dinosaurs, want 5", dinos)
	}
}
