package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// gift_to_player.go is Config.GiftsPickWhoGains (#9157): a card that gives
// the player it names something goes to the player the bot wants to have it.
//
// Undeclared, such a pick was priced as harm to that player, with the
// leader premium, and an Aura on the bot itself was declined as a Curse. On
// the issue's board (the bot on 30, the leader on 57 with the biggest
// board) Stream of Life, Congregate, Early Harvest, Paradox Haze and Shadow
// of the Second Sun all went on the leader.
//
// The cards now declare what they give:
//
//   - life for each point of X, or for each creature on the battlefield,
//     is read as that much LifeGain, which giftsValue prices like Healing
//     Hands's: a gain at the bot or a teammate, a cost at an opponent;
//   - untapped basic lands are worth what the bot's hand casts with their
//     mana this turn (untapExtraSpend, less this spell's own cost);
//   - an Aura that helps its player (Purpose.Aura "benefit") is worth the
//     bot's upkeep rows and cards over engine_yield.go's window. The untap
//     step in Shadow's added phase is not priced.
//
// Any player may take these, so one that gives the bot nothing is held
// rather than aimed elsewhere. The gifts only an opponent may take (Hunted
// Troll's tokens, Farsight Adept's card) declare amounts an entry already
// had, so PriceTriggerTargets prices them (trigger_targets.go). ScoreEval
// weighs every opponent but the strongest alike, so such a gift was a tie
// between them and went to the first listed: giftTieBreak settles it by each
// seat's share of the opponents' threat.

// giftEntry is a target entry with its counted life resolved: LifeGainPerX
// at the X the move announces and LifeGainPerCreature on this board. An
// entry that gives an amount only this switch reads is no entry with the
// switch off, so the pick keeps the price it had undeclared. A copy: the
// card's own view is untouched.
func (p *Policy) giftEntry(st *state, e *protocol.TargetPurposeView, x int) *protocol.TargetPurposeView {
	if !countedGift(e) {
		return e
	}
	if !p.cfg.GiftsPickWhoGains {
		return nil
	}
	if e.UntapsBasics {
		return e
	}
	out := *e
	out.LifeGain = e.LifeGainPerX * max(x, 0)
	if e.LifeGainPerCreature > 0 {
		for _, c := range st.bfCards() {
			if isCreature(c) {
				out.LifeGain += e.LifeGainPerCreature
			}
		}
	}
	return &out
}

func countedGift(e *protocol.TargetPurposeView) bool {
	return e != nil && (e.LifeGainPerX != 0 || e.LifeGainPerCreature != 0 || e.UntapsBasics)
}

// idleGift says why a cast is held: every pick of it is a counted gift, and
// it gives the bot nothing. "" for any other cast.
func (p *Policy) idleGift(st *state, card *protocol.CardView, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) string {
	if !p.cfg.GiftsPickWhoGains || card == nil || len(targets) == 0 {
		return ""
	}
	if helpsEnchantedPlayer(card, targets) {
		if v, _ := p.playerAuraValue(st, card, targets); v <= 0 {
			return "cast declined: an Aura that would help us nothing here"
		}
		return ""
	}
	for _, t := range targets {
		e := entryOf(t)
		if t.Kind != "player" || !countedGift(e) || e.LifeGain > 0 {
			return ""
		}
		if v, _ := p.untapBasicsPick(st, t, e, card); v > 0 {
			return ""
		}
	}
	return "cast declined: it gives us nothing now"
}

// untapBasicsPick prices a player pick whose basic lands untap: for the bot,
// the mana its hand can spend on top of this turn's, once spell is paid for.
// Another player's lands are worth nothing to the bot. ok is false for any
// other entry.
func (p *Policy) untapBasicsPick(st *state, t targetRef, e *protocol.TargetPurposeView, spell *protocol.CardView) (float64, bool) {
	if e == nil || !e.UntapsBasics || !p.cfg.GiftsPickWhoGains {
		return 0, false
	}
	if t.ID != st.me || st.seat == nil || spell == nil {
		return 0, true
	}
	tapped, untapped := 0, 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isLand(c) || !isType(c, "basic") {
			continue
		}
		if c.Tapped {
			tapped++
		} else {
			untapped++
		}
	}
	cost := manaValue(spell.ManaCost, 0)
	budget := st.myMana + protocol.ManaPoolTotal(st.seat.ManaPool)
	costs := st.untapSpends(spell.InstanceID)
	// The basics that pay for the spell untap with the rest.
	after := max(budget-cost, 0) + tapped + min(cost, untapped)
	extra := spendWithin(costs, after) - spendWithin(costs, budget)
	return untapTempoShare * p.cfg.SpellPerMana * float64(max(extra, 0)), true
}

// helpsEnchantedPlayer reports whether the cast puts an Aura that helps its
// host (Purpose.Aura "benefit") on a player.
func helpsEnchantedPlayer(card *protocol.CardView, targets []targetRef) bool {
	return cursesPlayer(card, targets) && auraPurposeOf(card) == auraBenefit
}

// playerAuraValue is what the cast's targets are worth when card is an Aura
// that helps the player it enchants, false for any other cast. For the bot:
// its cards and its upkeep rows' firings over the window. On any other
// player it does nothing for the bot.
func (p *Policy) playerAuraValue(st *state, card *protocol.CardView, targets []targetRef) (float64, bool) {
	if !p.cfg.GiftsPickWhoGains || !helpsEnchantedPlayer(card, targets) {
		return 0, false
	}
	for _, t := range targets {
		if t.Kind != "player" || t.ID != st.me {
			return 0, true
		}
	}
	v := float64(card.Purpose.EnchantedPlayerDraws) * st.w.Hand * engineTurns
	if n := card.Purpose.EnchantedPlayerUpkeeps; n > 0 {
		v += float64(n) * st.upkeepRowsYield(p.cfg)
	}
	return v, true
}

// upkeepRowsYield is what the declared upkeep rows of the bot's permanents
// yield from one more upkeep a turn over the window.
func (st *state) upkeepRowsYield(cfg Config) float64 {
	var v float64
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		for i := range c.AbilityRows {
			if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "your_upkeep" {
				v += st.firingRowYield(cfg, c, r.Purpose)
			}
		}
	}
	return v
}

// giftTieShare is how much of a gift's worth giftTieBreak counts: enough to
// order seats that price alike, too little to outweigh anything else.
const giftTieShare = 0.01

// giftTieBreak is what is taken off a trigger's gifts to opponents, by each
// seat's share of the opponents' threat (pact_player.go). Zero for harm, for
// damage and for a seat on the bot's side.
func (p *Policy) giftTieBreak(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.GiftsPickWhoGains {
		return 0
	}
	var v float64
	for _, t := range targets {
		e := entryOf(t)
		if t.Kind != "player" || !givesPlayer(e) || e.Damage > 0 || st.ally(t.ID) {
			continue
		}
		x := st.w.Hand*float64(e.Draws) - p.cfg.DiscardWeight*float64(e.Discards) +
			p.cfg.TokenWeight*float64(e.Tokens) + st.w.Life*float64(e.LifeGain-e.LifeLoss) + st.w.Turn*float64(e.ExtraTurns)
		v += giftTieShare * max(x, 0) * st.oppositionShare(t.ID)
	}
	return v
}
