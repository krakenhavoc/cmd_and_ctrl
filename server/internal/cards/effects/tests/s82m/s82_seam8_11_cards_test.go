package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// s82_seam8_11_cards_test.go — S82 seam S8-11 (outside the game II), the
// cards of batch g023.

func s8x11Playtest(name, typeLine, cost string) game.Card {
	c := effectstest.OutsideCard(name, typeLine)
	c.ManaCost = cost
	c.Printed = &game.PrintedFacts{SetCode: "mb2", PromoTypes: []string{"playtest"}}
	return c
}

func s8x11Plain(name, typeLine, cost string) game.Card {
	c := effectstest.OutsideCard(name, typeLine)
	c.ManaCost = cost
	return c
}

func s8x11ToMain(t *testing.T, g *game.Game) {
	t.Helper()
	for g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
}

// Playtest Wish opens a playtest card from the sideboard, paid with mana of
// any type, once, and nothing that is not a playtest card.
func TestPlaytestWishPlaysAPlaytestCardWithAnyMana(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2,
		s8x11Playtest("Playtest Bear", "Creature — Bear", "{G}"),
		s8x11Playtest("Playtest Elk", "Creature — Elk", "{G}"),
		s8x11Plain("Plain Bear", "Creature — Bear", "{G}"))
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "Playtest Wish", "Sorcery", "42ca6a59-cef4-4701-9a69-79dc1a70a655", nil)
	effectstest.PassPriorityAroundTable(t, g)

	if err := g.CastSpell(me.ID, effectstest.SideCardID(me, "Plain Bear"), game.CastSpellParams{FromZone: "outside", Strict: true}); err == nil {
		t.Fatal("a card that is not a playtest card was cast through Playtest Wish")
	}
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	bear := effectstest.SideCardID(me, "Playtest Bear")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{FromZone: "outside", Strict: true}); err != nil {
		t.Fatalf("the playtest card was not cast with colorless mana for {G}: %v", err)
	}
	if !g.Stack.Contains(bear) {
		t.Fatal("the playtest card is not on the stack")
	}
	effectstest.PassPriorityAroundTable(t, g)
	me.ManaPool.AddMana(game.ManaToken{Color: "G"})
	if err := g.CastSpell(me.ID, effectstest.SideCardID(me, "Playtest Elk"), game.CastSpellParams{FromZone: "outside", Strict: true}); err == nil {
		t.Error("Playtest Wish played a second card")
	}
}

// s8x11Cast puts a catalog permanent card in the active player's hand, casts
// it for free in the main phase and resolves it.
func s8x11Cast(t *testing.T, g *game.Game, name, typeLine, oracle string, power, toughness int) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: power, Toughness: toughness, Owner: me.ID, Controller: me.ID})
	s8x11ToMain(t, g)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

const (
	s8x11Fear    = "de31dc5e-e8ec-40ff-bcd2-9c9a5f000144"
	s8x11Arbiter = "3726f4c5-c815-4368-abe4-e6463aea9e94"
	s8x11Shell   = "d7125892-71f2-4baa-ba2f-065b2595eb8f"
	s8x11Kids    = "416151f2-8913-4b6e-bc66-134f07da92ac"
)

// Fear of the Unknown's cast trigger exiles the chosen playtest card face up
// and lets its owner cast it from exile with mana of any type; a card that is
// not a playtest card is not offered.
func TestFearOfTheUnknownExilesAPlaytestCardToCast(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2,
		s8x11Playtest("Playtest Bear", "Creature — Bear", "{G}"),
		s8x11Plain("Plain Bear", "Creature — Bear", "{G}"))
	me := g.Seats[0]
	s8x11ToMain(t, g)
	fear := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: fear, Name: "Fear of the Unknown", TypeLine: "Enchantment Creature — Nightmare",
		OracleID: s8x11Fear, Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, fear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast Fear of the Unknown: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g) // the cast trigger resolves above the spell
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatalf("no playtest pick: %+v", g.PendingChoices)
	}
	if got := effectstest.CandidateNames(g, c); !effectstest.EqualNames(got, []string{"Playtest Bear"}) {
		t.Fatalf("candidates %v, want only the playtest card", got)
	}
	if c.ChooseMin != 1 {
		t.Errorf("the pick may be declined (min %d): \"choose\" is not \"you may\"", c.ChooseMin)
	}
	bear := effectstest.SideCardID(me, "Playtest Bear")
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if !g.Exile.Contains(bear) || me.Sideboard.Contains(bear) {
		t.Fatal("the playtest card did not go from outside the game to exile")
	}
	if !g.Stack.Contains(fear) {
		t.Fatal("Fear of the Unknown is no longer on the stack")
	}
	effectstest.PassPriorityAroundTable(t, g) // Fear resolves
	me.ManaPool.AddMana(game.ManaToken{Color: "C"})
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("the exiled card was not cast with colorless mana for {G}: %v", err)
	}
	if !g.Stack.Contains(bear) {
		t.Error("the exiled card is not on the stack")
	}
}

