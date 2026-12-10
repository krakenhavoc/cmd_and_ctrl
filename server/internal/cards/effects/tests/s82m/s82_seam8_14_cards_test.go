package testss82m

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_14_cards_test.go — S82 GAP8 seam S8-14 (#6479): per-player starting
// life set by a commander, "cards over the minimum", and the cards built on the
// deck-construction rules (whose deck half is internal/deck's
// commander_deck_rules_test.go), each from its real catalog entry.

const (
	s814Theopholos = "aecb67cf-59e9-4afc-b2ad-5827ae31c5cc"
	s814Witty      = "3fb1b853-62ef-47ac-86d1-d6fe6f7f6963"
	s814Arvad      = "a98df6bd-e806-4ee1-a418-ad318d5d0425"
	s814Daxiver    = "1a77d08b-c876-468f-84e4-1669bec2676a"
	s814Hadran     = "02ffacbf-8d1d-4e87-b11a-0e2a46c0cba6"
	s814Knight     = "fb3d0a19-b759-4d48-b60c-54eab21413d7"
)

func TestS814CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s814Theopholos: "Theopholos, Order Acolyte", s814Witty: "Witty Demon", s814Arvad: "Arvad of the Weatherlight",
		s814Daxiver: "Daxiver, Izzet Electromancer", s814Hadran: "Hadran, Naya Sunseeder", s814Knight: "The Knight of Land Drops",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// s814Table starts a two-seat Commander game: seat 0's commander is `cmd` (the
// test's own when cmd.Name is empty) and seat 0's deck holds `extra` cards over
// 100; seat 0 has the first turn. Every hand is kept.
func s814Table(t *testing.T, cmd game.Card, extra int) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := range 2 {
		c := game.NewCommander(fmt.Sprintf("Commander %d", i+1), uuid.Nil)
		n := 99
		if i == 0 {
			n += extra
			if cmd.Name != "" {
				cmd.InstanceID, cmd.IsCommander = uuid.New(), true
				c = cmd
			}
		}
		deck := []game.Card{c}
		for range n {
			deck = append(deck, game.NewCard("basic-filler", uuid.Nil))
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(5, 8))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	return g
}

func s814Theo(identity ...string) game.Card {
	return game.Card{Name: "Theopholos, Order Acolyte", OracleID: s814Theopholos, TypeLine: "Legendary Creature — Dwarf Cleric",
		ManaCost: "{3}{W}", Colors: []string{"W"}, ColorIdentity: identity, Power: 3, Toughness: 3}
}

// --- Theopholos, Order Acolyte ---------------------------------------------

// "As the game begins, if Theopholos is your commander and your deck's color
// identity is mono-white, your starting life total is increased by 10."
func TestS814TheopholosRaisesItsOwnersStartingLife(t *testing.T) {
	g := s814Table(t, s814Theo("W"), 0)
	me, opp := g.Seats[0], g.Seats[1]
	if me.Life != 50 || effects.StartingLifeOfPlayer(g, me) != 50 {
		t.Errorf("mono-white Theopholos: life %d, starting %d; want 50", me.Life, effects.StartingLifeOfPlayer(g, me))
	}
	if opp.Life != 40 || effects.StartingLifeOfPlayer(g, opp) != 40 {
		t.Errorf("the opponent: life %d, starting %d; want 40", opp.Life, effects.StartingLifeOfPlayer(g, opp))
	}
	// A partner of another colour (here the identity itself) switches it off.
	g = s814Table(t, s814Theo("W", "B"), 0)
	if me := g.Seats[0]; me.Life != 40 || effects.StartingLifeOfPlayer(g, me) != 40 {
		t.Errorf("a white-black identity: life %d, starting %d; want 40", me.Life, effects.StartingLifeOfPlayer(g, me))
	}
}

// "Whenever Theopholos attacks, if your life total is greater than your
// starting life total, creatures you control get +1/+1 until end of turn."
// The starting total is the raised one: 50 is not greater than 50.
func TestS814TheopholosAttackComparesWithTheRaisedStartingLife(t *testing.T) {
	g := s814Table(t, s814Theo("W"), 0)
	me, opp := g.Seats[0], g.Seats[1]
	theo := effectstest.B27Push(g, me.ID, "Theopholos, Order Acolyte", "Legendary Creature — Dwarf Cleric", s814Theopholos, "{3}{W}", 3, 3, "W")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, theo)
	if n := effectstest.TriggersOnStackFrom(g, theo); n != 0 {
		t.Fatalf("at 50 life against a starting 50 the trigger fired (%d)", n)
	}
	effectstest.EndTheTurn(t, g)
	effectstest.AdvanceToMainOf(t, g, 0)
	g.WithWriteLock(func() { me.Life = 51 })
	effectstest.DeclareAttack(t, g, opp.ID, theo)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, bear); c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("at 51 life the bear is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
}

