package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_9986_test.go — #9986 (the trig148
// prompt audit): three rows the check couldn't compare, so a batch
// they were in asked for an order that can't matter.
//
//   - Ob Nixilis, the Fallen's landfall drain beside Icetill Explorer's
//     landfall mill (seed 248400 T6).
//   - Malcolm, Keen-Eyed Navigator's Treasures beside Ramirez DePietro's
//     exile-with-permission (seed 148101 T4).
//   - Two Nesting Dovehawks' beginning-of-combat populates (seed 148002
//     T10): copies of one source-blind row.

const (
	obNixilis9986Oracle      = "154104b7-4125-4276-8bc7-9a6edfe48cb9"
	icetillExplorer9986      = "109cdefd-e8cc-4ac7-b6ba-2cfdef8d780f"
	vinelasherKudzu9986      = "62204fac-a367-475c-bfb9-80a87af2d2f1"
	ramirez9986Oracle        = "a3b8690e-ac47-444f-924e-ab2a12a85431"
	nestingDovehawk9986      = "fe8fc442-ed17-40b2-8624-69f2eed3f9be"
	legionWarboss9986Oracle  = "0ccb9af3-6902-4130-a59c-4c882dc3a2fd"
	malcolmNavigator9986Orcl = "a66f8b44-0163-4456-b152-4acefab896a4"
)

// settleAnsweringYes passes priority until the stack is empty, picking
// `target` for every target prompt and answering every "you may" yes,
// and returns the why of the first trigger-order prompt it meets ("" when
// none opened).
func settleAnsweringYes(t *testing.T, g *game.Game, chooser uuid.UUID, target game.TargetRef) string {
	t.Helper()
	for i := 0; i < 40; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return ch.TriggerOrderWhy
		}
		if p := effectstest.LatestPickTarget(g, chooser); p != nil {
			if err := g.ResolvePickTargets(p.ID, chooser, []game.TargetRef{target}); err != nil {
				t.Fatalf("ResolvePickTargets: %v", err)
			}
			continue
		}
		if p := effectstest.LatestTriggerPromptFor(g, chooser); p != nil {
			if err := g.ResolveTriggerPrompt(p.ID, chooser, true); err != nil {
				t.Fatalf("ResolveTriggerPrompt: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingChoices) == 0 {
			return ""
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("the stack never settled")
	return ""
}

func TestObNixilisDrainBesideALandfallCounterDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ob := effectstest.PushCatalogPermanent(g, me.ID, "Ob Nixilis, the Fallen", "Legendary Creature — Demon", obNixilis9986Oracle, false)
	kudzu := effectstest.PushCatalogPermanent(g, me.ID, "Vinelasher Kudzu", "Creature — Plant", vinelasherKudzu9986, false)
	life := opp.Life
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	if why := settleAnsweringYes(t, g, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); why != "" {
		t.Fatalf("asked for an order between Ob Nixilis's drain and Vinelasher Kudzu's counter: %q", why)
	}
	if opp.Life != life-3 {
		t.Errorf("opponent life %d -> %d, want -3", life, opp.Life)
	}
	if n := effectstest.CardByID(g, ob).Counters[game.CounterPlusOne]; n != 3 {
		t.Errorf("Ob Nixilis has %d +1/+1 counters, want 3", n)
	}
	if n := effectstest.CardByID(g, kudzu).Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("Vinelasher Kudzu has %d +1/+1 counters, want 1", n)
	}
}

// Beside Icetill Explorer's mill (the audit's batch) it still asks, now
// for the true reason: the mill shows a card before the "you may" is
// answered, so milling first can change the choice.
func TestObNixilisDrainBesideALandfallMillAsksAboutTheMay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Ob Nixilis, the Fallen", "Legendary Creature — Demon", obNixilis9986Oracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Icetill Explorer", "Creature — Insect Scout", icetillExplorer9986, false)
	for i := 0; i < 5; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	}
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	why := settleAnsweringYes(t, g, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID})
	if why == "" || strings.Contains(why, "can't yet compare") {
		t.Fatalf("why = %q, want the \"you may\" reason", why)
	}
}