// With no playtest card outside the game, the trigger asks nothing.
func TestFearOfTheUnknownWithNoPlaytestCardAsksNothing(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2, s8x11Plain("Plain Bear", "Creature — Bear", "{G}"))
	me := g.Seats[0]
	s8x11ToMain(t, g)
	fear := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: fear, Name: "Fear of the Unknown", TypeLine: "Enchantment Creature — Nightmare",
		OracleID: s8x11Fear, Power: 6, Toughness: 6, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, fear, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast Fear of the Unknown: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LatestChooseCardsFor(g, me.ID); c != nil {
		t.Fatalf("a pick went up with no playtest card: %+v", c)
	}
	if len(g.Exile.Cards) != 0 {
		t.Error("something was exiled")
	}
}

// Wizened Arbiter exchanges a revealed white card with a card in the hand:
// one comes in, the other goes outside the game. Only white cards are
// offered.
func TestWizenedArbiterExchangesAWhiteCardWithAHandCard(t *testing.T) {
	white := s8x11Plain("Swords", "Instant", "{W}")
	white.Colors = []string{"W"}
	g := effectstest.NewSideboardCatalogGame(t, 2, white, s8x11Plain("Shock", "Instant", "{R}"))
	me, opp := g.Seats[0], g.Seats[1]
	s8x11Cast(t, g, "Wizened Arbiter", "Creature — Human Soldier Wizard", s8x11Arbiter, 2, 1)
	effectstest.PassPriorityAroundTable(t, g) // the enters trigger
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatalf("no reveal pick: %+v", g.PendingChoices)
	}
	if got := effectstest.CandidateNames(g, c); !effectstest.EqualNames(got, []string{"Swords"}) {
		t.Fatalf("candidates %v, want only the white card", got)
	}
	swords := effectstest.SideCardID(me, "Swords")
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{swords}); err != nil {
		t.Fatalf("reveal: %v", err)
	}
	if sc := findSide(me, swords); sc == nil || !sc.IsKnownTo(opp.ID) {
		t.Error("the white card was not revealed to the table")
	}
	h := effectstest.LatestChooseCardsFor(g, me.ID)
	if h == nil {
		t.Fatal("no hand pick for the exchange")
	}
	given := me.Hand.Cards[0].InstanceID
	if err := g.ResolveChooseCards(h.ID, me.ID, []uuid.UUID{given}); err != nil {
		t.Fatalf("exchange: %v", err)
	}
	if !me.Hand.Contains(swords) || me.Sideboard.Contains(swords) {
		t.Error("the revealed card did not come into the hand")
	}
	if me.Hand.Contains(given) || !me.Sideboard.Contains(given) {
		t.Error("the hand card did not go outside the game")
	}
}

// Declining the reveal moves nothing.
func TestWizenedArbiterDeclineMovesNothing(t *testing.T) {
	white := s8x11Plain("Swords", "Instant", "{W}")
	white.Colors = []string{"W"}
	g := effectstest.NewSideboardCatalogGame(t, 2, white)
	me := g.Seats[0]
	hand := len(me.Hand.Cards)
	s8x11Cast(t, g, "Wizened Arbiter", "Creature — Human Soldier Wizard", s8x11Arbiter, 2, 1)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatal("no reveal pick")
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, nil); err != nil {
		t.Fatal(err)
	}
	if effectstest.LatestChooseCardsFor(g, me.ID) != nil {
		t.Error("a hand pick went up after the reveal was declined")
	}
	if len(me.Hand.Cards) != hand || len(me.SideboardCards()) != 1 {
		t.Error("something moved")
	}
}

