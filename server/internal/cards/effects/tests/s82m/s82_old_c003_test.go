package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	oldC003Metamorphose = "77d6c141-5670-4120-9346-dc2fdcb66e50"
	oldC003MinaDenn     = "e091718c-0c26-46d9-b694-f95effbac3e5"
	oldC003Moments      = "b6d22228-a45e-4296-9ae2-1649e04b1c53"
	oldC003Mudhole      = "ce5ca56a-fce8-4e19-807f-7b8638fe4bcf"
	oldC003Opaline      = "a871b03e-0218-4c15-8ad8-c8284b5be45f"
	oldC003Patron       = "2d70b4fe-7aaf-4ffd-920c-023b44707e1f"
	oldC003Phage        = "09d01406-b529-4c3b-900e-d8c889a4c400"
	oldC003Predict      = "72a7faa0-cb0c-4841-84f3-e340b19fe045"
	oldC003Price        = "35064a72-c052-496f-8f1a-6dbc5e617d3f"
	oldC003Pulmonic     = "f578465d-f3a5-48da-bcab-cffbbdd88be8"
)

func TestOldC003CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC003Metamorphose: "Metamorphose", oldC003MinaDenn: "Mina and Denn, Wildborn", oldC003Moments: "Moment's Peace",
		oldC003Mudhole: "Mudhole", oldC003Opaline: "Opaline Sliver", oldC003Patron: "Patron Wizard",
		oldC003Phage: "Phage the Untouchable", oldC003Predict: "Predict", oldC003Price: "Price of Glory",
		oldC003Pulmonic: "Pulmonic Sliver",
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

func TestOldC003MetamorphoseTucksAndLetsTheOpponentPutAPermanentCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Their Ogre", "Creature — Ogre", 4, 4)
	creature := effectstest.PushCatalogHandCard(opp, "Their Bear", "Creature — Bear", "")
	instant := effectstest.PushCatalogHandCard(opp, "Their Instant", "Instant", "")
	effectstest.CastCatalogSpell(t, g, "Metamorphose", "Instant", oldC003Metamorphose, effectstest.CardRefs(victim))
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(victim); z == nil || z.Kind != game.ZoneLibrary {
		t.Fatalf("the target is in %v, want its owner's library", z)
	}
	if top, err := opp.Library.Top(); err != nil || top.InstanceID != victim {
		t.Error("the target is not on top of its owner's library")
	}
	effectstest.AnswerChooseCards(t, g, opp.ID, creature)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(creature) {
		t.Error("the creature card the opponent chose did not enter")
	}
	if !opp.Hand.Contains(instant) {
		t.Error("the instant left the opponent's hand")
	}
}

func TestOldC003MinaAndDennGivesAnExtraLandPlayAndTrample(t *testing.T) {
	spec, _ := effects.Lookup(oldC003MinaDenn)
	if spec.AdditionalLandPlays != 1 {
		t.Fatalf("additional land plays = %d, want 1", spec.AdditionalLandPlays)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	m := effectstest.B12Push(g, me.ID, "Mina and Denn, Wildborn", "Legendary Creature — Elf Ally", oldC003MinaDenn, 4, 4)
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.FloatMana(t, g, me, "{R}{G}")
	if err := g.ActivateCatalogAbility(me.ID, m, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("activated without returning a land")
	}
	if err := g.ActivateCatalogAbility(me.ID, m, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear), ReturnIDs: []uuid.UUID{land}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(land) {
		t.Error("the land was not returned to its owner's hand")
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Error("the target creature did not gain trample")
	}
}

func TestOldC003MomentsPeacePreventsCombatDamageAndFlashesBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	bear := effectstest.SeedBear(g, me.ID)
	peace := effectstest.CastCatalogSpell(t, g, "Moment's Peace", "Instant", oldC003Moments, nil)
	effectstest.PassPriorityAroundTable(t, g)
	life := opp.Life
	effectstest.AttackWith(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("life %d → %d, want the combat damage prevented", life, opp.Life)
	}
	if !me.Graveyard.Contains(peace) {
		t.Fatal("Moment's Peace is not in the graveyard")
	}
	effectstest.FloatMana(t, g, me, "{G}{G}{G}")
	if err := g.CastSpell(me.ID, peace, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: "flashback", Strict: true}); err != nil {
		t.Fatalf("flashback: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(peace) {
		t.Error("the flashed-back spell is not exiled")
	}
}

func TestOldC003MudholeExilesOnlyTheLandCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	land1 := effectstest.PushGraveyardCardTyped(opp, "Old Forest", "Basic Land — Forest")
	land2 := effectstest.PushGraveyardCardTyped(opp, "Old Dryad Arbor", "Land Creature — Forest Dryad")
	spell := effectstest.PushGraveyardCardTyped(opp, "Old Spell", "Sorcery")
	mine := effectstest.PushGraveyardCardTyped(g.Seats[0], "My Land", "Land")
	effectstest.CastCatalogSpell(t, g, "Mudhole", "Instant", oldC003Mudhole, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{land1, land2} {
		if !g.Exile.Contains(id) {
			t.Errorf("land card %s was not exiled", id)
		}
	}
	if !opp.Graveyard.Contains(spell) || !g.Seats[0].Graveyard.Contains(mine) {
		t.Error("a nonland card, or another player's graveyard, was touched")
	}
}

func TestOldC003OpalineSliverDrawsWhenAnOpponentsSpellTargetsAnySliver(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, opp.ID, "Opaline Sliver", "Creature — Sliver", oldC003Opaline, 2, 2)
	other := effectstest.B12Creature(g, opp.ID, "Plain Sliver", "Creature — Sliver", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	hand := opp.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != hand {
		t.Fatal("a spell targeting a non-Sliver drew a card")
	}
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(other))
	effectstest.AnswerLatestTriggerPrompt(t, g, opp.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Size() != hand+1 {
		t.Fatalf("the Sliver's controller has %d cards in hand, want %d", opp.Hand.Size(), hand+1)
	}
	_ = me
}

func TestOldC003PatronWizardCountersUnlessTheyPayOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	pw := effectstest.B12Push(g, opp.ID, "Patron Wizard", "Creature — Human Wizard", oldC003Patron, 2, 2)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.PlayerRefs(opp.ID))
	if err := g.ActivateCatalogAbility(opp.ID, pw, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bolt), TapIDs: []uuid.UUID{pw}}); err != nil {
		t.Fatalf("Patron Wizard: %v", err)
	}
	if tapped, _ := effectstest.BattlefieldCardTapped(g, pw); !tapped {
		t.Error("the Wizard was not tapped as the cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	// The caster declines to pay {1}: the Bolt is countered.
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 40 {
		t.Errorf("the Bolt resolved: life %d", opp.Life)
	}
	if !me.Graveyard.Contains(bolt) {
		t.Error("the countered Bolt is not in its owner's graveyard")
	}
}

func TestOldC003PhageLosesTheGameUnlessCastFromHandAndKillsWhatItHits(t *testing.T) {
	// Put onto the battlefield: its controller loses.
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Phage the Untouchable", TypeLine: "Legendary Creature — Avatar Minion", OracleID: oldC003Phage,
		Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Eliminated && g.Outcome == nil {
		t.Error("Phage entering without a cast from hand did not make its controller lose")
	}
}

func oldC003PhageCastFromHand(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	cast := effectstest.CastAndResolveCreature(t, g, "Phage the Untouchable", "Legendary Creature — Avatar Minion", oldC003Phage)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Eliminated || g.Outcome != nil {
		t.Fatal("Phage cast from hand made its controller lose")
	}
	// The cast one is summoning sick: fight with a copy of the same card that is not.
	_ = cast
	phage := effectstest.B12Push(g, me.ID, "Phage Two", "Creature — Avatar Minion", oldC003Phage, 4, 4)
	return g, me, opp, phage
}

func TestOldC003PhageDestroysACreatureItDamagesAndEliminatesAPlayerItHits(t *testing.T) {
	g, _, opp, phage := oldC003PhageCastFromHand(t)
	wall := effectstest.InvB1Push(g, opp.ID, "Wall", "Creature — Wall", "", 0, 9)
	effectstest.Mrd3BlockedBy(t, g, opp.ID, phage, wall)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wall) {
		t.Error("the creature Phage damaged was not destroyed")
	}
	g2, _, opp2, phage2 := oldC003PhageCastFromHand(t)
	effectstest.AttackWith(t, g2, opp2.ID, phage2)
	effectstest.PassPriorityAroundTable(t, g2)
	if !opp2.Eliminated {
		t.Error("the player Phage dealt combat damage to did not lose the game")
	}
}

