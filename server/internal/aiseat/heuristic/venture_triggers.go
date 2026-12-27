package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// venture_triggers.go is Config.PriceVentureTriggers (#8338, the triggered
// half): a creature whose triggered row ventures into the dungeon is
// priced with the ventures it is expected to make.
//
// The cast and activated venturers were priced by PriceVentures
// (venture_value.go), but a row that ventures on an attack, a hit or a
// death declared nothing: Triumphant Adventurer was a 2/1 deathtouch for
// two, Yuan-Ti Malison a 2/1 for two, Clattering Skeletons a 1/3 for
// three, whatever room the venture would reach. Such a row now declares
// Ventures beside its Fires frequency, and each firing is priced as one
// venture is (the room venture.go would pick next, at VentureWeight),
// times the firings expected over the window, as engine_yield.go counts
// them:
//
//   - self_attacks and combat_damage_to_player: engineTurns turns, its
//     creatures dealing combat damage on engineCombatShare of them (the
//     nearest declared measure of how often it attacks);
//   - self_dies: ventureDeathShare of one firing, since the death may
//     come after the game is decided;
//   - with PriceVentureCastTriggers, you_cast: the spells of its kind in
//     hand the bot expects to cast over the window (expectedSpellCasts),
//     at most engineTurns for a once-a-turn row (Varis, Silverymoon
//     Ranger); creature_enters: the creature cards in hand it expects to
//     cast (expectedCreatureCasts, Radiant Solar's others).
//
// Later ventures go deeper into the dungeon, but they are priced at the
// next room, as a second venture of one effect is.

// ventureDeathShare is the share of a death venture counted at the
// creature's cast.
const ventureDeathShare = 0.5

// ventureTriggerValue is what card's triggered venture rows add to its
// cast: zero with either switch off, off a creature, and for a card
// with none.
func (p *Policy) ventureTriggerValue(st *state, card *protocol.CardView) float64 {
	if !p.cfg.PriceVentureTriggers || card == nil || !isCreature(card) {
		return 0
	}
	var firings float64
	for i := range card.AbilityRows {
		r := &card.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Ventures <= 0 || r.Purpose.FiresIf != "" {
			continue
		}
		n := float64(r.Purpose.Ventures)
		switch r.Purpose.Fires {
		case "self_attacks", "combat_damage_to_player":
			firings += n * engineTurns * engineCombatShare
		case "self_dies":
			firings += n * ventureDeathShare
		case "you_cast":
			if p.cfg.PriceVentureCastTriggers {
				k := float64(st.expectedSpellCasts(card, r.Purpose.CastSpells))
				if r.Purpose.OncePerTurn {
					k = min(k, engineTurns)
				}
				firings += n * k
			}
		case "creature_enters":
			if p.cfg.PriceVentureCastTriggers {
				firings += n * float64(len(st.expectedCreatureCasts(card)))
			}
		}
	}
	if firings == 0 {
		return 0
	}
	return firings * p.ventureValue(st, 1)
}