func findSide(p *game.Player, id uuid.UUID) *game.Card {
	for i := range p.Sideboard.Cards {
		if p.Sideboard.Cards[i].InstanceID == id {
			return &p.Sideboard.Cards[i]
		}
	}
	return nil
}

// Compleated Clone Shell looks at four random sideboard cards, exiles one
// face down linked to itself, and when it dies turns it face up and offers
// a free cast of it.
func TestCompleatedCloneShellImprintsFromTheSideboardAndCastsItWhenItDies(t *testing.T) {
	side := []game.Card{
		s8x11Plain("Big Spell", "Sorcery", "{9}"),
		s8x11Plain("Two", "Sorcery", "{9}"),
		s8x11Plain("Three", "Sorcery", "{9}"),
		s8x11Plain("Four", "Sorcery", "{9}"),
		s8x11Plain("Five", "Sorcery", "{9}"),
	}
	g := effectstest.NewSideboardCatalogGame(t, 2, side...)
	me, opp := g.Seats[0], g.Seats[1]
	shell := s8x11Cast(t, g, "Compleated Clone Shell", "Artifact Creature — Phyrexian Shapeshifter", s8x11Shell, 3, 3)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatalf("no imprint pick: %+v", g.PendingChoices)
	}
	if len(c.ChooseCards) != 4 || c.ChooseMin != 1 {
		t.Fatalf("the pick offers %d cards (min %d), want four random cards and one required", len(c.ChooseCards), c.ChooseMin)
	}
	pick := c.ChooseCards[0]
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{pick}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var ex *game.Card
	for i := range g.Exile.Cards {
		if g.Exile.Cards[i].InstanceID == pick {
			ex = &g.Exile.Cards[i]
		}
	}
	if ex == nil || !ex.FaceDown {
		t.Fatalf("the picked card is not face down in exile: %+v", ex)
	}
	if ex.IsKnownTo(opp.ID) || !ex.IsKnownTo(me.ID) {
		t.Error("the imprinted card is not seen by its exiler alone")
	}
	if len(me.SideboardCards()) != 4 {
		t.Errorf("%d cards left outside the game, want 4", len(me.SideboardCards()))
	}
	effectstest.KillCreature(t, g, me.ID, shell)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.MustResolutionCastOffer(t, g, me.ID, effectstest.ResolutionCastOfferFor(g, me.ID).MayCastKeyword, pick)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, pick, game.CastSpellParams{}); err != nil {
		t.Fatalf("the free cast of the imprinted {9} card: %v", err)
	}
	if !g.Stack.Contains(pick) {
		t.Error("the imprinted card was not cast")
	}
}

