package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_payoff_test.go is #6984's Config.PriceSacrificePayoffs: an
// optional "you may sacrifice X. When you do, <payoff>" prompt is priced
// as the payoff less X. Each test also checks the old answer, "choose
// nothing", so it shows the difference.

func noSacrificePayoffs() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceSacrificePayoffs = false
	return heuristic.NewWithConfig(c)
}

// withSacrificePayoff gives the card a triggered row declaring sp.
func withSacrificePayoff(label string, sp protocol.SacrificePayoffView) func(*protocol.CardView) {
	return func(c *protocol.CardView) {
		c.AbilityRows = append(c.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: label, Purpose: &protocol.PurposeView{SacrificePayoff: &sp}})
	}
}

func tokenOpt(c *protocol.CardView) { c.IsToken = true }

// sacrificePrompt is the source's "you may sacrifice" prompt over the
// options, and the moves answering it: nothing, or each option.
func sacrificePrompt(t *testing.T, v protocol.GameView, src protocol.CardView, options ...protocol.CardView) aiseat.Input {
	t.Helper()
	withChoice(protocol.PendingChoiceView{
		ID: "sac", Kind: "own_permanents", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
		Source: src.InstanceID, Reason: src.Name + " — sacrifice?", Options: options, ChooseMax: 1,
	})(&v)
	moves := []legal.Move{choiceMove(t, 0, "sac", "choose nothing", map[string]any{})}
	for _, o := range options {
		moves = append(moves, choiceMove(t, 0, "sac", "choose "+o.Name, map[string]any{"card_ids": []string{o.InstanceID}}))
	}
	return input(0, v, moves...)
}

// judged13 seed 27810 T6: Ziatora's end step with Goblin tokens on
// offer. A 1/1 Goblin buys a point of damage and three Treasures.
func TestZiatoraSacrificesAGoblinToken(t *testing.T) {
	zia := creature(cardID(1), 0, "Ziatora, the Incinerator", 6, 6,
		withSacrificePayoff("Ziatora, the Incinerator — sacrifice another creature", protocol.SacrificePayoffView{DamageAtPower: true, Tokens: 3}))
	goblin := creature(cardID(2), 0, "Goblin", 1, 1, tokenOpt)
	miirym := creature(cardID(3), 0, "Miirym, Sentinel Wyrm", 6, 6)
	opp := creature(cardID(4), 1, "Grizzly Bears", 2, 2)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(zia, goblin, miirym, opp),
		withTurn(6, 0, "end"))
	in := sacrificePrompt(t, v, zia, goblin, miirym)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Goblin" {
		t.Errorf("the heuristic chose %q, want the Goblin token for Ziatora's payoff", got)
	}
	if got := chose(t, in, decide(t, noSacrificePayoffs(), in)); got != "choose nothing" {
		t.Errorf("with PriceSacrificePayoffs off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// judged13 seed 28904 T5: Skyfisher Spider enters with Cat tokens on offer
// and an opponent's big threat to destroy.
func TestSkyfisherSpiderTradesATokenForRemoval(t *testing.T) {
	spider := creature(cardID(1), 0, "Skyfisher Spider", 3, 3,
		withSacrificePayoff("Skyfisher Spider — you may sacrifice another creature; when you do, destroy target nonland permanent", protocol.SacrificePayoffView{DestroysNonland: true}))
	cat := creature(cardID(2), 0, "Cat", 1, 1, tokenOpt)
	wurm := creature(cardID(3), 1, "Massacre Wurm", 6, 5)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(spider, cat, wurm),
		withTurn(5, 0, "precombat_main"))
	in := sacrificePrompt(t, v, spider, cat)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Cat" {
		t.Errorf("the heuristic chose %q, want the Cat token for the Wurm", got)
	}
	if got := chose(t, in, decide(t, noSacrificePayoffs(), in)); got != "choose nothing" {
		t.Errorf("with PriceSacrificePayoffs off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With nothing worth destroying, Skyfisher Spider keeps its creature.
func TestSkyfisherSpiderKeepsItsCreatureWithNothingToDestroy(t *testing.T) {
	spider := creature(cardID(1), 0, "Skyfisher Spider", 3, 3,
		withSacrificePayoff("Skyfisher Spider — you may sacrifice another creature; when you do, destroy target nonland permanent", protocol.SacrificePayoffView{DestroysNonland: true}))
	wurm := creature(cardID(2), 0, "Massacre Wurm", 6, 5)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(spider, wurm),
		withTurn(5, 0, "precombat_main"))
	in := sacrificePrompt(t, v, spider, wurm)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q with no opposing permanent, want nothing sacrificed", got)
	}
}

// Chitterspitter feeds a token to grow its Squirrels.
func TestChitterspitterFeedsATokenToGrowSquirrels(t *testing.T) {
	cs := protocol.CardView{InstanceID: cardID(1), Name: "Chitterspitter", TypeLine: "Artifact", Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	withSacrificePayoff("Chitterspitter — sacrifice a token, put an acorn counter on it", protocol.SacrificePayoffView{SubtypeAnthemCounters: 1, AnthemSubtype: "squirrel"})(&cs)
	var squirrels []protocol.CardView
	for i := range 3 {
		squirrels = append(squirrels, creature(cardID(2+i), 0, "Squirrel", 1, 1, tokenOpt, func(c *protocol.CardView) { c.TypeLine = "Token Creature — Squirrel" }))
	}
	treasure := protocol.CardView{InstanceID: cardID(9), Name: "Treasure", TypeLine: "Token Artifact — Treasure", IsToken: true, Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{cs, treasure}, squirrels...)...),
		withTurn(7, 0, "upkeep"))
	in := sacrificePrompt(t, v, cs, squirrels[0], treasure)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got == "choose nothing" {
		t.Errorf("the heuristic chose %q, want a token fed to Chitterspitter", got)
	}
}

