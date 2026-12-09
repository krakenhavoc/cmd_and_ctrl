package testsru

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap11_k014_test.go — S82 GAP11 batch k014 (#6479): Davriel, Soul
// Broker, with its S11-15 piece (the offers and conditions of its −2). Each
// test plays the real catalog entry.

const k014Davriel = "22b5721d-c187-4e0f-b752-52c2a26f3505"

func k014Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var out game.Card
	var ok bool
	g.ReadSnapshot(func() { out, ok = g.LookupCardForEffect(id) })
	return out, ok
}

func k014Walker(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushCatalogWalkerWithLine(g, owner, "Davriel, Soul Broker", "Legendary Planeswalker — Davriel", k014Davriel, 4)
}

func k014Activate(t *testing.T, g *game.Game, me *game.Player, walker uuid.UUID, idx int, targets ...game.TargetRef) {
	t.Helper()
	if err := g.ActivateCatalogAbility(me.ID, walker, idx, game.ActivateAbilityParams{Targets: targets}); err != nil {
		t.Fatalf("activate ability %d: %v", idx, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// k014Pick answers the open option pick with the option starting `prefix`,
// reporting false when it was not among the three shown.
func k014Pick(t *testing.T, g *game.Game, chooser uuid.UUID, prefix string) bool {
	t.Helper()
	pick := effectstest.LatestOptionPickFor(g, chooser)
	if pick == nil {
		t.Fatalf("no option pick: %+v", g.PendingChoices)
	}
	if len(pick.PickOptions) != 3 {
		t.Fatalf("%d options shown, want three", len(pick.PickOptions))
	}
	for i, o := range pick.PickOptions {
		if strings.HasPrefix(o.Label, prefix) {
			effectstest.AnswerOptionPick(t, g, chooser, i)
			return true
		}
	}
	return false
}

// k014Run activates the −2 in fresh games until `offer` and then
// `condition` are among the three shown, picks both, and hands back the
// game. setup runs on each fresh game before the activation.
func k014Run(t *testing.T, offer, condition string, setup func(g *game.Game, me, opp *game.Player)) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	for range 200 {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		if setup != nil {
			setup(g, me, opp)
		}
		walker := k014Walker(g, me.ID)
		k014Activate(t, g, me, walker, 1)
		if !k014Pick(t, g, me.ID, offer) {
			continue
		}
		if !k014Pick(t, g, me.ID, condition) {
			continue
		}
		return g, me, opp, walker
	}
	t.Fatalf("never shown both %q and %q in 200 games", offer, condition)
	return nil, nil, nil, uuid.Nil
}

func k014Emblems(g *game.Game, who uuid.UUID) []string {
	var out []string
	for _, e := range effectstest.EmblemsOf(g, who) {
		out = append(out, e.Text)
	}
	return out
}

func TestK014DavrielIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, k014Davriel, "Davriel, Soul Broker")
}

// The offers are three of eight and the conditions three of eight, and
// different activations show different sets.
func TestK014DavrielShowsThreeOfEightAtRandom(t *testing.T) {
	seen := map[string]bool{}
	for range 12 {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		k014Activate(t, g, me, k014Walker(g, me.ID), 1)
		pick := effectstest.LatestOptionPickFor(g, me.ID)
		if pick == nil || len(pick.PickOptions) != 3 {
			t.Fatalf("the offers are not three: %+v", pick)
		}
		var labels []string
		for _, o := range pick.PickOptions {
			labels = append(labels, o.Label)
		}
		seen[strings.Join(labels, "|")] = true
	}
	if len(seen) < 2 {
		t.Errorf("the same three offers every time: %v", seen)
	}
}

// Draw three cards, then lose 6 life; Davriel pays 2 loyalty.
func TestK014DavrielDrawThreeLoseSix(t *testing.T) {
	var hand, life int
	g, me, _, walker := k014Run(t, "Draw three cards.", "You lose 6 life.", func(_ *game.Game, me, _ *game.Player) {
		hand, life = me.Hand.Size(), me.Life
	})
	if got := me.Hand.Size(); got != hand+3 {
		t.Errorf("hand %d, want %d", got, hand+3)
	}
	if me.Life != life-6 {
		t.Errorf("life %d, want %d", me.Life, life-6)
	}
	if c, _ := k014Card(g, walker); c.Counters[game.CounterLoyalty] != 2 {
		t.Errorf("Davriel has %d loyalty, want 2", c.Counters[game.CounterLoyalty])
	}
}

