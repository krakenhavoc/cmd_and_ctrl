package testss82m

import (
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d003_test.go — S82 gap batch d003 (Torment, #5612): each card played
// through the engine.

const (
	oldD003Memories = "d95dd8cc-ce7d-4d43-afbd-efaa2d3c7a35"
	oldD003Gambit   = "fab8c985-d7a9-41eb-9884-01128b97af5c"
	oldD003Flash    = "9f66855d-3ae8-4163-a5f1-aa23a9cd06a5"
	oldD003Shield   = "332716fb-cc1c-4a6f-b7d4-bd7f13cfa438"
	oldD003Gloom    = "cfc1156c-b787-4212-96e0-a8e3609069b7"
	oldD003Hybrid   = "c37e69a7-5596-4dce-a3c9-41f899e05f24"
	oldD003Gurzi    = "835733a2-3738-4fc0-97d5-33156b711ba4"
	oldD003Guardian = "c426c2b0-82fa-4ea0-bbdb-3a40e60c495e"
	oldD003Gull     = "124fea1b-c0e9-4e56-b026-82dddee0d36e"
	oldD003Hypnox   = "b850015f-527f-4e5a-87a6-46a0814bdb70"
)

func TestOldD003EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD003Memories: "False Memories", oldD003Gambit: "Flaming Gambit", oldD003Flash: "Flash of Defiance",
		oldD003Shield: "Floating Shield", oldD003Gloom: "Gloomdrifter", oldD003Hybrid: "Grotesque Hybrid",
		oldD003Gurzi: "Gurzigost", oldD003Guardian: "Hydromorph Guardian", oldD003Gull: "Hydromorph Gull", oldD003Hypnox: "Hypnox",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// oldD003Mana spells generic mana as colourless, which the pool can hold.
func oldD003Mana(cost string) string {
	out := ""
	for _, tok := range strings.SplitAfter(cost, "}") {
		if n, err := strconv.Atoi(strings.Trim(tok, "{}")); err == nil {
			tok = strings.Repeat("{C}", n)
		}
		out += tok
	}
	return out
}

func oldD003Activate(t *testing.T, g *game.Game, src uuid.UUID, row int, mana string, p game.ActivateAbilityParams) error {
	t.Helper()
	me := g.Seats[0]
	if mana != "" {
		effectstest.FloatMana(t, g, me, oldD003Mana(mana))
	}
	p.Strict = true
	return g.ActivateCatalogAbility(me.ID, src, row, p)
}

func oldD003Target(id uuid.UUID) []game.TargetRef {
	return []game.TargetRef{{Kind: game.TargetCard, ID: id}}
}

func oldD003SetColors(g *game.Game, id uuid.UUID, colors ...string) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Colors = colors
			}
		}
	})
}

func TestOldD003FalseMemoriesMillsSevenThenExilesSevenAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lib := me.Library.Size()
	mem := effectstest.CastCatalogSpell(t, g, "False Memories", "Instant", oldD003Memories, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := lib - me.Library.Size(); got != 7 {
		t.Fatalf("milled %d, want 7", got)
	}
	if !me.Graveyard.Contains(mem) || me.Graveyard.Size() != 8 {
		t.Fatalf("graveyard %d cards, want the seven milled and the spell", me.Graveyard.Size())
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	var keep uuid.UUID
	var picks []uuid.UUID
	for i, c := range me.Graveyard.Cards {
		if i == 0 {
			keep = c.InstanceID
			continue
		}
		picks = append(picks, c.InstanceID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, picks...)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Graveyard.Size() != 1 || !me.Graveyard.Contains(keep) {
		t.Errorf("graveyard %d cards after the exile, want the one card not named", me.Graveyard.Size())
	}
	for _, id := range picks {
		if !effectstest.InExile(g, id) {
			t.Errorf("%s was not exiled", id)
		}
	}
}

func TestOldD003FalseMemoriesExilesWhatItCanFromASmallGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Library.Cards = me.Library.Cards[:3] })
	effectstest.CastCatalogSpell(t, g, "False Memories", "Instant", oldD003Memories, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Graveyard.Size() != 0 {
		t.Errorf("graveyard %d cards, want 0: with seven or fewer, all are exiled", me.Graveyard.Size())
	}
}

