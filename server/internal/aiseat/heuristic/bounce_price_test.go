package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// bounce_price_test.go covers Config.PriceBounceTempo (#9464, #9477): a
// permanent returned to its owner's hand is worth what its controller
// loses.

func bounceOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceBounceTempo = false
	return heuristic.NewWithConfig(c)
}

func costs(cost string) cardOpt { return func(c *protocol.CardView) { c.ManaCost = cost } }

func counters(kind string, n int) cardOpt {
	return func(c *protocol.CardView) { c.Counters = map[string]int{kind: n} }
}

// entersRowOf gives a permanent an enters trigger that declares pv.
func entersRowOf(pv *protocol.PurposeView) cardOpt {
	return func(c *protocol.CardView) {
		c.Purpose = pv
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Enters: true, Label: "When this creature enters, do a thing."})
	}
}

// jaceMinusBoard is seed 13570700 turn 11 in small: the bot's Jace, the
// Mind Sculptor and seat 1's 22 lands and creatures.
func jaceMinusBoard(t *testing.T, theirLands int, picks ...protocol.CardView) aiseat.Input {
	t.Helper()
	minus := -1
	jace := protocol.CardView{
		InstanceID: cardID(1), Name: "Jace, the Mind Sculptor", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Jace", ManaCost: "{2}{U}{U}", KnownByYou: true, Counters: map[string]int{"loyalty": 5},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 2, LoyaltyCost: &minus, Label: "−1: Return target creature to its owner's hand.", TargetMode: "creature",
			Purpose: &protocol.PurposeView{RemovesByBounce: true},
		}},
	}
	board := append(lands(4), jace)
	for i := range theirLands {
		board = append(board, land(cardID(200+i), 1))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(21), withHandCount(2)), newSeat(2), newSeat(3)},
		withBattlefield(append(board, picks...)...), withTurn(11, 0, "precombat_main"))
	moves := []legal.Move{passMove(0)}
	for _, p := range picks {
		m := legal.Move{Kind: legal.KindActivate, Type: legal.TypeActivateAbility, Player: seatID(0), Label: "Jace -1 at " + p.Name}
		m.Params = mustJSON(t, map[string]any{"source_card_id": jace.InstanceID, "ability_index": 2,
			"targets": []map[string]any{{"kind": "card", "id": p.InstanceID}}})
		moves = append(moves, m)
	}
	return input(0, v, moves...)
}

func ulvenwaldHydra() protocol.CardView {
	return creature(cardID(40), 1, "Ulvenwald Hydra", 22, 22, costs("{4}{G}{G}"), keywords("reach"),
		entersRowOf(&protocol.PurposeView{Lands: 1}))
}

func steelbaneHydra() protocol.CardView {
	return creature(cardID(41), 1, "Steelbane Hydra", 18, 18, costs("{X}{G}{G}"), counters("+1/+1", 18))
}

// #9464's board: the counters are the whole of Steelbane Hydra, and the
// Ulvenwald Hydra comes back next turn for six of 22 lands with a land more.
func TestJaceReturnsTheHydraMadeOfCounters(t *testing.T) {
	in := jaceMinusBoard(t, 22, ulvenwaldHydra(), creature(cardID(42), 1, "Rampant Frogantua", 23, 23, costs("{2}{G}"), keywords("trample")), steelbaneHydra())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Jace -1 at Steelbane Hydra" {
		t.Errorf("chose %q, want the Hydra that is all counters", got)
	}
	if got := chose(t, in, decide(t, bounceOff(), in)); got == "Jace -1 at Steelbane Hydra" {
		t.Errorf("with the switch off it chose %q; the test no longer shows the difference", got)
	}
}

// bounceBoard is the bot's main phase with a removal spell offered at each
// pick, seat 1 on ownerLands lands.
func bounceBoard(t *testing.T, bounce bool, ownerLands int, extra []protocol.CardView, picks ...protocol.CardView) aiseat.Input {
	t.Helper()
	s := spell(cardID(1), 0, "Spell", "{1}{U}")
	s.TypeLine = "Sorcery"
	s.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByBounce: bounce}
	board := append(lands(3), extra...)
	for i := range ownerLands {
		board = append(board, land(cardID(200+i), 1))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(s)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3))},
		withBattlefield(append(board, picks...)...), withTurn(6, 0, "precombat_main"))
	moves := []legal.Move{passMove(0)}
	for _, p := range picks {
		moves = append(moves, castMove(t, 0, s.InstanceID, "Spell at "+p.Name, cardTarget(p.InstanceID)))
	}
	return input(0, v, moves...)
}

