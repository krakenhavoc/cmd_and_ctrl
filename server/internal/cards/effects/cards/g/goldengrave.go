package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goldengrave — Plane — Tarkir (Unknown Event playtest, S82 seam S8-13,
// #6479):
//
//	"When you planeswalk here, each player secretly chooses a Tarkir clan.
//	 Reveal the choices, then each player joins the clan they chose for as
//	 long you are on this plane.
//	 Whenever you attack a player not in your clan, creatures attacking that
//	 player get +2/+0 until end of turn.
//	 Whenever chaos ensues, each player in your clan draws two cards and
//	 creates a Treasure token."
//
// The secret choice is the secret choice round over the five clans (Abzan,
// Jeskai, Sultai, Mardu, Temur), asked of each player starting with the
// planar controller; the answers are revealed together and each player is in
// that clan while this plane object stays face up (PlaneAffiliationChoice,
// game.JoinOnPlaneForEffect). "You" is the planar controller (CR 901.6).
// "Whenever you attack a player" triggers once for each player attacked
// (OncePerBatchPerPlayer); a player is not in your clan unless both of you
// are in the same one, so a planar controller in no clan has nobody in it.
// The +2/+0 goes to the creatures attacking that player as the trigger
// resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6c4efd0a-cb3f-4a07-b9d5-51056d0f2ec9",
		Name:         "Goldengrave",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("Goldengrave — each player secretly chooses a Tarkir clan", func(g *game.Game, item *game.StackItem) error {
				return effects.PlaneAffiliationChoice{Kind: game.AffiliationClan, Values: effects.TarkirClans, Secret: true,
					Question: "Goldengrave — secretly choose a Tarkir clan"}.Apply(effects.NewContext(g, item))
			}),
			effects.OncePerBatchPerPlayer(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B16YouAttackedAPlayer(ev, source, g) && !inSameClan(g, source.Controller, ev.Target)
			}, "Goldengrave — creatures attacking that player get +2/+0 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					defender := effects.TriggerAttackTarget(item)
					return effects.BoostUntilEOT{
						Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
							return c.IsCreature() && c.AttackingTarget == defender
						},
						Power: 2,
						Label: "Goldengrave — +2/+0 until end of turn",
					}.Apply(effects.NewContext(g, item))
				})),
			effects.WheneverChaosEnsues("Goldengrave — each player in your clan draws two cards and creates a Treasure token",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, p := range effects.PlayersInTurnOrderFrom(g, item.Controller) {
						if !inSameClan(g, item.Controller, p) {
							continue
						}
						if err := (effects.DrawCards{Player: p, N: 2}).Apply(ctx); err != nil {
							return err
						}
						if err := (effects.CreateToken{Controller: p, Template: effects.TreasureToken(), N: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}

// inSameClan reports whether `other` is in `you`'s Tarkir clan: both hold a
// clan a face-up plane gave them, and it is the same one.
func inSameClan(g *game.Game, you, other uuid.UUID) bool {
	mine := g.PlaneAffiliationForEffect(you, game.AffiliationClan)
	return mine != "" && mine == g.PlaneAffiliationForEffect(other, game.AffiliationClan)
}