// Declining the "you may" drains nobody and puts no counters on him.
func TestObNixilisDeclinedDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ob := effectstest.PushCatalogPermanent(g, me.ID, "Ob Nixilis, the Fallen", "Legendary Creature — Demon", obNixilis9986Oracle, false)
	life := opp.Life
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	for i := 0; i < 20; i++ {
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if p := effectstest.LatestTriggerPromptFor(g, me.ID); p != nil {
			if err := g.ResolveTriggerPrompt(p.ID, me.ID, false); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if opp.Life != life || effectstest.CardByID(g, ob).Counters[game.CounterPlusOne] != 0 {
		t.Errorf("declined: opponent life %d -> %d, counters %d", life, opp.Life, effectstest.CardByID(g, ob).Counters[game.CounterPlusOne])
	}
}

func TestMalcolmTreasuresBesideRamirezDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, victim := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Malcolm, Keen-Eyed Navigator", "Legendary Creature — Siren Pirate", malcolmNavigator9986Orcl, false)
	ramirez := effectstest.PushCatalogPermanent(g, me.ID, "Ramirez DePietro, Pillager", "Legendary Creature — Human Pirate", ramirez9986Oracle, false)
	for i := 0; i < 3; i++ {
		victim.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Instant", Owner: victim.ID, Controller: victim.ID})
	}
	lib := victim.Library.Size()
	effectstest.AttackWith(t, g, victim.ID, ramirez)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order between Malcolm's Treasure and Ramirez's exile: %q", ch.TriggerOrderWhy)
	}
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Treasure"); n != 1 {
		t.Errorf("Treasures = %d, want 1", n)
	}
	if victim.Library.Size() != lib-1 {
		t.Errorf("the victim's library %d -> %d, want one card exiled", lib, victim.Library.Size())
	}
}

func TestMalcolmFreezesTheOpponentsItCounts(t *testing.T) {
	rows := game.CatalogTriggers(malcolmNavigator9986Orcl)
	if len(rows) != 1 || rows[0].Build == nil {
		t.Fatalf("Malcolm's rows: %+v", rows)
	}
	if steps, ok := effects.DoStepsOf(rows[0].Effect); !ok || len(steps) != 1 {
		t.Fatalf("Malcolm's effect is not a Do of one step: %v %v", steps, ok)
	}
}

// pushDovehawks puts n Nesting Dovehawks and one Goblin token under me
// and walks to the beginning of combat, returning the why of a
// trigger-order prompt that opened ("" when none did).
func pushDovehawksToCombat(t *testing.T, g *game.Game, me *game.Player, n int, extra ...string) string {
	t.Helper()
	for i := 0; i < n; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, "Nesting Dovehawk", "Creature — Bird", nestingDovehawk9986, false)
	}
	for _, oracle := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, "Legion Warboss", "Creature — Goblin Warrior", oracle, false)
	}
	effectstest.PushToken(g, me.ID, effects.RedGoblinToken())
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		return ch.TriggerOrderWhy
	}
	return ""
}

func TestTwoNestingDovehawksPopulateWithoutAsking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if why := pushDovehawksToCombat(t, g, me, 2); why != "" {
		t.Fatalf("asked for an order between two Dovehawks' populates: %q", why)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Goblin"); n != 3 {
		t.Errorf("Goblins = %d, want 3 (the token and two copies)", n)
	}
}

// A populate beside a trigger that makes a creature token copies a
// different set of tokens in each order, so that batch still asks.
func TestADovehawkPopulateBesideATokenMakerStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if pushDovehawksToCombat(t, g, me, 1, legionWarboss9986Oracle) == "" {
		t.Fatal("no prompt for a populate beside Legion Warboss's Goblin, want one")
	}
}

func TestPopulateIsSourceBlindOnlyWithoutAFilterOrTail(t *testing.T) {
	when := func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true }
	row := func(p effects.Populate) game.TriggeredAbility {
		return effects.On(game.EventETB, when, "Probe — populate", effects.Do(p))
	}
	if !effects.SourceBlindRow(row(effects.Populate{})) {
		t.Error("a plain populate is not source-blind")
	}
	if effects.SourceBlindRow(row(effects.Populate{Match: effects.Creature()})) {
		t.Error("a populate with a filter is source-blind")
	}
	if effects.SourceBlindRow(row(effects.Populate{Player: uuid.New()})) {
		t.Error("a populate for a named player is source-blind")
	}
	if rows := game.CatalogTriggers(nestingDovehawk9986); len(rows) != 2 || !rows[0].SourceBlind || rows[1].SourceBlind {
		t.Errorf("Nesting Dovehawk's rows: populate source-blind %v, counter source-blind %v", len(rows) > 0 && rows[0].SourceBlind, len(rows) > 1 && rows[1].SourceBlind)
	}
}