// Conjure a Manor Guardian into an empty hand, then exile two cards from
// the hand: only the Guardian is there, so each opponent draws one card.
func TestK014DavrielConjureThenExileShortfall(t *testing.T) {
	opps := map[uuid.UUID]int{}
	g, me, _, _ := k014Run(t, "Conjure a Manor Guardian", "Exile two cards from your hand.", func(g *game.Game, me, _ *game.Player) {
		g.WithWriteLock(func() { me.Hand.Cards = nil })
		for _, p := range g.Seats {
			if p.ID != me.ID {
				opps[p.ID] = p.Hand.Size()
			}
		}
	})
	if me.Hand.Size() != 0 {
		t.Errorf("hand %d after exiling, want 0", me.Hand.Size())
	}
	exiled := false
	for _, c := range g.Exile.Cards {
		exiled = exiled || c.Name == "Manor Guardian"
	}
	if !exiled {
		t.Error("the conjured Manor Guardian was not exiled")
	}
	for _, p := range g.Seats {
		if n, ok := opps[p.ID]; ok && p.Hand.Size() != n+1 {
			t.Errorf("an opponent has %d cards, want %d (one drawn for the shortfall)", p.Hand.Size(), n+1)
		}
	}
}

// With more than two cards you choose the two exiled, and nobody draws.
func TestK014DavrielExileTwoIsYourChoice(t *testing.T) {
	var keep uuid.UUID
	opps := map[uuid.UUID]int{}
	g, me, _, _ := k014Run(t, "Draw three cards.", "Exile two cards from your hand.", func(g *game.Game, me, _ *game.Player) {
		for _, p := range g.Seats {
			if p.ID != me.ID {
				opps[p.ID] = p.Hand.Size()
			}
		}
	})
	c := effectstest.Cmdr2WaitForChooseCards(t, g, me.ID)
	keep = me.Hand.Cards[0].InstanceID
	var two []uuid.UUID
	for _, h := range me.Hand.Cards[1:3] {
		two = append(two, h.InstanceID)
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, two); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	for _, id := range two {
		if got, ok := k014Card(g, id); !ok || !g.Exile.Contains(got.InstanceID) {
			t.Errorf("a chosen card was not exiled")
		}
	}
	if !me.Hand.Contains(keep) {
		t.Error("an unchosen card left the hand")
	}
	for _, p := range g.Seats {
		if n, ok := opps[p.ID]; ok && p.Hand.Size() != n {
			t.Errorf("an opponent drew though two cards were exiled")
		}
	}
}

func k014Creature(g *game.Game, owner uuid.UUID, name, cost string, p, tough int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Bear",
		ManaCost: cost, Power: p, Toughness: tough, PrintedPTKnown: true, Owner: owner, Controller: owner})
}

func k014Graveyard(g *game.Game, p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost,
			Power: 2, Toughness: 2, PrintedPTKnown: true, Owner: p.ID, Controller: p.ID})
	})
	return id
}

