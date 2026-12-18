package botarena_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fling_kill_test.go — #6724 on a real engine: Ziatora, the Incinerator's
// end step with a 4/4 to fling and an opponent at 3. The bot sacrifices
// the 4/4 (Config.FlingKills), then aims the reflexive trigger's damage
// at that opponent rather than at the 5/5 another seat controls.

type flingParams struct {
	CardIDs []string `json:"card_ids"`
	Target  *struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	} `json:"target"`
	Targets []struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	} `json:"targets"`
}

// flingDecide asks pol for seat me's move and returns it, decoded.
func flingDecide(t *testing.T, g *game.Game, pol *heuristic.Policy, me uuid.UUID) (legal.Move, flingParams, string) {
	t.Helper()
	in := aiseat.Input{View: protocol.FilterViewFor(protocol.ViewOfGame(g), me.String()), Seat: me}
	in.Moves = legal.EnumerateForWithOptions(g, me, legal.Options{OrderTargets: pol.TargetOrder(in), FullestTargetSets: pol.FullestTargetSets()})
	if len(in.Moves) == 0 {
		t.Fatal("no moves for the bot")
	}
	d, err := pol.Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	m := in.Moves[d.Index]
	var p flingParams
	if err := json.Unmarshal(m.Params, &p); err != nil {
		t.Fatal(err)
	}
	return m, p, d.Reason
}

func flingGame(t *testing.T, cfg heuristic.Config) (opp *game.Player, oppBefore int, fodderGone bool, bigLife int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.B29Push(g, me.ID, "Ziatora, the Incinerator", "Legendary Creature — Demon Dragon", effectstest.B29ZiatoraOracle, "{3}{B}{R}{G}", 6, 6, "B", "R", "G")
	fodder := effectstest.B16Creature(g, me.ID, "Fodder", "Creature — Goblin", 4, 4, "R")
	effectstest.B16Creature(g, other.ID, "Big Threat", "Creature — Beast", 4, 4, "G")
	opp.Life = 3
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		c.KnownBy = map[uuid.UUID]bool{}
		for _, s := range g.Seats {
			c.KnownBy[s.ID] = true
		}
	}
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID) == nil {
		t.Fatal("Ziatora's sacrifice was not asked")
	}
	pol := heuristic.NewWithConfig(cfg)
	m, p, _ := flingDecide(t, g, pol, me.ID)
	if len(p.CardIDs) == 0 {
		return opp, 3, false, other.Life
	}
	if p.CardIDs[0] != fodder.String() {
		t.Fatalf("the bot sacrificed %q, want the Fodder", m.Label)
	}
	effectstest.AnswerOwnPermanents(t, g, me.ID, fodder)
	effectstest.B04WaitForPick(t, g, me.ID)
	m, p, why := flingDecide(t, g, pol, me.ID)
	if cfg.FlingKills && !strings.Contains(why, "flung creature") {
		t.Errorf("the reflexive pick was priced by %q, not by the flung creature's damage", why)
	}
	tg := p.Target
	if tg == nil && len(p.Targets) == 1 {
		tg = &p.Targets[0]
	}
	if tg == nil {
		t.Fatalf("the reflexive trigger's pick %q names no target", m.Label)
	}
	id := uuid.MustParse(tg.ID)
	if tg.Kind == "player" {
		effectstest.PickPlayer(t, g, me.ID, id)
	} else {
		effectstest.PickCard(t, g, me.ID, id)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return opp, 3, true, other.Life
}

func TestZiatoraFlingsIntoTheSeatItKills(t *testing.T) {
	opp, _, flung, _ := flingGame(t, heuristic.DefaultConfig())
	if !flung {
		t.Fatal("the bot declined to sacrifice the 4/4 with an opponent at 3")
	}
	if opp.Life > 0 && !opp.Eliminated {
		t.Errorf("the opponent at 3 is on %d: the 4 damage went elsewhere", opp.Life)
	}
	off := heuristic.DefaultConfig()
	off.FlingKills = false
	if _, _, flung, _ := flingGame(t, off); flung {
		t.Error("with FlingKills off the bot still flung; the test no longer shows #6724")
	}
}
