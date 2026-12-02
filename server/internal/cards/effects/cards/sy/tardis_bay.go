package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TARDIS Bay — Plane — Gallifrey (Doctor Who, S82 #5473):
//
//	"The first spell you cast during each of your turns with mana value 2
//	 or greater has cascade. (When you cast that spell, exile cards from
//	 the top of your library until you exile a nonland card that costs
//	 less. You may cast it without paying its mana cost. Put the exiled
//	 cards on the bottom in a random order.)
//	 When chaos ensues, gain control of target artifact. Then planeswalk."
//
// A plane (ADR 0216 §6). The static is Maelstrom Nexus's granted cascade
// (GrantsCascade) read from the command zone for the planar controller,
// narrowed to their own turn and to the first spell they cast that turn
// whose mana value as cast (EventCast's Amount, CR 202.3) is 2 or more: a
// cheaper spell cast earlier does not use it up, and a second spell of 2
// or more is skipped. The chaos ability takes the artifact for good (an
// indefinite layer-2 effect, which outlives the plane), then the planar
// controller planeswalks (CR 701.31). An illegal target at resolution
// means the whole ability does nothing (CR 608.2b), the planeswalk too.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "424b2702-e7c6-4056-8466-a43782d7df2b",
		Name:         "TARDIS Bay",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.S82AfrB16GrantsCascadeWhen("TARDIS Bay — cascade", tardisBayFirstSpellOfTwoOrMore),
			effects.Targeting(effects.WheneverChaosEnsues("TARDIS Bay — gain control of target artifact, then planeswalk",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetCard {
							continue
						}
						if err := (effects.GainControl{Target: t.ID, Duration: game.IndefiniteDuration(), Label: "TARDIS Bay — gains control"}).Apply(ctx); err != nil {
							return err
						}
					}
					return g.PlaneswalkForEffect(item.Controller)
				}),
				effects.TargetPermanent("target artifact", effects.Artifact())),
		},
	})
}

// tardisBayFirstSpellOfTwoOrMore is "the first spell you cast during each
// of your turns with mana value 2 or greater": it is the planar
// controller's turn, the spell's mana value as cast is 2 or more, and no
// spell they cast earlier this turn had a mana value of 2 or more.
func tardisBayFirstSpellOfTwoOrMore(ev game.Event, source *game.Card, g *game.Game) bool {
	if ev.Amount < 2 || !effects.IsActivePlayer(g, source.Controller) {
		return false
	}
	for _, e := range g.EventsThisTurn() {
		if e.Seq >= ev.Seq {
			break
		}
		if e.Kind == game.EventCast && e.Actor == source.Controller && e.Amount >= 2 {
			return false
		}
	}
	return true
}
