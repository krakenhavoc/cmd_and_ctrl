package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// hand_anthem.go is Config.PriceHandAnthems (#8173, bot111): the cast of
// an anthem or a lord is worth what it pumps.
//
// A declared anthem (ADR 0242) reached the policy only from the
// battlefield (lord_anthem.go prices removal at a lord by it). In hand
// the card was its flat body or permanent price: Glorious Anthem +0.80
// beside no creature and beside eight (11100402, never cast in five
// turns), Flowering of the White Tree +1.60 beside twenty, Legion
// Lieutenant +1.86 beside ten Vampire tokens (11100405 round 8). The view
// now stamps a hand card's anthems with the creatures each would reach if
// it were cast (game.HandAnthems), and the cast adds, for each one, its
// value pumped less its value now: the same count class_level_board.go
// makes for a Class level's anthem. A creature of an opponent's that an
// anthem would reach ("creatures get +1/+1") counts against the cast.

// handAnthemValue is what card's declared anthems add to the board as it
// stands, never below zero; zero with the switch off or for a card that
// declares none.
func (p *Policy) handAnthemValue(st *state, card *protocol.CardView) float64 {
	if !p.cfg.PriceHandAnthems || card == nil || len(card.Anthems) == 0 {
		return 0
	}
	v := 0.0
	for _, a := range card.Anthems {
		for _, id := range a.Creatures {
			c := st.bf[id]
			if c == nil || !isCreature(c) || id == card.InstanceID {
				continue
			}
			grown := *c
			grown.Power += a.Power
			grown.Toughness += a.Toughness
			d := st.w.CreatureValue(&grown) - st.w.CreatureValue(c)
			if c.Controller != st.me {
				d = -d
			}
			v += d
		}
	}
	return max(v, 0)
}
