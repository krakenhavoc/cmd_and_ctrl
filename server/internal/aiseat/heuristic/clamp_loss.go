package heuristic

import (
	"regexp"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_loss.go is what the creature a clamp kills costs the bot, and what
// a clamp pays when its host dies some other way (#7243, #7146).
//
// clampDrawValue charged sacrificeLoss: the creature's whole body, its
// ability rows and sacrificeCardCost. Three parts of that are not lost.
//
//   - Config.ClampDropsTemporary (#7243): a keyword the creature has only
//     until end of turn. Localized Destruction left a 1/1 Human token
//     indestructible, and the 2.20 that added priced Skullclamp's equip
//     onto it at −1.25 (data26, 3-seat 56603 A). The view names those
//     keywords (CardView.temporary_keywords).
//   - Config.ClampReplacementLoss (#7146): a body worth more than it costs
//     to have again. An X/1 is worth at most one card (Weights.Hand) and
//     the mana for it (PermanentPerMana each), which is what the bot would
//     pay to put the same body back. Pteramander's flying made a 1/1 for
//     {U} worth more than the two cards (judged-f5f72642-1052-s0), and so
//     did a Birds of Paradise's (53111 A). sacrificeCardCost is not added:
//     the card was spent when the creature was cast, and the cap already
//     counts it. The creature's ability rows are charged on top, but not
//     "Enters with ..." (Walking Ballista), which is spent. A mana creature
//     is charged ManaSource while the bot has clampManaSources or fewer and
//     holds a card they can't cast. A token has no card to buy again: its
//     body is charged.
//   - Config.ClampDropsSpentRows (#7619): a trigger that fired as the
//     creature was cast, entered or was turned face up does nothing more on
//     the battlefield. Its row is not charged, and neither is the mana that
//     paid for it: the body is capped as a token's is (tokenReplacementCap).
//     Cloud of Faeries and Ainok Survivalist cost 2.80 against Skullclamp's
//     2.40; they cost 1.70 now. A bot that can flicker its own permanents is
//     charged as before: the trigger may fire again.
//   - Config.CreditClampDeaths (#7146): a creature already wearing the
//     clamp draws the cards however it dies, so giving it up to a sacrifice
//     costs that much less, and after combat the clamp goes on the creature
//     the bot's own "you may sacrifice a permanent" trigger takes next
//     (judged-fe3289e2-1638-s2). A block's own credit for it is
//     Config.BlockReadsClampDeaths (#7140).

// withoutTemporaryKeywords is c as it will be next turn: without the
// keywords an effect gave it until end of turn.
func withoutTemporaryKeywords(c *protocol.CardView) *protocol.CardView {
	if c == nil || len(c.TemporaryKeywords) == 0 {
		return c
	}
	bare := *c
	bare.Abilities = nil
	for _, a := range c.Abilities {
		if !foldedIn(c.TemporaryKeywords, a) {
			bare.Abilities = append(bare.Abilities, a)
		}
	}
	return &bare
}

func foldedIn(list []string, s string) bool {
	for _, k := range list {
		if strings.EqualFold(k, s) {
			return true
		}
	}
	return false
}

// clampLoss is what the bot gives up when a clamp kills c.
func (p *Policy) clampLoss(st *state, c *protocol.CardView) float64 {
	if p.cfg.ClampKeepsEquipment {
		c = st.withoutEquipmentGrants(c)
	}
	if p.cfg.ClampDropsTemporary {
		c = withoutTemporaryKeywords(c)
	}
	if p.cfg.ClampReplacementLoss {
		return p.replacementLoss(st, c)
	}
	return st.sacrificeLoss(p.cfg, c)
}

// replacementLoss is Config.ClampReplacementLoss's price of an X/1.
func (p *Policy) replacementLoss(st *state, c *protocol.CardView) float64 {
	whole := *c
	whole.Tapped, whole.SummoningSick = false, false
	body := st.w.CombatValue(&whole)
	if !c.IsToken {
		mana := manaValue(c.ManaCost, 0)
		if p.cfg.ClampBodyBySize {
			// #7146: the body that is left, not what was paid for it. Cloud
			// of Faeries' second mana bought an enters trigger that is spent
			// (judged-7b5279b7-1257-s0, judged-8a0076f9-1085-s3).
			mana = min(mana, max(c.Power, 1))
		}
		body = min(body, st.w.Hand+st.w.PermanentPerMana*float64(mana))
	} else if p.cfg.ClampCapsTokens {
		body = min(body, tokenReplacementCap(st))
	}
	dropSpent := p.cfg.ClampDropsSpentRows && !st.ownsFlicker()
	if dropSpent && slices.ContainsFunc(c.AbilityRows, func(r protocol.AbilityRowView) bool { return rowSpent(&r) }) {
		// Part of its mana paid for the trigger it has used: the body left
		// costs no more to have again than a token's.
		body = min(body, tokenReplacementCap(st))
	}
	if p.cfg.ClampFodderReturns && returnsAfterDeath(c) {
		// clamp_host.go: it comes back, rows and all.
		return bounceShare * body
	}
	whole.AbilityRows = nil
	for _, r := range c.AbilityRows {
		if !strings.HasPrefix(strings.ToLower(r.Label), "enters with ") && !(dropSpent && rowSpent(&r)) {
			whole.AbilityRows = append(whole.AbilityRows, r)
		}
	}
	v := body + st.w.rowUtility(&whole)
	if credit := st.ownDiesCredit(p.cfg, c); credit > 0 {
		// Its own death trigger is cashed, not lost (sacrifice_dies.go).
		v = max(body-credit, 0)
	}
	if len(c.ManaAbilities) > 0 && st.manaSources() <= clampManaSources && st.handNeedsMana() {
		v += st.w.ManaSource
	}
	return v
}

// ownsFlicker reports whether the bot holds or controls a card that declares
// it flickers one of the bot's own permanents, so an enters trigger that is
// spent may fire again.
func (st *state) ownsFlicker() bool {
	flickers := func(pv *protocol.PurposeView) bool {
		return pv != nil && pv.Targets != nil && slices.ContainsFunc(*pv.Targets, func(t protocol.TargetPurposeView) bool { return t.Flickers })
	}
	hand := st.seatHand()
	for i := range hand {
		if flickers(hand[i].Purpose) {
			return true
		}
	}
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		for i := range c.AbilityRows {
			if flickers(c.AbilityRows[i].Purpose) {
				return true
			}
		}
	}
	return false
}

