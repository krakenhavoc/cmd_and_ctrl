package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// commander_leaves_return_bot_test.go is #8481 through the real engine and
// catalog: an opponent's Grasp of Fate exiles the bot's commander "until
// this enchantment leaves the battlefield". The bot sends it home with
// Config.CommanderSkipsLeavesReturns, and #7784's wait keeps it in exile
// without.

const graspOfFateOracle = "1b26a54f-6c27-4940-b77e-2a66175c5eff"

func TestBotSendsItsCommanderHomeFromAnOpponentsGraspOfFate(t *testing.T) {
	for _, on := range []bool{true, false} {
		g := newSettledTable(t, 8481)
		active, bot := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		c := game.Card{
			InstanceID: uuid.New(), Name: "Test Commander", TypeLine: "Legendary Creature — Bear",
			Power: 2, Toughness: 2, Owner: bot.ID, Controller: bot.ID, IsCommander: true,
		}
		c.AddKnowersAll(seatIDs(g))
		g.Battlefield.PushTop(c)
		effectstest.CastCatalogSpell(t, g, "Grasp of Fate", "Enchantment", graspOfFateOracle, nil)
		for i := 0; i < 16 && effectstest.CommanderReturnPromptFor(g, bot.ID) == nil; i++ {
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.HobAnswerTargets(t, g, active.ID, c.InstanceID)
			effectstest.HobAnswerOrder(t, g, active.ID)
		}
		cfg := heuristic.DefaultConfig()
		cfg.CommanderSkipsLeavesReturns = on
		label := answerCommanderReturnAsTheBot(t, g, bot.ID, cfg)
		home := bot.Command.Contains(c.InstanceID)
		if home != on {
			t.Errorf("switch %v: answered %q, commander in the command zone %v, want %v", on, label, home, on)
		}
	}
}
