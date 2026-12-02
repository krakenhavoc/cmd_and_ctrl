package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 older sets, gap batch d013 (Odyssey, #5613).

const (
	oldD013Demoralize = "d0741810-0772-47f3-a709-4739fbf85576"
	oldD013Caretaker  = "654bcf7f-9325-4a4b-8a50-41fdd2b7e514"
	oldD013Farmhand   = "5f6aa548-0ab3-451f-b291-10cac3f3ea1a"
	oldD013Wererat    = "7fbd5f69-f6b4-4ad7-8e9e-47a798324f6c"
	oldD013DruidsCall = "e71f4fe8-2ecd-450b-8c41-5e38d749f59d"
	oldD013Recruiter  = "d047a819-5196-4a16-8d67-a4edaf6fdef0"
	oldD013Shrine     = "ecf613a7-a3df-4da6-b3db-4626b5ae8df6"
	oldD013Fellowship = "26f87a39-29ed-4649-b5d8-204f6a40a41d"
	oldD013Embolden   = "9904873c-7669-4485-b380-f28ff529b45c"
	oldD013Epicenter  = "264cb7f6-6d36-4e58-87f4-83ccaa998a32"
)

func TestOldD013CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD013Demoralize: "Demoralize", oldD013Caretaker: "Devoted Caretaker", oldD013Farmhand: "Diligent Farmhand",
		oldD013Wererat: "Dirty Wererat", oldD013DruidsCall: "Druid's Call", oldD013Recruiter: "Dwarven Recruiter",
		oldD013Shrine: "Dwarven Shrine", oldD013Fellowship: "Earnest Fellowship", oldD013Embolden: "Embolden",
		oldD013Epicenter: "Epicenter",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func oldD013Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	return g, me, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// oldD013Mill puts n cards into the player's graveyard through real moves, so the layers are told.
func oldD013Mill(t *testing.T, g *game.Game, p *game.Player, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		id := effectstest.PushLibraryCardForTest(p, game.Card{Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: p.ID}, id); err != nil {
			t.Fatalf("MoveCardByID: %v", err)
		}
	}
}

func oldD013Give(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(colors...)...) })
}

// --- Demoralize -------------------------------------------------------------

func TestOldD013DemoralizeGivesMenaceAndThresholdStopsBlocks(t *testing.T) {
	for _, threshold := range []bool{false, true} {
		g, me, opp := oldD013Table(t)
		mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
		theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
		if threshold {
			oldD013Mill(t, g, me, 7)
		} else {
			oldD013Mill(t, g, me, 6)
		}
		effectstest.CastCatalogSpell(t, g, "Demoralize", "Instant", oldD013Demoralize, nil)
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range []uuid.UUID{mine, theirs} {
			if !effectstest.HasEffectiveKeyword(t, g, id, "menace") {
				t.Errorf("threshold=%v: a creature lacks menace", threshold)
			}
			cantBlock := effectstest.AuraRestrictions(t, g, id)&game.CantBlock != 0
			if cantBlock != threshold {
				t.Errorf("threshold=%v: can't block = %v", threshold, cantBlock)
			}
		}
	}
}

// --- Devoted Caretaker ------------------------------------------------------

