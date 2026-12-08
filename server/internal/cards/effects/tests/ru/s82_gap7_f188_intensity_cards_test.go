package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f188_intensity_cards_test.go — S82 GAP7 batches f188 and f189
// (#6479): the Intensity cards on seam S7-14 (game/intensity.go).

const (
	f188Minthara  = "587fb8c0-ba33-4c5e-9ab3-dc75eb30da5f"
	f188Discharge = "cdbe8211-1d52-4857-8ed8-134a46095168"
	f188Cygnet    = "8562a27c-f858-460c-a57e-2a45edb668b3"
	f188Skull     = "323b642e-d709-4768-a130-30b4389c66e2"
	f188Hellion   = "b78dd31f-cc1e-4e7e-8930-dd3378dcb772"
	f188Jarsyl    = "a38ee1da-bdc7-4893-88f6-d23ed30b7418"
	f188Piece     = "bdf4c82b-b3bd-4d57-8c2c-c99f1270577a"
	f188Amulet    = "b1e650eb-aa18-4fda-bb8d-9c60ffc9d136"
	f188Drix      = "c1d9e7c8-008b-4043-908e-cf64d690628f"
	f188Colossal  = "8e4d8bf5-2b67-4ef8-b83d-2324070d7d49"
	f189Hymn      = "7c71821d-2ac2-4fcd-b672-d4ce4a83cdb8"
	f189Legion    = "92b44644-cd7b-4568-911c-8a0fdccf4882"
	f189Mycelic   = "c271c1c2-d7b8-4aef-9bd4-59d641afd595"
	f189Shanty    = "aab3b43f-dea4-42c6-abaa-55b3a914259a"
	f189Ogre      = "7eb3d5af-c455-441b-9b8c-1bce45ea4b46"
	f189Runaway   = "89036ad4-0b21-470c-8dd5-49e0351cf2f3"
	f189Arek      = "ea1130c0-0bf1-47e6-a475-c5eaeddbbba1"
	f189Teysa     = "65213e52-3f49-42d9-92b2-a97b3943d6c7"
	f189Sentinel  = "93d28a2f-b559-47a6-8e89-cc09e50e54bf"
)

func TestF188F189IntensityCardsAreRegisteredFull(t *testing.T) {
	for oracle, want := range map[string]struct {
		name  string
		start int
	}{
		f188Minthara: {"Minthara of the Absolute", 0}, f188Discharge: {"Static Discharge", 3},
		f188Skull: {"Chittering Skullspeaker", 0}, f188Hellion: {"Great Desert Hellion", 1},
		f188Jarsyl: {"Jarsyl, Dark Age Scion", 1}, f188Piece: {"Piece It Together", 1},
		f188Amulet: {"Quickbeast Amulet", 0}, f188Drix: {"Drix Interlacer", 0},
		f188Colossal: {"Colossal Chorus", 2}, f189Hymn: {"Hymn to the Ages", 1},
		f189Legion: {"Legion's Chant", 3}, f189Mycelic: {"Mycelic Ballad", 2},
		f189Shanty: {"Ribald Shanty", 2}, f189Ogre: {"Bellowsbreath Ogre", 1},
		f189Runaway: {"Runaway Growth", 1}, f189Arek: {"Arek, False Goldwarden", 0},
		f189Teysa: {"Teysa of the Ghost Council", 0}, f189Sentinel: {"Sundering Sentinel", 2},
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", want.name)
			continue
		}
		if spec.Name != want.name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", want.name, spec.Name, spec.Completeness, spec.Caveats)
		}
		if spec.StartingIntensity == nil || *spec.StartingIntensity != want.start {
			t.Errorf("%s: starting intensity %v, want %d", want.name, spec.StartingIntensity, want.start)
		}
	}
	// Skipped with their clause (see the batch's commit message).
	// Summitfest Closing Ceremony was built by S82 GAP9 seam S9-22
	// (summitfest_closing_ceremony_test.go).
	for _, oracle := range []string{f188Cygnet} {
		if _, ok := effects.Lookup(oracle); ok {
			t.Errorf("%s is registered but was skipped", oracle)
		}
	}
}

