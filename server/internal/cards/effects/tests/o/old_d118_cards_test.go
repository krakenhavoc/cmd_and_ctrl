package testso

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_d118_cards_test.go — Champions and Betrayers of Kamigawa, gap batch d118
// (#5603). Each test plays the real catalog entry and asserts what its text says.

const (
	oldD118Sift      = "4f5978a6-40c2-49df-8277-48a6d4f6f23e"
	oldD118Zubera    = "8d5a8513-0728-46ff-be72-3aefa07c7658"
	oldD118Soilshape = "8c166a06-b056-4a05-ae23-715289e12e36"
	oldD118Bruiser   = "934d42b2-5dca-4a29-82d3-6778796178d9"
	oldD118Cloud     = "ec6a09d2-d90a-4c3b-940b-659e471baf88"
	oldD118Guard     = "a3caf864-a9d4-4854-9fc3-408354ed1fe6"
	oldD118Mage      = "03e1cdd5-b687-4dc0-967e-244b70f5ed15"
	oldD118Rain      = "63c5f42b-13d0-4391-b033-4ab2f4e3152b"
	oldD118Savant    = "33cbb650-a756-4e06-8b18-6cc97b2340b4"
	oldD118Seer      = "7b4ff283-ab2d-4eb2-8bd3-7398e4da0e95"
	oldD118Reach     = "c81ca8ff-92f3-481e-82f7-0673b6c74ea0"
	oldD118LavaSpike = "2837888c-bfa8-4955-9334-0605ad409f7e"
)

func TestOldD118EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD118Sift: "Sift Through Sands", oldD118Zubera: "Silent-Chant Zubera", oldD118Soilshape: "Soilshaper",
		oldD118Bruiser: "Sokenzan Bruiser", oldD118Cloud: "Soratami Cloudskater", oldD118Guard: "Soratami Mirror-Guard",
		oldD118Mage: "Soratami Mirror-Mage", oldD118Rain: "Soratami Rainshaper", oldD118Savant: "Soratami Savant",
		oldD118Seer: "Soratami Seer",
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

// oldD118Table is a game at the first main phase with `lands` Islands for the
// active player and a Soratami of the given kind, returning both.
func oldD118Table(t *testing.T, name, oracle string, lands int) (*game.Game, *game.Player, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	src := effectstest.PushCatalogPermanent(g, me.ID, name, "Creature — Moonfolk Wizard", oracle, false)
	var ids []uuid.UUID
	for i := 0; i < lands; i++ {
		ids = append(ids, effectstest.CcLand(g, me.ID, "Island", "Basic Land — Island"))
	}
	return g, me, opp, src, ids
}

func TestOldD118SokenzanBruiserHasMountainwalk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Sokenzan Bruiser", "Creature — Ogre Warrior", oldD118Bruiser, false)
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "mountainwalk") {
		t.Error("Sokenzan Bruiser lacks mountainwalk")
	}
}

func TestOldD118CloudskaterLoots(t *testing.T) {
	g, me, _, src, lands := oldD118Table(t, "Soratami Cloudskater", oldD118Cloud, 1)
	if !effectstest.HasKeywordOnBattlefield(t, g, src, "flying") {
		t.Error("no flying")
	}
	if err := effectstest.RavB2Activate(t, g, me.ID, src, 0, game.ActivateAbilityParams{}, "C", "C"); err == nil {
		t.Fatal("activated without returning a land")
	}
	hand := me.Hand.Size()
	effectstest.RavB2MustActivate(t, g, me.ID, src, 0, game.ActivateAbilityParams{ReturnIDs: lands}, "C", "C")
	effectstest.AnswerChooseCardsOrDiscard(t, g, me)
	// +1 for the returned land, +1 draw, -1 discard.
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want +1 (the land and a loot)", hand, got)
	}
}

func TestOldD118MirrorGuardMakesASmallCreatureUnblockable(t *testing.T) {
	g, me, opp, src, lands := oldD118Table(t, "Soratami Mirror-Guard", oldD118Guard, 1)
	small := effectstest.B12Creature(g, me.ID, "Small", "Creature — Bear", 2, 2)
	big := effectstest.B12Creature(g, me.ID, "Big", "Creature — Bear", 3, 3)
	if err := effectstest.RavB2Activate(t, g, me.ID, src, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(big), ReturnIDs: lands}, "C", "C"); err == nil {
		t.Fatal("targeted a creature with power 3")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, src, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(small), ReturnIDs: lands}, "C", "C")
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, small)
	if err := g.DeclareBlocker(blocker, small); err == nil {
		t.Error("the unblockable creature was blocked")
	}
}

func TestOldD118MirrorMageBouncesWithThreeLands(t *testing.T) {
	g, me, opp, src, lands := oldD118Table(t, "Soratami Mirror-Mage", oldD118Mage, 3)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	if err := effectstest.RavB2Activate(t, g, me.ID, src, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(victim), ReturnIDs: lands[:2]}, "C", "C", "C"); err == nil {
		t.Fatal("activated with only two lands returned")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, src, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(victim), ReturnIDs: lands}, "C", "C", "C")
	if g.Battlefield.Contains(victim) || !opp.Hand.Contains(victim) {
		t.Error("the target creature was not returned to its owner's hand")
	}
	for _, l := range lands {
		if !me.Hand.Contains(l) {
			t.Error("a land was not returned")
		}
	}
}

