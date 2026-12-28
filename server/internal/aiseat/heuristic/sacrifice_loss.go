package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sacrifice_loss.go prices what the bot gives up when it must sacrifice
// a permanent of its choice (#3615): an edict ("each player sacrifices a
// creature", choose_cards with the sacrifice destination) and a
// sacrifice_choice (Korvold's "sacrifice another permanent").
//
// Both read permanentValue, the board evaluation, and three of its terms
// are wrong for a permanent that is gone for good:
//
//   - Summoning sickness and being tapped are discounts for this turn
//     only. A creature cast this turn is a whole creature next turn,
//     so the bot gave up the Sai, Master Thopterist it had just cast
//     and kept its own 1/1 Thopter token.
//   - A token and a card with the same body are the same on the board,
//     but the card is a card spent: sacrificeCardCost more.
//   - The bot's own commander goes to the command zone and is cast
//     again for more: it is the deck's best card (CommanderBonus), and
//     the recast costs CommanderTax for itself and for each cast
//     already made, whose {2} it pays again. The bot sacrificed Veyran, Voice
//     of Duality, its 1/3 engine, to keep a 3/3, and Grumgully, the
//     Generous to keep Ivy Lane Denizen.

// sacrificeCardCost is what a nontoken permanent's card is worth on top
// of its body when it is sacrificed: a card is not a token.
const sacrificeCardCost = 0.5

// sacrificeLoss is what sacrificing `c` costs the bot. With
// PriceSacrificeLoss off it is permanentValue, as before.
func (st *state) sacrificeLoss(cfg Config, c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	if !cfg.PriceSacrificeLoss {
		return st.permanentValue(c)
	}
	whole := *c
	whole.Tapped, whole.SummoningSick = false, false
	v := st.permanentValue(&whole)
	if c.Tapped && WontUntap(c) {
		// A permanent that will not untap is worth what it is now.
		v = st.permanentValue(c)
	}
	// #9595 (sacrifice_stunned.go): the body its stun counters idle.
	if cfg.SacrificeReadsStun {
		v = max(v-st.w.stunnedBodyLoss(&whole, c.Counters["stun"]), 0)
	}
	if !c.IsToken {
		v += sacrificeCardCost
	}
	// #6901: its own death trigger fires as it goes (sacrifice_dies.go).
	if cfg.SacrificeDiesCredit {
		if credit := st.ownDiesCredit(cfg, c); credit > 0 {
			body := st.w.CombatValue(&whole)
			if !c.IsToken {
				body += sacrificeCardCost
			}
			v = max(min(v, body)-credit, 0)
		}
	}
	// #6901: a mana source given up while the hand or the command zone
	// holds a card it cannot yet cast (sacrifice_dies.go).
	// #7612: a mana rock is one too (land_worth.go).
	source := isType(c, "land") && len(c.ManaAbilities) > 0 || cfg.PriceLandWorth && !isCreature(c) && repeatableMana(c) > 0
	if cfg.SacrificeDiesCredit && source && st.handNeedsMana() {
		v += st.w.ManaSource
	}
	if c.IsCommander && c.Owner == st.me {
		v += cfg.CommanderBonus + st.w.CommanderTax*float64(1+st.commanderCasts(c.InstanceID))
	}
	// #7146 (clamp_loss.go): a clamp it wears draws as it dies.
	if cfg.CreditClampDeaths && isCreature(c) && c.Controller == st.me {
		v = max(v-float64(st.clampsOn(c))*st.w.Hand, 0)
	}
	if cfg.SacrificeReadsClamps {
		// #7619 (clamp_host.go): a clamp is worth its next kill's cards.
		v += st.clampWorth(c, nil)
	}
	// #8144: a permanent that returns itself (sacrifice_self_return.go).
	// #9468: and what it holds in exile goes back either way
	// (freed_exiles.go).
	return v*st.sacrificeReturnKeep(cfg, c) + st.freedExiles(cfg, c)
}

// commanderCasts is how many times the bot has cast commander `id` from
// the command zone: the recast after a sacrifice pays {2} more for each.
func (st *state) commanderCasts(id string) int {
	if st.seat == nil {
		return 0
	}
	return st.seat.CommanderCasts[id]
}
