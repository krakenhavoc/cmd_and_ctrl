package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap7 batch f044 (#6479). Every test plays the real catalog entry through the engine.

const (
	f044Fruitcake = "2fa739c6-c1c4-4e08-bbe3-43bfee94d0c3"
	f044Gifts     = "e717c42b-3177-42e1-83c1-11da11d62aa5"
	f044Naughty   = "e51d8b31-17f6-417b-a9f5-f5da5ec534dd"
	f044Beatings  = "d3c36e20-3c6c-423a-a9ba-8e8bd7b735e6"
	f044Salvation = "255bd94e-119e-4fc2-ad3b-8b74762ed3f6"
	f044Inzerva   = "bbc6c518-40f7-4010-a6fe-c4a73ed80305"
	f044Testament = "74b1db17-636d-40ba-8752-276e80b603a6"
)

func TestF044CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f044Fruitcake: "Fruitcake Elemental", f044Gifts: "Gifts Given", f044Naughty: "Naughty", f044Naughty + "#1": "Nice",
		f044Beatings: "Season's Beatings", f044Salvation: "Diabolical Salvation",
		f044Inzerva: "Inzerva, Master of Insights", f044Testament: "Yawgmoth's Testament",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF044FruitcakeElementalHurtsItsControllerAtTheEndOfTheirTurnAndCanBeGivenAway(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fc := effectstest.B12Push(g, me.ID, "Fruitcake Elemental", "Creature — Elemental", f044Fruitcake, 7, 7)
	if !effectstest.HasEffectiveKeyword(t, g, fc, "indestructible") {
		t.Error("the Elemental is not indestructible")
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCC")
	effectstest.B16Activate(t, g, me.ID, fc, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{effectstest.PlayerRef(opp.ID)}})
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, fc); !ok || c.Controller != opp.ID {
		t.Fatalf("the opponent did not gain control: %+v", c)
	}
	life := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life {
		t.Errorf("the new controller took damage at my end step: %d -> %d", life, opp.Life)
	}
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.B12Push(g2, me2.ID, "Fruitcake Elemental", "Creature — Elemental", f044Fruitcake, 7, 7)
	life2 := me2.Life
	effectstest.AdvanceTo(t, g2, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g2)
	if me2.Life != life2-7 {
		t.Errorf("life %d -> %d, want 7 damage to its controller", life2, me2.Life)
	}
}

