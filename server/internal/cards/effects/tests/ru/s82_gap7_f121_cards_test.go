package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f121_cards_test.go — S82 GAP7 batch f121 (#6479): perpetual
// changes (seam S7-04): Alchemy cards of Duskmourn and Lorwyn Eclipsed.

const (
	f121AerialistOracle = "6b305f2a-c07b-482c-859d-a3215ea85543"
	f121EmberkinOracle  = "d56ae143-b5d4-4fe5-86d5-6d23891856db"
	f121ShredderOracle  = "1b7e0a9d-cc3d-45ae-a323-177860503852"
	f121GuardOracle     = "edba6b04-d53f-428d-9486-0b22f2f0251c"
	f121StruggleOracle  = "82cb6351-58db-462d-a49b-ad365f19f1ec"
	f121ElegyOracle     = "fe815a34-6c47-4cb1-88b7-d9cb5480cfdd"
	f121LookoutOracle   = "e53dfa22-2afb-4cd7-a604-553c4e257c54"
)

func TestF121EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f121AerialistOracle: "Improvising Aerialist", f121EmberkinOracle: "Valiant Emberkin",
		f121ShredderOracle: "Soul Shredder", f121GuardOracle: "Wary Zone Guard",
		f121StruggleOracle: "Circadian Struggle", f121ElegyOracle: "Elvish Elegy", f121LookoutOracle: "Mischievous Lookout",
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

func f121Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f121Hand(me *game.Player) {
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
}

// tapForSurvival taps the card and walks to the second main phase.
func f121ToSecondMain(t *testing.T, g *game.Game, tap uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == tap {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF121ImprovisingAerialistGivesItselfAndTheTopNonFlyingCreatureFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	aerialist := effectstest.PushAnnCatalogCreature(g, me.ID, "Improvising Aerialist", f121AerialistOracle, 3, 2)
	flier, ground, spell := uuid.New(), uuid.New(), uuid.New()
	me.Library.PushTop(game.Card{InstanceID: ground, Name: "Ground Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: flier, Name: "Sky Bird", TypeLine: "Creature — Bird", Keywords: []string{"flying"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: spell, Name: "Divination", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	f121ToSecondMain(t, g, aerialist)
	if !slices.Contains(f121Card(g, aerialist).PerpetualKeywords, "flying") {
		t.Error("the Aerialist did not gain flying")
	}
	if !slices.Contains(f121Card(g, ground).PerpetualKeywords, "flying") {
		t.Error("the top creature card without flying did not gain flying")
	}
	if len(f121Card(g, flier).PerpetualKeywords) != 0 || len(f121Card(g, spell).PerpetualKeywords) != 0 {
		t.Error("a card that is not the top creature without flying changed")
	}
}

func TestF121ImprovisingAerialistDoesNothingUntapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	aerialist := effectstest.PushAnnCatalogCreature(g, me.ID, "Improvising Aerialist", f121AerialistOracle, 3, 2)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if kw := f121Card(g, aerialist).PerpetualKeywords; len(kw) != 0 {
		t.Errorf("an untapped Aerialist gained %v", kw)
	}
}

func TestF121WaryZoneGuardReturnsALandAndGrows(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	guard := effectstest.PushAnnCatalogCreature(g, me.ID, "Wary Zone Guard", f121GuardOracle, 3, 3)
	land, spell := uuid.New(), uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: land, Name: "Old Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: spell, Name: "Old Spell", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == guard {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.AnswerPickTargetIfOpen(t, g, land)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, land); !ok {
		t.Error("the land did not return")
	}
	if !me.Graveyard.Contains(spell) {
		t.Error("the nonland card left the graveyard")
	}
	if dp, dt := f121Card(g, guard).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("the Guard got %+d/%+d, want +1/+1", dp, dt)
	}
}

func f121ShredderScene(t *testing.T, inGraveyard bool) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var shredder uuid.UUID
	if inGraveyard {
		shredder = uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: shredder, Name: "Soul Shredder", TypeLine: "Artifact — Vehicle", OracleID: f121ShredderOracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	} else {
		shredder = effectstest.B12Push(g, me.ID, "Soul Shredder", "Artifact — Vehicle", f121ShredderOracle, 2, 2)
	}
	a := effectstest.B12Push(g, opp.ID, "Imp", "Creature — Imp", "", 1, 1)
	b := effectstest.B12Push(g, opp.ID, "Ogre", "Creature — Ogre", "", 2, 2)
	g.WithWriteLock(func() {
		_ = g.DestroyPermanentForEffect(a)
		_ = g.DestroyPermanentForEffect(b)
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	return g, shredder
}

func TestF121SoulShredderOnTheBattlefieldGrowsOncePerBatchOfDeaths(t *testing.T) {
	g, shredder := f121ShredderScene(t, false)
	if dp, dt := f121Card(g, shredder).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("Soul Shredder got %+d/%+d, want +1/+1 (one batch of deaths)", dp, dt)
	}
}

func TestF121SoulShredderInTheGraveyardGrowsToo(t *testing.T) {
	g, shredder := f121ShredderScene(t, true)
	if dp, dt := f121Card(g, shredder).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("Soul Shredder in the graveyard got %+d/%+d, want +1/+1", dp, dt)
	}
}

func TestF121SoulShredderReturnsFromTheGraveyardForTwoSacrifices(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Soul Shredder", TypeLine: "Artifact — Vehicle", OracleID: f121ShredderOracle, ManaCost: "{2}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	one := effectstest.B12Creature(g, me.ID, "One", "Creature — Bear", 1, 1)
	two := effectstest.B12Creature(g, me.ID, "Two", "Creature — Bear", 1, 1)
	effectstest.B06AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{one}}); err == nil {
		t.Fatal("activated with one sacrifice")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{one, two}, Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, id); !ok {
		t.Error("Soul Shredder did not return")
	}
}