// --- helpers -------------------------------------------------------------

func f188Intensity(g *game.Game, id uuid.UUID) int {
	var n int
	g.WithWriteLock(func() { n = g.IntensityForEffect(id) })
	return n
}

func f188Intensify(g *game.Game, id uuid.UUID, n int) {
	g.WithWriteLock(func() { g.IntensifyForEffect("test", n, id) })
}

func f188Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 8; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func f188Layered(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f188OnBattlefieldByOracle(g *game.Game, oracle string) uuid.UUID {
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == oracle {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

func f188HandCard(p *game.Player, name, typeLine, oracle string) uuid.UUID {
	id := uuid.New()
	p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, Owner: p.ID, Controller: p.ID})
	return id
}

func f188LibraryCard(p *game.Player, name, typeLine, oracle string) uuid.UUID {
	id := uuid.New()
	p.Library.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, Owner: p.ID, Controller: p.ID})
	return id
}

// f188Cast casts a hand card of the active player and resolves it.
func f188Cast(t *testing.T, g *game.Game, id uuid.UUID, targets ...game.TargetRef) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Targets: targets}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	f188Settle(t, g, me.ID)
}

// --- Static Discharge ----------------------------------------------------

// It deals its intensity, then every Static Discharge I own intensifies
// (the one cast, now in the graveyard, and one in my library), and not an
// opponent's; the next one deals 4.
func TestF188StaticDischargeDealsItsIntensityThenIntensifies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	first := f188HandCard(me, "Static Discharge", "Sorcery", f188Discharge)
	second := f188LibraryCard(me, "Static Discharge", "Sorcery", f188Discharge)
	theirs := f188HandCard(opp, "Static Discharge", "Sorcery", f188Discharge)
	life := effectstest.LifeOf(g, opp.ID)
	f188Cast(t, g, first, effectstest.PlayerTarget(opp.ID))
	if got := effectstest.LifeOf(g, opp.ID); got != life-3 {
		t.Fatalf("life %d → %d, want -3", life, got)
	}
	if !me.Graveyard.Contains(first) {
		t.Fatal("the sorcery is not in the graveyard")
	}
	if a, b, c := f188Intensity(g, first), f188Intensity(g, second), f188Intensity(g, theirs); a != 4 || b != 4 || c != 3 {
		t.Fatalf("intensities cast %d, library %d, opponent's %d; want 4, 4, 3", a, b, c)
	}
	g.WithWriteLock(func() {
		c, err := me.Library.Remove(second)
		if err != nil {
			t.Fatal(err)
		}
		me.Hand.PushTop(c)
	})
	life = effectstest.LifeOf(g, opp.ID)
	f188Cast(t, g, second, effectstest.PlayerTarget(opp.ID))
	if got := effectstest.LifeOf(g, opp.ID); got != life-4 {
		t.Errorf("second cast: life %d → %d, want -4", life, got)
	}
	if a := f188Intensity(g, first); a != 5 {
		t.Errorf("the first one in the graveyard is %d, want 5", a)
	}
}

// --- Chittering Skullspeaker ---------------------------------------------

func TestF188ChitteringSkullspeakerIntensifiesThenDrawsAndLoses(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	other := f188LibraryCard(me, "Chittering Skullspeaker", "Creature — Squirrel Warlock", f188Skull)
	hand, life := me.Hand.Size(), effectstest.LifeOf(g, me.ID)
	first := effectstest.CastHoldCreature(t, g, "Chittering Skullspeaker", "Creature — Squirrel Warlock", f188Skull, 1, 1)
	f188Settle(t, g, me.ID)
	if n := f188Intensity(g, first); n != 1 {
		t.Fatalf("intensity %d, want 1", n)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want one draw", hand, got)
	}
	if got := effectstest.LifeOf(g, me.ID); got != life-1 {
		t.Errorf("life %d → %d, want -1", life, got)
	}
	// The library copy was intensified too (and may have been drawn).
	if n := f188Intensity(g, other); n != 1 {
		t.Errorf("the other Skullspeaker is %d, want 1", n)
	}
	hand, life = me.Hand.Size(), effectstest.LifeOf(g, me.ID)
	second := effectstest.CastHoldCreature(t, g, "Chittering Skullspeaker", "Creature — Squirrel Warlock", f188Skull, 1, 1)
	f188Settle(t, g, me.ID)
	if n := f188Intensity(g, second); n != 1 {
		t.Fatalf("a new card starts at 0 and is intensified once: %d", n)
	}
	if n := f188Intensity(g, first); n != 2 {
		t.Errorf("the first one is %d, want 2", n)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want one card drawn", hand, got)
	}
	if got := effectstest.LifeOf(g, me.ID); got != life-1 {
		t.Errorf("life %d → %d, want -1 (its own intensity is 1)", life, got)
	}
}