func TestOldC003PredictDrawsTwoOnAMatchAndOneOtherwise(t *testing.T) {
	for _, tc := range []struct {
		name  string
		guess string
		want  int
	}{{"match", "Known Card", 2}, {"miss", "Something Else", 1}} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
		effectstest.SeedLibrary(opp, "Known Card", "Next Card")
		hand := me.Hand.Size()
		effectstest.CastCatalogSpell(t, g, "Predict", "Instant", oldC003Predict, effectstest.PlayerRefs(opp.ID))
		effectstest.PassPriorityAroundTable(t, g)
		oldC003AnswerName(t, g, me.ID, tc.guess)
		effectstest.PassPriorityAroundTable(t, g)
		// The cast itself took Predict out of the hand.
		if got := me.Hand.Size() - (hand - 0); got != tc.want {
			t.Errorf("%s: drew %d, want %d", tc.name, got, tc.want)
		}
		if !oldC003InGraveyard(opp, "Known Card") {
			t.Errorf("%s: the top card was not milled", tc.name)
		}
	}
}

func TestOldC003PriceOfGloryDestroysALandTappedOffTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, me.ID, "Price of Glory", "Enchantment", oldC003Price, 0, 0)
	mine := effectstest.B31Push(g, me.ID, "Forest", "Basic Land — Forest", "", "", 0, 0)
	theirs := effectstest.B31Push(g, opp.ID, "Forest", "Basic Land — Forest", "", "", 0, 0)
	effectstest.TapForMana(t, g, me.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(mine) {
		t.Error("a land tapped on its controller's own turn was destroyed")
	}
	effectstest.TapForMana(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("a land tapped for mana on another player's turn survived")
	}
}

func TestOldC003PulmonicSliverGivesFlyingAndATopOfLibraryReplacement(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	p := effectstest.B12Push(g, me.ID, "Pulmonic Sliver", "Creature — Sliver", oldC003Pulmonic, 3, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for _, id := range []uuid.UUID{p, theirs} {
		if !effectstest.HasEffectiveKeyword(t, g, id, "flying") {
			t.Errorf("Sliver %s has no flying", id)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "flying") {
		t.Error("a non-Sliver has flying")
	}
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(theirs))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptional(t, g, opp, true)
	effectstest.PassPriorityAroundTable(t, g)
	if top, err := opp.Library.Top(); err != nil || top.InstanceID != theirs {
		t.Errorf("their dead Sliver is in %v, want on top of its owner's library", g.FindCardZoneForEffect(theirs))
	}
}

// oldC003AnswerName answers the open card-name prompt of chooser.
func oldC003AnswerName(t *testing.T, g *game.Game, chooser uuid.UUID, name string) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == chooser {
			if err := g.ResolveCardNameChoice(c.ID, chooser, name); err != nil {
				t.Fatalf("ResolveCardNameChoice: %v", err)
			}
			return
		}
	}
	t.Fatal("no card-name prompt is open")
}

func oldC003InGraveyard(p *game.Player, name string) bool {
	for _, c := range p.Graveyard.Cards {
		if c.Name == name {
			return true
		}
	}
	return false
}