// A logged window (wubrg-dragons, T5 end step): Ziatora offered The
// Ur-Dragon, the bot's 10/10 commander cast that turn, to fling at a 7/7.
// The commander is worth more than the kill and three Treasures.
func TestZiatoraKeepsItsCommander(t *testing.T) {
	zia := creature(cardID(1), 0, "Ziatora, the Incinerator", 6, 6,
		withSacrificePayoff("Ziatora, the Incinerator — sacrifice another creature", protocol.SacrificePayoffView{DamageAtPower: true, Tokens: 3}))
	ur := creature(cardID(2), 0, "The Ur-Dragon", 10, 10, func(c *protocol.CardView) {
		c.IsCommander = true
		c.SummoningSick = true
		c.Abilities = []string{"flying"}
	})
	forerunners := creature(cardID(3), 1, "End-Raze Forerunners", 7, 7)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(19)), newSeat(1, withLife(38)), newSeat(2, withLife(33))},
		withBattlefield(zia, ur, forerunners),
		withTurn(5, 0, "end"))
	in := sacrificePrompt(t, v, zia, ur)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q, want The Ur-Dragon kept", got)
	}
}

// yumaPrompt is Yuma's attack trigger over the bot's lands, with lands
// in play and a hand of the given cards.
func yumaPrompt(t *testing.T, lands int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	yuma := creature(cardID(1), 0, "Yuma, Proud Protector", 3, 3, attacking(1),
		withSacrificePayoff("Yuma, Proud Protector — you may sacrifice a land; if you do, draw a card", protocol.SacrificePayoffView{Draws: 1}))
	bf := []protocol.CardView{yuma}
	var opts []protocol.CardView
	for i := range lands {
		l := land(cardID(10+i), 0, func(c *protocol.CardView) { c.Name = fmt.Sprintf("Mountain %d", i) })
		bf = append(bf, l)
		opts = append(opts, l)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...),
		withTurn(9, 0, "declare_attackers"))
	return sacrificePrompt(t, v, yuma, opts...)
}

// Yuma, Proud Protector (judged13, otc-desert-bloom): with eight lands and
// nothing in hand to spend them on, a land is worth less than a card.
func TestYumaTradesASpareLandForACard(t *testing.T) {
	in := yumaPrompt(t, 8)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "choose nothing" {
		t.Errorf("the heuristic chose %q with eight lands and an empty hand, want a land for a card", got)
	}
	if got := chose(t, in, decide(t, noSacrificePayoffs(), in)); got != "choose nothing" {
		t.Errorf("with PriceSacrificePayoffs off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With three lands and a five-drop in hand, Yuma keeps its land.
func TestYumaKeepsALandItNeeds(t *testing.T) {
	big := creature(cardID(50), 0, "Big Thing", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{4}{G}" })
	in := yumaPrompt(t, 3, big)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q with three lands and a five-drop in hand, want the lands kept", got)
	}
}

// #7482, data51's seed 7545700 (rot 0) T4: Ruthless Lawbringer enters
// with Prosperous Innkeeper 1/1 on offer, and the opponents hold Vraska,
// Betrayal's Sting and a Sol Ring. Its row now declares DestroysNonland,
// as Skyfisher Spider's does, so the Innkeeper buys the kill.
func TestRuthlessLawbringerTradesTheInnkeeperForRemoval(t *testing.T) {
	law := creature(cardID(1), 0, "Ruthless Lawbringer", 3, 2,
		withSacrificePayoff("Ruthless Lawbringer — you may sacrifice another creature", protocol.SacrificePayoffView{DestroysNonland: true}))
	inn := creature(cardID(2), 0, "Prosperous Innkeeper", 1, 1)
	vraska := walkerCard(cardID(3), 1, "Vraska, Betrayal's Sting", 4)
	vraska.ManaCost = "{4}{B}{B/P}"
	ring := artifact(cardID(4), 2, "Sol Ring")
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(law, inn, vraska, ring),
		withTurn(4, 0, "precombat_main"))
	in := sacrificePrompt(t, v, law, inn)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose Prosperous Innkeeper" {
		t.Errorf("the heuristic chose %q, want the Innkeeper sacrificed to destroy Vraska", got)
	}
	if got := chose(t, in, decide(t, noSacrificePayoffs(), in)); got != "choose nothing" {
		t.Errorf("with PriceSacrificePayoffs off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// #7482: with only its commander on offer and no opposing nonland
// permanent to destroy, Ruthless Lawbringer sacrifices nothing.
func TestRuthlessLawbringerKeepsItsCommanderWithNoTarget(t *testing.T) {
	law := creature(cardID(1), 0, "Ruthless Lawbringer", 3, 2,
		withSacrificePayoff("Ruthless Lawbringer — you may sacrifice another creature", protocol.SacrificePayoffView{DestroysNonland: true}))
	cmdr := creature(cardID(2), 0, "Elenda, Saint of Dusk", 4, 4, func(c *protocol.CardView) { c.IsCommander = true })
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(law, cmdr),
		withTurn(4, 0, "precombat_main"))
	in := sacrificePrompt(t, v, law, cmdr)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "choose nothing" {
		t.Errorf("the heuristic chose %q with nothing to destroy, want its commander kept", got)
	}
}
