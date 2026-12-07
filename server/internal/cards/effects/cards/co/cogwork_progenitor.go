package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cogwork Progenitor — Artifact Creature — Gnome {1}{W}, 2/2 (Alchemy: The
// Lost Caverns of Ixalan, S82 GAP8 g059, seam S8-33, #6479):
//
//	"At the beginning of your end step, you may exile another artifact you
//	 control or an artifact card in your graveyard. If you do, seek an
//	 artifact card. That card perpetually has base power and toughness 1/1
//	 and becomes a Gnome creature in addition to its other types."
//
// The choice across two zones (the S8-33 piece) is one up-to-one card pick
// whose candidates are the other artifacts its controller controls and the
// artifact cards in their graveyard, as data on the ordinary choose-cards
// prompt; choosing none is "you may" declined. The answer checks the card
// is still such an artifact where it was offered (CR 608.2c) and exiles it;
// only a card that really reached exile is "if you do", and then the seek
// finds an artifact card at random (the keyed pick stream), puts it into
// the hand and perpetually sets its base power and toughness to 1/1 and
// adds the Creature type and the Gnome subtype (the S7-04 perpetual mods).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1defe44d-49bc-4207-a957-36a51da2d29b",
		Name:         "Cogwork Progenitor",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Cogwork Progenitor — you may exile another artifact you control or an artifact card in your graveyard; if you do, seek an artifact card that perpetually becomes a 1/1 Gnome creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					you := ctx.Controller()
					cands := cogworkCandidates(g, you, item.SourceCardID)
					if len(cands) == 0 {
						return nil
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:  you,
						Source:   item.SourceCardID,
						Question: "Cogwork Progenitor — you may exile another artifact you control or an artifact card in your graveyard",
						Cards:    cands,
						Min:      0,
						Max:      1,
						ThenKey:  cogworkProgenitorExile,
					})
					return nil
				}),
		},
	})
}

// cogworkCandidates is the pick's pool: the other artifacts `you` controls,
// in battlefield order, then the artifact cards in `you`'s graveyard.
func cogworkCandidates(g *game.Game, you, self uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.InstanceID != self && c.Controller == you && c.IsArtifact() {
			out = append(out, c.InstanceID)
		}
	}
	if p := g.PlayerByIDForEffect(you); p != nil && p.Graveyard != nil {
		for _, c := range p.Graveyard.Cards {
			if c.IsArtifact() {
				out = append(out, c.InstanceID)
			}
		}
	}
	return out
}

var (
	// cogworkProgenitorExile exiles the chosen card if it is still one of
	// the pool's. An on-disk key: never renamed, never reused.
	cogworkProgenitorExile = game.RegisterChooseCardsThen("choose-cards/s82-gap8-g059-cogwork-progenitor-exile", func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) != 1 {
			return nil
		}
		id := r.Picked[0]
		still := false
		for _, c := range cogworkCandidates(g, r.Chooser, r.Source) {
			if c == id {
				still = true
			}
		}
		if !still {
			return nil
		}
		return g.ExileCardKeyedForEffect(id, game.KeyedTail{Ref: cogworkProgenitorSeek, Player: r.Chooser, Source: r.Source})
	})

	// cogworkProgenitorSeek is "If you do, seek an artifact card. That card
	// perpetually …". An on-disk key: never renamed, never reused.
	cogworkProgenitorSeek = effects.CardTail("then/s82-gap8-g059-cogwork-progenitor-seek", func(ctx *effects.Context, o game.TailOutcome) error {
		if len(o.IDs) == 0 {
			return nil
		}
		you := o.Tail.Player
		ids := effects.SeekPick(ctx, you, func(c game.Card) bool { return c.IsArtifact() }, 1)
		if len(ids) == 0 {
			return nil
		}
		if err := ctx.Game.TakeFromLibraryToHandKeyedForEffect(you, ids, game.KeyedTail{}); err != nil {
			return err
		}
		mods := append(game.SetBasePTMods(1, 1), game.AddTypesMod("Creature"), game.AddSubtypesMod(ctx.TextSubtype("Gnome")))
		return ctx.Game.PerpetuallyModifyForEffect(ids[0], "Cogwork Progenitor", mods...)
	})
)