func TestOldD118RainshaperGivesShroud(t *testing.T) {
	g, me, opp, src, lands := oldD118Table(t, "Soratami Rainshaper", oldD118Rain, 1)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	if err := effectstest.RavB2Activate(t, g, me.ID, src, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(theirs), ReturnIDs: lands}, "C", "C", "C"); err == nil {
		t.Fatal("targeted an opponent's creature")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, src, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(mine), ReturnIDs: lands}, "C", "C", "C")
	if !effectstest.HasKeywordOnBattlefield(t, g, mine, "shroud") {
		t.Error("the creature did not gain shroud")
	}
	effectstest.DcCleanup(g)
	if effectstest.HasKeywordOnBattlefield(t, g, mine, "shroud") {
		t.Error("shroud outlived the turn")
	}
}

func TestOldD118SavantCountersUnlessThreeIsPaid(t *testing.T) {
	g, me, _, src, lands := oldD118Table(t, "Soratami Savant", oldD118Savant, 1)
	spike := effectstest.CastCatalogSpell(t, g, "Lava Spike", "Sorcery — Arcane", oldD118LavaSpike, []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[2].ID}})
	life := g.Seats[2].Life
	effectstest.RavB2MustActivate(t, g, me.ID, src, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(spike), ReturnIDs: lands}, "C", "C", "C")
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Seats[2].Life != life {
		t.Errorf("the countered spell still dealt damage (life %d → %d)", life, g.Seats[2].Life)
	}
}

func TestOldD118SeerWheelsYourHand(t *testing.T) {
	g, me, _, src, lands := oldD118Table(t, "Soratami Seer", oldD118Seer, 2)
	old := me.Hand.Size()
	var before []uuid.UUID
	for _, c := range me.Hand.Cards {
		before = append(before, c.InstanceID)
	}
	effectstest.RavB2MustActivate(t, g, me.ID, src, 0, game.ActivateAbilityParams{ReturnIDs: lands}, "C", "C", "C", "C")
	// The two returned lands join the hand first (the cost), then the whole
	// hand is discarded and that many cards drawn.
	if got := me.Hand.Size(); got != old+2 {
		t.Errorf("hand %d → %d, want %d (everything discarded, the same number drawn)", old, got, old+2)
	}
	for _, id := range before {
		if me.Hand.Contains(id) {
			t.Error("a card from the old hand is still in hand")
		}
	}
}

func TestOldD118SilentChantGainsPerZuberaThatDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	chant := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Silent-Chant Zubera", TypeLine: "Creature — Zubera Spirit", OracleID: oldD118Zubera,
		Power: 1, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	other := effectstest.B12Creature(g, me.ID, "Other Zubera", "Creature — Zubera Spirit", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	life := me.Life
	effectstest.KillCreature(t, g, me.ID, other)
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.KillCreature(t, g, me.ID, chant)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Life - life; got != 4 {
		t.Errorf("gained %d life, want 4 (two Zubera died this turn)", got)
	}
}

func TestOldD118SoilshaperAnimatesALandOnASpiritCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Soilshaper", "Creature — Spirit", oldD118Soilshape, false)
	land := effectstest.CcLand(g, me.ID, "Forest", "Basic Land — Forest")
	effectstest.CastCatalogSpell(t, g, "Plain Spirit", "Creature — Spirit", "", nil)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.PickCard(t, g, me.ID, land)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, land); p != 3 || tough != 3 {
		t.Errorf("the land is %d/%d, want a 3/3 creature", p, tough)
	}
	c, _ := effectstest.BattlefieldCard(g, land)
	if types := c.Effective().Types; !slices.Contains(types, "Land") || !slices.Contains(types, "Creature") {
		t.Error("the animated land is not still a land and a creature")
	}
	effectstest.DcCleanup(g)
	if p, _ := effectstest.EffectivePTOf(t, g, land); p == 3 {
		t.Error("the land stayed a creature past the turn")
	}
}

func TestOldD118SiftDrawsTwoDiscardsOneAndSearchesWithBothSpellsCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	unspeakable := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: unspeakable, Name: "The Unspeakable", TypeLine: "Legendary Creature — Spirit", Owner: me.ID, Controller: me.ID})
	// Without the two named spells: draw two, discard one, no search.
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Sift Through Sands", "Instant — Arcane", oldD118Sift, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCardsOrDiscard(t, g, me)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want +1 (two drawn, one discarded, the spell cast)", hand, got)
	}
	if g.Battlefield.Contains(unspeakable) {
		t.Error("The Unspeakable was found without the two named spells")
	}
}

func TestOldD118SiftFindsTheUnspeakableAfterBothNamedSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	unspeakable := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: unspeakable, Name: "The Unspeakable", TypeLine: "Legendary Creature — Spirit", Owner: me.ID, Controller: me.ID})
	effectstest.SeedLibraryTop(me, "Filler One", "Sorcery", "{1}")
	effectstest.SeedLibraryTop(me, "Filler Two", "Sorcery", "{1}")
	effectstest.SeedLibraryTop(me, "Filler Three", "Sorcery", "{1}")
	effectstest.CastCatalogSpell(t, g, "Peer Through Depths", "Instant — Arcane", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Reach Through Mists", "Instant — Arcane", oldD118Reach, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Sift Through Sands", "Instant — Arcane", oldD118Sift, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCardsOrDiscard(t, g, me)
	// The optional search prompt: take the card.
	effectstest.AnswerSearchByID(t, g, me.ID, unspeakable)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(unspeakable) {
		t.Errorf("The Unspeakable did not enter the battlefield; pending %d", len(g.PendingChoices))
	}
}