// bouncePrices is a pick's price destroyed, bounced, and bounced with the
// switch off.
func bouncePrices(t *testing.T, ownerLands int, pick protocol.CardView, extra ...protocol.CardView) (destroy, bounce, off float64) {
	t.Helper()
	label := "Spell at " + pick.Name
	destroy = rankValue(t, heuristic.New(), bounceBoard(t, false, ownerLands, extra, pick), label)
	in := bounceBoard(t, true, ownerLands, extra, pick)
	return destroy, rankValue(t, heuristic.New(), in, label), rankValue(t, bounceOff(), in, label)
}

// #9477: a nontoken 5/5 for four mana beside eight lands comes back for
// half a turn; it was priced as destroyed.
func TestABounceOfANontokenCreatureIsLessThanRemoval(t *testing.T) {
	d, b, off := bouncePrices(t, 8, creature(cardID(40), 1, "Hill Giant", 5, 5, costs("{3}{R}")))
	if off != d {
		t.Errorf("with the switch off the bounce is %.2f and the destroy %.2f; the test no longer shows the difference", off, d)
	}
	if !(b < 0.8*d && b > 0) {
		t.Errorf("the bounce is %.2f beside a destroy at %.2f, want well under it", b, d)
	}
}

// Its price rises with the share of a turn the recast takes.
func TestABouncesPriceFollowsTheRecast(t *testing.T) {
	last := -100.0
	for _, cost := range []string{"{R}", "{2}{R}", "{4}{R}"} {
		_, b, _ := bouncePrices(t, 8, creature(cardID(40), 1, "Giant "+cost, 5, 5, costs(cost)))
		if b <= last {
			t.Errorf("a 5/5 for %s is worth %.2f, no more than the cheaper one's %.2f", cost, b, last)
		}
		last = b
	}
}

// Guards: these keep the removal price.
func TestBouncesThatKeepTheRemovalPrice(t *testing.T) {
	token := func(c *protocol.CardView) { c.IsToken = true }
	stolen := func(c *protocol.CardView) { c.Owner = seatID(2).String() }
	for name, c := range map[string]struct {
		lands int
		pick  protocol.CardView
	}{
		"a token":                      {8, creature(cardID(40), 1, "Beast", 5, 5, costs(""), token)},
		"a token copy with a cost":     {8, creature(cardID(40), 1, "Copy", 5, 5, costs("{1}{G}"), token)},
		"a whole turn's mana":          {4, creature(cardID(40), 1, "Giant", 5, 5, costs("{4}{R}"))},
		"another player's card":        {8, creature(cardID(40), 1, "Loan", 5, 5, costs("{1}{G}"), stolen)},
		"a land":                       {8, land(cardID(40), 1)},
		"a creature with no mana cost": {8, creature(cardID(40), 1, "Back face", 5, 5, costs(""))},
	} {
		if d, b, _ := bouncePrices(t, c.lands, c.pick); b != d {
			t.Errorf("%s: the bounce is %.2f and the destroy %.2f, want the same", name, b, d)
		}
	}
	// Most of a turn's mana is near it.
	if d, b, _ := bouncePrices(t, 6, creature(cardID(40), 1, "Giant", 5, 5, costs("{4}{R}"))); b < 0.8*d || b > d {
		t.Errorf("a creature that costs five of seven mana is worth %.2f bounced, want near the removal's %.2f", b, d)
	}
}

