package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Malcolm, Keen-Eyed Navigator — 2/2 Legendary Creature — Siren
// Pirate for {2}{U}:
//
//	"Flying
//	 Whenever one or more Pirates you control deal damage to your
//	 opponents, you create a Treasure token for each opponent dealt
//	 damage.
//	 Partner"
//
// Breeches, Brazen Plunderer's trigger paying out in mana instead of
// cards — the ramp half of the same attack. Both partners in the
// same deck is the intended line.
//
// No "combat" in the printed text, so a Pirate's noncombat damage counts too.
// The whole batch of damage is one trigger, and its one creation makes a
// Treasure for each opponent hit (effects.OneOrMoreDamagedYourOpponents): three
// Pirates into three opponents make three, and "create one additional
// Treasure" (Xorn) adds one, not three.
//
// Partner is a deck-construction rule (CR 702.124h) that internal/deck
// reads off the oracle text (#2874), so Malcolm can be one of two
// partner commanders.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a66f8b44-0163-4456-b152-4acefab896a4",
		Name:            "Malcolm, Keen-Eyed Navigator",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{malcolmTreasures()},
	})
}

// malcolmTreasures is the damage row with its count frozen on the item
// as it is put on the stack: one Treasure for each opponent
// OneOrMoreDamagedYourOpponents lists. Created
// through CreateTokensForItemAmount, whose footprint reads the count off
// the item, so a batch beside it asks only when the order can show
// (ADR 0018, #9986). An item saved before the count was frozen counts
// its list as it resolves (OrItemPlayers).
func malcolmTreasures() game.TriggeredAbility {
	t := effects.OneOrMoreDamagedYourOpponents("Malcolm — create a Treasure", effects.Cmdr2B05PirateDealtDamageToAPlayer, nil)
	build := t.Build
	t.Build = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) *game.StackItem {
		item := build(ev, source, lki, g)
		if item != nil {
			// The count replaces the list: the footprint check reads an
			// item that carries only its frozen amount.
			item.Params.Amount, item.Params.Objects = len(item.Params.Objects), nil
		}
		return item
	}
	t.Effect = effects.Do(effects.CreateTokensForItemAmount{Template: effects.TreasureToken(), OrItemPlayers: true})
	return t
}
