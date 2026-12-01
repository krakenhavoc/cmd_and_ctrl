package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c011_cards_test.go — S82 older-set gap batch c011. Every test plays
// the real catalog entry through the engine.

const (
	oldC011Ichorid     = "5261ba70-b641-461d-9d9f-fce17764ad67"
	oldC011Second      = "41bfef9f-6eb7-49c7-9b90-ff9f385ba670"
	oldC011Silvos      = "665b8bbf-c30b-4875-a5c2-fc3b9767ecac"
	oldC011Soulcatcher = "2480e56e-365c-4656-9364-25408e896ac4"
	oldC011Touch       = "566eafea-c8c2-43d6-b491-f20de276cdb6"
	oldC011Might       = "c8187c8d-23fa-436f-9efa-ea4cb80cdc08"
	oldC011Visara      = "79b999bc-2d4b-41e1-b64e-f0c080a9a2c5"
	oldC011Swarm       = "13ba9ef8-2010-4d3f-8c62-85b7c5620031"
	oldC011Wings       = "b07d8095-c5e2-4bf8-b055-af97ce5df4a4"
	oldC011Insight     = "ee1c7532-dc97-432d-964f-1c4087ab5248"
)

func TestOldC011EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{
		oldC011Ichorid, oldC011Second, oldC011Silvos, oldC011Soulcatcher, oldC011Touch,
		oldC011Might, oldC011Visara, oldC011Swarm, oldC011Wings, oldC011Insight,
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

func oldC011Activate(g *game.Game, me *game.Player, id uuid.UUID, idx int, params game.ActivateAbilityParams) error {
	params.Strict = true
	return g.ActivateCatalogAbility(me.ID, id, idx, params)
}

func TestOldC011IchoridIsSacrificedAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	ich := effectstest.B12Push(g, me.ID, "Ichorid", "Creature — Horror", oldC011Ichorid, 3, 1)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ich) {
		t.Error("Ichorid survived the end step")
	}
	if !me.Graveyard.Contains(ich) {
		t.Error("Ichorid is not in its owner's graveyard")
	}
}

func oldC011GraveyardIchorid(g *game.Game, me *game.Player, blackFodder bool) (ich, fodder uuid.UUID) {
	ich = uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: ich, Name: "Ichorid", TypeLine: "Creature — Horror", OracleID: oldC011Ichorid,
		ManaCost: "{3}{B}", Colors: []string{"B"}, Power: 3, Toughness: 1, Owner: me.ID, Controller: me.ID})
	fodder = uuid.New()
	c := game.Card{InstanceID: fodder, Name: "Black Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{B}", Colors: []string{"B"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	if !blackFodder {
		c.Name, c.ManaCost, c.Colors = "Green Bear", "{1}{G}", []string{"G"}
	}
	me.Graveyard.PushTop(c)
	return
}

func TestOldC011IchoridReturnsByExilingABlackCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ich, fodder := oldC011GraveyardIchorid(g, me, true)
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, fodder)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(ich) {
		t.Error("Ichorid did not return to the battlefield")
	}
	if effectstest.ZoneOf(g, fodder) != game.ZoneExile {
		t.Errorf("the black creature card is in %v, want exile", effectstest.ZoneOf(g, fodder))
	}
}

func TestOldC011IchoridDoesNotReturnWithoutAChoice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ich, fodder := oldC011GraveyardIchorid(g, me, true)
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ich) || !me.Graveyard.Contains(fodder) {
		t.Error("Ichorid returned, or the card was exiled, though the player declined")
	}
}

func TestOldC011IchoridNeedsABlackCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ich, _ := oldC011GraveyardIchorid(g, me, false)
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Error("offered a choice with no black creature card to exile")
	}
	if g.Battlefield.Contains(ich) {
		t.Error("Ichorid returned with nothing to exile")
	}
}

func TestOldC011SecondThoughtsExilesAnAttackerAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	atk := effectstest.B12Creature(g, opp.ID, "Attacker", "Creature — Ogre", 3, 3)
	idle := effectstest.B12Creature(g, opp.ID, "Idle", "Creature — Ogre", 3, 3)
	effectstest.DeclareAttack(t, g, me.ID, atk)
	if err := g.CastSpell(opp.ID, oldC011HandCard(opp, "Second Thoughts", "Instant", oldC011Second), game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(idle)}); err == nil {
		t.Error("targeted a creature that is not attacking")
	}
	before := me.Hand.Size()
	id := oldC011HandCard(me, "Second Thoughts", "Instant", oldC011Second)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(atk)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOf(g, atk) != game.ZoneExile {
		t.Errorf("the attacker is in %v, want exile", effectstest.ZoneOf(g, atk))
	}
	if me.Hand.Size() != before+1 {
		t.Errorf("hand %d → %d, want +1: the spell cast (it was added to the hand) and a card drawn", before, me.Hand.Size())
	}
}

func oldC011HandCard(p *game.Player, name, typeLine, oracle string) uuid.UUID {
	return effectstest.HandCardForTest(p, name, typeLine, oracle)
}

