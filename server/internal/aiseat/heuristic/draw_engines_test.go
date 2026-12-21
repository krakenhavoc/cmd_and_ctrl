package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_engines_test.go covers Config.PriceDrawEngines (#6719): Rhystic
// Study's opponent_cast row and Elemental Bond's draws_at_power row, for
// the bot's own cast and as an opponent's removal target.

func noDrawEngines() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceDrawEngines = false
	return c
}

func TestDrawEnginesSwitch(t *testing.T) {
	if heuristic.BaselineConfig().PriceDrawEngines || !heuristic.DefaultConfig().PriceDrawEngines {
		t.Error("want PriceDrawEngines on in DefaultConfig and off in BaselineConfig")
	}
}

// rhysticStudy is the catalog's row: a card for each spell an opponent
// of its controller casts, unless that player pays {1}.
func rhysticStudy(id string, controller int) protocol.CardView {
	c := engineCard(id, "Rhystic Study", "{2}{U}")
	c.Owner, c.Controller = seatID(controller).String(), seatID(controller).String()
	c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "opponent_cast", Draws: 1})}
	return c
}

// elementalBond is the catalog's row: a card for each creature with power
// 3 or more that enters under its controller's control.
func elementalBond(id string, controller int) protocol.CardView {
	c := engineCard(id, "Elemental Bond", "{2}{G}")
	c.Owner, c.Controller = seatID(controller).String(), seatID(controller).String()
	c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "creature_enters", Draws: 1, DrawsAtPower: 3})}
	return c
}

// The bot's own Rhystic Study: a card for each of three opponents' spells
// over two rounds, on the half of them nobody pays for.
func TestRhysticStudyIsPricedByOpponentsCasts(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	c := rhysticStudy(cardID(1), 0)
	on, _ := castRank(t, cfg, c)
	off, _ := castRank(t, noDrawEngines(), c)
	if want := 3 * 2 * 0.5 * cfg.Weights.Hand; !near(on-off, want) {
		t.Errorf("Rhystic Study adds %.2f, want %.2f (three cards)", on-off, want)
	}
}

// removalPick is a destroy that can take the opponent's engine or the
// opponent's 1/1 Thopter token (judged-e7bdc0fd-1834-s0's two picks).
func removalPick(t *testing.T, cfg heuristic.Config, engine protocol.CardView) string {
	t.Helper()
	kill := spell(cardID(1), 0, "Disenchant", "{1}{W}")
	thopter := creature(cardID(31), 1, "Thopter", 1, 1, keywords("flying"))
	thopter.TypeLine = "Token Artifact Creature — Thopter"
	thopter.IsToken = true
	bf := append(lands(2), engine, thopter)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Disenchant targeting "+engine.Name, cardTarget(engine.InstanceID)),
		castMove(t, 0, kill.InstanceID, "Cast Disenchant targeting Thopter", cardTarget(cardID(31))))
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// An opponent's Rhystic Study is a better destroy target than a 1/1
// Thopter token; with the switch off its draws are not counted.
func TestRemovalTakesAnOpponentsRhysticStudy(t *testing.T) {
	study := rhysticStudy(cardID(40), 1)
	if got := removalPick(t, heuristic.DefaultConfig(), study); got != "Cast Disenchant targeting Rhystic Study" {
		t.Errorf("chose %q, want Rhystic Study", got)
	}
	if got := removalPick(t, noDrawEngines(), study); got == "Cast Disenchant targeting Rhystic Study" {
		t.Errorf("with PriceDrawEngines off it chose %q; the test no longer shows the difference", got)
	}
}

// An opponent's Elemental Bond counts its draw on half of the creatures
// expected to enter: its price as a removal target rises by that share
// of two cards, half of which removal is worth (opposing_yield.go).
func TestAnOpponentsElementalBondCountsItsDraws(t *testing.T) {
	price := func(cfg heuristic.Config) float64 {
		kill := spell(cardID(1), 0, "Disenchant", "{1}{W}")
		bf := append(lands(2), elementalBond(cardID(40), 1))
		v := newView([]protocol.PlayerView{
			newSeat(0, withHand(kill)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
		in := input(0, v, passMove(0),
			castMove(t, 0, kill.InstanceID, "Cast Disenchant targeting Elemental Bond", cardTarget(cardID(40))))
		for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
			if r.Index == 1 {
				return r.Value
			}
		}
		t.Fatal("the Disenchant was not ranked")
		return 0
	}
	on, off := price(heuristic.DefaultConfig()), price(noDrawEngines())
	if on <= off {
		t.Errorf("Elemental Bond prices %.2f with PriceDrawEngines and %.2f without; want its draws counted", on, off)
	}
}