// The counters and the Aura on it don't come back, and its Equipment has to
// be attached again.
func TestABounceCountsWhatFallsOffThePick(t *testing.T) {
	plain := creature(cardID(40), 1, "Giant", 5, 5, costs("{1}{R}"))
	grown := creature(cardID(40), 1, "Giant", 5, 5, costs("{1}{R}"), counters("+1/+1", 3))
	_, p, pOff := bouncePrices(t, 8, plain)
	_, g, gOff := bouncePrices(t, 8, grown)
	if g <= p {
		t.Errorf("a 5/5 with three counters is worth %.2f bounced, no more than a plain one's %.2f", g, p)
	}
	if gOff != pOff {
		t.Errorf("with the switch off they are %.2f and %.2f; the test no longer shows the difference", gOff, pOff)
	}
	on := func(id string) *protocol.TargetRefView { return &protocol.TargetRefView{Kind: "card", ID: id} }
	aura := protocol.CardView{InstanceID: cardID(60), Name: "Rancor", Owner: seatID(1).String(), Controller: seatID(1).String(),
		TypeLine: "Enchantment — Aura", ManaCost: "{G}", KnownByYou: true, AttachedTo: on(plain.InstanceID)}
	sword := aura
	sword.Name, sword.TypeLine, sword.Purpose = "Sword", "Artifact — Equipment", &protocol.PurposeView{EquipCost: "{2}"}
	for _, a := range []protocol.CardView{aura, sword} {
		if _, with, _ := bouncePrices(t, 8, plain, a); with <= p {
			t.Errorf("with %s on it the 5/5 is worth %.2f bounced, no more than bare at %.2f", a.Name, with, p)
		}
	}
}

// An enters trigger it gets again comes off the price.
func TestABounceGivesTheEntersTriggerAgain(t *testing.T) {
	bare := creature(cardID(40), 1, "Drake", 2, 2, costs("{4}{U}"))
	mulldrifter := creature(cardID(40), 1, "Drake", 2, 2, costs("{4}{U}"), entersRowOf(&protocol.PurposeView{Draws: 2}))
	dB, b, _ := bouncePrices(t, 12, bare)
	dM, m, _ := bouncePrices(t, 12, mulldrifter)
	if (dM - m) <= (dB - b) {
		t.Errorf("a bounce loses %.2f of a drawing creature's price and %.2f of a bare one's, want more", dM-m, dB-b)
	}
}

// A commander is priced by the same share, and never above its cap.
func TestABouncedCommanderIsCastAgainWithoutTax(t *testing.T) {
	for _, lands := range []int{3, 12} {
		d, b, off := bouncePrices(t, lands, creature(cardID(40), 1, "Aurelia", 5, 5, costs("{2}{R}{W}"), commander()))
		if off != d {
			t.Errorf("%d lands: with the switch off the bounce is %.2f and the destroy %.2f; the test no longer shows the difference", lands, off, d)
		}
		if b > d {
			t.Errorf("%d lands: the bounce is %.2f, above the commander's cap %.2f", lands, b, d)
		}
	}
	if d, b, _ := bouncePrices(t, 12, creature(cardID(40), 1, "Aurelia", 5, 5, costs("{W}"), commander())); b >= d {
		t.Errorf("a commander recast for one of thirteen mana is worth %.2f bounced, want under its cap %.2f", b, d)
	}
}

// A commander whose next hit kills the bot keeps its price: it can't attack
// the turn it is cast again.
func TestABounceStillStopsALethalCommander(t *testing.T) {
	killer := creature(cardID(40), 1, "Rafiq", 6, 6, costs("{G}"), commander())
	in := bounceBoard(t, true, 12, nil, killer)
	in.View.Seats[0].CommanderDamage = map[string]int{killer.InstanceID: 15}
	label := "Spell at " + killer.Name
	if on, off := rankValue(t, heuristic.New(), in, label), rankValue(t, bounceOff(), in, label); on != off {
		t.Errorf("a bounce of the commander about to kill the bot is worth %.2f with the switch and %.2f without", on, off)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("chose %q, want the bounce", got)
	}
}

// The bot's own permanent is priced as it was.
func TestABounceOfItsOwnPermanentIsUnchanged(t *testing.T) {
	own := creature(cardID(40), 0, "Own Giant", 5, 5, costs("{3}{R}"))
	in := bounceBoard(t, true, 8, nil, own)
	label := "Spell at " + own.Name
	if on, off := rankValue(t, heuristic.New(), in, label), rankValue(t, bounceOff(), in, label); on != off {
		t.Errorf("a bounce of its own creature is worth %.2f with the switch and %.2f without", on, off)
	}
}