// Two random creature cards come back and are perpetually +1/+1; the land
// stays. Then each creature you don't control perpetually gets +1/+1, and
// yours does not.
func TestK014DavrielReturnTwoRandomThenOpponentsGrow(t *testing.T) {
	var land, mine, theirs uuid.UUID
	var creatures []uuid.UUID
	g, me, _, _ := k014Run(t, "Return two random creature cards", "Each creature you don't control", func(g *game.Game, me, opp *game.Player) {
		creatures = []uuid.UUID{
			k014Graveyard(g, me, "Bear A", "Creature — Bear", "{1}{G}"),
			k014Graveyard(g, me, "Bear B", "Creature — Bear", "{1}{G}"),
			k014Graveyard(g, me, "Bear C", "Creature — Bear", "{1}{G}"),
		}
		land = k014Graveyard(g, me, "Forest", "Basic Land — Forest", "")
		mine = k014Creature(g, me.ID, "My Bear", "{1}{G}", 2, 2)
		theirs = k014Creature(g, opp.ID, "Their Bear", "{1}{G}", 2, 2)
	})
	back := 0
	for _, id := range creatures {
		if me.Hand.Contains(id) {
			back++
			if c, _ := k014Card(g, id); c.Effective().Power != 3 || c.Effective().Toughness != 3 {
				t.Errorf("a returned creature card is %d/%d, want 3/3", c.Effective().Power, c.Effective().Toughness)
			}
		}
	}
	if back != 2 {
		t.Errorf("%d creature cards returned, want 2", back)
	}
	if me.Hand.Contains(land) {
		t.Error("the land came back")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 3 || tough != 3 {
		t.Errorf("the opponent's creature is %d/%d, want 3/3", p, tough)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, mine); p != 2 {
		t.Errorf("your creature grew to power %d", p)
	}
}

// The creature card with the highest mana value comes back onto the
// battlefield; then two permanents are sacrificed.
func TestK014DavrielHighestManaValueThenSacrificeTwo(t *testing.T) {
	var small, big uuid.UUID
	var a, b uuid.UUID
	g, me, _, walker := k014Run(t, "Return a random creature card with the highest", "Sacrifice two permanents.", func(g *game.Game, me, _ *game.Player) {
		small = k014Graveyard(g, me, "Small", "Creature — Bear", "{1}{G}")
		big = k014Graveyard(g, me, "Big", "Creature — Bear", "{4}{G}")
		a = k014Creature(g, me.ID, "Fodder A", "{G}", 1, 1)
		b = k014Creature(g, me.ID, "Fodder B", "{G}", 1, 1)
	})
	if !g.Battlefield.Contains(big) {
		t.Fatal("the mana value 5 creature is not on the battlefield")
	}
	if g.Battlefield.Contains(small) {
		t.Error("the smaller creature came back")
	}
	effectstest.AnswerSacrifice(t, g, me.ID, a)
	effectstest.AnswerSacrifice(t, g, me.ID, b)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("the two chosen permanents are still on the battlefield")
	}
	if !g.Battlefield.Contains(walker) || !g.Battlefield.Contains(big) {
		t.Error("a permanent that was not chosen was sacrificed")
	}
	_ = me
}

// The +2/+0 emblem and the -1/-0 emblem: your creature is +1/+0.
func TestK014DavrielPowerEmblems(t *testing.T) {
	var bear, theirs uuid.UUID
	g, me, _, _ := k014Run(t, "You get an emblem with \"Creatures you control get +2/+0.", "You get an emblem with \"Creatures you control get -1/-0.", func(g *game.Game, me, opp *game.Player) {
		bear = k014Creature(g, me.ID, "Bear", "{1}{G}", 2, 2)
		theirs = k014Creature(g, opp.ID, "Their Bear", "{1}{G}", 2, 2)
	})
	if n := len(k014Emblems(g, me.ID)); n != 2 {
		t.Fatalf("%d emblems, want 2", n)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 2 {
		t.Errorf("your Bear is %d/%d, want 3/2", p, tough)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 2 {
		t.Errorf("the opponent's Bear has power %d, want 2", p)
	}
}

// The {B}-less and the {B}-more emblems.
func TestK014DavrielCostEmblems(t *testing.T) {
	g, me, _, _ := k014Run(t, "You get an emblem with \"Spells you cast cost {B} less", "You get an emblem with \"Spells you cast cost {B} more", nil)
	got := strings.Join(k014Emblems(g, me.ID), "|")
	if !strings.Contains(got, "cost {B} less") || !strings.Contains(got, "cost {B} more") {
		t.Errorf("emblems %q", got)
	}
}

// One {B}-less emblem: a {1}{B} sorcery and a {2} sorcery each cast for one
// colourless mana (CR 118.7b), and a {2}{B} one does not.
func TestK014DavrielCostsBLess(t *testing.T) {
	g, me, _, _ := k014Run(t, "You get an emblem with \"Spells you cast cost {B} less", "You lose 6 life.", nil)
	for _, c := range []struct {
		cost string
		ok   bool
	}{{"{1}{B}", true}, {"{2}", true}, {"{2}{B}", false}} {
		g.WithWriteLock(func() { me.ManaPool = nil })
		effectstest.B06AddMana(me, "C")
		id := effectstest.HandCardFull(me, "Probe "+c.cost, "Sorcery", c.cost, "", nil)
		err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
		if (err == nil) != c.ok {
			t.Errorf("a %s sorcery with one colourless mana: cast error %v, want ok=%v", c.cost, err, c.ok)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
}

// The Davriel-planeswalkers emblem gives Davriel "+2: Draw a card."; the
// draw emblem exiles the top two cards of the library on each draw.
func TestK014DavrielGrantAndDrawExile(t *testing.T) {
	g, me, _, walker := k014Run(t, "You get an emblem with \"Davriel planeswalkers", "You get an emblem with \"Whenever you draw a card, exile", nil)
	effectstest.GrantedLoyaltyRow(t, g, walker, "+2: Draw a card.")
	lib, exile := me.Library.Size(), g.Exile.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("DrawCard: %v", err)
	}
	effectstest.MonSettle(t, g)
	if got := me.Library.Size(); got != lib-3 {
		t.Errorf("library %d after a draw, want %d", got, lib-3)
	}
	if got := g.Exile.Size(); got != exile+2 {
		t.Errorf("exile %d, want %d", got, exile+2)
	}
}

// The draw emblem gains 2 life per card; the upkeep emblem loses 1 life for
// each creature you control.
func TestK014DavrielDrawGainAndUpkeepLoss(t *testing.T) {
	g, me, _, _ := k014Run(t, "You get an emblem with \"Whenever you draw a card, you gain 2", "You get an emblem with \"At the beginning of your upkeep", func(g *game.Game, me, _ *game.Player) {
		k014Creature(g, me.ID, "Bear A", "{1}{G}", 2, 2)
		k014Creature(g, me.ID, "Bear B", "{1}{G}", 2, 2)
	})
	life := me.Life
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("DrawCard: %v", err)
	}
	effectstest.MonSettle(t, g)
	if me.Life != life+2 {
		t.Fatalf("life %d after a draw, want %d", me.Life, life+2)
	}
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToMainOf(t, g, (seat+1)%len(g.Seats))
	life = me.Life
	effectstest.AdvanceToMainOf(t, g, seat)
	// Upkeep: lose 2 (two creatures; Davriel is not one). Draw step: gain 2.
	if me.Life != life {
		t.Errorf("life %d at your next main phase, want %d (-2 at upkeep, +2 for the draw)", me.Life, life)
	}
}

// −3: target creature an opponent controls perpetually gets -3/-3.
func TestK014DavrielMinusThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := k014Creature(g, opp.ID, "Big", "{4}", 5, 5)
	walker := k014Walker(g, me.ID)
	k014Activate(t, g, me, walker, 2, game.TargetRef{Kind: game.TargetCard, ID: big})
	if p, tough := effectstest.EffectivePTOf(t, g, big); p != 2 || tough != 2 {
		t.Errorf("the target is %d/%d, want 2/2", p, tough)
	}
	mine := k014Creature(g, me.ID, "Mine", "{4}", 5, 5)
	walker2 := k014Walker(g, me.ID)
	err := g.ActivateCatalogAbility(me.ID, walker2, 2, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: mine}}})
	if err == nil {
		t.Error("the −3 targeted a creature you control")
	}
}

