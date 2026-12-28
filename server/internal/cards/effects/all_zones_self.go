package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// all_zones_self.go — the battlefield half of Spec.AllZonesSelf (S82 GAP10
// seam S10-01, #6479; game/all_zones_self.go has the other zones).

// AllZonesSelfStatics are the card's statics on itself for the record: one
// row a layer (a name in layer 3, keywords in layer 6, a base power and
// toughness in layer 7b), each applying while the condition holds. They are
// the card's own abilities, so the layer pass orders them by its timestamp.
// The record is one printed sentence, so a removal of its abilities (CR 613.1f)
// leaves the parts in later layers than the first (CR 613.6, #9116).
func AllZonesSelfStatics(s *game.AllZonesSelf) []game.StaticAbility {
	self := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.InstanceID == source.InstanceID && s.Holds(target)
	}
	var out []game.StaticAbility
	if s.Name != "" {
		name := s.Name
		out = append(out, game.StaticAbility{
			Label:     s.Text,
			Layer:     game.Layer3Text,
			AppliesTo: self,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Name = name
			},
		})
	}
	if len(s.Keywords) > 0 {
		kws := append([]string(nil), s.Keywords...)
		out = append(out, game.StaticAbility{
			Label:     s.Text,
			Layer:     game.Layer6Ability,
			AppliesTo: self,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				for _, kw := range kws {
					c.Abilities = game.AppendKeywordAbility(c.Abilities[:len(c.Abilities):len(c.Abilities)], kw)
				}
			},
		})
	}
	if s.SetsPT {
		p, t := s.Power, s.Toughness
		out = append(out, game.StaticAbility{
			Label:     s.Text,
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7B_Set,
			AppliesTo: self,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Power, c.Toughness = p, t
			},
		})
	}
	return OnePrintedEffect(s.Text, out...)
}
