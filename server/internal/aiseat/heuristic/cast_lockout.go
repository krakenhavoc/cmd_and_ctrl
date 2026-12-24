package heuristic

import (
	"encoding/json"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_lockout.go is Config.PriceCastLockout (#7643): a cast that bars the
// bot's other spells this turn costs the best spell it bars.
//
// Conduit of Worlds offers a graveyard card as its ability resolves, and
// the cast bans every later one: "if you do, you can't cast additional
// spells this turn". The offer was priced as any other cast, so the bot
// took a 1/1 Gnarlwood Dryad and locked out The Eldest Reborn, which it
// had the mana for and which made two opponents sacrifice their only
// creatures (judged-42393ea4-1325-s2).
//
// Only the offer is priced here. Whether to activate the ability in the
// first place is the activation's price.

// CastLockoutText is what a row says when a cast it offers is the bot's
// last this turn. An aiseat test drives the real card to pin it.
const CastLockoutText = "you can't cast additional spells this turn"

// castLockoutCost is the price of the best spell the bot could cast from
// its hand or command zone this turn and could not once it makes cast m,
// 0 when m answers no such offer. Only a spell priced without a pick is
// counted, and only in the bot's own main phase, when the whole hand is
// castable: outside those the cost is understated, never overstated.
func (p *Policy) castLockoutCost(st *state, m legal.Move) float64 {
	if !p.cfg.PriceCastLockout || m.ResolutionCast == "" || st.seat == nil || !st.myTurn ||
		(st.step != "precombat_main" && st.step != "postcombat_main") {
		return 0
	}
	ch := st.choices[m.ResolutionCast]
	if ch == nil || !castLocksOut(st.bf[ch.Source]) {
		return 0
	}
	base := st.manaAvailable(p.manaModel(st))
	best := 0.0
	consider := func(c *protocol.CardView, zone string) {
		if c.InstanceID == castID(m) || isLand(c) || c.LegalTargets != nil || c.TargetMode != "" {
			return
		}
		cp := castParams{InstanceID: c.InstanceID, FromZone: zone}
		params, err := json.Marshal(map[string]any{"instance_id": c.InstanceID, "from_zone": zone})
		if err != nil {
			return
		}
		other := legal.Move{Type: m.Type, Player: m.Player, Params: params, Kind: legal.KindCast}
		cost, ok := st.planCastCost(other, c, cp)
		if !ok || !canPay(base, cost) {
			return
		}
		v, _ := p.valueOfCast(st, other)
		best = max(best, v)
	}
	for i := range st.seat.Hand.Cards {
		consider(&st.seat.Hand.Cards[i], "hand")
	}
	for i := range st.seat.Command.Cards {
		consider(&st.seat.Command.Cards[i], "command")
	}
	return best
}

// castLocksOut reports whether a cast offered by permanent c bars its
// controller's other spells this turn.
func castLocksOut(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "activated" && strings.Contains(strings.ToLower(r.Label), CastLockoutText) {
			return true
		}
	}
	return false
}
