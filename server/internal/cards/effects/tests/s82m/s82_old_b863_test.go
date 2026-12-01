package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b863_test.go — The Dark, "Mana and ramp, Instants and sorceries,
// Lands, Artifacts, ...", batch 863 (#5638). Every test plays the real catalog
// entry through the engine.

const (
	o863CoalGolem  = "64b63847-27dd-469b-aad3-58e061f92817"
	o863Wizard     = "d16d2451-1c21-4a6b-8a4a-40ac8cd9fe08"
	o863Touch      = "ddd053ea-5b91-4def-a003-2e297a170d99"
	o863Amnesia    = "8345187a-a210-49d7-bdce-10fb2909e050"
	o863Binding    = "8bbc9f21-2b4d-4d03-aef1-f5bf0b79257c"
	o863Festival   = "8e594801-4a8d-4dcd-b328-7eb3de65cf90"
	o863Path       = "5419eae0-3c12-4748-9cf8-d927752e527e"
	o863Haven      = "8f7f4061-8998-40e9-b980-c63f27e7a5cd"
	o863Calendar   = "301a59c1-e372-4c31-a2a8-88c5ba7d822a"
	o863Robbers    = "6698b059-f1ed-4023-9d44-fbdf39fb159a"
	o863Cry        = "b636f17d-b54a-4a72-9a5e-ce13e7b4f00a"
	o863Leviathan  = "d8c49932-9b4f-4cb0-a7e9-4b7eb12203ee"
	o863HiddenPath = "f1c9f5df-d36a-4e15-bae4-81190e4be477"
)

func TestS82OldB863EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{o863CoalGolem, o863Wizard, o863Touch, o863Amnesia, o863Binding, o863Festival, o863Path, o863Haven, o863Calendar, o863Robbers, o863Cry, o863Leviathan, o863HiddenPath} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %v with %d caveats, want Full with none", spec.Name, spec.Completeness, len(spec.Caveats))
		}
	}
}

func o863Pool(p *game.Player) []string {
	out := effectstest.Batch01PoolColors(p)
	slices.Sort(out)
	return out
}

func TestS82OldB863ApprenticeWizardMakesThreeColorlessForABlue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	wiz := effectstest.PushCatalogPermanent(g, me.ID, "Apprentice Wizard", "Creature — Human Wizard", o863Wizard, false)
	effectstest.FloatForTest(g, me, "U")
	effectstest.TapForMana(t, g, me.ID, wiz)
	if got := o863Pool(me); !slices.Equal(got, []string{"C", "C", "C"}) {
		t.Errorf("pool = %v, want three colorless", got)
	}
	if err := g.ActivateManaAbility(me.ID, wiz, 0, game.ManaAbilityParams{}); err == nil {
		t.Error("the Wizard produced mana again while tapped")
	}
}

func TestS82OldB863CoalGolemSacrificesItselfForThreeRed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	golem := effectstest.PushCatalogPermanent(g, me.ID, "Coal Golem", "Artifact Creature — Golem", o863CoalGolem, true)
	effectstest.FloatForTest(g, me, "CCC")
	effectstest.TapForMana(t, g, me.ID, golem)
	if got := o863Pool(me); !slices.Equal(got, []string{"R", "R", "R"}) {
		t.Errorf("pool = %v, want RRR", got)
	}
	if g.Battlefield.Contains(golem) {
		t.Error("Coal Golem was not sacrificed")
	}
}

