package testst

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_step_trigger_player_test.go — #9448. Under shared team turns
// Ghirapur Orrery's "each player's upkeep … that player draws" triggers
// once for each player of the active team (CR 805.4d). The two triggers
// have one label, so the prompt, the stack and the log name the player.

const orreryLabel9448 = "Ghirapur Orrery — that player draws three cards"

// orreryUpkeep9448 stops at seat 0's upkeep with every hand empty and
// seat 2's Orrery triggered.
func orreryUpkeep9448(t *testing.T, teams bool) *game.Game {
	t.Helper()
	prev := game.OracleRulesText
	game.OracleRulesText = func(id string) (string, bool) {
		return "Each player may play an additional land on each of their turns.\nAt the beginning of each player's upkeep, if that player has no cards in hand, that player draws three cards.", id == effectstest.C2GhirapurOrreryOracle
	}
	t.Cleanup(func() { game.OracleRulesText = prev })
	g := game.NewGame()
	for _, name := range []string{"Ada", "Bo", "Cy", "Di"} {
		deck := make([]game.Card, 40)
		for j := range deck {
			deck[j] = game.NewCard("filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(name, deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if teams {
		on := true
		if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
			t.Fatalf("UpdateSettings: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	other := 1
	if teams {
		other = 2
	}
	effectstest.AdvanceToUpkeepOf(t, g, other)
	orrery := effectstest.PushCatalogPermanent(g, g.Seats[2].ID, "Ghirapur Orrery", "Artifact", effectstest.C2GhirapurOrreryOracle, false)
	g.WithWriteLock(func() {
		// Every seat can see it, so the log may name it.
		c, _ := g.LookupCardPtrForEffect(orrery)
		c.KnownBy = map[uuid.UUID]bool{}
		for _, p := range g.Seats {
			c.KnownBy[p.ID] = true
		}
		g.Seats[2].TriggerOrder = game.TriggerOrderAlways
	})
	for i := 0; i < 80 && !(g.Turn.ActiveSeat == 0 && g.Turn.Step == game.StepUpkeep); i++ {
		g.WithWriteLock(func() {
			for _, p := range g.Seats {
				p.Hand.Cards = nil
			}
		})
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		if g.Turn.Step != game.StepUpkeep || g.Turn.ActiveSeat != 0 {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	return g
}

func logTexts9448(v protocol.GameView, kind protocol.LogKind) []string {
	var out []string
	for _, e := range v.Log {
		if e.Kind == kind && e.Label == orreryLabel9448 {
			out = append(out, e.Text)
		}
	}
	return out
}

func TestTeamStepTriggersNameThePlayerTheyAreFor(t *testing.T) {
	g := orreryUpkeep9448(t, true)
	ada, bo, cy := g.Seats[0].ID.String(), g.Seats[1].ID.String(), g.Seats[2].ID
	both := []string{ada, bo}

	v := protocol.ViewOfGameFor(g, cy.String())
	var order *protocol.PendingChoiceView
	for i := range v.PendingChoices {
		if v.PendingChoices[i].Kind == string(game.PendingChoiceTriggerOrder) {
			order = &v.PendingChoices[i]
		}
	}
	if order == nil {
		t.Fatalf("no trigger-order prompt: %+v", v.PendingChoices)
	}
	var named []string
	var ids []uuid.UUID
	for _, o := range order.TriggerOptions {
		if o.Label != orreryLabel9448 {
			t.Errorf("option label %q changed", o.Label)
		}
		named = append(named, o.AboutPlayer)
		ids = append(ids, uuid.MustParse(o.ID))
	}
	if !slices.Equal(named, both) {
		t.Fatalf("the order rows are for %v, want Ada then Bo %v", named, both)
	}

	if err := g.ResolveTriggerOrder(uuid.MustParse(order.ID), cy, ids); err != nil {
		t.Fatalf("ResolveTriggerOrder: %v", err)
	}
	// The player is on the item, so a restored table still names them.
	g = effectstest.RestoreThroughJSON(t, g)
	v = protocol.ViewOfGameFor(g, ada)
	named = nil
	for _, it := range v.StackItems {
		if it.Label != orreryLabel9448 {
			t.Errorf("stack label %q changed", it.Label)
		}
		named = append(named, it.AboutPlayer)
	}
	slices.Sort(named)
	slices.Sort(both)
	if !slices.Equal(named, both) {
		t.Errorf("the stack's triggers are for %v, want one each %v", named, both)
	}
	want := []string{"Cy's trigger: " + orreryLabel9448 + " (for Ada)", "Cy's trigger: " + orreryLabel9448 + " (for Bo)"}
	if got := logTexts9448(v, protocol.LogTrigger); !slices.Equal(got[max(0, len(got)-2):], want) {
		t.Errorf("trigger lines %q, want %q", got, want)
	}

	for i := 0; i < 4 && g.Stack != nil && len(g.StackMeta) > 0; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	v = protocol.ViewOfGameFor(g, ada)
	got := logTexts9448(v, protocol.LogResolve)
	got = got[max(0, len(got)-2):]
	slices.Sort(got)
	want = []string{orreryLabel9448 + " (for Ada) resolved", orreryLabel9448 + " (for Bo) resolved"}
	if !slices.Equal(got, want) {
		t.Errorf("resolve lines %q, want %q", got, want)
	}
}

// A free-for-all upkeep has one player: nothing is added.
func TestFreeForAllStepTriggerNamesNobody(t *testing.T) {
	g := orreryUpkeep9448(t, false)
	v := protocol.ViewOfGameFor(g, g.Seats[0].ID.String())
	if len(v.StackItems) != 1 || v.StackItems[0].Label != orreryLabel9448 || v.StackItems[0].AboutPlayer != "" {
		t.Fatalf("stack %+v, want one Orrery trigger for nobody in particular", v.StackItems)
	}
	got := logTexts9448(v, protocol.LogTrigger)
	if len(got) == 0 || got[len(got)-1] != "Cy's trigger: "+orreryLabel9448 {
		t.Errorf("trigger lines %q", got)
	}
}
