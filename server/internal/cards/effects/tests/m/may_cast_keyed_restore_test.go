package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	cardslu "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/lu"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// may_cast_keyed_restore_test.go — #4361 S5: every may_cast offer the
// catalog makes is keyed (game.RegisterMayCastThen), so a table waiting on
// one is a strict restore point and the restored answer does what the
// card says.

// restoredMayCast round-trips g strictly and returns the restored table
// and the may_cast waiting on `chooser` there.
func restoredMayCast(t *testing.T, g *game.Game, chooser uuid.UUID) (*game.Game, *game.PendingChoice) {
	t.Helper()
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceMayCast, chooser) == nil {
		t.Fatalf("setup: no may_cast is waiting: %+v", g.PendingChoices)
	}
	restored := effectstest.RestoreRoundTrip(t, g, true)
	c := effectstest.LatestChoiceOfKindFor(restored, game.PendingChoiceMayCast, chooser)
	if c == nil {
		t.Fatal("the restored table lost the offer")
	}
	return restored, c
}

// --- Malcolm, Alluring Scoundrel ---------------------------------------------

// Malcolm's free-cast offer at four chorus counters: the restored offer still
// casts the discarded card for {0}, and a restored decline grants nothing.
func TestAMalcolmFreeCastOfferIsARestorePoint(t *testing.T) {
	for _, accept := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		id := effectstest.PushMalcolm(t, g, me.ID, 3)
		effectstest.AdvanceToMain(t, g)
		pitch := uuid.New()
		me.Hand.PushTop(game.Card{
			InstanceID: pitch, Name: "Pitched Spell", TypeLine: "Instant",
			ManaCost: "{4}{U}{U}", Owner: me.ID, Controller: me.ID,
		})
		effectstest.DealCombatDamageToPlayer(g, id, opp.ID, 2)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerDiscard(t, g, me.ID, pitch)

		restored := effectstest.RestoreRoundTrip(t, g, true)
		effectstest.MustResolutionCastOffer(t, restored, me.ID, game.MayCastKeywordFreeCast, pitch)
		var perm *game.CastPermission
		restored.ReadSnapshot(func() { perm = restored.CastPermissionOnCardByIDForEffect(pitch) })
		if perm == nil || perm.Cost != "{0}" || perm.Player != me.ID {
			t.Fatalf("the restored offer holds %+v, want a {0} cast for the controller", perm)
		}
		if !accept {
			effectstest.DeclineResolutionCast(t, restored, me.ID)
			restored.ReadSnapshot(func() { perm = restored.CastPermissionOnCardByIDForEffect(pitch) })
			if perm != nil {
				t.Error("a declined offer left a cast open")
			}
			continue
		}
		if err := effectstest.CastThroughResolutionCast(t, restored, me.ID, pitch, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("the free cast on the restored table: %v", err)
		}
	}
}

const oldMalcolmQuestionOracle = "test-9256-old-malcolm-question"

func init() {
	effects.Register(effects.Spec{
		OracleID: oldMalcolmQuestionOracle,
		Name:     "Test Old Malcolm Question",
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.QueueMayCastKeyedForEffect(game.MayCastPrompt{
				Chooser: ctx.Controller(), Source: ctx.Source(), Card: ctx.Game.PlayerByIDForEffect(ctx.Controller()).Graveyard.Cards[0].InstanceID,
				Question: "Malcolm, Alluring Scoundrel — cast Pitched Spell without paying its mana cost?",
			}, cardslu.MalcolmFreeCast, nil)
		},
	})
}

// The yes/no Malcolm asked before #9256, saved while it was open: a restored
// yes makes today's offer in the same resolution, and a restored no grants
// nothing.
func TestAnOldMalcolmQuestionStillAnswers(t *testing.T) {
	for _, accept := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		pitch := uuid.New()
		me.Graveyard.PushTop(game.Card{
			InstanceID: pitch, Name: "Pitched Spell", TypeLine: "Instant",
			ManaCost: "{4}{U}{U}", Owner: me.ID, Controller: me.ID,
		})
		effectstest.CastCatalogSpell(t, g, "Test Old Malcolm Question", "Instant", oldMalcolmQuestionOracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		restored, c := restoredMayCast(t, g, me.ID)
		if err := restored.ResolveMayCast(c.ID, me.ID, accept); err != nil {
			t.Fatalf("ResolveMayCast: %v", err)
		}
		if !accept {
			if len(restored.PlayerByIDForEffect(me.ID).CastPermissions) != 0 || restored.ResolutionPaused() {
				t.Error("a declined question left a cast open")
			}
			continue
		}
		effectstest.MustResolutionCastOffer(t, restored, me.ID, game.MayCastKeywordFreeCast, pitch)
		if err := effectstest.CastThroughResolutionCast(t, restored, me.ID, pitch, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("the free cast on the restored table: %v", err)
		}
	}
}