func TestOldD013CaretakerGrantsProtectionFromInstantsAndSorceries(t *testing.T) {
	g, me, opp := oldD013Table(t)
	caretaker := effectstest.PushCatalogPermanent(g, me.ID, "Devoted Caretaker", "Creature — Human Cleric", oldD013Caretaker, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(me, "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, caretaker, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(theirs)}); err == nil {
		t.Fatal("the Caretaker targeted a permanent its controller does not control")
	}
	if err := g.ActivateCatalogAbility(me.ID, caretaker, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, ct := range []string{"Instant", "Sorcery"} {
		if !effectstest.HasEffectiveKeyword(t, g, bear, game.ProtectionFromCardType(ct)) {
			t.Errorf("the Bear lacks protection from %s", ct)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, game.ProtectionFromCardType("Creature")) {
		t.Error("the Bear has protection from creatures")
	}
}

// --- Diligent Farmhand ------------------------------------------------------

func TestOldD013FarmhandSacrificesToFetchATappedBasic(t *testing.T) {
	g, me, _ := oldD013Table(t)
	farmhand := effectstest.PushCatalogPermanent(g, me.ID, "Diligent Farmhand", "Creature — Human Druid", oldD013Farmhand, false)
	forest := effectstest.PushLibraryCardForTest(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	oldD013Give(g, me, "G", "G")
	if err := g.ActivateCatalogAbility(me.ID, farmhand, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if effectstest.OnBattlefieldByID(g, farmhand) {
		t.Error("the Farmhand was not sacrificed as a cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{forest}); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.OnBattlefieldByID(g, forest) || !effectstest.AlliTapped(t, g, forest) {
		t.Error("the Forest is not on the battlefield tapped")
	}
}

func TestOldD013FarmhandCountsAsMuscleBurstInAGraveyardOnlyForThatSpell(t *testing.T) {
	g, me, opp := oldD013Table(t)
	effectstest.PushCatalogGraveyardCard(me, "Diligent Farmhand", "Creature — Human Druid", oldD013Farmhand, 1, 1)
	effectstest.PushCatalogGraveyardCard(opp, "Muscle Burst", "Instant", "", 0, 0)
	effectstest.PushCatalogGraveyardCard(opp, "Flame Burst", "Instant", "", 0, 0)
	if got := effects.OldD013GraveyardCardsNamed(g, "Muscle Burst"); got != 2 {
		t.Errorf("Muscle Burst counts %d, want 2 (the card and the Farmhand)", got)
	}
	if got := effects.OldD013GraveyardCardsNamed(g, "Flame Burst"); got != 1 {
		t.Errorf("Flame Burst counts %d, want 1 (the Farmhand is not a Flame Burst)", got)
	}
	if got := effects.OldD013GraveyardCardsNamed(g, "Diligent Farmhand"); got != 1 {
		t.Errorf("Diligent Farmhand counts %d, want 1", got)
	}
}

// --- Dirty Wererat ----------------------------------------------------------

func TestOldD013WereratRegeneratesForADiscardAndGrowsAtThreshold(t *testing.T) {
	g, me, _ := oldD013Table(t)
	rat := effectstest.PushCatalogPermanent(g, me.ID, "Dirty Wererat", "Creature — Human Rat Minion", oldD013Wererat, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, rat)
		c.Power, c.Toughness = 2, 3
	})
	if p, tough := effectstest.PtOf(t, g, rat); p != 2 || tough != 3 || effectstest.AuraRestrictions(t, g, rat)&game.CantBlock != 0 {
		t.Fatalf("below threshold the Wererat is %d/%d", p, tough)
	}
	pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
	oldD013Give(g, me, "B")
	if err := g.ActivateCatalogAbility(me.ID, rat, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{pitch}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.P1Destroy(t, g, rat)
	effectstest.P1WantZone(t, g, rat, game.ZoneBattlefield, "the regenerated Wererat")
	oldD013Mill(t, g, me, 6)
	if p, tough := effectstest.PtOf(t, g, rat); p != 4 || tough != 5 {
		t.Errorf("at threshold the Wererat is %d/%d, want 4/5", p, tough)
	}
	if effectstest.AuraRestrictions(t, g, rat)&game.CantBlock == 0 {
		t.Error("the Wererat can block at threshold")
	}
}

// --- Druid's Call -----------------------------------------------------------

func TestOldD013DruidsCallGivesTheControllerSquirrelsEqualToTheDamage(t *testing.T) {
	g, me, opp := oldD013Table(t)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 5)
	source := effectstest.B12Creature(g, me.ID, "Pinger", "Creature — Bear", 1, 1)
	effectstest.AuraCast(t, g, "Druid's Call", oldD013DruidsCall, theirs)
	effectstest.Pr6Damage(t, g, source, theirs, 3)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Squirrel" && c.Controller == opp.ID {
				n++
			}
		}
	})
	if n != 3 {
		t.Errorf("the enchanted creature's controller has %d Squirrels, want 3", n)
	}
}

// --- Dwarven Recruiter ------------------------------------------------------

func TestOldD013RecruiterPutsAnyNumberOfDwarvesOnTopInOrder(t *testing.T) {
	g, me, _ := oldD013Table(t)
	var dwarves []uuid.UUID
	for _, name := range []string{"Alpha", "Beta", "Gamma"} {
		dwarves = append(dwarves, effectstest.PushLibraryCardForTest(me, game.Card{Name: name, TypeLine: "Creature — Dwarf"}))
	}
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear"})
	effectstest.CastCatalogSpell(t, g, "Dwarven Recruiter", "Creature — Dwarf", oldD013Recruiter, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatalf("no search prompt: %+v", g.PendingChoices)
	}
	if effectstest.SearchOptionNamed(g, c, "Bear") != uuid.Nil {
		t.Error("the search offered a non-Dwarf")
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, dwarves); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	order := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePutInLibrary, me.ID)
	if order == nil {
		t.Fatal("no prompt to order the Dwarves")
	}
	want := []uuid.UUID{dwarves[1], dwarves[2], dwarves[0]}
	if err := g.ResolvePutInLibrary(order.ID, me.ID, nil, want); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	if got := effectstest.RavB3LibraryTop(me, 3); !effectstest.RavB3SameOrder(got, want) {
		t.Fatalf("library top %v, want %v", got, want)
	}
}

// --- Dwarven Shrine ---------------------------------------------------------

func TestOldD013ShrineDamagesTheCasterTwiceTheSameNamedCards(t *testing.T) {
	for _, copies := range []int{0, 1, 2} {
		g, me, opp := oldD013Table(t)
		effectstest.PushCatalogPermanent(g, opp.ID, "Dwarven Shrine", "Enchantment", oldD013Shrine, false)
		for i := 0; i < copies; i++ {
			owner := me
			if i%2 == 1 {
				owner = opp
			}
			effectstest.PushCatalogGraveyardCard(owner, "Bolt", "Instant", "", 0, 0)
		}
		effectstest.PushCatalogGraveyardCard(me, "Other", "Instant", "", 0, 0)
		life := me.Life
		effectstest.CastCatalogSpell(t, g, "Bolt", "Instant", "", nil)
		effectstest.PassPriorityAroundTable(t, g)
		if want := life - 2*copies; me.Life != want {
			t.Errorf("%d copies: caster at %d life, want %d", copies, me.Life, want)
		}
	}
}