// The Charitable Kids gifts a nonland card from outside the game: the
// opponent owns it and may cast it free, and the gift trigger draws, gains
// 2 life and puts two +1/+1 counters on the Kids.
func TestTheCharitableKidsGiftsACardAndRewardsTheGiver(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2,
		s8x11Plain("Big Bear", "Creature — Bear", "{9}"),
		s8x11Plain("Forest", "Land", ""))
	me, opp := g.Seats[0], g.Seats[1]
	kids := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: kids, Name: "The Charitable Kids", TypeLine: "Legendary Creature — Human Advisor",
		OracleID: s8x11Kids, Power: 2, Toughness: 6, Owner: me.ID, Controller: me.ID})
	g.Battlefield.PushTop(func() game.Card {
		c, _ := me.Hand.Remove(kids)
		return c
	}())
	// Advance into precombat main: the beginning-of-main trigger.
	s8x11ToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatalf("no gift pick: %+v", g.PendingChoices)
	}
	if got := effectstest.CandidateNames(g, c); !effectstest.EqualNames(got, []string{"Big Bear"}) {
		t.Fatalf("candidates %v, want only the nonland card", got)
	}
	bear := effectstest.SideCardID(me, "Big Bear")
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatal(err)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	if opp.Sideboard == nil || !opp.Sideboard.Contains(bear) || me.Sideboard.Contains(bear) {
		t.Fatal("the card did not become the opponent's")
	}
	if c := findSide(opp, bear); c.Owner != opp.ID {
		t.Errorf("owner %v, want the recipient", c.Owner)
	}
	// The recipient casts the {9} card free from their own container while the
	// ability resolves (#9256); the gift trigger waits.
	life, hand := me.Life, len(me.Hand.Cards)
	offer := effectstest.MustResolutionCastOffer(t, g, opp.ID, game.MayCastKeywordFreeCast, bear)
	if offer.DeclineLabel != "Leave it outside the game" {
		t.Errorf("decline label %q", offer.DeclineLabel)
	}
	for _, s := range g.Seats {
		pc := protocol.ViewOfGameFor(g, s.ID.String()).PendingChoices[0]
		if got := len(pc.Options) > 0 && pc.Options[0].Name == "Big Bear"; !got && s.ID == opp.ID {
			t.Errorf("the recipient's prompt does not name the card: %+v", pc.Options)
		} else if got && s.ID != opp.ID && s.ID != me.ID {
			t.Error("a bystander's prompt names a card outside the game")
		}
	}
	g = effectstest.RestoreRoundTrip(t, g, true)
	me, opp = g.PlayerByIDForEffect(me.ID), g.PlayerByIDForEffect(opp.ID)
	if err := effectstest.CastThroughResolutionCast(t, g, opp.ID, bear, game.CastSpellParams{FromZone: "outside", Strict: true}); err != nil {
		t.Fatalf("the recipient's free cast: %v", err)
	}
	effectstest.CastInsideTheResolution(t, g, bear)
	if c, ok := g.LookupCardForEffect(bear); !ok || c.Owner != opp.ID || c.Controller != opp.ID {
		t.Errorf("the gifted spell is %+v", c)
	}
	effectstest.PassPriorityAroundTable(t, g) // the gift trigger
	effectstest.PassPriorityAroundTable(t, g) // the gifted spell
	if me.Life != life+2 || len(me.Hand.Cards) != hand+1 {
		t.Errorf("life %d (want %d), hand %d (want %d)", me.Life, life+2, len(me.Hand.Cards), hand+1)
	}
	for _, bc := range g.Battlefield.Cards {
		if bc.InstanceID == kids && bc.Counters[game.CounterPlusOne] != 2 {
			t.Errorf("the Kids have %d +1/+1 counters, want 2", bc.Counters[game.CounterPlusOne])
		}
	}
}

// Declined, the gifted card stays the recipient's, outside the game, and can't
// be cast later. The gift was given, so its trigger still resolves (#9256).
func TestTheCharitableKidsDeclinedGiftCannotBeCastLater(t *testing.T) {
	g := effectstest.NewSideboardCatalogGame(t, 2, s8x11Plain("Big Bear", "Creature — Bear", "{9}"))
	me, opp := g.Seats[0], g.Seats[1]
	g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "The Charitable Kids", TypeLine: "Legendary Creature — Human Advisor",
		OracleID: s8x11Kids, Power: 2, Toughness: 6, Owner: me.ID, Controller: me.ID})
	s8x11ToMain(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	bear := effectstest.SideCardID(me, "Big Bear")
	if err := g.ResolveChooseCards(effectstest.LatestChooseCardsFor(g, me.ID).ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatal(err)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	life := me.Life
	effectstest.DeclineResolutionCast(t, g, opp.ID)
	if len(opp.CastPermissions) != 0 {
		t.Errorf("a permission lingers: %+v", opp.CastPermissions)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(opp.ID, bear, game.CastSpellParams{FromZone: "outside", Strict: true}); err == nil {
		t.Error("the declined card was cast later")
	}
	if !opp.Sideboard.Contains(bear) {
		t.Error("the gifted card is not the recipient's")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 {
		t.Errorf("life %d, want %d from the gift trigger", me.Life, life+2)
	}
}
