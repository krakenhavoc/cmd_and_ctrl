package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_prevention_8094_test.go — #8094: a damage-prevention
// record (Morningtide's Light's "until your next turn, prevent all damage
// that would be dealt to you", Fog's "prevent all combat damage") made the
// whole board opaque to the trigger-order check for its duration, so every
// batch at the table asked.

const selflessSquireOracle = "7d079c78-b2a9-444f-ab54-c61c041baa6d"

// morningtidesLight leaves the record Morningtide's Light's first line
// does: all damage to player is prevented until their next turn.
func morningtidesLight(g *game.Game, player uuid.UUID) {
	g.WithWriteLock(func() {
		if !g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
			Controller: player, ProtectPlayer: player, UntilYourNextTurn: true,
			Label: "Morningtide's Light — prevent all damage that would be dealt to you",
		}) {
			panic("no record")
		}
	})
}

func fog(g *game.Game, player uuid.UUID) {
	g.WithWriteLock(func() {
		if !g.PreventCombatDamageThisTurnForEffect(uuid.Nil, player, "Fog — prevent all combat damage") {
			panic("no record")
		}
	})
}

func pushDamageEachOpponentPair(g *game.Game, controller uuid.UUID) {
	effectstest.PushCatalogPermanent(g, controller, "Guttersnipe", "Creature — Goblin Shaman", effectstest.B03GuttersnipeOracle, false)
	effectstest.PushCatalogPermanent(g, controller, "Firebrand Archer", "Creature — Human Archer", effectstest.FirebrandArcherOracle, false)
}

func TestPlainPreventionRecordLeavesTheBoardReadable(t *testing.T) {
	for _, c := range []struct {
		name string
		// endStep: the batch is the Statue's drain and a scheduled draw at
		// the end step; otherwise it is Guttersnipe's and Firebrand
		// Archer's damage on a cast.
		endStep bool
		setup   func(g *game.Game, me, opp *game.Player)
	}{
		{"Morningtide's Light for me beside the Statue's drain and a draw", true, func(g *game.Game, me, _ *game.Player) {
			morningtidesLight(g, me.ID)
		}},
		{"an opponent's Morningtide's Light beside the Statue's drain and a draw", true, func(g *game.Game, _, opp *game.Player) {
			morningtidesLight(g, opp.ID)
		}},
		{"Fog beside the Statue's drain and a draw", true, func(g *game.Game, _, _ *game.Player) {
			fog(g, uuid.Nil)
		}},
		{"Druid's Deliverance for the opponent beside the Statue's drain and a draw", true, func(g *game.Game, _, opp *game.Player) {
			fog(g, opp.ID)
		}},
		{"two damage triggers at the shielded opponent", false, func(g *game.Game, _, opp *game.Player) {
			morningtidesLight(g, opp.ID)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			c.setup(g, me, opp)
			if c.endStep {
				pushStatueExileInstead(g, me.ID)
				scheduleAtEndStep(g, me.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
				effectstest.AdvanceTo(t, g, game.StepEnd)
			} else {
				pushDamageEachOpponentPair(g, me.ID)
				effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
			}
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Errorf("asked for an order: %q", ch.TriggerOrderWhy)
			}
		})
	}
}

// The shield still does its work: the damage to the shielded opponent is
// prevented, with no prompt in front of it.
func TestPlainPreventionRecordStillPrevents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	morningtidesLight(g, opp.ID)
	pushDamageEachOpponentPair(g, me.ID)
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if opp.Life != life {
		t.Errorf("shielded opponent at %d, want %d", opp.Life, life)
	}
}

// What can show keeps the prompt: a charge, whose charge goes to whichever
// damage comes first; a follow-up on the prevented damage; a "whenever
// damage is prevented" watcher (Selfless Squire), which reacts to the
// damage the record turns into prevention; and a shielded player the batch
// could still take out of the game (the damage is read as the most it can
// do, so the elimination rule still asks).
func TestPreventionRecordStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name string
		want game.TriggerOrderReason
		run  func(t *testing.T, g *game.Game, me, opp *game.Player)
	}{
		{"a 3-point charge on the opponent beside two damage triggers", game.TriggerOrderReasonBoardOpaque, func(t *testing.T, g *game.Game, me, opp *game.Player) {
			g.WithWriteLock(func() {
				if !g.PreventNextDamageThisTurnForEffect(uuid.Nil, opp.ID, 3, false, "Mending Hands — prevent the next 3") {
					panic("no record")
				}
			})
			pushDamageEachOpponentPair(g, me.ID)
			effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
		}},
		{"a combat shield with a follow-up beside the Statue and a draw", game.TriggerOrderReasonBoardOpaque, func(t *testing.T, g *game.Game, me, _ *game.Player) {
			g.WithWriteLock(func() {
				if !g.PreventCombatDamageThenThisTurnForEffect(uuid.Nil, uuid.Nil, game.ShieldFollowUp{Controller: me.ID, Body: effects.DrawOneBody}, "Inkshield-like") {
					panic("no record")
				}
			})
			pushStatueExileInstead(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
			effectstest.AdvanceTo(t, g, game.StepEnd)
		}},
		{"Selfless Squire beside two damage triggers at its shielded controller", game.TriggerOrderReasonReactor, func(t *testing.T, g *game.Game, me, opp *game.Player) {
			morningtidesLight(g, opp.ID)
			effectstest.PushCatalogPermanent(g, opp.ID, "Selfless Squire", "Creature — Human Soldier", selflessSquireOracle, false)
			pushDamageEachOpponentPair(g, me.ID)
			effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
		}},
		{"Vivi's damage at a shielded opponent at 1 life beside Ugin's exile of their permanent", game.TriggerOrderReasonElimination, func(t *testing.T, g *game.Game, me, opp *game.Player) {
			morningtidesLight(g, opp.ID)
			pushColoredVivi(g, me.ID)
			effectstest.PushCatalogWalker(g, me.ID, "Ugin, Eye of the Storms", effectstest.UginEyeOfTheStormsOracle, 7)
			victim := effectstest.PushUginVictim(g, opp.ID, "A Green Bear", []string{"G"})
			opp.Life = 1
			castColorlessSorcery(t, g)
			effectstest.B04WaitForPick(t, g, me.ID)
			effectstest.PickCard(t, g, me.ID, victim)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			before := promptsByReason(t, c.want)
			c.run(t, g, me, opp)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil {
				ch = effectstest.TriggerOrderPromptFor(g, me.ID)
			}
			if ch == nil {
				t.Fatal("no prompt, want one")
			}
			if got := promptsByReason(t, c.want) - before; got != 1 {
				t.Errorf("%q moved by %v, want 1 (%q)", c.want, got, ch.TriggerOrderWhy)
			}
			t.Logf("%q", ch.TriggerOrderWhy)
		})
	}
}
