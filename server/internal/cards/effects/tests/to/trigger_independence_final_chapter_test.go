package teststo

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_final_chapter_test.go — #9264: a finished Saga is
// sacrificed once its last chapter leaves the stack (CR 714.4), partway
// through the batch, so the item after it sees a board without the Saga.

func finalChapterProbe(name string, steps ...effects.Applier) string {
	id := "test-final-chapter-" + name
	effects.Register(effects.Spec{OracleID: id, Name: name, Triggered: []game.TriggeredAbility{
		effects.On(game.EventBeginPrecombatMain, func(ev game.Event, src *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.Actor == src.Controller
		}, name, effects.Do(steps...)),
	}})
	return id
}

var (
	finalChapterCounter = finalChapterProbe("Enchantment Count Probe", effects.GainLifeForEach{Name: "enchantment you control", Count: func(ctx *effects.Context) int {
		return effects.CountControlled(ctx.Game, ctx.Controller(), func(c game.Card) bool { return c.IsEnchantment() })
	}})
	finalChapterLife = finalChapterProbe("Main Phase Life Probe", effects.GainLife{Amount: 2})
)

// finalChapterPlay starts my main phase with a Saga one lore counter short of its
// last chapter, and settles it.
func finalChapterPlay(t *testing.T, mode string, lore map[string]int, others func(g *game.Game, me *game.Player)) (bool, string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for name, n := range lore {
		id := effectstest.PushCatalogPermanent(g, me.ID, name, "Enchantment — Saga", effectstest.OracleByName(name), false)
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
				c.Counters = map[string]int{game.CounterLore: n}
			}
		}
	}
	others(g, me)
	if mode != "" {
		if err := g.SetTriggerOrderPreference(me.ID, game.TriggerOrderAlways); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 32 && g.Turn.Step != game.StepPrecombatMain; i++ {
		if _, err := g.AdvanceStep(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatal(err)
		}
	}
	asked := k8089Settle(t, g, uuid.Nil, mode == "reversed")
	return asked, k8089Final(g)
}

func TestAFinalChapterBesideACountOfEnchantmentsStillAsks(t *testing.T) {
	play := func(mode string) (bool, string) {
		return finalChapterPlay(t, mode, map[string]int{"Maximum Carnage": 2}, func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Enchantment Count Probe", "Artifact", finalChapterCounter, false)
		})
	}
	if asked, _ := play(""); !asked {
		t.Error("no trigger-order prompt opened")
	}
	_, a := play("offered")
	_, b := play("reversed")
	if a == b {
		t.Errorf("both orders give one game:\n%s", a)
	}
}

func TestAFinalChapterBesideALifeGainDoesNotAsk(t *testing.T) {
	k8089Same(t, func(mode string) (bool, string) {
		return finalChapterPlay(t, mode, map[string]int{"Maximum Carnage": 2}, func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Main Phase Life Probe", "Artifact", finalChapterLife, false)
		})
	})
}

// #9265: Gregor at 3 power with two cards left: drawing first loses me the game
// before the other trigger resolves (CR 104.3c, 800.4a).
func TestGregorDrawingPastTheLibraryStillAsks(t *testing.T) {
	var row game.TriggeredAbility
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Gregor, Shrewd Magistrate")) {
		row = r
	}
	probe := t9070OnCast(t, "Gregor", row)
	board := func(cards int) k8089Board {
		return k8089Board{creatures: []string{probe}, probes: []string{k8089Drain}, setup: func(_ *testing.T, g *game.Game, me, _ *game.Player, _ uuid.UUID) {
			for i := range g.Battlefield.Cards {
				if c := &g.Battlefield.Cards[i]; c.OracleID == probe {
					c.Power, c.Toughness = 3, 3
				}
			}
			me.Library.Cards = me.Library.Cards[:cards]
		}}
	}
	if asked, _ := k8089Play(t, board(2), ""); !asked {
		t.Error("no trigger-order prompt opened")
	}
	_, a := k8089Play(t, board(2), "offered")
	_, b := k8089Play(t, board(2), "reversed")
	if a == b {
		t.Errorf("both orders give one game:\n%s", a)
	}
	k8089Same(t, func(mode string) (bool, string) { return k8089Play(t, board(3), mode) })
}

// #9265: Bladecoil Serpent's draw is as many cards as the pairs of {U} its
// trigger was built with, so it asks only when those pass the library.
func TestBladecoilSerpentsDrawAsksOnlyPastTheLibrary(t *testing.T) {
	var row game.TriggeredAbility
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Bladecoil Serpent")) {
		if len(r.Footprint) > 0 {
			row = r
		}
	}
	probe := k8089Cast("Bladecoil row probe")
	probe.Effect, probe.Footprint = row.Effect, row.Footprint
	probe.Build = func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, "Bladecoil row probe")
		item.Params.Amount = 2
		return item
	}
	id := k8089("Bladecoil Row Probe", probe)
	board := func(cards int) k8089Board {
		return k8089Board{probes: []string{id, k8089Drain}, setup: func(_ *testing.T, _ *game.Game, me, _ *game.Player, _ uuid.UUID) {
			me.Library.Cards = me.Library.Cards[:cards]
		}}
	}
	if asked, _ := k8089Play(t, board(1), ""); !asked {
		t.Error("no trigger-order prompt opened")
	}
	k8089Same(t, func(mode string) (bool, string) { return k8089Play(t, board(2), mode) })
}
