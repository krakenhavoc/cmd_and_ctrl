package cardsth

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Faction Dragon — Legendary Creature — Dragon, 4/3 (Unknown Event
// playtest; S82 GAP10 batch j024, seam S10-01, owner answer Q27 (a), #6479):
//
//	"Flying
//	 If The Faction Dragon is your commander, choose a faction during deck
//	 building. This card's mana cost is that faction's mana symbols. (For
//	 example, if you choose Abzan, it costs {W}{B}{G}.)
//	 Spells you cast with the chosen faction's watermark cost {1} less to
//	 cast.
//	 Other creatures you control with the chosen faction's watermark get
//	 +1/+1."
//
// The owner's Q27 reading (docs/rulings/un-readings.md): a faction is a
// watermark with a fixed colour set, the ten Ravnica guilds, the five Alara
// shards, the five Tarkir clans and the five Strixhaven colleges, and its
// mana cost is one coloured symbol of each of that faction's colours. The
// faction is a deck-list choice its owner makes for it as their commander
// (S9-07, "{choice: Abzan}"); the seated card's mana cost, colours and colour
// identity are the faction's in every zone (deck/deck_choices_seat.go). A
// card's watermark is its printing's (game.Card.PrintedWatermark, Scryfall's
// watermark), so a token or a copy outside a printing has none. As anything
// but its owner's commander it has no choice and no mana cost, and the two
// statics match nothing.
func init() {
	chosen := func(source *game.Card) string {
		if source == nil {
			return ""
		}
		return strings.ToLower(game.DeckChoiceAt(*source, 0))
	}
	effects.Register(effects.Spec{
		OracleID:        "68a71222-aa93-465f-8f8c-73a241c88ba5",
		Name:            "The Faction Dragon",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"A faction is a Ravnica guild, Alara shard, Tarkir clan or Strixhaven college as its printed watermark, and its mana cost is one symbol of each of the faction's colours."},
		PrintedKeywords: []string{"flying"},
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Spells you cast with the chosen faction's watermark cost {1} less to cast.", effects.YourSpell(),
				func(q game.CostQuery) bool {
					f := chosen(&q.Source)
					return f != "" && strings.EqualFold(q.Card.PrintedWatermark(), f)
				}),
		},
		Static: []game.StaticAbility{{
			Label: "Other creatures you control with the chosen faction's watermark get +1/+1.",
			Layer: game.Layer7PT, SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				f := chosen(source)
				return f != "" && target.InstanceID != source.InstanceID && target.Controller == source.Controller &&
					target.IsCreature() && strings.EqualFold(target.PrintedWatermark(), f)
			},
			Apply: effects.PumpBy(1, 1),
		}},
	})
}
