package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Asmoranomardicadaistinaculdacar's Kitchen — Plane — Hell (Unknown Event):
//
//	"Whenever you planeswalk here and whenever a creature enters under
//	 your control, create a Food token.
//	 Whenever you gain life, target opponent loses that much life.
//	 Whenever Chaos ensues, you may sacrifice any number of artifacts or
//	 creatures. Draw that many cards and lose that much life."
//
// The first ability is ONE trigger with two conditions (OnAny): the
// planeswalk here and a creature entering under the planar controller's
// control (the plane itself is not a creature, so "another" never matters).
// The drain is Vito's: the amount is the life gained. The chaos ability's
// sacrifice is "you may" with a floor of none, and the cards drawn and the
// life lost are the number actually sacrificed.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1d2bad25-dbe3-4b51-a78b-4a95dd5669fe",
		Name:         "Asmoranomardicadaistinaculdacar's Kitchen",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventPlaneswalkTo, game.EventETB}, kitchenWalkedHereOrCreatureEntered,
				"Asmoranomardicadaistinaculdacar's Kitchen — create a Food token", effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
			effects.WheneverYouGainLifeTargetOpponentLosesThatMuch("Asmoranomardicadaistinaculdacar's Kitchen — target opponent loses that much life"),
			effects.WheneverChaosEnsues("Asmoranomardicadaistinaculdacar's Kitchen — you may sacrifice any number of artifacts or creatures; draw that many cards and lose that much life",
				func(g *game.Game, item *game.StackItem) error {
					return effects.ChoosePermanents{
						Question: "Asmoranomardicadaistinaculdacar's Kitchen — sacrifice any number of artifacts or creatures",
						Keyed:    kitchenSacrificed,
						Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
							var out []uuid.UUID
							for _, c := range g.BattlefieldCardsForEffect() {
								if c.Controller == of && (c.IsCreature() || c.IsArtifact()) {
									out = append(out, c.InstanceID)
								}
							}
							return out, 0, 0
						},
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

func kitchenWalkedHereOrCreatureEntered(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventPlaneswalkTo:
		return ev.CardID == source.InstanceID && ev.Actor == source.Controller
	case game.EventETB:
		return effects.CreatureEnteredUnderYourControl(ev, source, lki, g)
	}
	return false
}

// kitchenSacrificed draws and loses life once the sacrifices have been made.
// An on-disk key: never renamed, never reused.
var kitchenSacrificed = effects.RegisterPermanentsPick("prompt-run/asmoranomardicadaistinaculdacars-kitchen-sacrifice", effects.PermanentsDef{
	Sacrifice: true,
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		n := picked.Count()
		if n == 0 {
			return nil
		}
		if err := (effects.DrawCards{N: n}).Apply(ctx); err != nil {
			return err
		}
		return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), ctx.Controller(), -n)
	},
})