// --- Minthara of the Absolute --------------------------------------------

func TestF188MintharaPumpsAndIntensifiesOnceEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	minthara := effectstest.B12Push(g, me.ID, "Minthara of the Absolute", "Legendary Creature — Elf Cleric", f188Minthara, 2, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	fodder2 := effectstest.B12Creature(g, me.ID, "Fodder Two", "Creature — Bear", 1, 1)
	if p := f188Layered(t, g, bear).CurrentPower(); p != 2 {
		t.Fatalf("bear power %d at intensity 0, want 2", p)
	}
	effectstest.P1Destroy(t, g, fodder)
	g.RunStateChecksForTest()
	f188Settle(t, g, me.ID)
	if n := f188Intensity(g, minthara); n != 1 {
		t.Fatalf("intensity %d after a permanent left, want 1", n)
	}
	if p := f188Layered(t, g, bear).CurrentPower(); p != 3 {
		t.Errorf("bear power %d, want 3", p)
	}
	if p := f188Layered(t, g, minthara).CurrentPower(); p != 3 {
		t.Errorf("Minthara power %d, want 3", p)
	}
	effectstest.P1Destroy(t, g, fodder2)
	g.RunStateChecksForTest()
	f188Settle(t, g, me.ID)
	if n := f188Intensity(g, minthara); n != 1 {
		t.Errorf("a second leave the same turn intensified it: %d", n)
	}
}

// --- Great Desert Hellion ------------------------------------------------

func TestF188GreatDesertHellionDiscardIntensifiesAndLeaveDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	spare := effectstest.B13HandCard(me, "Spare", "Sorcery", "")
	effectstest.B13HandCard(me, "Other", "Sorcery", "")
	hellion := effectstest.B12Push(g, me.ID, "Great Desert Hellion", "Creature — Hellion", f188Hellion, 5, 5)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, spare)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(hellion) {
		t.Fatal("the Hellion was sacrificed although a card was discarded")
	}
	if n := f188Intensity(g, hellion); n != 2 {
		t.Fatalf("intensity %d, want 2", n)
	}
	// It leaves: discard the hand (one card) and draw two.
	effectstest.P1Destroy(t, g, hellion)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerConfirmFor(t, g, me, true)
	f188Settle(t, g, me.ID)
	if got := me.Hand.Size(); got != 2 {
		t.Errorf("hand %d, want the two cards drawn", got)
	}
}

func TestF188GreatDesertHellionIsSacrificedWithoutADiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	hellion := effectstest.B12Push(g, me.ID, "Great Desert Hellion", "Creature — Hellion", f188Hellion, 5, 5)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(hellion) {
		t.Fatal("with an empty hand the Hellion was kept")
	}
	if n := f188Intensity(g, hellion); n != 1 {
		t.Errorf("intensity %d, want 1 (nothing discarded)", n)
	}
	// Declining the leave trigger keeps the hand.
	effectstest.AnswerConfirmFor(t, g, me, false)
	f188Settle(t, g, me.ID)
	if me.Hand.Size() != 0 {
		t.Errorf("declined, hand %d, want 0", me.Hand.Size())
	}
}

// --- Jarsyl, Dark Age Scion ----------------------------------------------

