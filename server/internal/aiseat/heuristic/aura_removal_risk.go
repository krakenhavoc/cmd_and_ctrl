package heuristic

import (
	"math"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// aura_removal_risk.go is Config.AuraRemovalRisk (#9626, #8362
// look-ahead): a buff Aura cast on the bot's own creature into an
// opponent's open removal.
//
// A buff Aura was priced by its grant and a share of its host's worth
// (aura_host.go, attach_host.go), and nothing read the seats that could
// kill the host in response: the host dies, the Aura goes with it, and the
// bot is down two cards for one. #9328 prices removal already on the
// stack; this is removal that could come.
//
// With the switch on, a buff Aura cast from hand at the bot's own
// creature, in its own main phase, is charged what the cast is worth (the
// Aura's own value and its host price) times the chance some opponent
// answers the host in response. Each opponent's chance is read as
// counterChance reads a counter:
//
//	q      = auraRemovalCardShare + auraRemovalSeenShare·min(seen, auraRemovalSeenMax)
//	chance = 1 − (1 − q)^hand
//
// where seen is the instant removal the seat has shown this game (an
// instant that declares it removes its target, bounce included, in a
// graveyard by owner or on the stack by caster), and zero for a seat with
// no card in hand or no mana open. The chances combine as the chance at
// least one seat answers. The base is about two instant answers in a
// 99-card deck, the arena's average.
//
// Exempt: a host with shroud, hexproof or protection, and an Aura that
// saves itself (umbra or totem armor, or a row that returns it to its
// owner's hand as Rancor's does).
//
// The cast waits for a tapped-out turn only as any lower price does: a
// cheaper play or a pass now outranks it.
//
// Fair play (ADR 0247 §3): hand counts, untapped sources, graveyards and
// the stack. No hand card, no library.

const (
	// auraRemovalCardShare is the chance one card in an opponent's hand
	// is instant removal it can cast, before any is seen.
	auraRemovalCardShare = 0.02
	// auraRemovalSeenShare is what each instant removal seen adds.
	auraRemovalSeenShare = 0.06
	// auraRemovalSeenMax caps the removal counted.
	auraRemovalSeenMax = 3
)

// noteRemovals reads every graveyard's and the stack's instant removal
// into the policy's per-game memo. Called with p.mu held.
func (p *Policy) noteRemovals(st *state) {
	if !p.cfg.AuraRemovalRisk || st.view == nil {
		return
	}
	game := st.view.ID + "/" + st.me
	m := p.removalSeen
	if m == nil || m.game != game {
		m = &trickMemo{game: game, bySeat: map[string]map[string]bool{}}
		p.removalSeen = m
	}
	note := func(owner string, c *protocol.CardView) {
		if owner == "" || c == nil || !isType(c, "instant") || !declaresRemoval(c) {
			return
		}
		if m.bySeat[owner] == nil {
			m.bySeat[owner] = map[string]bool{}
		}
		m.bySeat[owner][c.InstanceID] = true
	}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		for j := range s.Graveyard.Cards {
			c := &s.Graveyard.Cards[j]
			owner := c.Owner
			if owner == "" {
				owner = s.ID
			}
			note(owner, c)
		}
	}
	for i := range st.view.Stack.Cards {
		c := &st.view.Stack.Cards[i]
		note(c.Controller, c)
	}
}

// removalsSeenBy is how much instant removal seat has shown this game.
func (p *Policy) removalsSeenBy(seat string) int {
	if p.removalSeen == nil {
		return 0
	}
	return len(p.removalSeen.bySeat[seat])
}

// auraRemovalChance is the chance at least one opponent answers a host in
// response.
func (p *Policy) auraRemovalChance(st *state) float64 {
	miss := 1.0
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.Teammate || st.ally(o.ID) || o.Hand <= 0 || st.openManaOf(o.ID) <= 0 {
			continue
		}
		seen := min(p.removalsSeenBy(o.ID), auraRemovalSeenMax)
		q := min(auraRemovalCardShare+auraRemovalSeenShare*float64(seen), 1)
		miss *= math.Pow(1-q, float64(o.Hand))
	}
	return 1 - miss
}

// auraRemovalCharge is what Config.AuraRemovalRisk charges cast card,
// worth worth, at targets: worth times auraRemovalChance, for a buff
// Aura from hand at the bot's own creature in its own main phase. Zero
// when it does not apply.
func (p *Policy) auraRemovalCharge(st *state, card *protocol.CardView, cp castParams, targets []targetRef, worth float64) float64 {
	if !p.cfg.AuraRemovalRisk || worth <= 0 || card == nil || auraPurposeOf(card) != auraBenefit || cp.FromZone != "" && cp.FromZone != "hand" {
		return 0
	}
	if !st.myTurn || !st.sorcerySpeed || len(targets) != 1 || targets[0].Kind != "card" {
		return 0
	}
	host := st.bf[targets[0].ID]
	if host == nil || host.Controller != st.me || !isCreature(host) || hostWarded(host) || auraSavesItself(card) {
		return 0
	}
	return worth * p.auraRemovalChance(st)
}

// hostWarded reports whether an opponent's targeted removal cannot reach
// c, or may not: shroud, hexproof or any protection.
func hostWarded(c *protocol.CardView) bool {
	// hasKeyword reads a prefix: "hexproof from", "protection from".
	return hasKeyword(c, "shroud") || hasKeyword(c, "hexproof") || hasKeyword(c, "protection")
}

// auraSavesItself reports whether an Aura outlives its host's removal:
// umbra (totem) armor, or a triggered row that returns it to its owner's
// hand (Rancor).
func auraSavesItself(c *protocol.CardView) bool {
	if hasKeyword(c, "umbra armor") || hasKeyword(c, "totem armor") {
		return true
	}
	for i := range c.AbilityRows {
		l := strings.ToLower(c.AbilityRows[i].Label)
		if strings.Contains(l, "umbra armor") || strings.Contains(l, "totem armor") {
			return true
		}
		if c.AbilityRows[i].Kind == "triggered" && strings.Contains(l, "return") && strings.Contains(l, "owner's hand") {
			return true
		}
	}
	return false
}