// oldD003AnswerPick answers the open reveal pick of `chooser` with the cards.
func oldD003AnswerPick(t *testing.T, g *game.Game, chooser uuid.UUID, picks ...uuid.UUID) {
	t.Helper()
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceRevealPick, chooser)
	if c == nil {
		t.Fatal("no reveal-pick prompt is open for the chooser")
	}
	if err := g.ResolveRevealPick(c.ID, chooser, picks); err != nil {
		t.Fatalf("ResolveRevealPick: %v", err)
	}
}

func oldD003CastGambit(t *testing.T, g *game.Game, x int, target game.TargetRef) {
	t.Helper()
	me := g.Seats[0]
	c := game.NewCard("Flaming Gambit", me.ID)
	c.TypeLine, c.OracleID = "Instant", oldD003Gambit
	me.Hand.PushTop(c)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Targets: []game.TargetRef{target}, XValue: x}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestOldD003FlamingGambitLetsTheTargetsControllerTakeItOnACreature(t *testing.T) {
	// No creature to redirect to: the player takes it.
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	life := opp.Life
	oldD003CastGambit(t, g, 3, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
	if opp.Life != life-3 {
		t.Errorf("life %d, want %d", opp.Life, life-3)
	}
	// A creature, taken: it takes the damage, the player does not.
	g = effectstest.NewCatalogGame(t)
	opp = g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	life = opp.Life
	oldD003CastGambit(t, g, 2, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
	oldD003AnswerPick(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the creature survived 2 damage")
	}
	if opp.Life != life {
		t.Errorf("the player lost %d life although a creature took the damage", life-opp.Life)
	}
	// A creature, declined: the player takes it.
	g = effectstest.NewCatalogGame(t)
	opp = g.Seats[1]
	bear = effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	life = opp.Life
	oldD003CastGambit(t, g, 2, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
	oldD003AnswerPick(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) || opp.Life != life-2 {
		t.Errorf("declined: bear on the battlefield=%v, life %d, want the bear alive and %d", g.Battlefield.Contains(bear), opp.Life, life-2)
	}
}

func TestOldD003FlamingGambitHasFlashbackForXRR(t *testing.T) {
	spec, _ := effects.Lookup(oldD003Gambit)
	var found bool
	for _, a := range spec.AlternativeCosts {
		found = found || strings.Contains(a.Label, "Flashback")
	}
	if !found || !spec.XMatters {
		t.Errorf("flashback=%v xMatters=%v", found, spec.XMatters)
	}
}

func TestOldD003FlashOfDefianceStopsGreenAndWhiteCreaturesBlocking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	green := effectstest.B12Creature(g, opp.ID, "Green", "Creature — Bear", 2, 2)
	white := effectstest.B12Creature(g, opp.ID, "White", "Creature — Knight", 2, 2)
	red := effectstest.B12Creature(g, opp.ID, "Red", "Creature — Ogre", 2, 2)
	oldD003SetColors(g, green, "G")
	oldD003SetColors(g, white, "W")
	oldD003SetColors(g, red, "R")
	effectstest.CastCatalogSpell(t, g, "Flash of Defiance", "Sorcery", oldD003Flash, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if r := effectstest.AuraRestrictions(t, g, green); r&game.CantBlock == 0 {
		t.Error("a green creature can still block")
	}
	if r := effectstest.AuraRestrictions(t, g, white); r&game.CantBlock == 0 {
		t.Error("a white creature can still block")
	}
	if r := effectstest.AuraRestrictions(t, g, red); r&game.CantBlock != 0 {
		t.Error("a red creature can't block")
	}
	spec, _ := effects.Lookup(oldD003Flash)
	if len(spec.AlternativeCosts) != 1 || spec.AlternativeCosts[0].Life != 3 {
		t.Errorf("flashback costs: %+v, want one paying 3 life", spec.AlternativeCosts)
	}
}

func TestOldD003FloatingShieldProtectsFromTheChosenColorAndCanBeSacrificedForOther(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	shield := effectstest.AuraCast(t, g, "Floating Shield", oldD003Shield, bear)
	effectstest.AnswerColor(t, g, me.ID, "W")
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(shield) {
		t.Fatal("a white Aura choosing white fell off its own creature (CR 702.16n)")
	}
	if !effectstest.HasString(effectstest.ProtectionsOn(t, g, bear), "white") {
		t.Error("the enchanted creature lacks protection from the chosen color")
	}
	if effectstest.HasString(effectstest.ProtectionsOn(t, g, other), "white") {
		t.Error("the other creature has it already")
	}
	if err := oldD003Activate(t, g, shield, 0, "", game.ActivateAbilityParams{Targets: oldD003Target(other)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(shield) {
		t.Error("the Aura was not sacrificed")
	}
	if !effectstest.HasString(effectstest.ProtectionsOn(t, g, other), "white") {
		t.Error("the target did not gain protection from the color the Aura had chosen")
	}
	if effectstest.HasString(effectstest.ProtectionsOn(t, g, bear), "white") {
		t.Error("the formerly enchanted creature kept the protection after the Aura left")
	}
}

func TestOldD003GloomdrifterShrinksNonblackCreaturesOnlyAtThreshold(t *testing.T) {
	for _, filled := range []int{6, 7} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 3, 3)
		zombie := effectstest.B12Creature(g, opp.ID, "Zombie", "Creature — Zombie", 3, 3)
		oldD003SetColors(g, zombie, "B")
		effectstest.BlbMPFillGraveyard(g, me, filled)
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Gloomdrifter", TypeLine: "Creature — Zombie Minion", OracleID: oldD003Gloom,
			Power: 2, Toughness: 2, Colors: []string{"B"}, Owner: me.ID, Controller: me.ID})
		effectstest.AdvanceToMain(t, g)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		drifter := id
		effectstest.AssertKeywords(t, g, drifter, "flying")
		if filled == 6 {
			if p, tough := effectstest.PtOf(t, g, bear); p != 3 || tough != 3 {
				t.Errorf("six cards: the Bear is %d/%d, want 3/3", p, tough)
			}
			continue
		}
		if p, tough := effectstest.PtOf(t, g, bear); p != 1 || tough != 1 {
			t.Errorf("seven cards: the Bear is %d/%d, want 1/1", p, tough)
		}
		if p, tough := effectstest.PtOf(t, g, zombie); p != 3 || tough != 3 {
			t.Errorf("seven cards: the black Zombie is %d/%d, want 3/3", p, tough)
		}
	}
}

func TestOldD003GrotesqueHybridDestroysWhatItDamagesAndDiscardsForEvasion(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hybrid := effectstest.B12Push(g, me.ID, "Grotesque Hybrid", "Creature — Zombie", oldD003Hybrid, 3, 3)
	wall := effectstest.InvB1Push(g, opp.ID, "Wall", "Creature — Wall", "", 0, 9)
	effectstest.Mrd3BlockedBy(t, g, opp.ID, hybrid, wall)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wall) {
		t.Error("the creature the Hybrid damaged survived")
	}
	// The discard ability.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	h2 := effectstest.B12Push(g2, me2.ID, "Grotesque Hybrid", "Creature — Zombie", oldD003Hybrid, 3, 3)
	card := effectstest.HandSpell(me2, "Spare", "Sorcery", "")
	if err := oldD003Activate(t, g2, h2, 0, "", game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{card}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	for _, kw := range []string{"flying", game.ProtectionFromColor("G"), game.ProtectionFromColor("W")} {
		if !effectstest.HasEffectiveKeyword(t, g2, h2, kw) {
			t.Errorf("the Hybrid lacks %q", kw)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g2, h2, game.ProtectionFromColor("B")) {
		t.Error("the Hybrid has protection from black")
	}
}

func TestOldD003GurzigostIsTaxedTwoCardsFromItsOwnGraveyardAndAssignsAsUnblocked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gz := effectstest.B12Push(g, me.ID, "Gurzigost", "Creature — Beast", oldD003Gurzi, 6, 8)
	a := effectstest.PushGraveyardCardTyped(me, "Fuel", "Sorcery")
	b := effectstest.PushGraveyardCardTyped(me, "Fuel", "Sorcery")
	theirs := effectstest.PushGraveyardCardTyped(opp, "Theirs", "Sorcery")
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.UpkeepPromptFor(t, g, me.ID)
	if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{a, theirs}); err == nil {
		t.Fatal("paid with an opponent's card")
	}
	if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{a}); err == nil {
		t.Fatal("paid with one card for two")
	}
	if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{a, b}); err != nil {
		t.Fatalf("pay: %v", err)
	}
	if !g.Battlefield.Contains(gz) {
		t.Error("Gurzigost was sacrificed after paying")
	}
	if me.Library.Size() < 2 || me.Library.Cards[0].InstanceID != b && me.Library.Cards[1].InstanceID != b {
		t.Error("the cards are not on the bottom of the library")
	}
	// One card in the graveyard can't pay.
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	gz2 := effectstest.B12Push(g2, me2.ID, "Gurzigost", "Creature — Beast", oldD003Gurzi, 6, 8)
	effectstest.PushGraveyardCardTyped(me2, "Fuel", "Sorcery")
	effectstest.WalkToUpkeepOfSeat0(t, g2)
	effectstest.PassPriorityAroundTable(t, g2)
	if c := effectstest.UpkeepPromptFor(t, g2, me2.ID); c != nil {
		_ = g2.ResolvePayUnless(c.ID, me2.ID, false)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if g2.Battlefield.Contains(gz2) {
		t.Error("Gurzigost paid two cards with one")
	}
	// The ability.
	g3 := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g3)
	me3 := g3.Seats[0]
	gz3 := effectstest.B12Push(g3, me3.ID, "Gurzigost", "Creature — Beast", oldD003Gurzi, 6, 8)
	card := effectstest.HandSpell(me3, "Spare", "Sorcery", "")
	if err := oldD003Activate(t, g3, gz3, 0, "{G}{G}", game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{card}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g3)
	var granted bool
	g3.ReadSnapshot(func() {
		c, ok := g3.LookupCardForEffect(gz3)
		granted = ok && c.Effective().AssignsAsThoughUnblocked
	})
	if !granted {
		t.Error("Gurzigost has no permission to assign its damage as though it weren't blocked")
	}
}

