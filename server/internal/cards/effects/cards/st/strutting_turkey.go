package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Strutting Turkey — Host Creature — Bird {3}{W}, 2/2 (Unstable, S82 GAP7
// f153, #6479):
//
//	"When this creature enters, exile target creature card with mana value 2
//	 or less from your graveyard. If it has augment, combine it with a host
//	 you control. Otherwise, put it onto the battlefield."
//
// A host (S7-09, game/augment.go): the enters trigger is its host ability.
// The card is chosen as the trigger goes on the stack and re-checked as it
// resolves (CR 608.2b). Once it is exiled, an augment card is combined
// with a host you control (the engine combines from exile as well as from
// a hand, CombineAugmentForEffect): the only host is used, several ask you
// which, none leaves the card in exile. Any other card is put onto the
// battlefield under your control.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0aee11c8-9881-43c8-9c0e-544960c831e7",
		Name:         "Strutting Turkey",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.HostETB(effects.Targeting(effects.WhenThisEnters("Strutting Turkey — exile target creature card with mana value 2 or less from your graveyard; combine it with a host or put it onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := ctx.ClauseTarget(0)
					if !ok {
						return nil
					}
					return effects.ExileTarget{Target: t.ID, ThenTail: ctx.ItemTail(struttingTurkeyExiled)}.Apply(ctx)
				}),
				effects.TargetCardInGraveyard("target creature card with mana value 2 or less from your graveyard", effects.YouOwn(), effects.Creature(), effects.ManaValueLE(2)))),
		},
	})
}

func struttingTurkeyHosts(g *game.Game, player uuid.UUID) []uuid.UUID {
	return effects.PermanentsControlledByMatching(g, player, effects.IsHost())
}

// struttingTurkeyExiled is the rest of the sentence, for the card that
// reached exile. An on-disk key: never renamed, never reused.
var struttingTurkeyExiled = effects.CardTail("then/strutting-turkey-exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	id := o.IDs[0]
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	if !effects.F155HostOrHasAugment(c) || c.HasSupertype(game.HostSupertype) {
		return effects.ReturnFromExile{Target: id, Controller: ctx.Controller()}.Apply(ctx)
	}
	hosts := struttingTurkeyHosts(ctx.Game, ctx.Controller())
	switch len(hosts) {
	case 0:
		return nil
	case 1:
		ctx.Game.CombineAugmentForEffect(ctx.Controller(), id, hosts[0])
		return nil
	}
	return effects.ChoosePermanents{
		Question: "Strutting Turkey — choose a host you control to combine " + c.PublicName() + " with",
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			return struttingTurkeyHosts(g, of), 1, 1
		},
		Keyed: struttingTurkeyHostChosen,
		Carry: []uuid.UUID{id},
	}.Apply(ctx)
})

// struttingTurkeyHostChosen combines the exiled augment card with the
// chosen host. An on-disk key: never renamed, never reused.
var struttingTurkeyHostChosen = effects.RegisterPermanentsPick("prompt-run/strutting-turkey-host", effects.PermanentsDef{
	ThenRun: func(ctx *effects.Context, picked game.PromptedPicks, r game.RunDone) error {
		hosts := picked.Cards()
		if len(hosts) == 0 || len(r.Carry) == 0 {
			return nil
		}
		ctx.Game.CombineAugmentForEffect(ctx.Controller(), r.Carry[0], hosts[0])
		return nil
	},
})
