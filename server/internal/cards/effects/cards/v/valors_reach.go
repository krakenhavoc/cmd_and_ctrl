package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Valor's Reach — Plane — Kylem (March of the Machine Commander, S82 GAP8
// g046, S8-28, #6479):
//
//	"Whenever your team attacks with exactly two creatures, those creatures
//	 gain double strike until end of turn.
//	 Whenever chaos ensues, untap up to two target creatures your team
//	 controls. If it's a main phase, there is an additional combat phase
//	 after this phase, followed by an additional main phase."
//
// "Your team" is you: the table has no teams (Sylvia Brightspear's reading).
// The attack trigger is Love on the Battlefield's "exactly two" reader on the
// planar controller's declaration, one trigger per declaration (CR 603.2c).
// "Those creatures" are the two declared: they are read from this combat's
// attack records (AttackersThisCombatForEffect), so one removed from combat
// before the trigger resolves still gains double strike, and one that left
// the battlefield is a new object and gains nothing (CR 400.7).
//
// The chaos ability untaps the targets still legal (CR 608.2b), then, only
// when a main phase is in progress, adds a combat phase and a main phase
// after it (CR 500.8; Relentless Assault's anchor, which adds nothing
// outside a main phase).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "61b5984a-de6a-4d5a-8b20-e2fb3b553a34",
		Name:         "Valor's Reach",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventAttack, effects.LoveOnTheBattlefieldExactlyTwo,
				"Valor's Reach — those creatures gain double strike until end of turn", valorsReachDoubleStrike)),
			effects.Targeting(effects.WheneverChaosEnsues("Valor's Reach — untap up to two target creatures your team controls; if it's a main phase, an additional combat phase and main phase",
				valorsReachChaos),
				effects.TargetCreature("up to two target creatures your team controls", effects.YouControl()).WithCount(0, 2)),
		},
	})
}

func valorsReachDoubleStrike(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item).AsGroupMember()
	var ids []uuid.UUID
	for _, ref := range g.AttackersThisCombatForEffect() {
		c, ok := g.LookupCardForEffect(ref.ID)
		if !ok || !effects.OnBattlefield(g, ref.ID) || g.ObjectEpochForEffect(ref.ID) != ref.Epoch || c.Controller != item.Controller {
			continue
		}
		ids = append(ids, ref.ID)
	}
	for _, id := range ids {
		if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"double strike"}, Label: "Valor's Reach — double strike"}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

func valorsReachChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (effects.UntapTarget{Target: t.ID}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.ExtraCombatAndMainAfterThisMain().Apply(ctx)
}