func TestOldD003HydromorphCreaturesCounterASpellThatTargetsYourCreature(t *testing.T) {
	for _, tc := range []struct {
		oracle, name, typeLine string
	}{
		{oldD003Guardian, "Hydromorph Guardian", "Creature — Elemental"},
		{oldD003Gull, "Hydromorph Gull", "Creature — Elemental Bird"},
	} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[0], g.Seats[1]
		hydro := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 2, 2)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 3, 3)
		foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Ogre", 3, 3)
		bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, oldD003Target(foe))
		if err := oldD003Activate(t, g, hydro, 0, "{U}", game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.RprB30Ref(bolt)}}); err == nil {
			t.Fatalf("%s: countered a spell that targets an opponent's creature", tc.name)
		}
		effectstest.PassPriorityAroundTable(t, g)
		g = effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp = g.Seats[0], g.Seats[1]
		hydro = effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 2, 2)
		bear = effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 3, 3)
		bolt = effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, oldD003Target(bear))
		if err := oldD003Activate(t, g, hydro, 0, "{U}", game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.RprB30Ref(bolt)}}); err != nil {
			t.Fatalf("%s: activate: %v", tc.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(hydro) {
			t.Errorf("%s was not sacrificed", tc.name)
		}
		if !g.Battlefield.Contains(bear) {
			t.Errorf("%s: the Bear died, so the Bolt was not countered", tc.name)
		}
		if !me.Graveyard.Contains(bolt) {
			t.Errorf("%s: the countered Bolt is in %q, want its owner's graveyard", tc.name, effectstest.ZoneOf(g, bolt))
		}
	}
}