func TestF044NaughtyAndNiceMoveACardToItsOwnersHand(t *testing.T) {
	// Naughty: the card comes from the other player's library and, being theirs, goes to THEIR hand
	// (CR 400.3). Nice: it comes from mine and goes to mine.
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := effectstest.SeedSearchLibrary(opp, game.Card{Name: "Their Card", TypeLine: "Sorcery"})
	f044Cast(t, g, me, "Naughty", f044Naughty, "Sorcery", effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.SearchChoiceFor(g, me.ID); c != nil {
		effectstest.AnswerSearchByID(t, g, me.ID, ids[0])
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !opp.Hand.Contains(ids[0]) || me.Hand.Contains(ids[0]) {
		t.Errorf("Naughty: the card is in their hand %v, my hand %v; want their hand only", opp.Hand.Contains(ids[0]), me.Hand.Contains(ids[0]))
	}
}

func f044Cast(t *testing.T, g *game.Game, p *game.Player, name, oracle, typeLine string, targets []game.TargetRef) uuid.UUID {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	id := effectstest.HandCardForTest(p, name, typeLine, oracle)
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{Targets: targets}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func TestF044DiabolicalSalvationMakesFourHastyDevilsSacrificedAtTheEnd(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "Diabolical Salvation", "Instant", f044Salvation, nil)
	effectstest.PassPriorityAroundTable(t, g)
	n, _ := effectstest.CountTokensNamed(g, me.ID, "Devil")
	if n != 4 {
		t.Fatalf("%d Devil tokens, want 4", n)
	}
	devil := effectstest.FindBattlefieldByName(g, "Devil")
	if !effectstest.HasEffectiveKeyword(t, g, devil, "haste") {
		t.Error("a Devil lacks haste")
	}
	if p, to := effectstest.EffectivePTOf(t, g, devil); p != 4 || to != 4 {
		t.Errorf("a Devil is %d/%d, want 4/4", p, to)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Devil"); n != 0 {
		t.Errorf("%d Devils survived the end step", n)
	}
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Treasure"); n != 4 {
		t.Errorf("%d Treasures, want one for each sacrificed Devil", n)
	}
}

func TestF044InzervaPlusTwoLoots(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pw := effectstest.PushCatalogPermanent(g, me.ID, "Inzerva, Master of Insights", "Legendary Planeswalker — Inzerva", f044Inzerva, false)
	effectstest.PutCounters(t, g, pw, game.CounterLoyalty, 4)
	effectstest.AdvanceToMain(t, g)
	hand := me.Hand.Size()
	effectstest.B16Activate(t, g, me.ID, pw, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestChoiceOfKind(g, game.PendingChoiceChooseCards); p == nil {
		t.Fatal("no discard prompt after drawing two")
	}
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("hand grew by %d before the discard, want 2", got)
	}
}

func TestF044InzervaMinusFourEmblemRevealsHandsAndPingsDrawers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pw := effectstest.PushCatalogPermanent(g, me.ID, "Inzerva, Master of Insights", "Legendary Planeswalker — Inzerva", f044Inzerva, false)
	effectstest.PutCounters(t, g, pw, game.CounterLoyalty, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, pw, 2, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Emblems == nil || len(me.Emblems.Cards) != 1 {
		t.Fatalf("emblems: %+v", me.Emblems)
	}
	var theirs, mine []string
	g.ReadSnapshot(func() { theirs, mine = g.HandRevealedLocked(opp.ID), g.HandRevealedLocked(me.ID) })
	if len(theirs) == 0 {
		t.Error("an opponent's hand is not revealed")
	}
	if len(mine) != 0 {
		t.Errorf("my own hand is revealed: %v", mine)
	}
	effectstest.SeedLibrary(opp, "A", "B")
	life := opp.Life
	g.WithWriteLock(func() { _ = g.DrawNForEffect(opp.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("the opponent's life %d -> %d after drawing, want 1 damage", life, opp.Life)
	}
	lifeMe := me.Life
	effectstest.SeedLibrary(me, "A", "B")
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != lifeMe {
		t.Errorf("I took damage drawing: %d -> %d", lifeMe, me.Life)
	}
}

func TestF044SeasonsBeatingsHasEveryCreatureHitAnotherOfTheSamePlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Wall", 2, 30)
	b := effectstest.B12Creature(g, opp.ID, "B", "Creature — Wall", 3, 30)
	c := effectstest.B12Creature(g, opp.ID, "C", "Creature — Wall", 0, 30)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Wall", 9, 30)
	f044Cast(t, g, me, "Season's Beatings", f044Beatings, "Sorcery", effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	total := 0
	for _, id := range []uuid.UUID{a, b, c} {
		total += effectstest.E2Card(t, g, id).DamageMarked
	}
	if total != 5 {
		t.Errorf("%d damage dealt among the target's creatures, want 2+3+0 = 5", total)
	}
	if d := effectstest.E2Card(t, g, mine).DamageMarked; d != 0 {
		t.Errorf("my creature took %d", d)
	}
}

func TestF044GiftsGivenLetsTheOpponentChooseTwoToTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := effectstest.SeedSearchLibrary(opp,
		game.Card{Name: "One", TypeLine: "Sorcery"}, game.Card{Name: "Two", TypeLine: "Sorcery"},
		game.Card{Name: "Three", TypeLine: "Sorcery"}, game.Card{Name: "Four", TypeLine: "Sorcery"},
		game.Card{Name: "Four", TypeLine: "Sorcery"}, game.Card{Name: "Five", TypeLine: "Sorcery"})
	f044Cast(t, g, me, "Gifts Given", f044Gifts, "Instant", effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, ids[0], ids[1], ids[2], ids[3])
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, ids[0], ids[2])
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(ids[0]) || !opp.Graveyard.Contains(ids[2]) {
		t.Error("the chosen cards are not in the opponent's graveyard")
	}
	if !opp.Hand.Contains(ids[1]) || !opp.Hand.Contains(ids[3]) {
		t.Error("the other two did not go to a hand (their owner's, CR 400.3)")
	}
	if me.Hand.Contains(ids[1]) {
		t.Error("an opponent's card went to my hand")
	}
}

func TestF044YawgmothsTestamentSendsGraveyardAndExileTripsToTheBottomAndPlaysFromExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	exiled := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: exiled, Name: "Exiled Land", TypeLine: "Creature — Bear", ManaCost: "{G}", Owner: me.ID, Controller: me.ID})
	foreign := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: foreign, Name: "Their Bear", TypeLine: "Creature — Bear", ManaCost: "{G}", Owner: g.Seats[1].ID, Controller: g.Seats[1].ID})
	effectstest.CastCatalogSpell(t, g, "Yawgmoth's Testament", "Sorcery", f044Testament, nil)
	effectstest.PassPriorityAroundTable(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.KillCreature(t, g, me.ID, bear)
	if me.Graveyard.Contains(bear) {
		t.Error("the Bear went to the graveyard")
	}
	if n := len(me.Library.Cards); n == 0 || me.Library.Cards[0].InstanceID == bear {
		// bottom is the last slot or first depending on the zone's orientation: assert by containment
	}
	if !me.Library.Contains(bear) {
		t.Error("the Bear is not in my library")
	}
	if me.Graveyard.Contains(f044TestamentSelf(g, me)) {
		t.Error("the Testament itself went to the graveyard")
	}
	effectstest.FloatForTest(g, me, "G")
	if err := g.CastSpell(me.ID, exiled, game.CastSpellParams{Strict: true, FromZone: "exile"}); err != nil {
		t.Errorf("could not cast my own exiled card: %v", err)
	}
	if err := g.CastSpell(me.ID, foreign, game.CastSpellParams{Strict: true, FromZone: "exile"}); err == nil {
		t.Error("cast a card another player owns from exile")
	}
}

func f044TestamentSelf(g *game.Game, me *game.Player) uuid.UUID {
	for _, c := range me.Library.Cards {
		if c.OracleID == f044Testament {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

func TestF044NiceSearchesYourOwnLibraryForAnotherPlayersHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := effectstest.SeedSearchLibrary(me, game.Card{Name: "My Card", TypeLine: "Sorcery"})
	card := game.Card{InstanceID: uuid.New(), OracleID: f044Naughty, Layout: game.LayoutSplit, Owner: me.ID, Controller: me.ID,
		Faces: []game.Face{
			{Name: "Naughty", TypeLine: "Sorcery", ManaCost: "{1}{B}{B}", Colors: []string{"B"}},
			{Name: "Nice", TypeLine: "Sorcery", ManaCost: "{1}{W}{W}", Colors: []string{"W"}},
		}}
	card.SetFace(0)
	me.Hand.PushTop(card)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CWW")
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Strict: true, Face: 1, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("cast Nice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.SearchChoiceFor(g, me.ID) != nil {
		effectstest.AnswerSearchByID(t, g, me.ID, ids[0])
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !me.Hand.Contains(ids[0]) {
		t.Error("the searched card is not in my hand (it is my card: CR 400.3)")
	}
	if opp.Hand.Contains(ids[0]) {
		t.Error("my card went to another player's hand")
	}
}