// The intervening "if" is asked again as it resolves.
func TestS814TheopholosRechecksOnResolution(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	effectstest.AdvanceToMainOf(t, g, seat)
	theo := effectstest.B27Push(g, me.ID, "Theopholos, Order Acolyte", "Legendary Creature — Dwarf Cleric", s814Theopholos, "{3}{W}", 3, 3, "W")
	g.WithWriteLock(func() { me.Life = effects.StartingLifeOfPlayer(g, me) + 1 })
	effectstest.DeclareAttack(t, g, opp.ID, theo)
	if n := effectstest.TriggersOnStackFrom(g, theo); n != 1 {
		t.Fatalf("triggers %d, want 1", n)
	}
	g.WithWriteLock(func() { me.Life = effects.StartingLifeOfPlayer(g, me) })
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, theo); c.CurrentPower() != 3 {
		t.Errorf("Theopholos is %d power after the condition stopped holding, want 3", c.CurrentPower())
	}
}

// --- Witty Demon ---------------------------------------------------------

func s814CastWitty(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	id := effectstest.HandCardForTest(me, "Witty Demon", "Creature — Demon", s814Witty)
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == id {
				me.Hand.Cards[i].ManaCost, me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = "{1}{B}{B}", 4, 3
			}
		}
	})
	effectstest.FillPoolColored(me, "B", 3)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Witty Demon: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

// 13 cards over the minimum (a 113-card deck, the commander outside the
// library on both sides): search for any card.
func TestS814WittyDemonTutorsWithThirteenOver(t *testing.T) {
	g := s814Table(t, game.Card{}, 13)
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 0)
	life := me.Life
	s814CastWitty(t, g, me)
	pick := effectstest.SearchChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatalf("no library search with 13 cards over the minimum (life %d → %d)", life, me.Life)
	}
	if me.Life != life {
		t.Errorf("life %d → %d, want no damage", life, me.Life)
	}
}

// 12 over: Witty Demon deals 4 damage to you, and nothing is searched.
func TestS814WittyDemonDamagesWithTwelveOver(t *testing.T) {
	g := s814Table(t, game.Card{}, 12)
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 0)
	life := me.Life
	s814CastWitty(t, g, me)
	if effectstest.SearchChoiceFor(g, me.ID) != nil {
		t.Fatal("a search opened with 12 cards over the minimum")
	}
	if me.Life != life-4 {
		t.Errorf("life %d → %d, want 4 damage", life, me.Life)
	}
}

// --- Arvad of the Weatherlight ---------------------------------------------

// "Whenever Arvad deals combat damage to an opponent, you may put a legendary
// permanent card from your hand onto the battlefield."
func TestS814ArvadPutsALegendaryPermanentFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	arvad := effectstest.B27Push(g, me.ID, "Arvad of the Weatherlight", "Legendary Creature — Human Knight", s814Arvad, "{2}{W}{B}", 3, 4, "W", "B")
	legend := effectstest.HandCardForTest(me, "Some Legend", "Legendary Creature — Elf", "")
	plain := effectstest.HandCardForTest(me, "Plain Bear", "Creature — Bear", "")
	sorcery := effectstest.HandCardForTest(me, "Legendary Sorcery", "Legendary Sorcery", "")
	effectstest.DealCombatDamageToPlayer(g, arvad, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no put offer after Arvad's combat damage")
	}
	for _, id := range []uuid.UUID{plain, sorcery} {
		for _, o := range pick.ChooseCards {
			if o == id {
				t.Errorf("the offer holds %v, which is not a legendary permanent card", id)
			}
		}
	}
	if pick.ChooseMin != 0 {
		t.Errorf("the offer's minimum is %d, want 0 (you may)", pick.ChooseMin)
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{legend}); err != nil {
		t.Fatalf("put the legend: %v", err)
	}
	if _, ok := effectstest.BattlefieldCard(g, legend); !ok {
		t.Error("the legendary creature card is not on the battlefield")
	}
}

// --- Daxiver, Izzet Electromancer -----------------------------------------

