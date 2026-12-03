package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Life Cloud — Sorcery {X}{W}{W}{W} (Unknown Event playtest, gap7 f062, #6479):
//
//	"Each player gains X life, draws X cards, returns X creatures from their
//	 graveyard to the battlefield, then returns X lands from their graveyard to the
//	 battlefield."
//
// Four steps, each over every player in turn order from the caster (a sorcery, so
// the caster is the active player, CR 101.4): everyone gains X, then everyone draws
// X, then each player chooses X creature cards from their own graveyard (all of
// them when fewer, CR 608.2) and they come back together, then the same for lands.
// The choices are Rise of the Witch-king's ReturnChosenFromGraveyard, a prompt to
// each player over their own graveyard; X of 0 does nothing at all, so no prompt
// is asked (the primitive reads a zero ceiling as "all", which is not what X = 0
// says).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "742bd7b1-3c66-48e3-a869-08f1b6c83b78",
		Name:         "Life Cloud",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			players := effects.TablePlayers(ctx)
			for _, p := range players {
				if err := (effects.GainLife{Player: p, Amount: x}).Apply(ctx); err != nil {
					return err
				}
			}
			for _, p := range players {
				if err := (effects.DrawCards{Player: p, N: x}).Apply(ctx); err != nil {
					return err
				}
			}
			for _, p := range players {
				if err := (effects.ReturnChosenFromGraveyard{
					Player:   p,
					Question: "Life Cloud — return X creature cards from your graveyard to the battlefield",
					Match:    func(c game.Card) bool { return c.IsCreature() },
					Min:      x, Max: x,
				}).Apply(ctx); err != nil {
					return err
				}
			}
			for _, p := range players {
				if err := (effects.ReturnChosenFromGraveyard{
					Player:   p,
					Question: "Life Cloud — return X land cards from your graveyard to the battlefield",
					Match:    func(c game.Card) bool { return c.IsLand() },
					Min:      x, Max: x,
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
