package protocol

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// anthem_view.go — #7214, ADR 0242: a lord's anthem on the wire.
//
// A lord's static row is a label ("Gives +1/+1."), and a seat pricing
// removal at the lord could not tell what removing it undoes. The view
// lists, for each declared anthem (game.StaticAbility.Anthem), what it
// gives and the creatures it reaches now, as the engine's own AppliesTo
// decides. The board is public, so is this.

// AnthemView is one declared anthem of a battlefield permanent.
type AnthemView struct {
	// Power and Toughness are what it gives each creature it reaches.
	Power     int `json:"power"`
	Toughness int `json:"toughness"`
	// Creatures are the instance IDs of the battlefield creatures it
	// reaches now, its source included when it reaches it. Never null
	// on the wire.
	Creatures []string `json:"creatures"`
}

// stampAnthems sets CardView.Anthems on each battlefield permanent with
// a declared anthem (game.AnthemsForEffect).
func stampAnthems(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		if av := anthemViews(g.AnthemsForEffect(i)); len(av) > 0 {
			view.Cards[i].Anthems = append(view.Cards[i].Anthems, av...)
		}
	}
}

// stampHandAnthems sets CardView.Anthems on each hand card with a
// declared anthem, with the creatures it would reach now if its owner
// cast it (game.HandAnthems, #8173). A hand card's anthem is its text, so
// a seat that may not see the card gets none: redactCardForViewer clears
// it with the rest of the card's characteristics.
func stampHandAnthems(g *game.Game, seats []PlayerView) {
	if g == nil {
		return
	}
	for si := range seats {
		seat := &seats[si]
		if len(seat.Hand.Cards) == 0 {
			continue
		}
		owner, err := uuid.Parse(seat.ID)
		if err != nil {
			continue
		}
		p := g.PlayerByIDForEffect(owner)
		if p == nil || p.Hand == nil {
			continue
		}
		for ci := range seat.Hand.Cards {
			cv := &seat.Hand.Cards[ci]
			for hi := range p.Hand.Cards {
				if p.Hand.Cards[hi].InstanceID.String() != cv.InstanceID {
					continue
				}
				if av := anthemViews(g.HandAnthems(&p.Hand.Cards[hi])); len(av) > 0 {
					cv.Anthems = av
				}
				break
			}
		}
	}
}

// KeywordGrantView is one keyword a battlefield permanent's declared
// static gives other creatures (game.StaticAbility.GrantsKeywords, #7498).
type KeywordGrantView struct {
	// Keyword is the canonical token.
	Keyword string `json:"keyword"`
	// Creatures are the instance IDs of the battlefield creatures, its
	// source left out, that have the keyword from it now and not from
	// their own text or a counter. Never empty.
	Creatures []string `json:"creatures"`
}

// stampKeywordGrants sets CardView.KeywordGrants on each battlefield
// permanent with a declared keyword grant (game.KeywordGrantsForEffect).
func stampKeywordGrants(g *game.Game, view *ZoneView) {
	if g == nil || g.Battlefield == nil || view == nil {
		return
	}
	for i := range view.Cards {
		if i >= len(g.Battlefield.Cards) {
			break
		}
		for _, r := range g.KeywordGrantsForEffect(i) {
			ids := make([]string, 0, len(r.Creatures))
			for _, id := range r.Creatures {
				ids = append(ids, id.String())
			}
			view.Cards[i].KeywordGrants = append(view.Cards[i].KeywordGrants, KeywordGrantView{Keyword: r.Keyword, Creatures: ids})
		}
	}
}

// anthemViews is the wire shape of what anthems give and reach, nil for
// none.
func anthemViews(reach []game.AnthemReach) []AnthemView {
	var out []AnthemView
	for _, a := range reach {
		ids := make([]string, 0, len(a.Creatures))
		for _, id := range a.Creatures {
			ids = append(ids, id.String())
		}
		out = append(out, AnthemView{Power: a.Power, Toughness: a.Toughness, Creatures: ids})
	}
	return out
}