func TestOldC011SilvosRegenerates(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	silvos := effectstest.B12Push(g, me.ID, "Silvos, Rogue Elemental", "Legendary Creature — Elemental", oldC011Silvos, 8, 5)
	if !effectstest.HasEffectiveKeyword(t, g, silvos, "trample") {
		t.Error("Silvos has no trample")
	}
	effectstest.FloatForTest(g, me, "G")
	if err := oldC011Activate(g, me, silvos, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.UsgB3Destroy(t, g, silvos)
	if !g.Battlefield.Contains(silvos) {
		t.Error("the regenerated Silvos was destroyed")
	}
}

func TestOldC011SoulcatcherGrowsOnlyWhenAFlyerDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	catcher := effectstest.B12Push(g, me.ID, "Soulcatcher", "Creature — Bird Soldier", oldC011Soulcatcher, 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	flyer := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird",
		Power: 1, Toughness: 1, Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.UsgB3Destroy(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CountersOn(g, catcher, "+1/+1") != 0 {
		t.Error("a creature without flying grew Soulcatcher")
	}
	effectstest.UsgB3Destroy(t, g, flyer)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, catcher, "+1/+1"); n != 1 {
		t.Errorf("Soulcatcher has %d counters after a flyer died, want 1", n)
	}
}

func TestOldC011StupefyingTouchDrawsAndLocksActivatedAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	host := effectstest.B12Push(g, me.ID, "Silvos, Rogue Elemental", "Legendary Creature — Elemental", oldC011Silvos, 8, 5)
	effectstest.FloatForTest(g, me, "GG")
	if err := oldC011Activate(g, me, host, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("the unenchanted creature could not activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	before := me.Hand.Size()
	effectstest.AuraCast(t, g, "Stupefying Touch", oldC011Touch, host)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before+1 {
		t.Errorf("hand %d → %d, want +1 from the enters draw", before, me.Hand.Size())
	}
	effectstest.FloatForTest(g, me, "G")
	if err := oldC011Activate(g, me, host, 0, game.ActivateAbilityParams{}); err == nil {
		t.Error("an enchanted creature activated an ability")
	}
}

func TestOldC011SylvanMightPumpsAndHasFlashback(t *testing.T) {
	spec, _ := effects.Lookup(oldC011Might)
	if len(spec.AlternativeCosts) != 1 || spec.AlternativeCosts[0].Key != "flashback" || spec.AlternativeCosts[0].ManaCost != "{2}{G}{G}" {
		t.Fatalf("alternative costs = %+v, want flashback {2}{G}{G}", spec.AlternativeCosts)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.P1g2Cast(t, g, "Sylvan Might", "Instant", oldC011Might, "", game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 4 || tough != 4 {
		t.Errorf("Bear is %d/%d, want 4/4", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Error("Bear has no trample")
	}
}

func TestOldC011VisaraDestroysWithoutRegeneration(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.AdvanceToMain(t, g)
	visara := effectstest.B12Push(g, me.ID, "Visara the Dreadful", "Legendary Creature — Gorgon", oldC011Visara, 5, 5)
	foe := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := oldC011Activate(g, me, visara, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with no target")
	}
	if err := oldC011Activate(g, me, visara, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(foe)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(foe) {
		t.Error("the target survived")
	}
	if err := oldC011Activate(g, me, visara, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(foe)}); err == nil {
		t.Error("activated while tapped")
	}
}

func TestOldC011XantidSwarmStopsTheDefenderCasting(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	swarm := effectstest.B12Push(g, me.ID, "Xantid Swarm", "Creature — Insect", oldC011Swarm, 0, 1)
	effectstest.DeclareAttack(t, g, opp.ID, swarm)
	effectstest.PassPriorityAroundTable(t, g)
	spell := effectstest.HandCardForTest(opp, "Shock", "Instant", "")
	if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(swarm)}); err == nil {
		t.Error("the defending player cast a spell")
	}
	other := g.Seats[2]
	bolt := effectstest.HandCardForTest(other, "Shock", "Instant", "")
	if err := g.CastSpell(other.ID, bolt, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(swarm)}); err != nil {
		t.Errorf("a player who is not defending was stopped from casting: %v", err)
	}
}

func TestOldC011GhostlyWingsBuffsAndBouncesTheHost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	host := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wings := effectstest.AuraCast(t, g, "Ghostly Wings", oldC011Wings, host)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, host); p != 3 || tough != 3 {
		t.Errorf("host is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, host, "flying") {
		t.Error("host has no flying")
	}
	pitch := effectstest.HandCardForTest(me, "Pitch", "Instant", "")
	if err := oldC011Activate(g, me, wings, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{pitch}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(host) || !me.Hand.Contains(host) {
		t.Error("the enchanted creature was not returned to its owner's hand")
	}
	if !me.Graveyard.Contains(pitch) {
		t.Error("the discarded card is not in the graveyard")
	}
}

func TestOldC011EmbodimentOfInsightAnimatesALandOnLandfall(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	emb := effectstest.B12Push(g, me.ID, "Embodiment of Insight", "Creature — Elemental", oldC011Insight, 4, 4)
	if !effectstest.HasEffectiveKeyword(t, g, emb, "vigilance") {
		t.Error("Embodiment has no vigilance")
	}
	land := effectstest.SeedLand(g, me.ID, "Forest", "Basic Land — Forest", "")
	if effectstest.HasEffectiveKeyword(t, g, land, "vigilance") {
		t.Error("a land that is not a creature has vigilance")
	}
	entering := effectstest.EnterFromHand(t, g, me.ID, "Forest", "Basic Land — Forest", "")
	effectstest.AnswerPickTarget(t, g, land)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsCreatureNow(g, land) {
		t.Fatal("the targeted land did not become a creature")
	}
	if p, tough := effectstest.PtOf(t, g, land); p != 3 || tough != 3 {
		t.Errorf("the land is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, land, "haste") || !effectstest.HasEffectiveKeyword(t, g, land, "vigilance") {
		t.Error("the animated land lacks haste or the vigilance Embodiment gives land creatures")
	}
	_ = entering
}