// --- Hideaway (Windbrisk Heights) ---------------------------------------------

// A hidden land's "play it?" mid-resolution: the restored yes plays it as
// this turn's land drop.
func TestAHiddenLandOfferIsARestorePoint(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	top := effectstest.StackTopLibrary(me, "A", "Hidden Mountain", "C", "D")
	for i := range me.Library.Cards {
		if me.Library.Cards[i].InstanceID == top[1] {
			me.Library.Cards[i].TypeLine = "Basic Land — Mountain"
			me.Library.Cards[i].ManaCost = ""
		}
	}
	heights := game.NewCard("Windbrisk Heights", me.ID)
	heights.OracleID = "3589bcfc-42b0-414a-adce-bc690dc631c8"
	heights.TypeLine = "Land"
	effectstest.EnterWithHideaway(t, g, heights, top[1])
	g.WithWriteLock(func() { g.LandsPlayedThisTurn[me.ID] = 0 })
	a := effectstest.PushVanillaCreature(g, me.ID, "A1", 1, 1)
	b := effectstest.PushVanillaCreature(g, me.ID, "A2", 1, 1)
	c := effectstest.PushVanillaCreature(g, me.ID, "A3", 1, 1)
	effectstest.DeclareAttack(t, g, opp.ID, a, b, c)
	effectstest.UntapForTest(g, heights.InstanceID)
	effectstest.FloatForTest(g, me, "W")
	if err := g.ActivateCatalogAbility(me.ID, heights.InstanceID, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	restored, offer := restoredMayCast(t, g, me.ID)
	if offer.MayCastCard != top[1] {
		t.Fatalf("the restored offer names %v, want the hidden land %v", offer.MayCastCard, top[1])
	}
	if err := restored.ResolveMayCast(offer.ID, me.ID, true); err != nil {
		t.Fatalf("ResolveMayCast: %v", err)
	}
	if _, ok := effectstest.CardOnBattlefield(restored, top[1]); !ok {
		t.Fatal("the restored yes did not play the hidden land")
	}
	if got := restored.LandsPlayedThisTurnFor(me.ID); got != 1 {
		t.Errorf("lands played = %d, want 1 (CR 305.2a)", got)
	}
}

// --- Ziatora's Envoy (free play from the top) ---------------------------------

// The Envoy's land offer: the restored yes plays the top land, and the
// restored no puts it into the hand.
func TestAZiatorasEnvoyLandOfferIsARestorePoint(t *testing.T) {
	for _, accept := range []bool{true, false} {
		tb := effectstest.NewEnvoyTable(t)
		land := tb.Top("Forest", "Basic Land — Forest", "", "")
		tb.Attack(t)

		restored, c := restoredMayCast(t, tb.G, tb.Me.ID)
		if c.MayCastKeyword != game.MayCastKeywordPlayOrHand || c.MayCastCard != land {
			t.Fatalf("restored offer %q over %v, want %q over the land", c.MayCastKeyword, c.MayCastCard, game.MayCastKeywordPlayOrHand)
		}
		if err := restored.ResolveMayCast(c.ID, tb.Me.ID, accept); err != nil {
			t.Fatalf("ResolveMayCast: %v", err)
		}
		rme := restored.PlayerByIDForEffect(tb.Me.ID)
		_, played := effectstest.CardOnBattlefield(restored, land)
		switch {
		case accept && (!played || rme.Hand.Contains(land)):
			t.Error("the restored yes did not play the land")
		case !accept && (played || !rme.Hand.Contains(land)):
			t.Error("the restored no did not put the land into the hand")
		}
		if rme.Library.Contains(land) {
			t.Error("the land is still in the library")
		}
	}
}
