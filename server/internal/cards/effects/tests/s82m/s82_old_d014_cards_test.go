package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 older sets, gap batch d014 (Odyssey, #5613).

const (
	oldD014EscapeArtist = "74f4d505-e114-47be-be27-a7949e8abdc7"
	oldD014Extract      = "36e937a9-e15e-4404-bcdd-c2b0943a34ad"
	oldD014FaceOfFear   = "605787fe-64e9-4de8-974a-473277b0ba2e"
	oldD014FilthyCur    = "4aa9764a-39ab-4d55-bc71-45f83035fb4c"
	oldD014FlameBurst   = "37e44e1c-481d-4f5d-b76b-036f40e9124e"
	oldD014FledglingImp = "e7eaffd5-bdaf-4f72-9c88-8196b3411894"
	oldD014GorillaTitan = "9ce80c55-a995-4226-8506-901f6cf06efc"
	oldD014Gravestorm   = "c815d510-73c9-4a8b-9947-f478a2f5297d"
	oldD014Healer       = "b92f6adb-64c6-4692-af9d-af4241203722"
	oldD014Hint         = "4db59824-6bcb-4707-977b-0ff699d8662b"
)

func TestOldD014CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD014EscapeArtist: "Escape Artist", oldD014Extract: "Extract", oldD014FaceOfFear: "Face of Fear",
		oldD014FilthyCur: "Filthy Cur", oldD014FlameBurst: "Flame Burst", oldD014FledglingImp: "Fledgling Imp",
		oldD014GorillaTitan: "Gorilla Titan", oldD014Gravestorm: "Gravestorm", oldD014Healer: "Hallowed Healer",
		oldD014Hint: "Hint of Insanity",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func oldD014Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	return g, me, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// oldD014Mill puts n cards into the player's graveyard through real moves, so the layers are told.
func oldD014Mill(t *testing.T, g *game.Game, p *game.Player, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		id := effectstest.PushLibraryCardForTest(p, game.Card{Name: "Filler", TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: p.ID}, id); err != nil {
			t.Fatalf("MoveCardByID: %v", err)
		}
	}
}

func oldD014Give(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(colors...)...) })
}

// --- Escape Artist ----------------------------------------------------------

func TestOldD014EscapeArtistCantBeBlockedAndBouncesItselfForADiscard(t *testing.T) {
	g, me, _ := oldD014Table(t)
	artist := effectstest.PushCatalogPermanent(g, me.ID, "Escape Artist", "Creature — Human Wizard", oldD014EscapeArtist, false)
	if effectstest.AuraRestrictions(t, g, artist)&game.CantBeBlocked == 0 {
		t.Error("the Escape Artist can be blocked")
	}
	oldD014Give(g, me, "U")
	if err := g.ActivateCatalogAbility(me.ID, artist, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated without a card to discard")
	}
	pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
	if err := g.ActivateCatalogAbility(me.ID, artist, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{pitch}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOfCard(g, artist); got != game.ZoneHand {
		t.Errorf("the Escape Artist is in %q, want the hand", got)
	}
	if got := effectstest.ZoneOfCard(g, pitch); got != game.ZoneGraveyard {
		t.Errorf("the discarded card is in %q, want the graveyard", got)
	}
}

// --- Extract ----------------------------------------------------------------

func TestOldD014ExtractExilesACardOfTheTargetsLibrary(t *testing.T) {
	g, me, opp := oldD014Table(t)
	want := effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Prize", TypeLine: "Creature — Bear", Owner: opp.ID, Controller: opp.ID})
	effectstest.PushLibraryCardForTest(opp, game.Card{Name: "Other", TypeLine: "Sorcery", Owner: opp.ID, Controller: opp.ID})
	effectstest.CastCatalogSpell(t, g, "Extract", "Sorcery", oldD014Extract, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatalf("the caster got no search prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveSearchLibrary(c.ID, me.ID, []uuid.UUID{want}); err != nil {
		t.Fatalf("ResolveSearchLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOfCard(g, want); got != game.ZoneExile {
		t.Errorf("the found card is in %q, want exile", got)
	}
}

// --- Face of Fear and Fledgling Imp -----------------------------------------

func TestOldD014DiscardForAKeywordRows(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle, kw string
		mana                       []string
	}{
		{"Face of Fear", "Creature — Horror", oldD014FaceOfFear, "fear", []string{"B", "B", "B"}},
		{"Fledgling Imp", "Creature — Imp", oldD014FledglingImp, "flying", []string{"B"}},
	} {
		g, me, _ := oldD014Table(t)
		id := effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, tc.oracle, false)
		if effectstest.HasEffectiveKeyword(t, g, id, tc.kw) {
			t.Fatalf("%s has %s before the ability", tc.name, tc.kw)
		}
		oldD014Give(g, me, tc.mana...)
		pitch := effectstest.HandSpell(me, "Pitch", "Sorcery", "")
		if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{pitch}}); err != nil {
			t.Fatalf("%s: activate: %v", tc.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.HasEffectiveKeyword(t, g, id, tc.kw) {
			t.Errorf("%s did not gain %s", tc.name, tc.kw)
		}
	}
}

// --- Filthy Cur -------------------------------------------------------------

func TestOldD014FilthyCurMakesItsControllerLoseLifeEqualToTheDamage(t *testing.T) {
	g, me, opp := oldD014Table(t)
	cur := effectstest.PushCatalogPermanent(g, me.ID, "Filthy Cur", "Creature — Dog", oldD014FilthyCur, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, cur)
		c.Power, c.Toughness = 2, 9
	})
	source := effectstest.B12Creature(g, opp.ID, "Pinger", "Creature — Bear", 1, 1)
	life, oppLife := me.Life, opp.Life
	effectstest.Pr6Damage(t, g, source, cur, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-3 || opp.Life != oppLife {
		t.Errorf("life %d / %d, want %d / %d", me.Life, opp.Life, life-3, oppLife)
	}
}

