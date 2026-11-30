package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b865_cards_test.go — Legends, batch 865 (S82 older sets, #5639):
// activated abilities. Every test plays the real catalog entry through the
// engine.

const (
	oldB865GiantSlug   = "1ce7f356-1f9b-44dc-9b05-f7b1ecc5d755"
	oldB865PixieQueen  = "38a7d4ef-d296-4896-9b6b-2fd3ad518243"
	oldB865Brownie     = "507ce455-bd02-49f9-bf64-4b2d21ffe0ea"
	oldB865WalkingDead = "5791456c-7b3c-4e93-a6d1-94ab01858816"
	oldB865Tomb        = "61473d8e-45f1-4753-918d-04918a466031"
	oldB865Ragnar      = "6d474413-e72f-414e-872f-aa00d38b7da4"
	oldB865Vault       = "77d3cc31-837a-408a-b7f8-5aa9de78e1b7"
	oldB865Nebu        = "7c48448e-4e13-4cda-999e-e06ae0f7dcea"
	oldB865NorthStar   = "9109437a-da80-463f-a92a-77d693d05d91"
	oldB865Boris       = "913aed6d-60c3-4d08-baf8-359e2c41a797"
	oldB865Dragonfly   = "b067aa04-5977-4371-85d1-78d2884df03f"
)

func TestOldB865EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{
		oldB865GiantSlug, oldB865PixieQueen, oldB865Brownie, oldB865WalkingDead, oldB865Tomb, oldB865Ragnar,
		oldB865Vault, oldB865Nebu, oldB865NorthStar, oldB865Boris, oldB865Dragonfly,
	} {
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

func oldB865Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.AdvanceToMain(t, g)
	return g, me, opp
}

func oldB865Activate(g *game.Game, me *game.Player, id uuid.UUID, idx int, params game.ActivateAbilityParams) error {
	params.Strict = true
	return g.ActivateCatalogAbility(me.ID, id, idx, params)
}

func oldB865Target(ids ...uuid.UUID) game.ActivateAbilityParams {
	var p game.ActivateAbilityParams
	for _, id := range ids {
		p.Targets = append(p.Targets, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	return p
}

func oldB865OnBattlefield(g *game.Game, id uuid.UUID) bool {
	var ok bool
	g.ReadSnapshot(func() { ok = g.Battlefield.Contains(id) })
	return ok
}

func TestOldB865WalkingDeadRegeneratesForB(t *testing.T) {
	g, me, opp := oldB865Table(t)
	dead := effectstest.B12Push(g, me.ID, "Walking Dead", "Creature — Zombie", oldB865WalkingDead, 1, 1)
	foe := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := oldB865Activate(g, me, dead, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated without {B}")
	}
	effectstest.FloatForTest(g, me, "B")
	if err := oldB865Activate(g, me, dead, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DamageAndSettle(t, g, foe, dead, 3)
	if !oldB865OnBattlefield(g, dead) {
		t.Fatal("the Walking Dead died despite its regeneration shield")
	}
	if !effectstest.B13Tapped(t, g, dead) {
		t.Error("a regenerated creature is tapped (CR 701.19a)")
	}
	// The shield is spent: the same damage kills it now.
	effectstest.DamageAndSettle(t, g, foe, dead, 3)
	if oldB865OnBattlefield(g, dead) {
		t.Error("the shield was not used up")
	}
}

func TestOldB865RagnarRegeneratesATargetCreature(t *testing.T) {
	g, me, opp := oldB865Table(t)
	ragnar := effectstest.B12Push(g, me.ID, "Ragnar", "Legendary Creature — Human Cleric", oldB865Ragnar, 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	foe := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.FloatForTest(g, me, "GW")
	if err := oldB865Activate(g, me, ragnar, 0, oldB865Target(bear)); err == nil {
		t.Fatal("activated without {U}")
	}
	effectstest.FloatForTest(g, me, "U")
	if err := oldB865Activate(g, me, ragnar, 0, oldB865Target(bear)); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if !effectstest.B13Tapped(t, g, ragnar) {
		t.Error("Ragnar did not tap to pay")
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DamageAndSettle(t, g, foe, bear, 3)
	if !oldB865OnBattlefield(g, bear) {
		t.Error("the targeted Bear did not regenerate")
	}
}

func TestOldB865PixieQueenGivesAnyCreatureFlying(t *testing.T) {
	g, me, opp := oldB865Table(t)
	queen := effectstest.B12Push(g, me.ID, "Pixie Queen", "Creature — Faerie", oldB865PixieQueen, 1, 1)
	foe := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if !effectstest.HasEffectiveKeyword(t, g, queen, "flying") {
		t.Error("the Pixie Queen lacks flying")
	}
	effectstest.FloatForTest(g, me, "GG")
	if err := oldB865Activate(g, me, queen, 0, oldB865Target(foe)); err == nil {
		t.Fatal("activated with two {G}")
	}
	effectstest.FloatForTest(g, me, "G")
	if err := oldB865Activate(g, me, queen, 0, oldB865Target(foe)); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, foe, "flying") {
		t.Error("the target did not gain flying")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if effectstest.HasEffectiveKeyword(t, g, foe, "flying") {
		t.Error("flying lasted past the end of turn")
	}
}

func TestOldB865EmeraldDragonflyGainsFirstStrike(t *testing.T) {
	g, me, _ := oldB865Table(t)
	fly := effectstest.B12Push(g, me.ID, "Emerald Dragonfly", "Creature — Insect", oldB865Dragonfly, 1, 1)
	if !effectstest.HasEffectiveKeyword(t, g, fly, "flying") || effectstest.HasEffectiveKeyword(t, g, fly, "first strike") {
		t.Fatal("the Dragonfly should fly and not yet have first strike")
	}
	effectstest.FloatForTest(g, me, "G")
	if err := oldB865Activate(g, me, fly, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with one {G}")
	}
	effectstest.FloatForTest(g, me, "G")
	if err := oldB865Activate(g, me, fly, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, fly, "first strike") {
		t.Error("no first strike after the ability resolved")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if effectstest.HasEffectiveKeyword(t, g, fly, "first strike") {
		t.Error("first strike lasted past the end of turn")
	}
}

func TestOldB865ShelkinBrownieStripsBandsWithOtherOnly(t *testing.T) {
	g, me, opp := oldB865Table(t)
	brownie := effectstest.B12Push(g, me.ID, "Shelkin Brownie", "Creature — Ouphe", oldB865Brownie, 1, 1)
	foe := effectstest.B12Creature(g, opp.ID, "Banding Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == foe {
				g.Battlefield.Cards[i].Keywords = append(g.Battlefield.Cards[i].Keywords, "banding", game.BandsWithOtherLegendary, "flying")
			}
		}
	})
	if !effectstest.ContainsString(effectstest.EffectiveAbilities(t, g, foe), game.BandsWithOtherLegendary) {
		t.Fatal("the fixture creature lacks its bands-with-other ability")
	}
	if err := oldB865Activate(g, me, brownie, 0, oldB865Target(foe)); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	got := effectstest.EffectiveAbilities(t, g, foe)
	if effectstest.ContainsString(got, game.BandsWithOtherLegendary) {
		t.Error("the target kept its bands-with-other ability")
	}
	if !effectstest.ContainsString(got, "banding") || !effectstest.ContainsString(got, "flying") {
		t.Errorf("abilities %v: plain banding and flying must stay", got)
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if !effectstest.ContainsString(effectstest.EffectiveAbilities(t, g, foe), game.BandsWithOtherLegendary) {
		t.Error("the ability did not come back at end of turn")
	}
}

func TestOldB865AlchorsTombRecolorsOnePermanentIndefinitely(t *testing.T) {
	g, me, opp := oldB865Table(t)
	tomb := effectstest.PushCatalogPermanent(g, me.ID, "Alchor's Tomb", "Artifact", oldB865Tomb, false)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.FillPool(me, 2)
	if err := oldB865Activate(g, me, tomb, 0, oldB865Target(theirs)); err == nil {
		t.Fatal("targeted a permanent an opponent controls")
	}
	if err := oldB865Activate(g, me, tomb, 0, oldB865Target(mine)); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "R")
	if got := effectstest.EffectiveColors(t, g, mine); len(got) != 1 || got[0] != "R" {
		t.Fatalf("colors %v, want exactly red", got)
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if got := effectstest.EffectiveColors(t, g, mine); len(got) != 1 || got[0] != "R" {
		t.Errorf("colors %v after the turn ended, want red to last indefinitely", got)
	}
}

func TestOldB865GiantSlugGainsChosenLandwalkAtYourNextUpkeep(t *testing.T) {
	g, me, _ := oldB865Table(t)
	slug := effectstest.B12Push(g, me.ID, "Giant Slug", "Creature — Slug", oldB865GiantSlug, 1, 1)
	effectstest.FillPool(me, 4)
	if err := oldB865Activate(g, me, slug, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated for {4}")
	}
	effectstest.FillPool(me, 1)
	if err := oldB865Activate(g, me, slug, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasEffectiveKeyword(t, g, slug, "swampwalk") {
		t.Fatal("the Slug has landwalk before the upkeep")
	}
	effectstest.B12ToMyNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B35AnswerOption(t, g, me.ID, "Swamp")
	if !effectstest.HasEffectiveKeyword(t, g, slug, "swampwalk") {
		t.Fatal("the Slug did not gain swampwalk")
	}
	if effectstest.HasEffectiveKeyword(t, g, slug, "islandwalk") {
		t.Error("the Slug gained a landwalk that was not chosen")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	if effectstest.HasEffectiveKeyword(t, g, slug, "swampwalk") {
		t.Error("landwalk lasted past the end of that turn")
	}
}

func TestOldB865GiantSlugThatLeftGainsNothing(t *testing.T) {
	g, me, _ := oldB865Table(t)
	slug := effectstest.B12Push(g, me.ID, "Giant Slug", "Creature — Slug", oldB865GiantSlug, 1, 1)
	effectstest.FillPool(me, 5)
	if err := oldB865Activate(g, me, slug, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DamageAndSettle(t, g, slug, slug, 5)
	effectstest.B12ToMyNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Error("a land type was asked for although the Slug is gone")
	}
}

func TestOldB865KnowledgeVaultExilesThenSacrificesForTheCards(t *testing.T) {
	g, me, _ := oldB865Table(t)
	vault := effectstest.PushCatalogPermanent(g, me.ID, "Knowledge Vault", "Artifact", oldB865Vault, false)
	top := me.Library.Cards[me.Library.Size()-1].InstanceID
	effectstest.FillPool(me, 2)
	if err := oldB865Activate(g, me, vault, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("exile activation: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(top) {
		t.Fatal("the top card was not exiled")
	}
	effectstest.UntapForTest(g, vault)
	second := me.Library.Cards[me.Library.Size()-1].InstanceID
	effectstest.FillPool(me, 2)
	if err := oldB865Activate(g, me, vault, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("second exile activation: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	hand := append([]uuid.UUID(nil), handIDs(me)...)
	if len(hand) == 0 {
		t.Fatal("the fixture hand is empty")
	}
	if err := oldB865Activate(g, me, vault, 1, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("sacrifice activation: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if oldB865OnBattlefield(g, vault) {
		t.Error("the Vault was not sacrificed")
	}
	for _, id := range hand {
		if me.Hand.Contains(id) || !me.Graveyard.Contains(id) {
			t.Errorf("old hand card %s was not discarded", id)
		}
	}
	if !me.Hand.Contains(top) || !me.Hand.Contains(second) || g.Exile.Contains(top) || g.Exile.Contains(second) {
		t.Error("the exiled cards did not go to their owner's hand")
	}
	if me.Graveyard.Contains(top) || me.Graveyard.Contains(second) {
		t.Error("the leaves-the-battlefield trigger sent the returned cards to the graveyard")
	}
}

func TestOldB865KnowledgeVaultLeavingPutsTheCardsInTheGraveyard(t *testing.T) {
	g, me, _ := oldB865Table(t)
	vault := effectstest.PushCatalogPermanent(g, me.ID, "Knowledge Vault", "Artifact", oldB865Vault, false)
	top := me.Library.Cards[me.Library.Size()-1].InstanceID
	effectstest.FillPool(me, 2)
	if err := oldB865Activate(g, me, vault, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(top) {
		t.Fatal("the top card was not exiled")
	}
	handBefore := me.Hand.Size()
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(vault); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(top) || g.Exile.Contains(top) {
		t.Error("the exiled card did not go to its owner's graveyard")
	}
	if me.Hand.Size() != handBefore {
		t.Error("the hand changed although the Vault was destroyed")
	}
}

func TestOldB865NebuchadnezzarDiscardsRevealedCardsWithTheName(t *testing.T) {
	g, me, opp := oldB865Table(t)
	nebu := effectstest.B12Push(g, me.ID, "Nebuchadnezzar", "Legendary Creature — Human Wizard", oldB865Nebu, 3, 3)
	opp.Hand.Cards = nil
	keep := effectstest.PushCatalogHandCard(opp, "Other Card", "Sorcery", "")
	gone1 := effectstest.PushCatalogHandCard(opp, "Named Card", "Sorcery", "")
	gone2 := effectstest.PushCatalogHandCard(opp, "Named Card", "Sorcery", "")
	unrevealed := effectstest.PushCatalogHandCard(opp, "Named Card", "Sorcery", "")
	effectstest.FillPool(me, 3)
	p := game.ActivateAbilityParams{Strict: true, XValue: 3, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}
	if err := g.ActivateCatalogAbility(me.ID, nebu, 0, p); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Named Card")
	effectstest.PassPriorityAroundTable(t, g)
	discarded := 0
	for _, id := range []uuid.UUID{gone1, gone2, unrevealed} {
		if opp.Graveyard.Contains(id) {
			discarded++
		}
	}
	// X = 3 of the four cards are revealed: the unrevealed one is whichever the
	// random pick left out, so either two or three named cards go.
	if !opp.Hand.Contains(keep) && !opp.Graveyard.Contains(keep) {
		t.Fatal("the card vanished")
	}
	if opp.Graveyard.Contains(keep) && discarded < 2 {
		t.Error("a differently named card was discarded")
	}
	if discarded < 2 || discarded > 3 {
		t.Errorf("%d named cards discarded, want 2 or 3 of the three revealed", discarded)
	}
}

func TestOldB865NebuchadnezzarWithXCoveringTheHandDiscardsEveryNamedCard(t *testing.T) {
	g, me, opp := oldB865Table(t)
	nebu := effectstest.B12Push(g, me.ID, "Nebuchadnezzar", "Legendary Creature — Human Wizard", oldB865Nebu, 3, 3)
	opp.Hand.Cards = nil
	keep := effectstest.PushCatalogHandCard(opp, "Other Card", "Sorcery", "")
	gone := effectstest.PushCatalogHandCard(opp, "Named Card", "Sorcery", "")
	effectstest.FillPool(me, 5)
	p := game.ActivateAbilityParams{Strict: true, XValue: 5, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}
	if err := g.ActivateCatalogAbility(me.ID, nebu, 0, p); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.ActNameFor(t, g, me.ID, "Named Card")
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(gone) {
		t.Error("the named card was not discarded")
	}
	if !opp.Hand.Contains(keep) {
		t.Error("a card with another name was discarded")
	}
}

func TestOldB865NebuchadnezzarIsMyTurnOnly(t *testing.T) {
	g, me, opp := oldB865Table(t)
	nebu := effectstest.B12Push(g, me.ID, "Nebuchadnezzar", "Legendary Creature — Human Wizard", oldB865Nebu, 3, 3)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.FillPool(me, 1)
	p := game.ActivateAbilityParams{Strict: true, XValue: 1, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}
	if err := g.ActivateCatalogAbility(me.ID, nebu, 0, p); err == nil {
		t.Error("activated during another player's turn")
	}
}

func TestOldB865NorthStarLetsOneSpellBePaidWithAnyMana(t *testing.T) {
	g, me, _ := oldB865Table(t)
	star := effectstest.PushCatalogPermanent(g, me.ID, "North Star", "Artifact", oldB865NorthStar, false)
	effectstest.FillPool(me, 3)
	if err := oldB865Activate(g, me, star, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated for {3}")
	}
	effectstest.FillPool(me, 1)
	if err := oldB865Activate(g, me, star, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	first := effectstest.PushCatalogHandCard(me, "First", "Instant", "")
	second := effectstest.PushCatalogHandCard(me, "Second", "Instant", "")
	for i := range me.Hand.Cards {
		if me.Hand.Cards[i].InstanceID == first || me.Hand.Cards[i].InstanceID == second {
			me.Hand.Cards[i].ManaCost = "{U}"
		}
	}
	effectstest.FillPoolColored(me, "R", 2)
	if err := g.CastSpell(me.ID, first, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("{U} off red mana under North Star: %v", err)
	}
	if err := g.CastSpell(me.ID, second, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("North Star paid for a second spell")
	}
}

func TestOldB865BorisDevilboonMakesAMinorDemon(t *testing.T) {
	g, me, _ := oldB865Table(t)
	boris := effectstest.B12Push(g, me.ID, "Boris Devilboon", "Legendary Creature — Zombie Wizard", oldB865Boris, 2, 2)
	effectstest.FloatForTest(g, me, "BR")
	effectstest.FillPool(me, 1)
	if err := oldB865Activate(g, me, boris, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated for three mana")
	}
	effectstest.FillPool(me, 1)
	if err := oldB865Activate(g, me, boris, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var found bool
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Minor Demon" && c.Controller == me.ID {
				found = c.Power == 1 && c.Toughness == 1 && c.HasSubtype("Demon") && len(c.Colors) == 2
			}
		}
	})
	if !found {
		t.Error("no 1/1 black and red Demon named Minor Demon on the battlefield")
	}
}
