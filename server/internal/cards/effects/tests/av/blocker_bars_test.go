package testsav

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// blocker_bars_test.go — #7550, ADR 0045's amendment of 2026-12-23: the
// "can't be blocked by creatures with power 2 or less" rules on the wire,
// wherever they come from.

const (
	barsQuestingBeast = "b685757b-521e-4353-a233-97052359723d"
	barsSaddle        = "f6cd939e-6b45-4d47-b251-7a09a149dedd"
	barsHish          = "0f15dd1b-3d32-4d58-ba46-957f108ae677"
	barsDelney        = "245d0ccf-87b6-460a-8b99-9e2079f2d375"
)

// barsOf is the battlefield card's cant_be_blocked_by rows, in words.
func barsOf(t *testing.T, g *game.Game, id uuid.UUID) string {
	t.Helper()
	for _, c := range protocol.ViewOfGame(g).Battlefield.Cards {
		if c.InstanceID != id.String() {
			continue
		}
		out := ""
		for _, r := range c.CantBeBlockedBy {
			out += "[" + r.Kind
			if r.Amount != nil {
				out += fmt.Sprintf(" %d", *r.Amount)
			}
			out += "]"
		}
		return out
	}
	t.Fatalf("%s is not on the battlefield in the view", id)
	return ""
}

func wantBars(t *testing.T, g *game.Game, what string, id uuid.UUID, want string) {
	t.Helper()
	if got := barsOf(t, g, id); got != want {
		t.Errorf("%s: cant_be_blocked_by = %q, want %q", what, got, want)
	}
}

func TestQuestingBeastListsItsBlockRuleUntilItLosesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beast := effectstest.B12Push(g, me.ID, "Questing Beast", "Legendary Creature — Beast", barsQuestingBeast, 4, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	wantBars(t, g, "Questing Beast", beast, "[power_at_most 2]")
	wantBars(t, g, "another creature", bear, "")
	wantBars(t, g, "an opponent's creature", theirs, "")

	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{Controller: opp.ID, SourceCardID: beast})
		if err := effects.UntilEndOfTurn(ctx, beast, nil, "loses all abilities", game.LoseAllAbilitiesMod()); err != nil {
			t.Fatal(err)
		}
	})
	wantBars(t, g, "Questing Beast with no abilities", beast, "")
}

func TestAnEffectsBlockRuleIsListedWhileItLasts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{Controller: me.ID, SourceCardID: bear})
		for _, m := range []game.Mod{
			effects.CantBeBlockedByPowerMod(2),
			game.CantBeBlockedByPowerAtLeastMod(5, "creatures with power 5 or greater"),
			// Not a comparison of power: left out.
			game.CantBeBlockedByColorMod("R"),
		} {
			if err := effects.UntilEndOfTurn(ctx, bear, nil, "test", m); err != nil {
				t.Fatal(err)
			}
		}
	})
	wantBars(t, g, "the creature the effects name", bear, "[power_at_most 2][power_at_least 5]")
	wantBars(t, g, "another creature", other, "")
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	wantBars(t, g, "the creature next turn", bear, "")
}

func TestOtherPermanentsBlockRulesAreListedOnTheCreaturesTheyBind(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rider := effectstest.B12Creature(g, me.ID, "Rider", "Creature — Knight", 3, 3)
	saddle := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), OracleID: barsSaddle, Name: "Saddle of the Cavalier",
		TypeLine: "Artifact — Equipment", Owner: me.ID, Controller: me.ID,
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: rider},
	})
	wantBars(t, g, "the equipped creature", rider, "[power_at_most 3]")
	wantBars(t, g, "the Equipment", saddle, "")

	// Hish of the Snake Cult grants daunt to Snakes its controller controls.
	snake := effectstest.B12Creature(g, me.ID, "Snake", "Creature — Snake", 1, 1)
	theirSnake := effectstest.B12Creature(g, opp.ID, "Their Snake", "Creature — Snake", 1, 1)
	effectstest.B12Push(g, me.ID, "Hish of the Snake Cult", "Legendary Creature — Snake", barsHish, 2, 5)
	wantBars(t, g, "a Snake with daunt", snake, "[power_at_most 2]")
	wantBars(t, g, "an opponent's Snake", theirSnake, "")

	// Delney, Streetwise Lookout: your creatures with power 2 or less.
	effectstest.B12Push(g, me.ID, "Delney, Streetwise Lookout", "Legendary Creature — Human Scout", barsDelney, 2, 2)
	wantBars(t, g, "a small creature beside Delney", snake, "[power_at_most 2][power_at_least 3]")
	wantBars(t, g, "a power-3 creature beside Delney", rider, "[power_at_most 3]")
}

func TestTheRingBearerListsGreaterPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 2)
	effectstest.RingTempt(t, g, me.ID)
	effectstest.AnswerRing(t, g, me.ID, bear)
	wantBars(t, g, "the Ring-bearer", bear, "[power_greater_than_own]")
	wantBars(t, g, "another creature", other, "")
}

// Every catalogued "can't be blocked by creatures with power N or less /
// greater" rule declares its bar. A card that builds one from
// CantBeBlockedBy and PowerLE works, and the view and the bots never see
// it: use CantBeBlockedByPowerAtMost or CantBeBlockedByPowerAtLeast.
func TestPowerBlockRulesDeclareTheirBar(t *testing.T) {
	label := regexp.MustCompile(`^creatures with power (\d+) or (less|greater)$`)
	seen := 0
	check := func(name string, rules []game.BlockRule) {
		for _, r := range rules {
			m := label.FindStringSubmatch(r.Label)
			if m == nil || (r.Reason != "" && r.Reason != game.BlockReasonCantBeBlockedBy) {
				continue
			}
			seen++
			kind := game.BlockerPowerAtMost
			if m[2] == "greater" {
				kind = game.BlockerPowerAtLeast
			}
			if r.Bar.Kind != kind || fmt.Sprint(r.Bar.Amount) != m[1] || r.Binds == nil {
				t.Errorf("%s: %q declares %+v", name, r.Label, r.Bar)
			}
		}
	}
	for _, spec := range effects.All() {
		check(spec.Name, spec.BlockRules)
		for _, gr := range spec.Grants {
			check(spec.Name+" (granted)", gr.BlockRules)
		}
	}
	if seen < 50 {
		t.Errorf("read %d rules, want the catalog's 50 or more", seen)
	}
}
