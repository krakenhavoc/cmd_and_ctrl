package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_grant_test.go covers Config.PriceCommanderGrants (#8402, ADR
// 0251): a Background is priced by the commander creature its grant goes
// on, at the cast and as a removal target.

func noCommanderGrants() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceCommanderGrants = false
	return heuristic.NewWithConfig(c)
}

func grantBackground(id string, controller int, name, cost string, g *protocol.CommanderGrantView) protocol.CardView {
	c := spell(id, controller, name, cost)
	c.TypeLine = "Legendary Enchantment — Background"
	c.IsCommander = true
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Grants: something"}}
	c.Purpose = &protocol.PurposeView{CommanderGrant: g}
	return c
}

func upkeepCounters() *protocol.CommanderGrantView {
	return &protocol.CommanderGrantView{AsItEnters: true, Does: &protocol.PurposeView{Fires: "your_upkeep", TargetCounters: 2}}
}

func upkeepImpulse() *protocol.CommanderGrantView {
	return &protocol.CommanderGrantView{Does: &protocol.PurposeView{Fires: "your_upkeep", Impulse: 1}}
}

func tokenAnthem() *protocol.CommanderGrantView {
	return &protocol.CommanderGrantView{Team: &protocol.StandingGrantView{Pump: protocol.PumpView{Power: 2, Toughness: 2}, TokensOnly: true}}
}

func withCommand(cards ...protocol.CardView) seatOpt {
	return func(p *protocol.PlayerView) {
		p.Command = protocol.ZoneView{Kind: "command", Owner: p.ID, Count: len(cards), Cards: cards}
	}
}

func soldiers(controller, n int, power int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < n; i++ {
		c := creature(cardID(700+i), controller, "Soldier", power, power)
		c.IsToken = true
		out = append(out, c)
	}
	return out
}