func TestF188JarsylCastsFromTheGraveyardAndIntensifies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	jarsyl := effectstest.B12Push(g, me.ID, "Jarsyl, Dark Age Scion", "Legendary Creature — Human Wizard", f188Jarsyl, 3, 3)
	one := effectstest.PushGraveyardPermanent(me, "One Drop", "Creature — Bear", "{G}")
	two := effectstest.PushGraveyardPermanent(me, "Two Drop", "Creature — Bear", "{1}{G}")
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	offer := effectstest.ResolutionCastFor(g, me.ID)
	if offer == nil {
		t.Fatalf("no free cast offered: %+v", g.PendingChoices)
	}
	if err := g.CastForResolutionChoice(me.ID, offer.ID, two, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: game.AltCostKeyGrantedCost, Strict: true}); err == nil {
		t.Fatal("a spell with mana value 2 was castable at intensity 1")
	}
	if err := g.CastForResolutionChoice(me.ID, offer.ID, one, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: game.AltCostKeyGrantedCost, Strict: true}); err != nil {
		t.Fatalf("cast the one-drop: %v", err)
	}
	f188Settle(t, g, me.ID)
	if !g.Battlefield.Contains(one) {
		t.Error("the cast creature did not resolve")
	}
	if n := f188Intensity(g, jarsyl); n != 2 {
		t.Errorf("intensity %d, want 2", n)
	}
}

func TestF188JarsylDeclinedDoesNotIntensify(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	jarsyl := effectstest.B12Push(g, me.ID, "Jarsyl, Dark Age Scion", "Legendary Creature — Human Wizard", f188Jarsyl, 3, 3)
	effectstest.PushGraveyardPermanent(me, "One Drop", "Creature — Bear", "{G}")
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclineResolutionCasts(t, g, me.ID)
	f188Settle(t, g, me.ID)
	if n := f188Intensity(g, jarsyl); n != 1 {
		t.Errorf("intensity %d after declining, want 1", n)
	}
}

// --- Piece It Together ---------------------------------------------------

func TestF188PieceItTogetherDrawsUntilFourThenTakesATurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	piece := f188HandCard(me, "Piece It Together", "Sorcery", f188Piece)
	hand := me.Hand.Size()
	f188Cast(t, g, piece)
	if got := me.Hand.Size(); got != hand {
		t.Errorf("hand %d → %d, want the card out and one drawn", hand, got)
	}
	if n := f188Intensity(g, piece); n != 2 {
		t.Fatalf("intensity %d, want 2", n)
	}
	turns := len(g.ExtraTurns)
	g.WithWriteLock(func() {
		c, err := me.Graveyard.Remove(piece)
		if err != nil {
			t.Fatal(err)
		}
		me.Hand.PushTop(c)
	})
	f188Intensify(g, piece, 2)
	hand = me.Hand.Size()
	f188Cast(t, g, piece)
	if got := len(g.ExtraTurns); got != turns+1 {
		t.Errorf("extra turns %d → %d, want one at intensity 4", turns, got)
	}
	if got := me.Hand.Size(); got != hand-1 {
		t.Errorf("hand %d → %d, want no draw", hand, got)
	}
	if n := f188Intensity(g, piece); n != 5 {
		t.Errorf("intensity %d, want 5", n)
	}
}

// --- Quickbeast Amulet ---------------------------------------------------

func TestF188QuickbeastAmuletGrowsByEnteringPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	amulet := effectstest.B12Push(g, me.ID, "Quickbeast Amulet", "Artifact — Equipment", f188Amulet, 0, 0)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == amulet {
				g.Battlefield.Cards[i].AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: bear}
			}
		}
	})
	effectstest.CastHoldCreature(t, g, "Big", "Creature — Giant", "", 3, 3)
	f188Settle(t, g, me.ID)
	if n := f188Intensity(g, amulet); n != 3 {
		t.Fatalf("intensity %d, want 3", n)
	}
	if c := f188Layered(t, g, bear); c.CurrentPower() != 5 || c.CurrentToughness() != 5 {
		t.Errorf("equipped bear %d/%d, want 5/5", c.CurrentPower(), c.CurrentToughness())
	}
	effectstest.CastHoldCreature(t, g, "Wall", "Creature — Wall", "", 0, 4)
	f188Settle(t, g, me.ID)
	if n := f188Intensity(g, amulet); n != 3 {
		t.Errorf("a 0-power creature intensified it to %d", n)
	}
}

