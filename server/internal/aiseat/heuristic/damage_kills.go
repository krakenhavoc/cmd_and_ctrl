package heuristic

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damage_kills.go is #6901's Config.DamageByKills: the bot's attacker
// divides its combat damage among its blockers (CR 510.1c) to kill the
// one worth the most.
//
// Every division was priced the same, so the enumerator's first one won:
// a 5-power attacker double-blocked by a Vampire token and Legion
// Lieutenant ("Other Vampires you control get +1/+1") killed the token.
// With the switch a division is priced by the blockers it gives lethal
// damage (the prompt's lethal amounts, or any damage with deathtouch),
// each at its removal price, an anthem lord with the bonus it gives the
// creatures of its controller that it names, plus any damage trampled
// over. Ties keep the enumerator's order.

type damageAssignParams struct {
	Assignments []struct {
		BlockerID string `json:"blocker_id"`
		Amount    int    `json:"amount"`
	} `json:"assignments"`
	TrampleToPlayer int `json:"trample_to_player"`
}

var lordRe = regexp.MustCompile(`(?i)^other ([a-z]+?)s? (?:creatures )?you control get \+(\d+)/\+(\d+)`)

// lordBonus is what c's "other Xs you control get +N/+N" static gives
// its controller's other creatures of that type: the bonus they lose
// when c dies.
func (st *state) lordBonus(c *protocol.CardView) float64 {
	var v float64
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		m := lordRe.FindStringSubmatch(strings.TrimSpace(r.Label))
		if m == nil {
			continue
		}
		kind := strings.ToLower(m[1])
		pw, _ := strconv.Atoi(m[2])
		tg, _ := strconv.Atoi(m[3])
		for _, o := range st.bfCards() {
			if o.InstanceID == c.InstanceID || o.Controller != c.Controller || !isCreature(o) {
				continue
			}
			if kind != "creature" && !strings.Contains(strings.ToLower(o.TypeLine), kind) {
				continue
			}
			v += st.w.Power*float64(pw) + st.w.Toughness*float64(tg)
		}
	}
	return v
}

// damageKillsValue prices one division of the bot's attacker's damage.
// ok is false when the prompt is not the bot's own attacker's division.
func (st *state) damageKillsValue(cfg Config, ch *protocol.PendingChoiceView, params json.RawMessage) (float64, bool) {
	if ch == nil || ch.DamageAssignment == nil {
		return 0, false
	}
	da := ch.DamageAssignment
	if da.BlockerDivides || da.Banding {
		return 0, false
	}
	atk := st.bf[da.AttackerCardID]
	if atk == nil || atk.Controller != st.me {
		return 0, false
	}
	lethal := map[string]int{}
	for i, id := range da.BlockerCardIDs {
		if i < len(da.Lethal) {
			lethal[id] = da.Lethal[i]
		}
	}
	ap := decode[damageAssignParams](params)
	v := 1.0
	dead := map[string]bool{}
	needs := map[string]int{}
	for _, a := range ap.Assignments {
		b := st.bf[a.BlockerID]
		if b == nil || a.Amount <= 0 || b.Controller == st.me {
			continue
		}
		need, ok := lethal[a.BlockerID]
		if !ok {
			need = max(b.Toughness-b.DamageMarked, 1)
		}
		needs[a.BlockerID] = need
		if a.Amount >= need || da.HasDeathtouch {
			dead[a.BlockerID] = true
			v += st.blockerKillValue(cfg, b)
			if !cfg.PriceLordAnthems || len(b.Anthems) == 0 {
				// #7214: a declared anthem is in cardTargetValue already.
				v += st.lordBonus(b)
			}
		}
	}
	if cfg.DamageLordShrink && !da.HasDeathtouch {
		// #8073: a blocker its dead lord's bonus kept alive.
		v += st.shrunkKills(cfg, ap, dead, needs)
	}
	v += float64(ap.TrampleToPlayer) * cfg.DamageToOpponent
	if cfg.DamageReflectBack {
		// #10330: an opponent's Wrathful Raptors hands it back
		// (damage_reflect_back.go).
		v = st.reflectBackCharge(ap, v)
	}
	return v, true
}
