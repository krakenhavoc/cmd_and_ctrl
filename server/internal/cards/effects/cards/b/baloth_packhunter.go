package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Baloth Packhunter — Creature — Beast {3}{G}, 3/3 (Arena Beta, S82 gap7 f083,
// #6479):
//
//	"Trample
//	 When this creature enters, put two +1/+1 counters on each other creature
//	 you control named Baloth Packhunter."
//
// "Other" is object identity (CR 109.1) and the name is read through the
// layers (a copy named Baloth Packhunter counts). The set is fixed as the
// trigger resolves (CR 608.2); each creature gets one placement of two
// counters, so a counter replacement applies once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ee4c29c3-f790-4e5e-a0d1-d47af7b62753",
		Name:            "Baloth Packhunter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Baloth Packhunter — put two +1/+1 counters on each other creature you control named Baloth Packhunter",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() && c.InstanceID != item.SourceCardID &&
							game.HasName(c, "Baloth Packhunter") {
							ids = append(ids, c.InstanceID)
						}
					}
					for _, id := range ids {
						if !effects.OnBattlefield(g, id) {
							continue
						}
						if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 2}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