// --- Drix Interlacer -----------------------------------------------------

func TestF188DrixInterlacerCountsArtifactsAndDrawsHalf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	drix := effectstest.B12Push(g, me.ID, "Drix Interlacer", "Artifact", f188Drix, 0, 0)
	for range 3 {
		effectstest.CastHoldCreature(t, g, "Trinket", "Artifact", "", 0, 0)
		f188Settle(t, g, me.ID)
	}
	effectstest.CastHoldCreature(t, g, "Bear", "Creature — Bear", "", 2, 2)
	f188Settle(t, g, me.ID)
	if n := f188Intensity(g, drix); n != 3 {
		t.Fatalf("intensity %d, want 3 (three artifacts, not the bear)", n)
	}
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, drix, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	f188Settle(t, g, me.ID)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want one card (half of 3)", hand, got)
	}
	if !me.Graveyard.Contains(drix) {
		t.Error("the Interlacer was not sacrificed")
	}
}

// --- Chorus cards --------------------------------------------------------

func TestF188ColossalChorusConjuresAndEveryChorusIntensifies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	chorus := f188HandCard(me, "Colossal Chorus", "Sorcery — Chorus", f188Colossal)
	hymn := f188LibraryCard(me, "Hymn to the Ages", "Instant — Chorus", f189Hymn)
	discharge := f188LibraryCard(me, "Static Discharge", "Sorcery", f188Discharge)
	f188Cast(t, g, chorus)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Conjured && c.Name == "Colossal Dreadmaw" && c.Owner == me.ID {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("%d Dreadmaws conjured, want 2", n)
	}
	if a, b, c := f188Intensity(g, chorus), f188Intensity(g, hymn), f188Intensity(g, discharge); a != 3 || b != 2 || c != 3 {
		t.Errorf("intensities chorus %d, hymn %d, non-Chorus %d; want 3, 2, 3", a, b, c)
	}
}

func TestF189HymnToTheAgesDrawsItsIntensity(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	hymn := f188HandCard(me, "Hymn to the Ages", "Instant — Chorus", f189Hymn)
	f188Intensify(g, hymn, 1)
	hand := me.Hand.Size()
	f188Cast(t, g, hymn)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want the card out and two drawn", hand, got)
	}
	if n := f188Intensity(g, hymn); n != 3 {
		t.Errorf("intensity %d, want 3", n)
	}
}

func TestF189LegionsChantReturnsWithinItsIntensity(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	chant := f188HandCard(me, "Legion's Chant", "Sorcery — Chorus", f189Legion)
	one := effectstest.PushGraveyardPermanent(me, "One", "Creature — Bear", "{W}")
	two := effectstest.PushGraveyardPermanent(me, "Two", "Creature — Bear", "{1}{W}")
	three := effectstest.PushGraveyardPermanent(me, "Three", "Creature — Bear", "{2}{W}")
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, chant, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChooseCards(g, me.ID)
	if pick == nil || !effectstest.SameIDs(pick.ChooseCards, []uuid.UUID{one, two, three}) {
		t.Fatalf("first pick %+v, want all three offered", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, two)
	pick = effectstest.LatestChooseCards(g, me.ID)
	if pick == nil || !effectstest.SameIDs(pick.ChooseCards, []uuid.UUID{one}) {
		t.Fatalf("second pick %+v, want only the one-drop (1 left)", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, one)
	f188Settle(t, g, me.ID)
	if !g.Battlefield.Contains(one) || !g.Battlefield.Contains(two) || g.Battlefield.Contains(three) {
		t.Errorf("battlefield one %v two %v three %v; want the one and the two only",
			g.Battlefield.Contains(one), g.Battlefield.Contains(two), g.Battlefield.Contains(three))
	}
	if n := f188Intensity(g, chant); n != 4 {
		t.Errorf("intensity %d, want 4", n)
	}
}

func TestF189MycelicBalladEdictsAndGains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ballad := f188HandCard(me, "Mycelic Ballad", "Sorcery — Chorus", f189Mycelic)
	var theirs []uuid.UUID
	for range 3 {
		theirs = append(theirs, effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2))
	}
	life := effectstest.LifeOf(g, me.ID)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, ballad, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SacrificeChoiceFor(g, opp.ID) == nil {
		t.Fatalf("no sacrifice prompt: %+v", g.PendingChoices)
	}
	effectstest.AnswerSacrifice(t, g, opp.ID, theirs[0], theirs[1])
	f188Settle(t, g, me.ID)
	alive := 0
	for _, id := range theirs {
		if g.Battlefield.Contains(id) {
			alive++
		}
	}
	if alive != 1 {
		t.Errorf("%d of their three creatures left, want 1 (two sacrificed)", alive)
	}
	if got := effectstest.LifeOf(g, me.ID); got != life+2 {
		t.Errorf("life %d → %d, want +2", life, got)
	}
	if n := f188Intensity(g, ballad); n != 3 {
		t.Errorf("intensity %d, want 3", n)
	}
}