func TestS82OldB863GaeasTouchPutsABasicForestOncePerTurnAndSacrificesForGG(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := effectstest.Top100ActiveSeat(g)
	touch := effectstest.PushCatalogPermanent(g, me.ID, "Gaea's Touch", "Enchantment", o863Touch, false)
	forest := uuid.New()
	mountain := uuid.New()
	snowless := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: forest, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	me.Hand.PushTop(game.Card{InstanceID: mountain, Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID})
	me.Hand.PushTop(game.Card{InstanceID: snowless, Name: "Wooded Foothills", TypeLine: "Land", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, touch, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil || len(c.ChooseCards) != 1 || c.ChooseCards[0] != forest {
		t.Fatalf("want a prompt offering only the basic Forest: %+v", c)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, forest)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(forest) || !me.Hand.Contains(mountain) {
		t.Error("the Forest did not enter, or the Mountain moved")
	}
	if err := g.ActivateCatalogAbility(me.ID, touch, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the ability was activated twice in one turn")
	}
	if err := g.ActivateManaAbility(me.ID, touch, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("sacrifice for mana: %v", err)
	}
	if got := o863Pool(me); !slices.Equal(got, []string{"G", "G"}) {
		t.Errorf("pool = %v, want GG", got)
	}
	if g.Battlefield.Contains(touch) {
		t.Error("Gaea's Touch was not sacrificed")
	}
}

func TestS82OldB863StoneCalendarTakesOneOffEverySpellYouCast(t *testing.T) {
	for _, calendar := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		if calendar {
			effectstest.PushCatalogPermanent(g, me.ID, "Stone Calendar", "Artifact", o863Calendar, false)
		}
		effectstest.FloatForTest(g, me, "G")
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
		if calendar && err != nil {
			t.Errorf("a {1}{G} spell was not castable for {G} with Stone Calendar: %v", err)
		}
		if !calendar && err == nil {
			t.Error("a {1}{G} spell was castable for {G} without Stone Calendar")
		}
	}
}

func TestS82OldB863HiddenPathGivesEveryGreenCreatureForestwalk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Hidden Path", "Enchantment", o863HiddenPath, false)
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "My Elf", TypeLine: "Creature — Elf", Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Elf", TypeLine: "Creature — Elf", Colors: []string{"G"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	red := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Red Ogre", TypeLine: "Creature — Ogre", Colors: []string{"R"}, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	for name, want := range map[string]bool{"my green": true, "their green": true, "red": false} {
		id := map[string]uuid.UUID{"my green": mine, "their green": theirs, "red": red}[name]
		if got := effectstest.HasEffectiveKeyword(t, g, id, "forestwalk"); got != want {
			t.Errorf("%s creature has forestwalk = %v, want %v", name, got, want)
		}
	}
}

func TestS82OldB863GraveRobbersExileAnArtifactCardAndGainTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	robbers := effectstest.PushCatalogPermanent(g, me.ID, "Grave Robbers", "Creature — Human Rogue", o863Robbers, false)
	art := effectstest.PushGraveyardPermanent(opp, "Their Sword", "Artifact — Equipment", "{2}")
	bear := effectstest.PushGraveyardPermanent(opp, "Their Bear", "Creature — Bear", "{1}{G}")
	effectstest.FloatForTest(g, me, "B")
	if err := g.ActivateCatalogAbility(me.ID, robbers, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("targeted a nonartifact card")
	}
	life := me.Life
	effectstest.B16Activate(t, g, me.ID, robbers, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(art)})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Contains(art) || !opp.Graveyard.Contains(bear) {
		t.Error("the artifact card was not the one exiled")
	}
	if me.Life != life+2 {
		t.Errorf("life %d → %d, want +2", life, me.Life)
	}
}

func TestS82OldB863MartyrsCryExilesWhiteCreaturesAndTheirControllersDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	w := func(owner uuid.UUID, name string, colors ...string) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Human", Colors: colors, Power: 1, Toughness: 1, Owner: owner, Controller: owner})
	}
	mineW := w(me.ID, "My White", "W")
	theirW1 := w(opp.ID, "Their White One", "W")
	theirW2 := w(opp.ID, "Their White Two", "W")
	green := w(opp.ID, "Their Green", "G")
	effectstest.FloatForTest(g, me, "WW")
	myHand, theirHand := me.Hand.Size(), opp.Hand.Size()
	effectstest.CastFromHandForTest(t, g, me, "Martyr's Cry", "Sorcery", "{W}{W}", o863Cry, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{mineW, theirW1, theirW2} {
		if g.Battlefield.Contains(id) {
			t.Error("a white creature survived")
		}
	}
	if !g.Battlefield.Contains(green) {
		t.Error("a nonwhite creature was exiled")
	}
	if got := me.Hand.Size(); got != myHand+1 {
		t.Errorf("my hand %d → %d, want one drawn for my white creature", myHand, got)
	}
	if got := opp.Hand.Size(); got != theirHand+2 {
		t.Errorf("their hand %d → %d, want two drawn", theirHand, got)
	}
}

