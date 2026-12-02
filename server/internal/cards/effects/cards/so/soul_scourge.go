package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Soul Scourge — Creature — Nightmare Horror {4}{B}, 3/2 (Torment, #5612):
//
//	"Flying
//	 When this creature enters, target player loses 3 life.
//	 When this creature leaves the battlefield, that player gains 3 life."
//
// The two triggers are linked (CR 607.2): the enters trigger records the
// player it drained as a player note on this permanent (Card.PlayerNotes,
// cleared as it leaves, kept in its last-known information, CR 608.2h), and
// the leaves trigger reads that note back, so only the player that was
// drained gains the life. If the enters trigger never resolved, or its target
// was gone, the leaves trigger has no player and does nothing.
//
// No simplification.
func init() {
	const note = "soul-scourge/drained"
	enters := effects.Targeting(effects.WhenThisEnters("Soul Scourge — target player loses 3 life", func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		who, ok := effects.FirstLegalPlayerTarget(ctx)
		if !ok {
			return nil
		}
		if err := g.ChangePlayerLifeForEffect(item.SourceCardID, who, -3); err != nil {
			return err
		}
		g.SetPlayerNoteForEffect(item.SourceCardID, who, note)
		return nil
	}), effects.TargetPlayer("target player"))
	leaves := effects.On(game.EventLTB, effects.Self, "Soul Scourge — that player gains 3 life", func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		info, ok := ctx.SourcePermanent()
		if !ok {
			return nil
		}
		for _, n := range info.PlayerNotes {
			if n.Note == note {
				return effects.GainLife{Player: n.Player, Amount: 3}.Apply(ctx)
			}
		}
		return nil
	})
	effects.Register(effects.Spec{
		OracleID:        "d66e89a3-d582-4867-899c-f560b8a5b973",
		Name:            "Soul Scourge",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{enters, leaves},
	})
}