func TestF189RibaldShantyDamagesACreatureOrPlaneswalkerOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	shanty := f188HandCard(me, "Ribald Shanty", "Instant — Chorus", f189Shanty)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, shanty, game.CastSpellParams{Targets: effectstest.PlayerRefs(opp.ID), Strict: true}); err == nil {
		t.Fatal("a player was a legal target")
	}
	f188Cast(t, g, shanty, game.TargetRef{Kind: game.TargetCard, ID: bear})
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(bear) {
		t.Error("the 2/2 survived 2 damage")
	}
	if n := f188Intensity(g, shanty); n != 3 {
		t.Errorf("intensity %d, want 3", n)
	}
}

// --- Bellowsbreath Ogre --------------------------------------------------

func TestF189BellowsbreathOgreDealsItsIntensityThenGrows(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Push(g, me.ID, "Bellowsbreath Ogre", "Artifact Creature — Ogre Shaman", f189Ogre, 3, 3)
	f188Intensify(g, ogre, 1)
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.DeclareAttack(t, g, opp.ID, ogre)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	f188Settle(t, g, me.ID)
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Errorf("life %d → %d, want -2", life, got)
	}
	if n := f188Intensity(g, ogre); n != 3 {
		t.Errorf("intensity %d, want 3", n)
	}
}

// --- Runaway Growth ------------------------------------------------------

func TestF189RunawayGrowthAddsItsIntensityThenGrows(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	forest := effectstest.B31Push(g, me.ID, "Forest", "Basic Land — Forest", "", "", 0, 0)
	aura := effectstest.PushAuraOnLand(t, g, me.ID, "Runaway Growth", f189Runaway, forest)
	effectstest.TapForMana(t, g, me.ID, forest)
	if got := effectstest.SortedPool(me); len(got) != 2 || got[0] != "G" || got[1] != "G" {
		t.Fatalf("pool %v, want {G}{G}", got)
	}
	if n := f188Intensity(g, aura); n != 2 {
		t.Fatalf("intensity %d, want 2", n)
	}
	effectstest.UntapForTest(g, forest)
	effectstest.TapForMana(t, g, me.ID, forest)
	if got := effectstest.SortedPool(me); len(got) != 5 {
		t.Errorf("second tap: pool %v, want five {G} (2 + 3)", got)
	}
}

// --- Arek, False Goldwarden ----------------------------------------------

