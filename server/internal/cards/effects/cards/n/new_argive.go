package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// New Argive — Plane — Dominaria (March of the Machine Commander, S82 gap7
// f002, #6479):
//
//	"Whenever a historic creature you control attacks, it gets +2/+2 until
//	 end of turn. (Artifacts, legendaries, and Sagas are historic.)
//	 Whenever chaos ensues, reveal cards from the top of your library until
//	 you reveal a historic card. Put that card into your hand and the rest
//	 on the bottom of your library in a random order."
//
// A plane (ADR 0216 §6), controlled by the planar controller (CR 901.6). The
// first ability triggers once for each historic creature (CR 700.6) that
// player declares as an attacker, read as it is declared; the pump goes on
// that attacker as the object it was, so one that left the battlefield since
// gets nothing. The chaos ability (CR 311.7) is the shared reveal-until run:
// the hit goes to the hand and every other revealed card goes under in a
// random order; with no historic card the whole library is revealed and goes
// under.
//
// No simplification.
func init() {
	const label = "New Argive — the attacking historic creature gets +2/+2 until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "08427dab-3874-4a29-bd63-cbd16c1d229d",
		Name:         "New Argive",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			{
				Watches: []game.EventKind{game.EventAttack},
				Key:     label,
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					if !effects.AttackDeclaredByYou(ev, source.Controller) {
						return false
					}
					c, ok := g.LookupCardForEffect(ev.CardID)
					return ok && c.IsCreature() && effects.B09IsHistoric(c)
				},
				Build: effects.EventCardTriggerItem(label),
				Effect: func(g *game.Game, item *game.StackItem) error {
					o := item.Params.Object
					c, ok := g.LookupCardForEffect(o.ID)
					if !ok || c.ObjectEpoch != o.Epoch || !effects.OnBattlefield(g, o.ID) {
						return nil
					}
					return effects.BoostUntilEOT{Target: o.ID, Power: 2, Toughness: 2, Label: "New Argive — +2/+2"}.Apply(effects.NewContext(g, item))
				},
			},
			effects.WheneverChaosEnsues("New Argive — reveal until a historic card; put it into your hand and the rest on the bottom in a random order",
				effects.SocB30RevealUntilToHandRestBottom("New Argive", effects.B09IsHistoric)),
		},
	})
}
