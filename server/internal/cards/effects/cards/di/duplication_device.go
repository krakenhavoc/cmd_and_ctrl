package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/google/uuid"
)

// Duplication Device — Artifact — Contraption (Unstable, S82 GAP7 f146,
// #6479):
//
//	"Whenever you crank this Contraption, until end of turn, target creature
//	 becomes a copy of any creature on the battlefield, except it's an
//	 artifact in addition to its other types."
//
// The creature copied is no target: its controller chooses it as the
// trigger resolves, any creature on the battlefield (the target itself
// included). The copy is one record until end of turn (BecomeCopy), and
// the "except" adds the artifact type to the copied values.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5dee1b7e-7175-481d-9fa1-1873c73ffafc",
		Name:         "Duplication Device",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCrankThis("Duplication Device", duplicationDeviceResolve), effects.TargetCreature("target creature")),
		},
	})
}

func duplicationDeviceResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return effects.ChoosePermanents{
		Question: "Duplication Device — choose a creature on the battlefield; the target becomes a copy of it",
		Candidates: func(g *game.Game, _ uuid.UUID) ([]uuid.UUID, int, int) {
			var out []uuid.UUID
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.IsCreature() {
					out = append(out, c.InstanceID)
				}
			}
			return out, 1, 1
		},
		Keyed: duplicationDeviceChosen,
		Carry: []uuid.UUID{t.ID},
	}.Apply(ctx)
}

// duplicationDeviceChosen makes the target a copy of what was chosen. An
// on-disk key.
var duplicationDeviceChosen = effects.RegisterPermanentsPick("prompt-run/s82-gap7-f146-duplication-device", effects.PermanentsDef{
	ThenRun: func(ctx *effects.Context, picked game.PromptedPicks, r game.RunDone) error {
		cards := picked.Cards()
		if len(cards) == 0 || len(r.Carry) == 0 || !effects.OnBattlefield(ctx.Game, r.Carry[0]) {
			return nil
		}
		return effects.BecomeCopy{
			Targets: []uuid.UUID{r.Carry[0]},
			Of:      cards[0],
			Except:  func(v *game.PrintedValues) { v.AddCardType("Artifact") },
			Label:   "Duplication Device — becomes a copy until end of turn",
		}.Apply(ctx)
	},
})