func TestF189ArekGrowsAndDrainsItsIntensity(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	arek := effectstest.B12Push(g, me.ID, "Arek, False Goldwarden", "Legendary Creature — Human Cleric", f189Arek, 2, 2)
	other := f188LibraryCard(me, "Arek, False Goldwarden", "Legendary Creature — Human Cleric", f189Arek)
	for range 2 {
		effectstest.CastHoldCreature(t, g, "Bear", "Creature — Bear", "", 2, 2)
		f188Settle(t, g, me.ID)
	}
	if a, b := f188Intensity(g, arek), f188Intensity(g, other); a != 2 || b != 2 {
		t.Fatalf("intensities %d and %d, want 2 and 2", a, b)
	}
	theirs, mine := effectstest.LifeOf(g, opp.ID), effectstest.LifeOf(g, me.ID)
	effectstest.RavB2MustActivate(t, g, me.ID, arek, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID)}, "C", "C", "C", "W", "B")
	f188Settle(t, g, me.ID)
	if got := effectstest.LifeOf(g, opp.ID); got != theirs-2 {
		t.Errorf("their life %d → %d, want -2", theirs, got)
	}
	if got := effectstest.LifeOf(g, me.ID); got != mine+2 {
		t.Errorf("my life %d → %d, want +2", mine, got)
	}
}

// --- Teysa of the Ghost Council ------------------------------------------

func TestF189TeysaMakesASpiritPumpsSpiritsAndBlinks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	teysa := effectstest.CastHoldCreature(t, g, "Teysa of the Ghost Council", "Legendary Creature — Spirit Advisor", f189Teysa, 0, 5)
	f188Settle(t, g, me.ID)
	if n := f188Intensity(g, teysa); n != 1 {
		t.Fatalf("intensity %d, want 1", n)
	}
	var spirit uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Spirit" && c.Controller == me.ID {
			spirit = c.InstanceID
		}
	}
	if spirit == uuid.Nil {
		t.Fatal("no Spirit token")
	}
	if c := f188Layered(t, g, spirit); c.CurrentPower() != 2 || c.CurrentToughness() != 1 {
		t.Errorf("Spirit %d/%d, want 2/1", c.CurrentPower(), c.CurrentToughness())
	}
	if c := f188Layered(t, g, teysa); c.CurrentPower() != 1 {
		t.Errorf("Teysa power %d, want 1 (it is a Spirit)", c.CurrentPower())
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(teysa) {
		t.Fatal("Teysa was not exiled")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, me.Seat)
	f188Settle(t, g, me.ID)
	teysa = f188OnBattlefieldByOracle(g, f189Teysa)
	if teysa == uuid.Nil {
		t.Fatal("Teysa did not return")
	}
	if !effectstest.HasEffectiveKeyword(t, g, teysa, "haste") {
		t.Error("the returned Teysa has no haste")
	}
	// It entered again: a second Spirit, and intensity 2.
	if n := f188Intensity(g, teysa); n != 2 {
		t.Errorf("intensity %d after the return, want 2", n)
	}
}

// --- Sundering Sentinel --------------------------------------------------

func TestF189SunderingSentinelGrowsEachReturn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs, mine := effectstest.LifeOf(g, opp.ID), effectstest.LifeOf(g, me.ID)
	sentinel := effectstest.CastHoldCreature(t, g, "Sundering Sentinel", "Artifact Creature — Construct", f189Sentinel, 6, 7)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	f188Settle(t, g, me.ID)
	if got := effectstest.LifeOf(g, opp.ID); got != theirs-2 {
		t.Errorf("their life %d → %d, want -2", theirs, got)
	}
	if got := effectstest.LifeOf(g, me.ID); got != mine+2 {
		t.Errorf("my life %d → %d, want +2", mine, got)
	}
	if n := f188Intensity(g, sentinel); n != 3 {
		t.Fatalf("intensity %d, want 3", n)
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(sentinel) {
		t.Fatal("the Sentinel was not exiled at the end step")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, me.Seat)
	effectstest.PassPriorityAroundTable(t, g)
	sentinel = f188OnBattlefieldByOracle(g, f189Sentinel)
	if sentinel == uuid.Nil {
		t.Fatal("the Sentinel did not return")
	}
	theirs = effectstest.LifeOf(g, opp.ID)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	f188Settle(t, g, me.ID)
	if got := effectstest.LifeOf(g, opp.ID); got != theirs-3 {
		t.Errorf("after the return: their life %d → %d, want -3", theirs, got)
	}
	if !effectstest.HasEffectiveKeyword(t, g, sentinel, "haste") {
		t.Error("the returned Sentinel has no haste")
	}
}