// +1: until your next turn, an opponent attacking you discards a card; one
// with an empty hand sacrifices an attacking creature instead.
func TestK014DavrielPlusOne(t *testing.T) {
	for _, empty := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		seat := g.Turn.ActiveSeat
		me := g.Seats[seat]
		opp := g.Seats[(seat+1)%len(g.Seats)]
		attacker := k014Creature(g, opp.ID, "Raider", "{1}{R}", 2, 2)
		walker := k014Walker(g, me.ID)
		k014Activate(t, g, me, walker, 0)
		if c, _ := k014Card(g, walker); c.Counters[game.CounterLoyalty] != 5 {
			t.Fatalf("Davriel has %d loyalty after +1, want 5", c.Counters[game.CounterLoyalty])
		}
		effectstest.AdvanceToMainOf(t, g, (seat+1)%len(g.Seats))
		if empty {
			g.WithWriteLock(func() { opp.Hand.Cards = nil })
		}
		hand := opp.Hand.Size()
		effectstest.DeclareAttack(t, g, me.ID, attacker)
		effectstest.PassPriorityAroundTable(t, g)
		if !empty {
			if effectstest.DiscardOwed(g, opp.ID) != 1 {
				t.Fatalf("the attacking opponent owes no discard: %+v", g.PendingChoices)
			}
			effectstest.DiscardFromHand(t, g, opp.ID)
			if opp.Hand.Size() != hand-1 {
				t.Errorf("the opponent's hand is %d, want %d", opp.Hand.Size(), hand-1)
			}
			if !g.Battlefield.Contains(attacker) {
				t.Error("the attacker was sacrificed though a card could be discarded")
			}
			continue
		}
		effectstest.AnswerSacrifice(t, g, opp.ID, attacker)
		if g.Battlefield.Contains(attacker) {
			t.Error("an opponent with no cards in hand did not sacrifice the attacker")
		}
	}
}
