package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Persecute Artist — Sorcery {1}{B}{B} (Unhinged):
//
//	"Choose an artist other than Rebecca Guay. Target player reveals their
//	 hand and discards all nonland cards with art by the chosen artist."
//
// S82 seam S8-35 (#6479, Q17 (a)): Persecute's shape with an artist for a
// colour. The artist is chosen from the card database's illustrators as
// the spell resolves, and the prompt refuses Rebecca Guay; the target's
// hand is revealed and every nonland card in it with art by that artist
// is discarded at once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1c17a602-84c2-4346-9acd-a7f45d992868",
		Name:         "Persecute Artist",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			victim := effects.TargetedPlayer(ctx)
			if victim == uuid.Nil {
				return nil
			}
			effects.ChooseArtistThen(ctx, "Persecute Artist — choose an artist other than Rebecca Guay",
				effects.WithCarry(ctx.ItemTail(persecuteArtistChosen), victim), "Rebecca Guay")
			return nil
		},
	})
}

// persecuteArtistChosen reveals the target's hand and discards its
// nonland cards with art by the chosen artist. An on-disk key.
var persecuteArtistChosen = effects.CardTail("then/persecute-artist-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 || o.Tail.Word == "" {
		return nil
	}
	victim := o.Tail.Carry[0]
	p := ctx.Game.PlayerByIDForEffect(victim)
	if p == nil {
		return nil
	}
	ctx.Game.RevealHandForEffect(victim)
	var ids []uuid.UUID
	for i := range p.Hand.Cards {
		c := &p.Hand.Cards[i]
		if !c.IsLand() && game.ArtBy(c, o.Tail.Word) {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return ctx.Game.DiscardCardsKeyedForEffect(victim, ids, ctx.Source(), game.KeyedTail{})
})