// "{T}: Add one mana of any color. Spend this mana only to cast instant and
// sorcery spells."
func TestS814DaxiverManaOnlyForInstantsAndSorceries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Daxiver, Izzet Electromancer", "Legendary Creature — Goblin Wizard", s814Daxiver, false)
	if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{Colors: []string{"G"}}); err != nil {
		t.Fatalf("mana ability: %v", err)
	}
	one, _ := game.ParseCost("{G}")
	growth := game.Card{Name: "Giant Growth", TypeLine: "Instant", ManaCost: "{G}"}
	bear := game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{G}"}
	if !me.ManaPool.CanPayFor(one, 0, game.ManaSpendForCast(growth)) {
		t.Error("the mana is refused for an instant")
	}
	if me.ManaPool.CanPayFor(one, 0, game.ManaSpendForCast(bear)) || me.ManaPool.CanPayFor(one, 0, game.ManaSpendForAbility(bear)) {
		t.Error("the mana pays for a creature spell or an ability")
	}
}

// --- Hadran, Naya Sunseeder ----------------------------------------------

// "Whenever a creature with power 4 or greater enters the battlefield under
// your control, draw a card."
func TestS814HadranDrawsForABigCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Hadran, Naya Sunseeder", "Legendary Creature — Cat Warrior", s814Hadran, false)
	small := effectstest.HandCardForTest(me, "Small", "Creature — Bear", "")
	big := effectstest.HandCardForTest(me, "Big", "Creature — Giant", "")
	theirs := effectstest.HandCardForTest(opp, "Their Big", "Creature — Giant", "")
	for _, c := range []struct {
		p    *game.Player
		id   uuid.UUID
		pow  int
		draw int
	}{{me, small, 3, 0}, {me, big, 4, 1}, {opp, theirs, 6, 0}} {
		g.WithWriteLock(func() {
			for i := range c.p.Hand.Cards {
				if c.p.Hand.Cards[i].InstanceID == c.id {
					c.p.Hand.Cards[i].Power, c.p.Hand.Cards[i].Toughness = c.pow, c.pow
				}
			}
			if _, err := g.PutFromHandOntoBattlefieldForEffect(c.id, game.HandEntryOptions{Controller: c.p.ID}); err != nil {
				t.Fatal(err)
			}
		})
		g.RunStateChecksForTest()
		before := me.Hand.Size()
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Size() - before; got != c.draw {
			t.Errorf("a %d-power creature under %s: drew %d, want %d", c.pow, c.p.Name, got, c.draw)
		}
	}
}

// --- The Knight of Land Drops ----------------------------------------------

// "Knights you control have haste and "At the beginning of your end step, if
// you didn't play a land this turn, you may discard a card, then draw a
// card.""
func TestS814KnightOfLandDropsGrantsHasteToKnights(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	knight := effectstest.B27Push(g, me.ID, "The Knight of Land Drops", "Legendary Creature — Human Knight", s814Knight, "{1}{R}", 1, 1, "R")
	squire := effectstest.B12Creature(g, me.ID, "Squire", "Creature — Human Knight", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Knight", "Creature — Human Knight", 2, 2)
	for id, want := range map[uuid.UUID]bool{knight: true, squire: true, bear: false, theirs: false} {
		if got := effectstest.P1g2HasKeyword(g, id, "haste"); got != want {
			t.Errorf("%v has haste %v, want %v", id, got, want)
		}
	}
}

func s814KnightEndStep(t *testing.T, playLand bool) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.AdvanceToMainOf(t, g, seat)
	effectstest.B27Push(g, me.ID, "The Knight of Land Drops", "Legendary Creature — Human Knight", s814Knight, "{1}{R}", 1, 1, "R")
	if playLand {
		effectstest.PlayLandFromHand(t, g, "Some Land", "")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	return g, me
}

func TestS814KnightOfLandDropsRummagesWithoutALandDrop(t *testing.T) {
	g, me := s814KnightEndStep(t, false)
	pitch := effectstest.HandCardForTest(me, "Pitch Me", "Instant", "")
	effectstest.PassPriorityUntilChoice(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityUntilChoice(t, g)
	hand := me.Hand.Size()
	effectstest.AnswerDiscard(t, g, me.ID, pitch)
	effectstest.Settle(t, g)
	if got := me.Hand.Size(); got != hand {
		t.Errorf("hand %d → %d, want a discard and a draw", hand, got)
	}
	if me.Hand.Contains(pitch) {
		t.Error("the discarded card is still in hand")
	}
}

func TestS814KnightOfLandDropsDoesNothingAfterALandDrop(t *testing.T) {
	g, me := s814KnightEndStep(t, true)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestTriggerPromptFor(g, me.ID); c != nil {
		t.Error("the end-step trigger asked after a land was played")
	}
	if c := effectstest.DiscardChoiceFor(g, me.ID); c != nil {
		t.Error("a discard opened after a land was played")
	}
}