func TestS82OldB863WordOfBindingTapsExactlyXCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	a := effectstest.B12Creature(g, opp.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Bear B", "Creature — Bear", 2, 2)
	spare := effectstest.B12Creature(g, opp.ID, "Spare", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "BBBB")
	effectstest.CastFromHandForTest(t, g, me, "Word of Binding", "Sorcery", "{X}{B}{B}", o863Binding, game.CastSpellParams{XValue: 2, Targets: effectstest.CardTargets(a, b)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.B16Tapped(t, g, a) || !effectstest.B16Tapped(t, g, b) || effectstest.B16Tapped(t, g, spare) {
		t.Errorf("tapped = %v %v %v, want true true false", effectstest.B16Tapped(t, g, a), effectstest.B16Tapped(t, g, b), effectstest.B16Tapped(t, g, spare))
	}
}

func TestS82OldB863AmnesiaMakesThemDiscardEveryNonland(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	for opp.Hand.Size() > 0 {
		opp.Hand.PopTop()
	}
	spell1 := o863Hand(opp, "Bolt", "Instant", "{R}")
	spell2 := o863Hand(opp, "Ogre", "Creature — Ogre", "{3}{R}")
	land := o863Hand(opp, "Mountain", "Basic Land — Mountain", "")
	effectstest.FloatForTest(g, me, "UUUUUU")
	effectstest.CastFromHandForTest(t, g, me, "Amnesia", "Sorcery", "{3}{U}{U}{U}", o863Amnesia, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(spell1) || !opp.Graveyard.Contains(spell2) {
		t.Error("a nonland card was kept")
	}
	if !opp.Hand.Contains(land) || opp.Hand.Size() != 1 {
		t.Errorf("hand = %d cards, want only the land", opp.Hand.Size())
	}
}

func TestS82OldB863FestivalOnlyInAnOpponentsUpkeepAndStopsEveryAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[1], g.Seats[0]
	attacker := effectstest.B12Creature(g, opp.ID, "Their Attacker", "Creature — Ogre", 3, 3)
	effectstest.AdvanceToMain(t, g)
	cast := func() error {
		effectstest.FloatForTest(g, me, "W")
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Festival", TypeLine: "Instant", ManaCost: "{W}", OracleID: o863Festival, Owner: me.ID, Controller: me.ID})
		return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
	}
	if err := cast(); err == nil {
		t.Fatal("Festival was cast outside an opponent's upkeep")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	if err := cast(); err != nil {
		t.Fatalf("Festival could not be cast in an opponent's upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, me.ID); err == nil {
		t.Error("a creature attacked after Festival")
	}
}

func o863Land(g *game.Game, owner uuid.UUID, name, typeLine, oracle string) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, owner, name, typeLine, oracle, false)
}

func TestS82OldB863SafeHavenExilesYourCreatureAndReturnsItWhenSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	haven := o863Land(g, me.ID, "Safe Haven", "Land", o863Haven)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, g.Seats[1-seat].ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, haven, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(other)}); err == nil {
		t.Fatal("exiled a creature I don't control")
	}
	effectstest.B16Activate(t, g, me.ID, haven, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Fatal("the creature was not exiled")
	}
	for _, accept := range []bool{false, true} {
		effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, accept)
		effectstest.PassPriorityAroundTable(t, g)
		if accept {
			if g.Battlefield.Contains(haven) || !o863OnBattlefieldNamed(g, "My Bear") {
				t.Error("accepted: the land stayed or the creature did not return")
			}
		} else if !g.Battlefield.Contains(haven) || o863OnBattlefieldNamed(g, "My Bear") {
			t.Error("declined: the land left or the creature returned")
		}
	}
}

func o863OnBattlefieldNamed(g *game.Game, name string) bool {
	return effectstest.CountOnBattlefield(g, name, g.Seats[g.Turn.ActiveSeat].ID) > 0
}

func o863Hand(p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID})
	return id
}

func TestS82OldB863LeviathanEntersTappedAndStaysTappedUnlessTwoIslandsGo(t *testing.T) {
	for _, accept := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := effectstest.Top100ActiveSeat(g)
		seat := g.Turn.ActiveSeat
		leviathan := effectstest.CastCatalogSpell(t, g, "Leviathan", "Creature — Leviathan", o863Leviathan, nil)
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.B16Tapped(t, g, leviathan) {
			t.Fatal("Leviathan did not enter tapped")
		}
		islands := []uuid.UUID{
			effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island"),
			effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island"),
			effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island"),
		}
		effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
		if !effectstest.B16Tapped(t, g, leviathan) {
			t.Fatal("Leviathan untapped during the untap step")
		}
		effectstest.PassPriorityAroundTable(t, g)
		picks := map[uuid.UUID][]uuid.UUID{}
		if accept {
			picks[me.ID] = islands[:2]
		}
		if legs := effectstest.AnswerPermanentPicks(t, g, me.ID, picks); legs == 0 {
			t.Fatal("no prompt to sacrifice Islands")
		}
		effectstest.PassPriorityAroundTable(t, g)
		gone := 0
		for _, id := range islands {
			if !g.Battlefield.Contains(id) {
				gone++
			}
		}
		if accept && (gone != 2 || effectstest.B16Tapped(t, g, leviathan)) {
			t.Errorf("accepted: %d Islands gone, tapped = %v; want 2 gone and untapped", gone, effectstest.B16Tapped(t, g, leviathan))
		}
		if !accept && (gone != 0 || !effectstest.B16Tapped(t, g, leviathan)) {
			t.Errorf("declined: %d Islands gone, tapped = %v; want none gone and still tapped", gone, effectstest.B16Tapped(t, g, leviathan))
		}
	}
}