// --- Flame Burst ------------------------------------------------------------

func TestOldD014FlameBurstCountsTheCopiesInAllGraveyards(t *testing.T) {
	for _, copies := range []int{0, 1, 3} {
		g, me, opp := oldD014Table(t)
		for i := 0; i < copies; i++ {
			owner := me
			if i%2 == 1 {
				owner = opp
			}
			effectstest.PushCatalogGraveyardCard(owner, "Flame Burst", "Instant", oldD014FlameBurst, 0, 0)
		}
		effectstest.PushCatalogGraveyardCard(me, "Other", "Instant", "", 0, 0)
		life := opp.Life
		effectstest.CastCatalogSpell(t, g, "Flame Burst", "Instant", oldD014FlameBurst, effectstest.PlayerRefs(opp.ID))
		effectstest.PassPriorityAroundTable(t, g)
		if want := life - (2 + copies); opp.Life != want {
			t.Errorf("%d copies in graveyards: life %d, want %d", copies, opp.Life, want)
		}
	}
}

// --- Gorilla Titan ----------------------------------------------------------

func TestOldD014GorillaTitanGrowsWhileYourGraveyardIsEmpty(t *testing.T) {
	g, me, _ := oldD014Table(t)
	titan := effectstest.PushCatalogPermanent(g, me.ID, "Gorilla Titan", "Creature — Ape", oldD014GorillaTitan, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, titan)
		c.Power, c.Toughness = 4, 4
	})
	if p, tough := effectstest.PtOf(t, g, titan); p != 8 || tough != 8 {
		t.Fatalf("with an empty graveyard the Titan is %d/%d, want 8/8", p, tough)
	}
	oldD014Mill(t, g, me, 1)
	if p, tough := effectstest.PtOf(t, g, titan); p != 4 || tough != 4 {
		t.Errorf("with a card in the graveyard the Titan is %d/%d, want 4/4", p, tough)
	}
}

// --- Gravestorm -------------------------------------------------------------

