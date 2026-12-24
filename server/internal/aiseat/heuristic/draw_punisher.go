package heuristic

import "math"

// draw_punisher.go — #6920: a card the bot draws under an opponent's
// Sheoldred, the Apocalypse costs it 2 life.
//
// The bot priced a draw as the cards it gains, with nothing for an
// opponent's per-draw punisher. Under Sheoldred it kept drawing into
// lethal range: three Tatyova land drops and then Pull from Tomorrow for
// X=5 at about 8 life (A-13005-sw R10, dead in its own main phase), Read
// the Bones at 26 after Night's Whisper (A-13021-sw R4, dead by R6).
//
// Sheoldred's opponent row already declares it (#6626): Fires
// "opponent_draw" with DrawerLosesLife 2, the life the opponent who drew
// loses. With Config.PriceDrawPunishers, each card a move draws for the
// bot (a draw spell or row, priced by drawsValue; a landfall, life-gain
// or creature-enter payoff's draw, priced by landfallRowValue) costs the
// life every such row of its opponents makes it lose, at the bot's life
// price (LifeCostValue), and a draw whose life is all the bot has left
// is refused like any other suicide.
//
// Not yet charged: a "you may draw" prompt (Rhystic Study's offer,
// Solemn Simulacrum's death trigger), which does not say on the wire
// that it draws, and the bot's own draw step.

// drawPunish is the life one card the bot draws makes it lose to its
// opponents' declared per-draw punishers. Zero when the Config does not
// price them.
func (st *state) drawPunish(cfg Config) int { return st.drawPunishWithout(cfg, "") }

// drawPunishWithout is drawPunish without the permanent skip, one that
// leaves the battlefield before the draw.
func (st *state) drawPunishWithout(cfg Config, skip string) int {
	if !cfg.PriceDrawPunishers || st.view == nil {
		return 0
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.InstanceID == skip {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "opponent_draw" {
				continue
			}
			// Spiteful Visions fires on its controller's draws too (#6610).
			if c.Controller == st.me && !r.Purpose.DrawerAnyPlayer {
				continue
			}
			n += max(r.Purpose.DrawerLosesLife, 0)
			// Orcish Bowmasters: 1 damage to any target for each draw. Its
			// controller may aim it at the seat that drew.
			if r.Purpose.Targets != nil {
				for _, t := range *r.Purpose.Targets {
					n += max(t.Damage, 0)
				}
			}
		}
	}
	return n
}

// drawPunishCost is what drawing n cards costs the bot in life to its
// opponents' punishers, and whether that life is all it has.
func (st *state) drawPunishCost(cfg Config, n float64) (float64, bool) {
	per := st.drawPunish(cfg)
	if per <= 0 || n <= 0 || st.myEval == nil {
		return 0, false
	}
	life := per * int(math.Ceil(n))
	if st.myEval.Life-life <= 0 && !st.myEval.CantLoseLife {
		return 0, true
	}
	return st.w.LifeCostValue(st.myEval.Life, life), false
}