// castBackground is what the bot, with three lands, pays for casting bg
// from the command zone beside `command` and `board`.
func castBackground(t *testing.T, pol *heuristic.Policy, bg protocol.CardView, command, board []protocol.CardView) float64 {
	t.Helper()
	v := newView([]protocol.PlayerView{
		newSeat(0, withCommand(append([]protocol.CardView{bg}, command...)...)),
		newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(append(manaLands(3, 0, 100), board...)...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, bg.InstanceID, "Cast the Background"))
	return rankValue(t, pol, in, "Cast the Background")
}

func abdel(controller int, cost string) protocol.CardView {
	c := creature(cardID(40), controller, "Abdel Adrian, Gorion's Ward", 4, 4, commander())
	c.ManaCost = cost
	return c
}

// The cast is worth most with a commander creature out, less with one a
// turn away, and the flat price with none in reach.
func TestABackgroundIsCastForTheCommanderItGoesOn(t *testing.T) {
	for name, g := range map[string]*protocol.CommanderGrantView{
		"Noble Heritage": upkeepCounters(), "Tavern Brawler": upkeepImpulse(), "Inspiring Leader": tokenAnthem(),
		"Criminal Past": {Pump: &protocol.PumpView{Keywords: []string{"menace"}}},
	} {
		t.Run(name, func(t *testing.T) {
			bg := grantBackground(cardID(1), 0, name, "{1}{W}", g)
			tokens := soldiers(0, 2, 1)
			out := append([]protocol.CardView{abdel(0, "{4}{W}")}, tokens...)
			price := func(pol *heuristic.Policy, command, board []protocol.CardView) float64 {
				return castBackground(t, pol, bg, command, board)
			}
			off := noCommanderGrants()
			flat := price(off, nil, tokens)
			if with := price(off, nil, append([]protocol.CardView{abdel(0, "{4}{W}")}, tokens...)); !nearly(with, flat) {
				t.Fatalf("switch off: %.2f with the commander, %.2f without; the test shows nothing", with, flat)
			}
			on := heuristic.New()
			carried := price(on, nil, out)
			soon := price(on, []protocol.CardView{abdel(0, "{3}{W}")}, tokens)
			far := price(on, []protocol.CardView{abdel(0, "{6}{W}")}, tokens)
			none := price(on, nil, tokens)
			if !(carried > flat && carried > soon && soon > far && nearly(far, none) && nearly(none, flat)) {
				t.Errorf("carried %.2f, a turn away %.2f, out of reach %.2f, no commander %.2f, flat %.2f", carried, soon, far, none, flat)
			}
		})
	}
}

// A grant that fires only as the creature enters is worth casting before
// it: Candlekeep Sage draws nothing for a commander already out.
func TestABackgroundThatWatchesTheCommanderEnterComesFirst(t *testing.T) {
	bg := grantBackground(cardID(1), 0, "Candlekeep Sage", "{1}{W}", &protocol.CommanderGrantView{AsItEnters: true, Does: &protocol.PurposeView{Draws: 1}})
	flat := castBackground(t, noCommanderGrants(), bg, nil, nil)
	out := castBackground(t, heuristic.New(), bg, nil, []protocol.CardView{abdel(0, "{4}{W}")})
	soon := castBackground(t, heuristic.New(), bg, []protocol.CardView{abdel(0, "{3}{W}")}, nil)
	if soon <= flat || !nearly(out, flat) {
		t.Errorf("a turn away %.2f, already out %.2f, flat %.2f; want more, then the same", soon, out, flat)
	}
}

// The recast tax puts the commander out of reach.
func TestABackgroundCountsTheCommanderTax(t *testing.T) {
	bg := grantBackground(cardID(1), 0, "Noble Heritage", "{1}{W}", upkeepCounters())
	cmd := abdel(0, "{3}{W}")
	price := func(casts int) float64 {
		v := newView([]protocol.PlayerView{newSeat(0, withCommand(bg, cmd), func(p *protocol.PlayerView) {
			p.CommanderCasts = map[string]int{cmd.InstanceID: casts}
		}), newSeat(1), newSeat(2), newSeat(3)}, withBattlefield(manaLands(3, 0, 100)...), withTurn(9, 0, "precombat_main"))
		return rankValue(t, heuristic.New(), input(0, v, passMove(0), castMove(t, 0, bg.InstanceID, "Cast the Background")), "Cast the Background")
	}
	if first, third := price(0), price(2); third >= first {
		t.Errorf("%.2f after two casts, %.2f before any; want less", third, first)
	}
}

// A stolen commander carries the grant for the thief.
func TestABackgroundOnAStolenCommanderHelpsTheThief(t *testing.T) {
	bg := grantBackground(cardID(1), 0, "Tavern Brawler", "{2}{R}", upkeepImpulse())
	stolen := abdel(0, "{4}{W}")
	stolen.Controller = seatID(1).String()
	if got, flat := castBackground(t, heuristic.New(), bg, nil, []protocol.CardView{stolen}), castBackground(t, noCommanderGrants(), bg, nil, []protocol.CardView{stolen}); got >= flat {
		t.Errorf("%.2f with an opponent holding the commander, flat %.2f; want less", got, flat)
	}
}

func disenchantTable(t *testing.T, bg protocol.CardView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	kill := spell(cardID(1), 0, "Disenchant", "{1}{W}")
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(append(append(manaLands(3, 0, 100), bg), board...)...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, kill.InstanceID, "Disenchant it", cardTarget(bg.InstanceID)))
}

// Removal of an opposing Background is worth what the commander carrying
// it loses, and less than the flat price with no commander out.
func TestRemovalAtABackgroundCountsWhatItTakesAway(t *testing.T) {
	for name, g := range map[string]*protocol.CommanderGrantView{"Noble Heritage": upkeepCounters(), "Tavern Brawler": upkeepImpulse()} {
		bg := grantBackground(cardID(30), 1, name, "{1}{W}", g)
		on, off := heuristic.New(), noCommanderGrants()
		alone, carried := disenchantTable(t, bg), disenchantTable(t, bg, abdel(1, "{4}{W}"))
		flat := rankValue(t, off, alone, "Disenchant it")
		if got := rankValue(t, on, alone, "Disenchant it"); got >= flat {
			t.Errorf("%s with no commander out: %.2f, flat %.2f; want less", name, got, flat)
		}
		if got, was := rankValue(t, on, carried, "Disenchant it"), rankValue(t, off, carried, "Disenchant it"); got <= was {
			t.Errorf("%s with the commander out: %.2f, switch off %.2f; want more", name, got, was)
		}
	}
}