func TestS82OldB863LeviathanAttacksOnlyBySacrificingTwoIslands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	leviathan := effectstest.B12Push(g, me.ID, "Leviathan", "Creature — Leviathan", o863Leviathan, 10, 10)
	islands := []uuid.UUID{
		effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island"),
		effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island"),
	}
	swamp := effectstest.B12Permanent(g, me.ID, "Swamp", "Basic Land — Swamp")
	effectstest.B64ReadyToAttack(g, leviathan)
	effectstest.AdvanceToMain(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttackerWith(leviathan, opp.ID, game.DeclareAttackersParams{}); err == nil {
		t.Fatal("attacked without sacrificing Islands")
	}
	if err := g.DeclareAttackerWith(leviathan, opp.ID, game.DeclareAttackersParams{Pay: game.CombatCostPayment{SacrificeIDs: []uuid.UUID{islands[0], swamp}}}); err == nil {
		t.Fatal("attacked after sacrificing a Swamp and an Island")
	}
	if err := g.DeclareAttackerWith(leviathan, opp.ID, game.DeclareAttackersParams{Pay: game.CombatCostPayment{SacrificeIDs: islands}}); err != nil {
		t.Fatalf("attack with two Islands sacrificed: %v", err)
	}
	if g.Battlefield.Contains(islands[0]) || g.Battlefield.Contains(islands[1]) {
		t.Error("the Islands were not sacrificed")
	}
}

func TestS82OldB863SorrowsPathSwapsBlockersAndHurtsItsController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	path := effectstest.PushCatalogPermanent(g, me.ID, "Sorrow's Path", "Land", o863Path, false)
	a1 := effectstest.B12Creature(g, me.ID, "Attacker One", "Creature — Ogre", 4, 4)
	a2 := effectstest.B12Creature(g, me.ID, "Attacker Two", "Creature — Ogre", 4, 4)
	b1 := effectstest.B12Creature(g, opp.ID, "Blocker One", "Creature — Bear", 2, 5)
	b2 := effectstest.B12Creature(g, opp.ID, "Blocker Two", "Creature — Bear", 2, 5)
	mine := effectstest.B12Creature(g, me.ID, "Bystander", "Creature — Bear", 1, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.Pr7bAttack(t, g, opp.ID, a1, a2)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{b1: a1, b2: a2})
	if err := g.ActivateCatalogAbility(me.ID, path, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(a1, a2)}); err == nil {
		t.Fatal("targeted attackers, not blocking creatures")
	}
	life := me.Life
	effectstest.B16Activate(t, g, me.ID, path, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(b1, b2)})
	effectstest.PassPriorityAroundTable(t, g)
	blocking := func(blocker, attacker uuid.UUID) bool {
		c, _ := g.LookupCardForEffect(blocker)
		return c.IsBlockingAttacker(attacker)
	}
	if !blocking(b1, a2) || !blocking(b2, a1) || blocking(b1, a1) || blocking(b2, a2) {
		t.Errorf("blockers not swapped: b1→a2 %v, b2→a1 %v, b1→a1 %v, b2→a2 %v", blocking(b1, a2), blocking(b2, a1), blocking(b1, a1), blocking(b2, a2))
	}
	if me.Life != life-2 {
		t.Errorf("life %d → %d, want 2 damage to me", life, me.Life)
	}
	for _, id := range []uuid.UUID{a1, a2, mine} {
		if got := effectstest.Pr6Marked(g, id); got != 2 {
			t.Errorf("a creature of mine has %d damage marked, want 2", got)
		}
	}
	if got := effectstest.Pr6Marked(g, b1); got != 0 {
		t.Errorf("their creature has %d damage marked, want 0", got)
	}
}