func TestOldD003HypnoxExilesAnOpponentsHandWhenCastFromHandAndReturnsItWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	c1 := effectstest.HandSpell(opp, "One", "Sorcery", "")
	c2 := effectstest.HandSpell(opp, "Two", "Sorcery", "")
	hyp := effectstest.CastAndResolveCreature(t, g, "Hypnox", "Creature — Nightmare Horror", oldD003Hypnox)
	if p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePickTarget, me.ID); p != nil {
		if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
			t.Fatalf("pick the opponent: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != 0 || !effectstest.InExile(g, c1) || !effectstest.InExile(g, c2) {
		t.Fatalf("the opponent's hand has %d cards, want 0 with both exiled", opp.Hand.Size())
	}
	effectstest.P1Destroy(t, g, hyp)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != 2 {
		t.Errorf("the opponent's hand has %d cards after it left, want the two back", opp.Hand.Size())
	}
}

func TestOldD003HypnoxDoesNothingWhenNotCastFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	effectstest.HandSpell(opp, "One", "Sorcery", "")
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Hypnox", TypeLine: "Creature — Nightmare Horror", OracleID: oldD003Hypnox,
		Power: 8, Toughness: 8, Owner: me.ID, Controller: me.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != 1 {
		t.Errorf("the opponent's hand has %d cards, want 1: it was not cast", opp.Hand.Size())
	}
}
