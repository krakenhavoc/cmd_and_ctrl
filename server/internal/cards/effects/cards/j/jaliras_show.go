package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jalira's Show — Plane — Las Vegas (Unknown Event playtest):
//
//	"Whenever you attack, create a 1/1 red Performer creature token with
//	 flying.
//	 Whenever you planeswalk here or chaos ensues, destroy up to one target
//	 creature. When you do, its controller reveals cards from the top of
//	 their library until they reveal a creature card. The player puts that
//	 card onto the battlefield, then puts the rest on the bottom of their
//	 library in a random order."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The
// Performer is the token this text describes in full (S82 seam S8-36,
// Q18 (a)): a 1/1 red Performer creature with flying. "Whenever you
// attack" is one trigger per attack declaration. The destroy is Jalira's
// Showroom's with "when you do" in front of the reveal: a reflexive
// trigger (CR 603.12) that exists only when the creature was destroyed —
// an indestructible or regenerated one starts nothing. "Its controller"
// is who controlled the creature as the ability resolved (CR 608.2h).
//
// No simplification.
func init() {
	const oracle = "eea700a1-a5f5-4b9e-aa03-8e092deb7396"
	performer := effects.SelfDefinedTokenRow("1/1 red Performer with flying", oracle)
	attack := effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return effects.AttackDeclaredByYou(ev, source.Controller)
	}, "Jalira's Show — create a 1/1 red Performer creature token with flying",
		func(g *game.Game, item *game.StackItem) error {
			return g.CreateTokenForEffect(item.Controller, effects.NewContext(g, item).TextToken(performer), 1)
		}))
	destroy := effects.Targeting(
		effects.WhenYouPlaneswalkToThisOrChaosEnsues("Jalira's Show — destroy up to one target creature",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id := effects.FirstLegalBattlefieldTarget(ctx)
				if id == uuid.Nil {
					return nil
				}
				c, ok := g.LookupCardForEffect(id)
				if !ok {
					return nil
				}
				// The reflexive half exists only if the creature was
				// destroyed: the keyed destroy reports what it destroyed.
				then := effects.WithCarry(ctx.ItemTail(jalirasShowDestroyed), c.Controller)
				return g.DestroyPermanentsKeyedForEffect([]uuid.UUID{id}, then)
			}),
		effects.TargetCreature("up to one target creature").WithCount(0, 1))
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Jalira's Show",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{attack, destroy},
	})
}

// jalirasShowDestroyed starts the reflexive trigger when the creature was
// destroyed (o.IDs holds it); Carry is its controller as the ability
// resolved. An on-disk key: never renamed, never reused.
var jalirasShowDestroyed = effects.CardTail("then/jaliras-show-destroyed", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 || len(o.Tail.Carry) == 0 {
		return nil
	}
	return effects.ReflexiveTrigger{
		Label:   "Jalira's Show — its controller reveals until a creature card and puts it onto the battlefield",
		Players: []uuid.UUID{o.Tail.Carry[0]},
		Body:    jalirasShowReveal,
	}.Apply(ctx)
})

// jalirasShowReveal is the reflexive half: the destroyed creature's
// controller reveals until a creature card, puts it onto the battlefield
// and the rest on the bottom in a random order. An on-disk key.
var jalirasShowReveal = game.ReflexiveBody("jaliras-show/reveal-until-creature",
	effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		for _, p := range ctx.Payload() {
			if p.Kind == game.TargetPlayer {
				return effects.RevealUntilThenPutOntoBattlefieldFor(ctx, p.ID, effects.Creature(), "Jalira's Show")
			}
		}
		return nil
	}), nil)
