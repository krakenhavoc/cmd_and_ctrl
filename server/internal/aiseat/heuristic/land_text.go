package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_text.go is Config.LandDropReadsText (#6900): the land drop reads
// what the land's own rows say it does, where the view carries no field
// for it. Label-reading follows destroy_targets.go's precedent: the
// labels are the catalog's, not oracle text.
//
// Round 11's blind judges turned down three land drops the colour
// tie-break (landDropColourFit) made by name order or by colours alone:
//
//   - Exotic Orchard's mana row has no `produced` while it is in hand
//     (its output is derived, and only a permanent's row is stamped with
//     color_options), so it read as a colourless land. Scrubland, two
//     colours already covered, went first, where the Orchard tapped for
//     the green an opponent's Forest makes (judged-62464427-157-s2).
//   - City of Brass deals 1 damage each time it is tapped, by a
//     triggered row, not a life cost on its mana row, so it read as a
//     painless five-colour land and went ahead of an Island in an Esper
//     hand whose colours were all covered (judged-2fa3b649-966-s3). A
//     painland's coloured row says the same in its label.
//   - Bojuka Bog's entry exiles a graveyard; the drop was priced as any
//     tapped land, so a Swamp went first while an opponent who acts next
//     had entombed Sheoldred (judged-da4e49c6-799-s2).
//
// With the switch on: a land whose row makes "one mana of any color an
// opponent's land could produce" makes the colours the opponents' lands
// make; a land whose coloured mana costs life or damage is worth nothing
// for a colour the bot already makes (a painless land would give it),
// only for one it lacks; and a land whose entry exiles a player's
// graveyard is worth landDropExileShare of each creature card of mana
// value landDropExileMinMV or more in the fullest opposing graveyard,
// capped at landDropExileCap, plus (ExileReadsDredge, #6900)
// landDropDredgeShare of each point of dredge in that graveyard. Which graveyard the Bog's trigger then
// exiles is target_outcomes.go's graveyardHateValue; this prices only
// whether the drop is worth making now, on the land drop's scale.

// landDropExileShare, landDropExileMinMV and landDropExileCap price a
// graveyard-exile land drop: Sheoldred (4) in a graveyard is 0.40, more
// than the +0.25 an untapped land that unlocks a spell gets.
const (
	landDropExileShare = 0.10
	landDropExileMinMV = 4
	landDropExileCap   = 1.0
	// landDropDredgeShare is #6900's dredge engine: each point of a
	// graveyard card's dredge N (CR 702.52a), so Stinkweed Imp's dredge
	// 5 is 0.40, Sheoldred's price. A dredge card comes back on every
	// draw its owner replaces, which exiling the graveyard ends.
	landDropDredgeShare = 0.08
)

// opponentLandColoursRow reports whether a mana row's label says it makes
// a colour an opponent's land could produce (Exotic Orchard).
func opponentLandColoursRow(ab *protocol.ManaAbilityView) bool {
	l := strings.ToLower(ab.Label)
	return ab.Produced == "" && strings.Contains(l, "opponent") && strings.Contains(l, "land could produce")
}

// landDropColours is the colours land c makes for the land drop: its
// rows' own, and with the switch on, an Exotic Orchard's the colours the
// living opponents' lands make.
func (p *Policy) landDropColours(st *state, c *protocol.CardView) map[string]bool {
	out := producedColors(c)
	if !p.cfg.LandDropReadsText {
		return out
	}
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if !ab.TapCost || ab.AddsNoMana || !opponentLandColoursRow(ab) {
			continue
		}
		for _, o := range st.bfCards() {
			if o.Controller == st.me || o.Controller == "" || !isLand(o) || !st.liveOpponent(o.Controller) {
				continue
			}
			for k := range producedColors(o) {
				out[k] = true
			}
		}
	}
	return out
}

// liveOpponent reports whether seat is an opponent still in the game.
func (st *state) liveOpponent(seat string) bool {
	for _, o := range st.opps {
		if o.ID == seat {
			return !o.Eliminated
		}
	}
	return false
}

// selfDamageLabel matches a triggered row whose whole text damages its
// controller (City of Brass: "1 damage to you").
var selfDamageLabel = regexp.MustCompile(`^(?:it deals |deals )?\d+ damage to you\.?$`)

// colouredManaHurts reports whether every coloured mana land c makes
// costs life or damage: a life cost on each coloured row (Mana
// Confluence), a coloured row whose label deals damage to its controller
// (a painland's), or a triggered row that damages the controller whenever
// it is tapped (City of Brass), with the switch on.
func (p *Policy) colouredManaHurts(c *protocol.CardView) bool {
	if colouredManaCostsLife(c) {
		return true
	}
	if !p.cfg.LandDropReadsText {
		return false
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && selfDamageLabel.MatchString(strings.ToLower(strings.TrimSpace(r.Label))) {
			return true
		}
	}
	seen := false
	for i := range c.ManaAbilities {
		ab := &c.ManaAbilities[i]
		if !ab.TapCost || ab.SacrificeCost || !strings.ContainsAny(ab.Produced, "WUBRG") {
			continue
		}
		if ab.LifeCost == 0 && !strings.Contains(strings.ToLower(ab.Label), "damage to you") {
			return false
		}
		seen = true
	}
	return seen
}

// exilesGraveyardRow reports whether land c has a triggered row that
// exiles a player's graveyard (Bojuka Bog).
func exilesGraveyardRow(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && strings.Contains(strings.ToLower(r.Label), "exile target player's graveyard") {
			return true
		}
	}
	return false
}

// landDropExileValue is what land c's graveyard exile is worth on the
// drop: landDropExileShare of the mana value of each creature card of
// mana value landDropExileMinMV or more in the fullest living opponent's
// graveyard, capped at landDropExileCap. Zero with the switch off, for a
// land with no such row, and when no graveyard holds such a card.
func (p *Policy) landDropExileValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.LandDropReadsText || !exilesGraveyardRow(c) {
		return 0
	}
	best := 0.0
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID == st.me || s.Eliminated {
			continue
		}
		mv, dredge := 0, 0
		for j := range s.Graveyard.Cards {
			g := &s.Graveyard.Cards[j]
			if p.cfg.ExileReadsDredge {
				// #6900: the graveyard's dredge engines.
				dredge += g.Dredge
			}
			if !isCreature(g) {
				continue
			}
			if v := manaValue(g.ManaCost, 0); v >= landDropExileMinMV {
				mv += v
			}
		}
		best = max(best, landDropExileShare*float64(mv)+landDropDredgeShare*float64(dredge))
	}
	return min(best, landDropExileCap)
}