// Inspiring Leader's declared anthem is what prices its removal: the
// grant does not count the same tokens again.
func TestRemovalAtInspiringLeaderCountsItsAnthemOnce(t *testing.T) {
	bg := grantBackground(cardID(30), 1, "Inspiring Leader", "{2}{W}", tokenAnthem())
	tokens := soldiers(1, 3, 3)
	a := protocol.AnthemView{Power: 2, Toughness: 2}
	for _, c := range tokens {
		a.Creatures = append(a.Creatures, c.InstanceID)
	}
	bg.Anthems = []protocol.AnthemView{a}
	in := disenchantTable(t, bg, append(tokens, abdel(1, "{4}{W}"))...)
	if on, off := rankValue(t, heuristic.New(), in, "Disenchant it"), rankValue(t, noCommanderGrants(), in, "Disenchant it"); !nearly(on, off) {
		t.Errorf("%.2f with the switch on, %.2f off; the anthem already prices it", on, off)
	}
}

// With the anthem stamped on a hand card, the cast counts the tokens once.
func TestInspiringLeaderInHandCountsItsAnthemOnce(t *testing.T) {
	bg := grantBackground(cardID(1), 0, "Inspiring Leader", "{2}{W}", tokenAnthem())
	tokens := soldiers(0, 3, 1)
	a := protocol.AnthemView{Power: 2, Toughness: 2}
	for _, c := range tokens {
		a.Creatures = append(a.Creatures, c.InstanceID)
	}
	board := append(tokens, abdel(0, "{4}{W}"))
	unstamped := castBackground(t, heuristic.New(), bg, nil, board)
	bg.Anthems = []protocol.AnthemView{a}
	if stamped := castBackground(t, heuristic.New(), bg, nil, board); !nearly(stamped, unstamped) {
		t.Errorf("%.2f with the anthem stamped, %.2f without; want the same", stamped, unstamped)
	}
}

// #8644: with five lands, Abdel Adrian ({4}{W}) can be cast now but not
// beside Inspiring Leader ({2}{W}). Cast first, he gets the anthem from
// the next turn either way, when the Background follows him, so the
// Background earns no credit for him and keeps its flat price.
func grantCastBeside(t *testing.T, pol *heuristic.Policy, bg protocol.CardView, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	cmd := abdel(0, "{4}{W}")
	v := newView([]protocol.PlayerView{
		newSeat(0, withCommand(bg, cmd), withHand(hand...)),
		newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(append(manaLands(5, 0, 100), soldiers(0, 4, 1)...)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), commandCastMove(t, 0, bg.InstanceID, "Cast the Background"), commandCastMove(t, 0, cmd.InstanceID, "Cast Abdel")}
	for _, c := range hand {
		moves = append(moves, castMove(t, 0, c.InstanceID, "Cast "+c.Name))
	}
	return input(0, v, moves...)
}

func TestABackgroundYieldsToACommanderCastableNow(t *testing.T) {
	bg := grantBackground(cardID(1), 0, "Inspiring Leader", "{2}{W}", tokenAnthem())
	off := heuristic.DefaultConfig()
	off.GrantYieldsToCastableCommander = false
	flat := rankValue(t, noCommanderGrants(), grantCastBeside(t, noCommanderGrants(), bg), "Cast the Background")
	before := rankValue(t, heuristic.NewWithConfig(off), grantCastBeside(t, heuristic.NewWithConfig(off), bg), "Cast the Background")
	now := rankValue(t, heuristic.New(), grantCastBeside(t, heuristic.New(), bg), "Cast the Background")
	if before <= flat || !nearly(now, flat) {
		t.Fatalf("switch off %.2f, on %.2f, flat %.2f; want off above flat and on at it", before, now, flat)
	}
	knight := creature(cardID(60), 0, "Knight of the White Orchid", 2, 2)
	knight.ManaCost = "{W}{W}"
	in := grantCastBeside(t, heuristic.New(), bg, knight)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "Cast Abdel" {
		t.Fatalf("switch off chose %q; the position shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Abdel" {
		t.Errorf("chose %q, want the commander before its Background", got)
	}
}

// A grant that fires as the commander enters still needs the Background
// out first, so it keeps that firing's share of the credit.
func TestABackgroundKeepsTheEntryFiringBeforeACastableCommander(t *testing.T) {
	bg := grantBackground(cardID(1), 0, "Candlekeep Sage", "{2}{W}", &protocol.CommanderGrantView{AsItEnters: true, Does: &protocol.PurposeView{Draws: 1}})
	flat := rankValue(t, noCommanderGrants(), grantCastBeside(t, noCommanderGrants(), bg), "Cast the Background")
	now := rankValue(t, heuristic.New(), grantCastBeside(t, heuristic.New(), bg), "Cast the Background")
	if now <= flat {
		t.Errorf("%.2f with the commander castable now, flat %.2f; want the entry draw counted", now, flat)
	}
}