func TestF121CircadianStruggleSeeksOneCardPerColourAndEachGetsACostCutPerColour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f121Hand(me)
	effectstest.B12Push(g, me.ID, "Green Bear", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Green Bear" {
				g.Battlefield.Cards[i].Colors = []string{"G"}
			}
		}
	})
	effectstest.B12Push(g, me.ID, "Blue Drake", "Creature — Drake", "", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Blue Drake" {
				g.Battlefield.Cards[i].Colors = []string{"U"}
			}
		}
	})
	green1, green2, blue, red, grey := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	push := func(id uuid.UUID, name string, colors []string) {
		me.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Test", ManaCost: "{3}", Colors: colors, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	}
	push(red, "Red", []string{"R"})
	push(grey, "Grey", nil)
	push(green1, "Green One", []string{"G"})
	push(green2, "Green Two", []string{"G"})
	push(blue, "Blue", []string{"U"})
	effectstest.CastCatalogSpell(t, g, "Circadian Struggle", "Instant", f121StruggleOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	got := 0
	for _, id := range []uuid.UUID{green1, green2, blue} {
		if !me.Hand.Contains(id) {
			continue
		}
		got++
		n := 0
		for _, p := range f121Card(g, id).Perpetual {
			if p.Mod.Kind == game.ModPerpetualCostLess {
				n++
			}
		}
		if n != 2 {
			t.Errorf("%s has %d cost reductions, want 2 (one per colour)", f121Card(g, id).Name, n)
		}
	}
	if got != 2 {
		t.Errorf("%d green or blue cards were sought, want 2 (X is the number of colours)", got)
	}
	if me.Hand.Contains(red) || me.Hand.Contains(grey) {
		t.Error("a card that shares no colour with your permanents was sought")
	}
}

func TestF121ElvishElegyMillsGrowsGraveyardCreaturesAndTakesAnElf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f121Hand(me)
	old := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: old, Name: "Old Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	elf, land, spell := uuid.New(), uuid.New(), uuid.New()
	me.Library.PushTop(game.Card{InstanceID: spell, Name: "Divination", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: land, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: elf, Name: "Elf Scout", TypeLine: "Creature — Elf Scout", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	effectstest.CastCatalogSpell(t, g, "Elvish Elegy", "Kindred Sorcery — Elf", f121ElegyOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 2 {
		t.Fatalf("pick = %+v, want the Elf and the land of the three milled cards", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, elf)
	if !me.Hand.Contains(elf) {
		t.Error("the Elf is not in hand")
	}
	if dp, dt := f121Card(g, old).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("the creature card already in the graveyard got %+d/%+d, want +1/+1", dp, dt)
	}
	if dp, _ := f121Card(g, elf).PerpetualPTDelta(); dp != 1 {
		t.Errorf("the milled Elf got %+d power, want +1 (it was a creature card in the graveyard)", dp)
	}
}

func TestF121ValiantEmberkinPumpsAndDoublesTargetTriggers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Valiant Emberkin", "Enchantment Creature — Mouse Glimmer", f121EmberkinOracle, 1, 2)
	prot := effectstest.PushAnnCatalogCreature(g, me.ID, "Angelic Protector", "cff434e1-e567-4a80-8dc5-593d70b0f348", 3, 3)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, []game.TargetRef{{Kind: game.TargetCard, ID: prot}})
	effectstest.PassPriorityAroundTable(t, g)
	if c := f121Card(g, prot); c.CurrentToughness() < 9 {
		t.Errorf("Angelic Protector has toughness %d, want 3 + two +0/+3 triggers = 9", c.CurrentToughness())
	}
}

func TestF121MischievousLookoutCastsAnArtifactFromTheGraveyardAsATwoOneRat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushAnnCatalogCreature(g, me.ID, "Mischievous Lookout", f121LookoutOracle, 2, 1)
	rock, second, aura, bear := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	push := func(id uuid.UUID, name, typeLine string) {
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
	}
	push(rock, "Old Rock", "Artifact")
	push(second, "Old Idol", "Artifact")
	push(aura, "Old Aura", "Enchantment — Aura")
	push(bear, "Old Bear", "Creature — Bear")
	effectstest.B06AddMana(me, "C", "C", "C")
	if err := effectstest.CondZoneCastFromGraveyard(g, me, aura); err == nil {
		t.Error("cast an Aura with the permission")
	}
	if err := effectstest.CondZoneCastFromGraveyard(g, me, bear); err == nil {
		t.Error("cast a creature card with the permission")
	}
	if err := effectstest.CondZoneCastFromGraveyard(g, me, rock); err != nil {
		t.Fatalf("cast the artifact: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, rock)
	if !ok {
		t.Fatal("the artifact did not resolve")
	}
	got := f121Card(g, rock)
	if !got.IsCreature() || !got.IsArtifact() || !got.HasSubtype("Rat") {
		t.Errorf("it is %v %v, want an artifact Rat creature", got.Effective().Types, got.Effective().Subtypes)
	}
	if p, tt := got.CurrentPower(), got.CurrentToughness(); p != 2 || tt != 1 {
		t.Errorf("it is %d/%d, want 2/1", p, tt)
	}
	_ = c
	if err := effectstest.CondZoneCastFromGraveyard(g, me, second); err == nil {
		t.Error("cast a second spell from the graveyard in the same turn")
	}
}
