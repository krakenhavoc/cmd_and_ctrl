package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gravitational Capture — Phenomenon (Unknown Event playtest, GAP7 seam S7-02;
// S82 GAP7 batch f195, #6479):
//
//	"When you encounter this phenomenon, each player reveals cards from the top
//	 of their library until they reveal a nonland permanent card with mana value 5
//	 or less. Each player puts that card onto the battlefield under the control of
//	 the player on their left and the other cards they revealed on the bottom of
//	 their library in a random order.
//	 (Then planeswalk away from this phenomenon).")
//
// A phenomenon (ADR 0216 slice 5): the planeswalk away is the engine's, once
// nothing of the phenomenon is left on the stack or asking (CR 704.6f). Every
// player reveals first, in turn order from the planar controller (the whole run
// is one reveal, the hit last, a token never a hit, CR 108.2), and only then does
// each player put their hit onto the battlefield under the control of the player
// on their left (CR 800.4a a player who has left gets none), the card staying its
// owner's (CR 108.3). The rest of each player's run goes to the bottom of that
// player's own library in a random order, a library with no such card bottoming
// all of its revealed cards. The mana value is the card's, in the library.
//
// No simplification.
func init() {
	hit := func(c game.Card) bool { return effects.IsPermanentCard(c) && !c.IsLand() && c.ManaValue() <= 5 }
	effects.Register(effects.Spec{
		OracleID:     "a4a87c06-b53c-4563-8ded-b0eebdfd39c2",
		Name:         "Gravitational Capture",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Gravitational Capture — each player reveals until a nonland permanent card with mana value 5 or less and puts it onto the battlefield under the control of the player on their left, the rest on the bottom of their library in a random order",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					players := effects.PlayersInTurnOrderFrom(g, item.Controller)
					type run struct {
						owner uuid.UUID
						cards []uuid.UUID
						hit   uuid.UUID
					}
					var runs []run
					for _, p := range players {
						cards, h := effects.RevealUntil(ctx, p, hit, "Gravitational Capture")
						runs = append(runs, run{owner: p, cards: cards, hit: h})
					}
					for _, r := range runs {
						left := g.NearestOpponentForEffect(r.owner, game.AttackDirectionLeft)
						if left == uuid.Nil {
							left = r.owner
						}
						if err := (effects.PutFromLibraryOntoBattlefield{
							Player:       left,
							LibraryOwner: r.owner,
							Cards:        r.cards,
							Match:        func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return r.hit != uuid.Nil && c.InstanceID == r.hit },
							All:          true,
							ThenCarry:    []uuid.UUID{r.owner},
							ThenTail:     gravitationalCaptureBottom,
						}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}

// gravitationalCaptureBottom is "the other cards they revealed on the bottom of
// their library in a random order": the rest go to the bottom of the library
// their owner has, which the put's carry names (the put's chooser is the player
// on the left). An on-disk key: never renamed, never reused.
var gravitationalCaptureBottom = effects.PutFromLibraryTail("put-from-library/gravitational-capture-bottom",
	func(ctx *effects.Context, res effects.PutFromLibraryResult) error {
		if len(res.Carry) == 0 {
			return nil
		}
		return ctx.Game.PutOnBottomInRandomOrderForEffect(res.Carry[0], game.ZoneLibrary, res.Rest)
	})
