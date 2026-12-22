package protocol

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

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
		for _, a := range g.AnthemsForEffect(i) {
			ids := make([]string, 0, len(a.Creatures))
			for _, id := range a.Creatures {
				ids = append(ids, id.String())
			}
			view.Cards[i].Anthems = append(view.Cards[i].Anthems, AnthemView{Power: a.Power, Toughness: a.Toughness, Creatures: ids})
		}
	}
}
