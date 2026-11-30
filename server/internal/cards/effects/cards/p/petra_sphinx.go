package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Petra Sphinx — Creature — Sphinx {2}{W}{W}{W}, 3/4 (Legends, S82 OLD b866,
// #5639):
//
//	"{T}: Target player chooses a card name, then reveals the top card of
//	 their library. If that card has the chosen name, that player puts it into
//	 their hand. If it doesn't, the player puts it into their graveyard."
//
// Vexing Arcanix's guess without the damage. The target player (not the
// controller) is asked for a name by a keyed card-name prompt, private to
// them; the name is free text (CR 201.2) and a split or double-faced card
// matches under any face. Their top card is then revealed: a match goes to
// their hand, anything else to their graveyard (an ordinary move, not a
// mill). An empty library does nothing, and a target who has left the game is
// not asked. A tap ability, so summoning sickness applies.
//
// No simplification.
func init() {
	petraSphinxNamed = game.RegisterTail("petra-sphinx/named", petraSphinxNamedBody)
	effects.Register(effects.Spec{
		OracleID:     "f1ae89ff-b23b-44b2-a30c-6f2ae3216189",
		Name:         "Petra Sphinx",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target player chooses a card name, then reveals the top card of their library.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				player, ok := effects.FirstLegalPlayerTarget(effects.NewContext(g, item))
				if !ok {
					return nil
				}
				g.QueueCardNameChoiceKeyedForEffect(player, item.SourceCardID,
					"Petra Sphinx — choose a card name",
					game.KeyedTail{Ref: petraSphinxNamed, Player: player, Source: item.SourceCardID})
				return nil
			},
		}},
	})
}

var petraSphinxNamed game.TailRef

func petraSphinxNamedBody(g *game.Game, o game.TailOutcome) error {
	player, source, name := o.Tail.Player, o.Tail.Source, o.Tail.Word
	revealed := g.RevealTopOfLibraryForEffect(player, source, 1, "Petra Sphinx — the top card of the library")
	if len(revealed) == 0 {
		return nil
	}
	return effects.TakeFromLibraryToHand{
		Player: player,
		Cards:  revealed,
		Match:  func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return game.CardNameMatches(c, name) },
		All:    true,
		Label:  "Petra Sphinx — it has the chosen name, so it goes into hand",
		Key:    petraSphinxTake,
	}.Apply(effects.KeyedContext(g, player, source))
}

// petraSphinxTake is the rest of the take: a card that did not have the name
// goes into its owner's graveyard.
var petraSphinxTake = effects.RegisterTake("choose-cards/petra-sphinx-take", effects.TakeDef{Then: func(g *game.Game, res effects.TakeFromLibraryResult) error {
	if len(res.Rest) == 0 {
		return nil
	}
	return effects.RestIntoGraveyard(g, res.Rest)
}})