func TestOldD014GravestormLetsTheOpponentExileOrYouMayDraw(t *testing.T) {
	for _, exile := range []bool{true, false} {
		g, me, opp := oldD014Table(t)
		effectstest.PushCatalogPermanent(g, me.ID, "Gravestorm", "Enchantment", oldD014Gravestorm, false)
		fodder := effectstest.PushCatalogGraveyardCard(opp, "Fodder", "Sorcery", "", 0, 0)
		effectstest.AuraSeedLibrary(me, 20)
		seat := g.Turn.ActiveSeat
		effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
		effectstest.PassPriorityAroundTable(t, g)
		hand := me.Hand.Size()
		if exile {
			effectstest.AnswerChooseCards(t, g, opp.ID, fodder)
		} else {
			effectstest.AnswerChooseCards(t, g, opp.ID)
			effectstest.AnswerConfirmFor(t, g, me, true)
		}
		effectstest.PassPriorityAroundTable(t, g)
		inExile := effectstest.ZoneOfCard(g, fodder) == game.ZoneExile
		if inExile != exile {
			t.Errorf("exile=%v: the graveyard card is in %q", exile, effectstest.ZoneOfCard(g, fodder))
		}
		drew := me.Hand.Size() - hand
		if wantDraw := !exile; (drew == 1) != wantDraw {
			t.Errorf("exile=%v: the controller drew %d", exile, drew)
		}
	}
}

func TestOldD014GravestormAsksToDrawWhenTheOpponentHasNothingToExile(t *testing.T) {
	g, me, opp := oldD014Table(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Gravestorm", "Enchantment", oldD014Gravestorm, false)
	effectstest.AuraSeedLibrary(me, 20)
	effectstest.AdvanceToUpkeepOfSeat(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	hand := me.Hand.Size()
	effectstest.AnswerConfirmFor(t, g, me, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
}

// --- Hallowed Healer --------------------------------------------------------

func TestOldD014HallowedHealerPreventsTwoAndFourAtThreshold(t *testing.T) {
	g, me, _ := oldD014Table(t)
	healer := effectstest.PushCatalogPermanent(g, me.ID, "Hallowed Healer", "Creature — Human Cleric", oldD014Healer, false)
	if err := g.ActivateCatalogAbility(me.ID, healer, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID)}); err == nil {
		t.Fatal("the threshold ability activated below seven cards")
	}
	if err := g.ActivateCatalogAbility(me.ID, healer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(uuid.New(), me.ID, 9) })
	if got := me.Life; got != life-7 {
		t.Errorf("life %d after 9 damage with a shield of 2, want %d", got, life-7)
	}
	// At threshold the second row prevents four.
	g2, me2, _ := oldD014Table(t)
	healer2 := effectstest.PushCatalogPermanent(g2, me2.ID, "Hallowed Healer", "Creature — Human Cleric", oldD014Healer, false)
	oldD014Mill(t, g2, me2, 7)
	if err := g2.ActivateCatalogAbility(me2.ID, healer2, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(me2.ID)}); err != nil {
		t.Fatalf("threshold activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	life2 := me2.Life
	g2.WithWriteLock(func() { _ = g2.DealDamageToPlayerForEffect(uuid.New(), me2.ID, 9) })
	if got := me2.Life; got != life2-5 {
		t.Errorf("life %d after 9 damage with a shield of 4, want %d", got, life2-5)
	}
}

// --- Hint of Insanity -------------------------------------------------------

func TestOldD014HintOfInsanityDiscardsEveryNonlandCardSharingANameInHand(t *testing.T) {
	g, _, opp := oldD014Table(t)
	hand := func(name, typeLine string) uuid.UUID {
		return effectstest.HandSpell(opp, name, typeLine, "")
	}
	bolt1, bolt2 := hand("Bolt", "Instant"), hand("Bolt", "Instant")
	bear1, bear2, bear3 := hand("Bear", "Creature — Bear"), hand("Bear", "Creature — Bear"), hand("Bear", "Creature — Bear")
	forest1, forest2 := hand("Forest", "Basic Land — Forest"), hand("Forest", "Basic Land — Forest")
	single := hand("Single", "Sorcery")
	effectstest.CastCatalogSpell(t, g, "Hint of Insanity", "Sorcery", oldD014Hint, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{bolt1, bolt2, bear1, bear2, bear3} {
		if got := effectstest.ZoneOfCard(g, id); got != game.ZoneGraveyard {
			t.Errorf("a duplicated nonland card is in %q, want the graveyard", got)
		}
	}
	for _, id := range []uuid.UUID{forest1, forest2, single} {
		if got := effectstest.ZoneOfCard(g, id); got != game.ZoneHand {
			t.Errorf("a land or single card is in %q, want the hand", got)
		}
	}
}