// --- Earnest Fellowship -----------------------------------------------------

func TestOldD013FellowshipGivesProtectionFromEachOfTheCreaturesColors(t *testing.T) {
	g, me, opp := oldD013Table(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Earnest Fellowship", "Enchantment", oldD013Fellowship, false)
	red := effectstest.SeedColoredCreature(g, me.ID, "Red", []string{"R"}, 0)
	gold := effectstest.SeedColoredCreature(g, opp.ID, "Gold", []string{"W", "U"}, 0)
	plain := effectstest.B12Creature(g, opp.ID, "Plain", "Creature — Bear", 2, 2)
	for _, tc := range []struct {
		id   uuid.UUID
		col  string
		want bool
	}{{red, "R", true}, {red, "W", false}, {gold, "W", true}, {gold, "U", true}, {gold, "R", false}, {plain, "R", false}} {
		if got := effectstest.HasEffectiveKeyword(t, g, tc.id, game.ProtectionFromColor(tc.col)); got != tc.want {
			t.Errorf("creature %v protection from %s = %v, want %v", tc.id, tc.col, got, tc.want)
		}
	}
}

// --- Embolden ---------------------------------------------------------------

func TestOldD013EmboldenPreventsFourDividedAndFlashesBack(t *testing.T) {
	g, me, _ := oldD013Table(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 9)
	spell := effectstest.HandCardOf(g, me, "Embolden", "Instant", "{2}{W}", oldD013Embolden)
	effectstest.B06AddMana(me, "W", "W", "W")
	targets := append(effectstest.CardRefs(bear), game.TargetRef{Kind: game.TargetPlayer, ID: me.ID})
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: targets, Distribution: map[uuid.UUID]int{bear: 4, me.ID: 1}, Strict: true}); err == nil {
		t.Fatal("a division of five was accepted")
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: targets, Distribution: map[uuid.UUID]int{bear: 3, me.ID: 1}, Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(uuid.New(), bear, 9) })
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(uuid.New(), me.ID, 9) })
	if prevented := (9 - effectstest.E2Card(t, g, bear).DamageMarked) + (9 - (life - me.Life)); prevented != 4 {
		t.Errorf("prevented %d, want 4", prevented)
	}
	if got := effectstest.ZoneOfCard(g, spell); got != game.ZoneGraveyard {
		t.Fatalf("Embolden is in %q, want the graveyard", got)
	}
	effectstest.B06AddMana(me, "W", "W")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: "flashback", Targets: effectstest.CardRefs(bear), Distribution: map[uuid.UUID]int{bear: 4}, Strict: true}); err != nil {
		t.Fatalf("flashback: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOfCard(g, spell); got != game.ZoneExile {
		t.Errorf("after flashback Embolden is in %q, want exile", got)
	}
}

// --- Epicenter --------------------------------------------------------------

func TestOldD013EpicenterIsAnEdictBelowThresholdAndAWrathOfLandsAtIt(t *testing.T) {
	t.Run("edict", func(t *testing.T) {
		g, me, opp := oldD013Table(t)
		keep := effectstest.B12Permanent(g, opp.ID, "Keep", "Basic Land — Island")
		lose := effectstest.B12Permanent(g, opp.ID, "Lose", "Basic Land — Island")
		mine := effectstest.B12Permanent(g, me.ID, "Mine", "Basic Land — Forest")
		effectstest.CastCatalogSpell(t, g, "Epicenter", "Sorcery", oldD013Epicenter, effectstest.PlayerRefs(opp.ID))
		effectstest.PassPriorityAroundTable(t, g)
		if c := effectstest.SacrificeChoiceFor(g, opp.ID); c == nil {
			t.Fatal("no sacrifice prompt")
		}
		effectstest.AnswerSacrifice(t, g, opp.ID, lose)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(keep) || g.Battlefield.Contains(lose) || !g.Battlefield.Contains(mine) {
			t.Error("want only the chosen land of the target sacrificed")
		}
	})
	t.Run("threshold", func(t *testing.T) {
		g, me, opp := oldD013Table(t)
		a := effectstest.B12Permanent(g, opp.ID, "A", "Basic Land — Island")
		b := effectstest.B12Permanent(g, me.ID, "B", "Basic Land — Forest")
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		oldD013Mill(t, g, me, 7)
		effectstest.CastCatalogSpell(t, g, "Epicenter", "Sorcery", oldD013Epicenter, effectstest.PlayerRefs(opp.ID))
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !g.Battlefield.Contains(bear) {
			t.Error("want every land of every player sacrificed and the creature kept")
		}
	})
}
