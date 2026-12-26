package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// subtype_triggers.go is Config.PriceSubtypeTriggers (#8385): a trigger
// that watches one creature subtype is priced by that tribe.
//
// Deeproot Waters ("whenever you cast a Merfolk spell, create a 1/1 blue
// Merfolk with hexproof") and Sanctum Seeker ("whenever a Vampire you
// control attacks, each opponent loses 1 life and you gain 1 life")
// declared nothing, so each was a flat proxy at any tribe size: Deeproot
// Waters +0.90 in 35 offers beside 0, 3 or 6 Merfolk, the Seeker +3.66
// beside 0 Vampires or 10 (bot147's seeds 1471003 T8 and 1472004 T9).
//
// Each row now declares Purpose.FiresSubtype beside its Fires:
//
//   - Deeproot Waters is a "you_cast" row with FiresSubtype "Merfolk" and
//     a 1/1 hexproof token, so cast_engines.go reads it as it reads
//     Monastery Mentor: a Merfolk cast with the Waters out is worth the
//     token, and in a turn plan holding Merfolk the Waters goes first.
//   - Sanctum Seeker is a "creature_attacks" row with FiresSubtype
//     "Vampire", LoseLifeEachOpponent 1 and LifeGain 1. Its cast is worth
//     one drain for each of the bot's Vampires, itself included, on the
//     share of turns its creatures connect (engine_yield.go's
//     engineTurns × engineCombatShare). In the swing each attacking
//     Vampire is a life the defender loses (attack_pings.go), life loss,
//     so no damage amplifier doubles it.
//
// Off, the arena's `heuristic-without:PriceSubtypeTriggers`, the view
// loses the declaration (withoutSubtypeTriggers), so both cards read as
// they did before #8385.

// spellOfFiresSubtype reports whether card c, a spell being cast or an
// attacking creature, is of the subtype a row's FiresSubtype names: any
// card when it names none.
func spellOfFiresSubtype(c *protocol.CardView, sub string) bool {
	return sub == "" || c != nil && hasSubtypeWord(c, strings.ToLower(sub))
}

// rowSpellMatches reports whether casting c sets off the you_cast row pp:
// a spell of its CastSpells kind and its FiresSubtype.
func rowSpellMatches(c *protocol.CardView, pp *protocol.PurposeView) bool {
	return castKindMatches(c, pp.CastSpells) && spellOfFiresSubtype(c, pp.FiresSubtype)
}

// subtypeAttackYield is what a creature_attacks row narrowed to a subtype
// on card c (being cast) yields over the window: once for each of the
// bot's creatures of the subtype, c among them, on the share of turns
// its creatures deal combat damage. once is firingValue's (the life it
// gains); the drain of each opponent is added here. A creature_attacks
// row with no subtype (Hellrider, Beastmaster Ascension) is priced
// elsewhere and gets nothing here.
func (st *state) subtypeAttackYield(cfg Config, c *protocol.CardView, pp *protocol.PurposeView, once float64) float64 {
	if pp.FiresSubtype == "" || st.view == nil {
		return 0
	}
	once += cfg.DamageToOpponent * float64(pp.LoseLifeEachOpponent*len(st.opps))
	if once <= 0 {
		return 0
	}
	n := 0
	self := false
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.InstanceID == c.InstanceID {
			self = true
		}
		if b.Controller == st.me && isCreature(b) && spellOfFiresSubtype(b, pp.FiresSubtype) {
			n++
		}
	}
	if !self && isCreature(c) && spellOfFiresSubtype(c, pp.FiresSubtype) {
		n++
	}
	return once * float64(n) * engineTurns * engineCombatShare
}

// withoutSubtypeTriggers is v with the purpose of every row that declares
// a FiresSubtype taken off, on copies, for Config.PriceSubtypeTriggers
// off: such a row reads as it did before it was declared.
func withoutSubtypeTriggers(v protocol.GameView) protocol.GameView {
	strip := func(cards []protocol.CardView) []protocol.CardView {
		copied := false
		for i := range cards {
			rows := cards[i].AbilityRows
			hit := -1
			for j := range rows {
				if rows[j].Purpose != nil && rows[j].Purpose.FiresSubtype != "" {
					hit = j
					break
				}
			}
			if hit < 0 {
				continue
			}
			if !copied {
				cards = slices.Clone(cards)
				copied = true
			}
			rows = slices.Clone(rows)
			for j := hit; j < len(rows); j++ {
				if rows[j].Purpose != nil && rows[j].Purpose.FiresSubtype != "" {
					rows[j].Purpose = nil
				}
			}
			cards[i].AbilityRows = rows
		}
		return cards
	}
	v.Battlefield.Cards = strip(v.Battlefield.Cards)
	v.Stack.Cards = strip(v.Stack.Cards)
	v.Exile.Cards = strip(v.Exile.Cards)
	if len(v.Seats) > 0 {
		v.Seats = slices.Clone(v.Seats)
	}
	for i := range v.Seats {
		s := &v.Seats[i]
		s.Hand.Cards = strip(s.Hand.Cards)
		s.Command.Cards = strip(s.Command.Cards)
		s.Graveyard.Cards = strip(s.Graveyard.Cards)
		s.Library.Cards = strip(s.Library.Cards)
	}
	return v
}