// A trigger's pick (Man-o'-War) goes by the same price: the 6/6 that is six
// counters over the 7/7 its controller casts again for one mana.
func TestAnEntersBouncePicksWhatItsControllerLoses(t *testing.T) {
	src := creature(cardID(5), 0, "Man-o'-War", 2, 2, costs("{2}{U}"))
	src.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Enters: true, Label: "Return target creature to its owner's hand",
		Purpose: &protocol.PurposeView{RemovesByBounce: true}}}
	cheap := creature(cardID(40), 1, "Cheap", 7, 7, costs("{G}"))
	grown := creature(cardID(41), 1, "Grown", 6, 6, costs("{G}"), counters("+1/+1", 6))
	board := append(lands(3), src, cheap, grown)
	for i := range 8 {
		board = append(board, land(cardID(200+i), 1))
	}
	choice := uint64(77)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}, withBattlefield(board...), withTurn(6, 0, "precombat_main"))
	v.PendingChoices = []protocol.PendingChoiceView{{ID: fmt.Sprint(choice), Kind: "pick_target", Chooser: seatID(0).String(), Source: src.InstanceID,
		PickTarget: &protocol.LegalTargetsView{Cards: []string{cheap.InstanceID, grown.InstanceID}}}}
	pick := func(c protocol.CardView) legal.Move {
		return legal.Move{Kind: legal.KindChoice, Type: legal.TypeResolveChoice, Player: seatID(0), Label: "Pick " + c.Name,
			Params: mustJSON(t, map[string]any{"choice_id": fmt.Sprint(choice), "target": map[string]any{"kind": "card", "id": c.InstanceID}})}
	}
	in := input(0, v, pick(cheap), pick(grown))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pick Grown" {
		t.Errorf("chose %q, want the creature made of counters", got)
	}
	if got := chose(t, in, decide(t, bounceOff(), in)); got != "Pick Cheap" {
		t.Errorf("with the switch off it chose %q; the test no longer shows the difference", got)
	}
}

// bounceTheAttackers is the declare blockers step of an opponent's turn: a
// 5/5 for one mana with bounce unblocked at the bot on life, and a 2/2 the
// bot blocks.
func bounceTheAttackers(t *testing.T, step string, life int) aiseat.Input {
	t.Helper()
	open := creature(cardID(40), 1, "Open", 5, 5, costs("{G}"), attacking(0))
	blocked := creature(cardID(41), 1, "Blocked", 2, 2, costs("{G}"), attacking(0))
	wall := creature(cardID(42), 0, "Wall", 0, 4, blocking(blocked.InstanceID))
	s := spell(cardID(1), 0, "Unsummon", "{U}")
	s.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByBounce: true}
	board := append(lands(1), open, blocked, wall)
	for i := range 12 {
		board = append(board, land(cardID(200+i), 1))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(s), withLife(life)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))},
		withBattlefield(board...), withTurn(9, 1, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, s.InstanceID, "Bounce Open", cardTarget(open.InstanceID)),
		castMove(t, 0, s.InstanceID, "Bounce Blocked", cardTarget(blocked.InstanceID)))
}

// The attacker whose damage kills the bot is worth its whole removal price.
func TestABounceStillStopsTheAttackerThatKills(t *testing.T) {
	for _, step := range []string{"declare_attackers", "declare_blockers"} {
		in := bounceTheAttackers(t, step, 5)
		on, off := rankValue(t, heuristic.New(), in, "Bounce Open"), rankValue(t, bounceOff(), in, "Bounce Open")
		if on < off {
			t.Errorf("%s: a bounce of the attacker about to kill the bot is worth %.2f with the switch and %.2f without", step, on, off)
		}
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Bounce Open" {
			t.Errorf("%s: chose %q, want the attacker that kills", step, got)
		}
	}
}

// A bounce of the only blocker still finds the kill.
func TestABounceStillClearsTheLastBlocker(t *testing.T) {
	blocker := creature(cardID(40), 1, "Wall", 2, 5, costs("{G}"))
	in := bounceBoard(t, true, 12, []protocol.CardView{creature(cardID(20), 0, "Ogre", 5, 5)}, blocker,
		creature(cardID(41), 2, "Titan", 8, 8, costs("{6}{G}{G}")))
	in.View.Seats[1].Life = 5
	in.View.Seats[0].Hand.Cards[0].ManaCost = "{1}{R}"
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Spell at Wall" {
		t.Errorf("chose %q (%s), want the blocker in the way of lethal", got, d.Reason)
	}
}