// tokenReplacementCap is Config.ClampCapsTokens (#7364): the most an X/1
// token a clamp kills costs. A token has no card to cast again, so
// replacementLoss charged its whole body, and keywords make a small body
// dear: a 1/1 flying Thopter was 2.95, more than Skullclamp's two cards at
// 2.40, so the bot moved the clamp between creatures it does not kill
// while six Thopters stood by (judged35, mono-blue-artifacts at 73 life).
// No token is worth more to the clamp than a one-mana creature card is: a
// card and one mana's permanent.
func tokenReplacementCap(st *state) float64 {
	return st.w.Hand + st.w.PermanentPerMana
}

// clampManaSources is how many mana sources still make a mana creature
// more than its body: with more than this, the elf has done its work.
const clampManaSources = 4

// clampsOn is how many cards the bot's clamps attached to c draw when c
// dies.
func (st *state) clampsOn(c *protocol.CardView) int {
	if c == nil {
		return 0
	}
	n := 0
	for _, e := range st.bfCards() {
		if e.Controller != st.me || !isEquipment(e) || e.AttachedTo == nil || e.AttachedTo.Kind == "player" || e.AttachedTo.ID != c.InstanceID {
			continue
		}
		if _, draws, ok := clampRows(e); ok {
			n += draws
		}
	}
	return n
}

// clampFodderValue is the price of moving a clamp, after combat, onto the
// creature the bot's own sacrifice trigger will take: two cards that
// depend on a later choice. It is over PassThreshold and under every cast,
// so it spends only mana nothing else wants.
const clampFodderValue = 0.35

var sacrificeTriggerRe = regexp.MustCompile(`(?i)you may sacrifice (?:a|another) (?:creature|permanent)( sharing a card type with it)?\b`)

// clampOntoFodder reports whether this activation puts a clamp on the
// creature a sacrifice trigger of the bot's will take: in its own
// postcombat main phase, the cheapest creature it controls.
func (p *Policy) clampOntoFodder(st *state, src *protocol.CardView, cp activateParams) bool {
	if !p.cfg.CreditClampDeaths || src == nil || src.Controller != st.me || !st.myTurn || st.view.Turn.Step != "postcombat_main" {
		return false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip {
		return false
	}
	if _, _, ok := clampRows(src); !ok || len(cp.Targets) == 0 || cp.Targets[0].Kind == "player" {
		return false
	}
	target := st.bf[cp.Targets[0].ID]
	if target == nil || target.Controller != st.me || !isCreature(target) || target.IsCommander {
		return false
	}
	if host := st.attach.hostOf(src); host != nil && host.InstanceID == target.InstanceID {
		return false
	}
	if !st.sacrificeTriggerWaits() {
		return false
	}
	loss := st.sacrificeLoss(p.cfg, target)
	for _, c := range st.bfCards() {
		if c.Controller == st.me && isCreature(c) && c.InstanceID != target.InstanceID && st.sacrificeLoss(p.cfg, c) <= loss {
			return false
		}
	}
	return true
}

// sacrificeTriggerWaits reports whether a permanent of the bot's has a
// triggered row that may sacrifice a creature. A row that wants a shared
// card type (Spirit-Sister's Call) needs a creature card in the graveyard.
func (st *state) sacrificeTriggerWaits() bool {
	for _, c := range st.bfCards() {
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind != "triggered" {
				continue
			}
			m := sacrificeTriggerRe.FindStringSubmatch(r.Label)
			if m == nil {
				continue
			}
			if m[1] == "" {
				return true
			}
			for i := range st.seat.Graveyard.Cards {
				if isType(&st.seat.Graveyard.Cards[i], "creature") {
					return true
				}
			}
		}
	}
	return false
}
