package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// purpose.go prices what a spell or an ability DOES, from the purpose
// the catalog declares for it (ADR 0126 §4, §6 and the discard half of
// §7).
//
// The wire never carried a spell's effect, so the heuristic priced
// every untargeted instant or sorcery by its mana value: Wrath of God
// and Divination were the same four-mana sorcery, and a wipe was cast
// onto the bot's own winning board as readily as onto a losing one. A
// purpose is the catalog's declared answer (`CardView.purpose`, on a
// mode, an alternative cost and an activated row too), and this file is
// the one place the policy reads it, so the cast price, the fuel price
// and the activation price agree about what one purpose is worth.
//
// Two halves:
//
//   - THE AMOUNTS (§6): cards drawn, searched out, milled on purpose,
//     discarded, lands put onto the battlefield, tokens made.
//
//     purposeValue = Hand × (draws + TutorWeight × tutors
//     + SelfMillWeight × selfMillTutor)
//     − DiscardWeight × discards
//     + ManaSource × lands + the ramp premium for those lands
//     + TokenWeight × tokens
//     + Weights.Energy × energy (ADR 0129 §7)
//     + AwakenLandShare × a hasty N/N creature (ADR 0135 §3)
//
//     The lands get PR 3's ramp premium (rampPremium's deficit), so a
//     Rampant Growth is worth most while the bot cannot cast what it
//     holds and fades to a plain land when it can.
//
//   - THE SWEEP (§4): the change in ScoreEval with the permanents the
//     sweep would remove taken off each seat's board. That is what
//     stops the bot wiping its own winning board: the same number that
//     says a wipe into the table's leader is worth a lot says one into
//     the bot's own army is worth less than nothing.

// purposeSet is what one cast or activation declares it does, gathered
// from the slot the move names: the alternative cost it claims, the
// modes it chose, or the card itself. Amounts add; sweeps are kept
// apart, because two modes that each remove a class remove their union.
type purposeSet struct {
	draws, discards, lands, tutors, selfMill, tokens, energy int
	// kickedReturns is the creature cards a multikicker's kicks return
	// from the bot's graveyard to the battlefield (#7823, Marshal's
	// Anthem), priced by kickedReturnValue.
	kickedReturns int
	// tutorsOntoBattlefield is how many of tutors enter the battlefield
	// rather than the hand (#6665, Config.PriceBattlefieldTutors).
	tutorsOntoBattlefield int
	// tutorsLandToHand is how many of tutors can only be a land put into
	// the hand (#7632, searched_land_drop.go).
	tutorsLandToHand int
	// revealsLandsToHand is how many cards a "reveal the top N, lands to
	// your hand" reveals (#8056, revealed_lands.go).
	revealsLandsToHand int
	// drawsX, drawsCounted and pileSplit are the draws whose amount is
	// not a printed number (#6593, draw_value.go): the announced X, a
	// count taken at resolution, and the cards of a pile split. counted
	// is set when any is declared, so Config.PriceCountedDraws off can
	// leave the whole purpose unpriced, as it was before they were.
	drawsX bool
	// halvesX is set when the X draw is half the announced X, rounded
	// down (#7138, Hydroid Krasis): drawnCards takes X/2.
	halvesX      bool
	drawsCounted string
	// drawCountSubtype is the subtype a "subtype_you_control" count
	// counts (#8385, Champion of Dusk's Vampires).
	drawCountSubtype string
	// drawLosesLife: its controller loses 1 life for each card the draw
	// draws (#8385, Champion of Dusk, draw_life.go).
	drawLosesLife bool
	pileSplit     int
	counted       bool
	// eachDrawsX is set when each player draws the announced X (#6714,
	// symmetric_draw.go): the bot's X is its own draw, each opponent's a
	// gift.
	eachDrawsX bool
	// eachReanimates is how many creature cards each player returns from
	// their own graveyard, each of mana value at most eachReanimatesMaxMV
	// when that is not 0 (#7579, each_reanimates.go).
	eachReanimates, eachReanimatesMaxMV int
	// eachDraws is a printed number each player draws (#7764, Temple
	// Bell), priced as eachDrawsX's X.
	eachDraws int
	// discardsHand is a whole-hand discard as it resolves (#7634,
	// plan_hand_discard.go). Not priced.
	discardsHand bool
	// awaken is the N of an awaken cast (ADR 0135 §3): the counters on
	// the land it makes a hasty 0/0 creature.
	awaken int
	// landsUntapped is how many of `lands` enter untapped (ADR 0136 §2):
	// mana the turn plan may spend this turn. Not priced.
	landsUntapped int
	// refundsLands is the N of its "untap up to N lands" (#6767,
	// plan_land_refunds.go): mana back for the turn plan. Not priced.
	refundsLands int
	// landsFromHand is how many of lands come from the hand, and
	// landsFromHandUntapped how many of those enter untapped (#7081,
	// precon_rows.go).
	landsFromHand, landsFromHandUntapped int
	// extraLands is the additional land drops it declares (#2678,
	// puts.go). Not one of hasAmounts' amounts: it is priced under its
	// own Config switch, beside the purpose rather than in place of a
	// spell's proxy.
	extraLands int
	// impulse is the cards it exiles that the bot may play this turn
	// (#2480, impulse.go). Not one of hasAmounts' amounts either: it is
	// priced under Config.PriceImpulse.
	impulse int
	// turns is the net whole turns it gives its controller: ExtraTurns
	// less SkipsTurns (ADR 0188 Decision 10, #3566). Priced at
	// Weights.Turn, outside hasAmounts' PricePurposes block, because the
	// weight itself is the switch (zero in BaselineConfig).
	turns int
	// extraCombat is the additional combat phases it adds, and
	// extraCombatAttackers who attacks in them (#8287,
	// extra_combat_cast.go). Priced under Config.PriceExtraCombatCasts.
	extraCombat          int
	extraCombatAttackers string
	// untapTarget is the creature a `one_target` cast names (#8300,
	// extra_combat_one_target.go), set from the move by valueOfCast. ""
	// prices the cast at the best of the bot's tapped creatures.
	untapTarget string
	// creatureTokens is how many of tokens are creatures, and tokensPer
	// the subtype a count-at-resolution row makes one token per
	// controlled creature of (#3165, token_payoff.go). Priced under
	// Config.PriceTokenPayoffs.
	creatureTokens int
	tokensPer      string
	// tokenBody is the creature token a purpose declares the body of,
	// and bodiedTokens how many of creatureTokens are it (#7011,
	// token_body.go). Priced under Config.PriceTokenBodies.
	tokenBody    *protocol.CardView
	bodiedTokens int
	// xTokenBody is the body of the creature tokens it makes X of (#8015,
	// x_tokens.go): made at the cast's X under Config.PriceXTokens.
	xTokenBody *protocol.CardView
	// oppCountTokenBody is the body of the creature tokens it makes one
	// of per creature its target opponents control (#10117,
	// target_opponent_tokens.go): counted from the cast's targets.
	oppCountTokenBody *protocol.CardView
	// xSizedTokenBody is the body, keywords only, of the one creature
	// token it makes X/X (#8705, cycled_payoff.go).
	xSizedTokenBody *protocol.CardView
	// landTokenBody is the body of the creature tokens it makes one of
	// for each land its controller controls (#8079,
	// enters_land_tokens.go).
	landTokenBody *protocol.CardView
	// faceDown is the face-down 2/2 creatures it puts onto the
	// battlefield under the bot's control (#7916, face_down_body.go).
	// Priced under Config.PriceFaceDownBodies.
	faceDown int
	// faceDownFromHand: they are cards the bot picks from its own hand.
	// faceDownOfCard: the card itself declares them, as a spell or as it
	// enters, not a row of it. Both are priced under
	// Config.PriceFaceDownEntries.
	faceDownFromHand, faceDownOfCard bool
	sweeps                           []protocol.SweepView
	// sweepSpares are the permanents a counted sweep spares on this cast
	// (#6703): Showstopping Surprise's target, which deals the damage to
	// each other creature. Set by valueOfCast under Config.CountSweeps.
	sweepSpares map[string]bool
	// targetsPriced is set by a cast or an activation whose targets a
	// declared entry prices (PriceTargetPurposes, target_purpose.go):
	// what it does is then declared, so the proxy goes. Never set on a
	// card being spent, which points at nothing.
	targetsPriced bool
	// doomedBody is set by valueOfCast on a nontoken creature cast the
	// bot's own entering damage kills as it enters (#7461,
	// Config.DoomedCastBodies, doomed_cast_body.go), or that its own
	// state trigger sacrifices as it lands (#7617, doomed_creatures.go):
	// resolvedValueFor
	// prices no lasting body. Never set on a card being spent.
	doomedBody bool

	// rummageDraws and rummageDiscards are a "you may discard N. If you
	// do, draw M" (Purpose.DrawsIfDiscards, #8026, may_rummage.go): kept
	// out of draws and discards, which purposeValue adds them to only
	// when the hand holds the cards to discard.
	rummageDraws, rummageDiscards int

	// riders is what it declares beside its main effect: scry, learn,
	// discover, amass, the Ring (#4978, riders.go). Priced under
	// Config.PriceRiders.
	riders riderSet
}

// add folds one declared purpose in.
func (ps *purposeSet) add(p *protocol.PurposeView) {
	if p == nil {
		return
	}
	if p.DrawsIfDiscards {
		// #8026: the draws wait on an optional discard (may_rummage.go).
		ps.rummageDraws += p.Draws
		ps.rummageDiscards += p.Discards
	} else {
		ps.draws += p.Draws
		ps.discards += p.Discards
	}
	if p.DrawsIsX || p.DrawsCounted != "" || p.PileSplit != 0 {
		ps.counted = true
		ps.drawsX = ps.drawsX || p.DrawsIsX
		ps.halvesX = ps.halvesX || p.DrawsIsX && p.HalvesX
		if p.DrawsCounted != "" {
			ps.drawsCounted, ps.drawCountSubtype = p.DrawsCounted, p.DrawCountSubtype
		}
		ps.drawLosesLife = ps.drawLosesLife || p.DrawLosesLife
		ps.pileSplit += p.PileSplit
	}
	ps.eachDrawsX = ps.eachDrawsX || p.EachPlayerDrawsX
	ps.eachReanimates += p.EachPlayerReanimates
	ps.eachReanimatesMaxMV = max(ps.eachReanimatesMaxMV, p.EachPlayerReanimatesMaxMV)
	ps.eachDraws += p.EachPlayerDraws
	ps.discardsHand = ps.discardsHand || p.DiscardsHand
	ps.lands += p.Lands
	if p.LandsFromHand {
		ps.landsFromHand += p.Lands
		ps.landsFromHandUntapped += p.LandsUntapped
	}
	ps.landsUntapped += p.LandsUntapped
	ps.refundsLands += p.RefundsLands
	ps.tutors += p.Tutors
	ps.tutorsOntoBattlefield += p.TutorsOntoBattlefield
	ps.tutorsLandToHand += p.TutorsLandToHand
	ps.revealsLandsToHand += p.RevealsLandsToHand
	ps.selfMill += p.SelfMillTutor
	ps.tokens += p.Tokens
	ps.creatureTokens += p.CreatureTokens
	if b := tokenBody(p); b != nil && min(p.CreatureTokens, p.Tokens) > 0 {
		ps.tokenBody = b
		ps.bodiedTokens += min(p.CreatureTokens, p.Tokens)
	}
	if p.TokensPerControlled != "" {
		ps.tokensPer = p.TokensPerControlled
	}
	if p.CreatureTokenSizeX {
		// #8705 (cycled_payoff.go): one X/X token, made at the X.
		ps.xSizedTokenBody = declaredTokenBody(0, 0, p.CreatureTokenKeywords)
	}
	if p.TokensCounted == tokensCountedX && p.CreatureTokenToughness > 0 {
		// #8015 (x_tokens.go): X tokens, made at the cast's X.
		ps.xTokenBody = declaredTokenBody(p.CreatureTokenPower, p.CreatureTokenToughness, p.CreatureTokenKeywords)
	}
	if p.TokensCounted == tokensCountedTargetOpponents && p.CreatureTokenToughness > 0 {
		// #10117 (target_opponent_tokens.go): one per creature its
		// target opponents control.
		ps.oppCountTokenBody = declaredTokenBody(p.CreatureTokenPower, p.CreatureTokenToughness, p.CreatureTokenKeywords)
	}
	ps.faceDown += p.FaceDown
	ps.faceDownFromHand = ps.faceDownFromHand || p.FaceDownFromHand
	ps.energy += p.Energy
	ps.awaken += p.AwakenLand
	ps.extraLands += p.ExtraLandDrops
	ps.impulse += p.Impulse
	ps.turns += p.ExtraTurns - p.SkipsTurns
	ps.extraCombat += p.ExtraCombat
	if p.ExtraCombatAttackers != "" {
		ps.extraCombatAttackers = p.ExtraCombatAttackers
	}
	ps.riders.add(p)
	if p.Sweep != nil {
		ps.sweeps = append(ps.sweeps, *p.Sweep)
	}
}

// addCard is add for the purpose the card itself declares.
func (ps *purposeSet) addCard(p *protocol.PurposeView) {
	ps.add(p)
	ps.faceDownOfCard = ps.faceDownOfCard || p != nil && p.FaceDown > 0
}

// hasAmounts reports whether any §6 amount is declared.
func (ps purposeSet) hasAmounts() bool {
	return ps.draws != 0 || ps.counted || ps.eachDrawsX || ps.eachDraws != 0 || ps.discards != 0 || ps.lands != 0 || ps.tutors != 0 ||
		ps.selfMill != 0 || ps.tokens != 0 || ps.energy != 0 || ps.awaken != 0 ||
		ps.rummageDraws != 0 || ps.rummageDiscards != 0 || ps.revealsLandsToHand != 0
}

// cardPurpose is the purpose the card itself declares: what the spell
// does, or a permanent's enters effect. It is the purpose a card being
// pitched to a cost is priced by, since no mode or alternative cost has
// been chosen for it.
func cardPurpose(c *protocol.CardView) purposeSet {
	var ps purposeSet
	if c != nil {
		ps.addCard(c.Purpose)
		if p := c.Purpose; p != nil && p.TokensCounted == tokensByLands && p.CreatureTokenToughness > 0 {
			// #8079 (enters_land_tokens.go): an enters effect's token for
			// each land. Only the card's own: an activated row's (Garruk's
			// −6) is land_counted_tokens.go's.
			ps.landTokenBody = declaredTokenBody(p.CreatureTokenPower, p.CreatureTokenToughness, p.CreatureTokenKeywords)
		}
	}
	return ps
}

// castPurpose is the purpose of the cast a move names. ADR 0126 §4: an
// overloaded Cyclonic Rift carries its purpose on the alternative cost,
// and a modal wipe (Farewell, Austere Command) carries one per mode, so
// the move is priced by the cost or modes it names. A slot that
// declares nothing it prices (nil, or only what it answers: ADR 0142
// §7, PurposeView.Priced) falls back to the card's own purpose.
func castPurpose(c *protocol.CardView, cp castParams) purposeSet {
	ps := castSlotPurpose(c, cp)
	// #3762: what the card does only when its kicker is paid. Added on a
	// cast that names the optional cost and on no other, so an unkicked
	// Waterspout Elemental is a body, and a kicked one a mass bounce that
	// skips a turn. The card declares Kicked only with a single kicker
	// (effects.Register), so any announced optional cost is it.
	if c != nil && c.Purpose != nil && c.Purpose.Kicked != nil && len(cp.OptionalCosts) > 0 {
		if !c.Purpose.KickedEach {
			ps.add(c.Purpose.Kicked)
			return ps
		}
		// #7823 (kicked_each.go): a multikicker's payoff, once per kick.
		for range kickedTimes(cp) {
			ps.add(c.Purpose.Kicked)
			if r := c.Purpose.Kicked.GraveyardReturn; r != nil && r.Kind == "creature" && !r.ToHand {
				ps.kickedReturns += r.Cards
			}
		}
	}
	return ps
}

// castSlotPurpose is castPurpose before the kicker: the purpose of the
// alternative cost, the modes or the card the move names.
func castSlotPurpose(c *protocol.CardView, cp castParams) purposeSet {
	if c == nil {
		return purposeSet{}
	}
	if cp.AlternativeCost != "" {
		for i := range c.AlternativeCosts {
			if ac := &c.AlternativeCosts[i]; ac.Key == cp.AlternativeCost && ac.Purpose.Priced() {
				var ps purposeSet
				ps.add(ac.Purpose)
				// ADR 0135 §3: awaken ADDS to what the spell does and
				// leaves the spell's own effect alone, so Coastal
				// Discovery cast for its awaken cost still draws two.
				if ac.Purpose.AwakenLand > 0 {
					ps.add(c.Purpose)
				}
				return ps
			}
		}
	}
	if c.Modes != nil && len(cp.Modes) > 0 {
		var ps purposeSet
		found := false
		for _, m := range cp.Modes {
			if m >= 0 && m < len(c.Modes.Options) && c.Modes.Options[m].Purpose.Priced() {
				ps.add(c.Modes.Options[m].Purpose)
				found = true
			}
		}
		if found {
			return ps
		}
	}
	return cardPurpose(c)
}

// rowPurpose is the purpose an activated row of `src` declares, nil
// when it declares none. Looked up by the row's own index, which is
// what the activate move names.
func rowPurpose(src *protocol.CardView, index int) *protocol.PurposeView {
	if row := rowAt(src, index); row != nil {
		return row.Purpose
	}
	return nil
}

// rowAt is activatedRow (windows.go) for a source that may be nil.
func rowAt(src *protocol.CardView, index int) *protocol.ActivatedAbilityView {
	if src == nil {
		return nil
	}
	return activatedRow(src, index)
}

// purposePriced reports whether this Config prices the purpose at all:
// its amounts under PricePurposes, its sweeps under PriceSweeps. When it
// does not, the caller keeps the price it had before ADR 0126.
func (p *Policy) purposePriced(ps purposeSet) bool {
	if ps.eachDrawsX && !p.cfg.PriceSymmetricDraws {
		// #6714: priced as it was before the draw was declared.
		return false
	}
	if ps.eachDraws != 0 && (!p.cfg.PriceSymmetricDraws || !p.cfg.PriceFixedSymmetricDraws) {
		// #7764: priced as it was before the draw was declared.
		return false
	}
	if ps.counted && !p.cfg.PriceCountedDraws {
		// #6593: priced as it was before the draw was declared.
		return false
	}
	if ps.halvesX && !p.cfg.PriceHalfXDraws {
		// #7138: priced as it was before Hydroid Krasis declared its draw.
		return false
	}
	if ps.drawsCounted == drawsOpponentsLostLife && !p.cfg.LifeLossDrawsAfterCombat {
		// #7620: priced as it was before the draw was declared.
		return false
	}
	if ps.drawsCounted == drawsSubtypeYouControl && !p.cfg.PriceSubtypeCountedDraws {
		// #8385: priced as it was before the draw was declared.
		return false
	}
	if (ps.rummageDraws != 0 || ps.rummageDiscards != 0) && !p.cfg.PriceMayRummage {
		// #8026: priced as it was before the rummage was declared.
		return false
	}
	if ps.faceDown != 0 && !p.readsFaceDown(ps) {
		// #7916: priced as it was before the face-down 2/2 was declared.
		return false
	}
	if ps.revealsLandsToHand != 0 && !p.cfg.PriceRevealedLands {
		// #8056: priced as it was before Mulch declared its reveal.
		return false
	}
	return (p.cfg.PricePurposes && ps.hasAmounts()) || (p.cfg.PriceSweeps && len(ps.sweeps) > 0) ||
		(p.cfg.PriceTargetPurposes && ps.targetsPriced) || (p.cfg.PriceImpulse && ps.impulse > 0) ||
		(p.cfg.PriceTokenPayoffs && ps.tokensPer != "") ||
		(p.cfg.PriceXTokens && ps.xTokenBody != nil) ||
		(p.cfg.PriceTargetOpponentTokens && ps.oppCountTokenBody != nil) ||
		(p.cfg.PriceCycledPayoffs && ps.xSizedTokenBody != nil) ||
		(p.cfg.PriceEntersLandTokens && ps.landTokenBody != nil) ||
		(p.cfg.PriceEachPlayerReanimation && ps.eachReanimates > 0) ||
		(p.cfg.Weights.Turn != 0 && ps.turns != 0) ||
		(p.cfg.PriceKickedEach && ps.kickedReturns > 0) ||
		p.readsFaceDown(ps)
}

// purposeValue prices a declared purpose for the bot: the §6 amounts
// plus the §4 sweep. `x` is the announced X a sweep's amount may be,
// `self` the card being cast (left out of the ramp deficit, as
// rampPremium leaves it out), and clampSweep floors the sweep at zero
// for a card that is being SPENT rather than cast: a wipe that would
// hurt the bot today is still a card it might want tomorrow.
func (p *Policy) purposeValue(st *state, ps purposeSet, x int, self *protocol.CardView, clampSweep bool) float64 {
	var v float64
	// #8015 (x_tokens.go): the tokens it makes X of, at this X.
	ps = p.withXTokens(ps, x)
	// #8705 (cycled_payoff.go): and the one token it makes X/X.
	ps = p.withXSizedToken(ps, x)
	// #8079 (enters_land_tokens.go): and those it makes one of per land.
	ps = p.withLandTokens(st, ps)
	ps = st.withRummage(p.cfg, ps, self)
	if p.cfg.PricePurposes && ps.hasAmounts() {
		v += st.w.Hand * (p.cfg.TutorWeight*float64(ps.tutors) + p.cfg.SelfMillWeight*float64(ps.selfMill))
		// #8457 (tutor_cast.go): a hand tutor's find read from the
		// bot's own library.
		v += p.tutorFindPremium(st, ps, self)
		// #6665: a card searched out onto the battlefield skips its
		// cast, worth BattlefieldTutorWeight more hands than one to hand.
		if p.cfg.PriceBattlefieldTutors {
			v += st.w.Hand * p.cfg.BattlefieldTutorWeight * float64(ps.tutorsOntoBattlefield)
		}
		// #6593: the cards drawn, counted on this board, and those past
		// the hand-size room at a quarter (draw_value.go).
		drawn := st.drawnCards(ps, x, p.cfg.PricePileHalf) + p.countedDrawSelf(st, ps, self)
		v += p.drawsValue(st, drawn, self)
		// #8385 (draw_life.go): the life it loses for each of them.
		v -= p.drawLifeCost(st, ps, drawn)
		// #6714: a draw each player gets (symmetric_draw.go).
		v += p.symmetricDrawValue(st, ps, x, self)
		// #8056 (revealed_lands.go): the lands a reveal is expected to
		// put into the hand.
		v += p.revealedLandsValue(st, ps, self)
		v -= p.cfg.DiscardWeight * float64(ps.discards)
		// The discards may trigger the bot's own discard payoffs
		// (discard_payoff.go): Mary Read's loot with an Island in hand
		// makes a Treasure.
		v += st.resolutionDiscardPayoff(p.cfg, ps.discards, self)
		// #7011: a creature token with a declared body is priced by it
		// (token_body.go).
		v += p.tokensValue(st, ps)
		// ADR 0129 §7: energy the effect gives, at the flat weight a
		// move spending it is charged.
		v += st.w.Energy * float64(ps.energy)
		if ps.lands > 0 {
			v += st.w.ManaSource * float64(ps.lands)
			v += p.rampFor(st, self, ps.lands)
			// #3072: each land is also what the bot's landfall payoffs
			// pay for it (landfall.go): Tatyova's card and life.
			v += p.landfallValue(st, ps.lands)
			// #7124 (library_horizon.go): and what they take from the
			// library under its horizon.
			v -= p.landsHorizonCost(st, ps.lands, true, p.cfg.PriceLandfallPayoffs, self)
		}
		v += p.awakenValue(st, ps.awaken)
	}
	// #7823 (kicked_each.go): the creature cards the kicks return.
	v += st.kickedReturnValue(ps)
	// ADR 0188 Decision 10: an extra turn is a whole turn gained, a
	// skipped one a whole turn lost.
	v += st.w.Turn * float64(ps.turns)
	// #3165: the creature tokens it makes pay the bot's creature-enter
	// payoffs (token_payoff.go).
	v += p.tokenPayoffValue(st, ps)
	// #4978: the riders beside its main effect (riders.go).
	v += p.riderValue(st, ps.riders, self)
	// #7916: the face-down 2/2s it puts onto the battlefield
	// (face_down_body.go).
	v += p.faceDownValue(st, ps, self)
	if p.cfg.PriceImpulse && ps.impulse > 0 {
		v += st.impulseValue(p.cfg, ps.impulse)
	}
	// #7579: a creature card each player returns (each_reanimates.go).
	if p.cfg.PriceEachPlayerReanimation && ps.eachReanimates > 0 {
		r := st.eachReanimatesValue(ps.eachReanimates, ps.eachReanimatesMaxMV, self)
		if clampSweep {
			r = max(r, 0)
		}
		v += r
	}
	if p.cfg.PriceSweeps && len(ps.sweeps) > 0 {
		// #7777 (vote_sweep.go): a sweep the votes decide, by the votes.
		rest, byVote := p.splitVoteSweeps(ps.sweeps)
		var s float64
		if len(rest) > 0 {
			s = p.sweepValue(st, rest, x, ps.sweepSpares)
			// #7655 (sweep_opponent_damage.go): and what it deals each
			// opponent.
			s += p.sweepOpponentDamageValue(st, rest, x)
		}
		for _, sw := range byVote {
			s += p.voteSweepValue(st, sw, self)
		}
		if clampSweep && s < 0 {
			s = 0
		}
		v += s
	}
	return v
}

// spellTargets is the cast's targets less the land an awaken cast names
// (ADR 0135 §3): the awaken clause is the statement's last, so its pick
// is the last target.
func spellTargets(c *protocol.CardView, cp castParams) []targetRef {
	if c == nil || cp.AlternativeCost == "" || len(cp.Targets) == 0 {
		return cp.Targets
	}
	for i := range c.AlternativeCosts {
		ac := &c.AlternativeCosts[i]
		if ac.Key == cp.AlternativeCost && ac.Purpose != nil && ac.Purpose.AwakenLand > 0 {
			return cp.Targets[:len(cp.Targets)-1]
		}
	}
	return cp.Targets
}

// awakenValue is what an awaken cast's land is worth (ADR 0135 §3,
// owner decision 6): a hasty N/N creature, priced as the board prices
// one (CreatureValue, with no summoning-sickness discount, because the
// land has haste), times AwakenLandShare for putting a land in the way
// of creature removal. Zero for no awaken.
func (p *Policy) awakenValue(st *state, n int) float64 {
	if n <= 0 || p.cfg.AwakenLandShare == 0 {
		return 0
	}
	body := protocol.CardView{Power: n, Toughness: n, Abilities: []string{"haste"}}
	return p.cfg.AwakenLandShare * st.w.CreatureValue(&body)
}

// bounceShare is how much of a bounced permanent a sweep takes (ADR
// 0126 §4): half, because it comes back. A token does not come back
// (CR 111.7), so a bounce takes all of it.
const bounceShare = 0.5

// selfReturnCost is what returning permanent c to its owner's hand as a
// cost gives up (#2028): bounceShare of it, because the card comes back
// and can be cast again, and all of a token, which ceases to exist in the
// hand (CR 111.7). The sweep reading of a bounce, priced on the bot's own
// permanent.
func (st *state) selfReturnCost(c *protocol.CardView) float64 {
	if c == nil {
		return 0
	}
	if c.IsToken {
		return st.permanentValue(c)
	}
	return bounceShare * st.permanentValue(c)
}

// partialShare is how much of a matched permanent a `partial` sweep is
// presumed to take. Partial says the class is an upper bound — a
// nonwhite Doom Blade sweep, "without flying" — and the view does not
// say which permanents the condition spares, so the estimate splits
// the difference rather than pricing the bound as certain.
const partialShare = 0.5

// sweepValue is ADR 0126 §4's wipe price: ScoreEval with every
// permanent the sweeps would remove taken off its controller's board,
// less ScoreEval as it stands. The Hand a cast costs is charged by
// valueOfCast, as for every cast.
//
// ScoreEval already weighs the opposition by OpponentMean and
// OpponentMax, so a wipe that hits the table's leader is worth more,
// and one that takes the bot's own board while the opponents have
// little is negative. Several sweeps (two modes of Austere Command)
// remove the union of what each removes.
func (p *Policy) sweepValue(st *state, sweeps []protocol.SweepView, x int, spares map[string]bool) float64 {
	return st.sweepValueFor(p.cfg, sweeps, x, spares)
}

// sweepValueFor is sweepValue under cfg, for the prices that have a
// state and a Config but no Policy (a card's keep value in hand).
func (st *state) sweepValueFor(cfg Config, sweeps []protocol.SweepView, x int, spares map[string]bool) float64 {
	if len(sweeps) == 0 || st.evals[st.me] == nil {
		return 0
	}
	if !cfg.PriceAttackerSweeps {
		sweeps = legacyAttackerSweeps(sweeps)
	}
	if !cfg.PricePowerSweeps {
		sweeps = legacyPowerSweeps(sweeps)
	}
	if !cfg.PriceColoredSweeps {
		sweeps = dropColoredSweeps(sweeps)
	}
	if !cfg.SweepXFloor {
		sweeps = legacyXFloorSweeps(sweeps)
	}
	cards := st.view.Battlefield.Cards
	share := make(map[string]float64, len(cards))
	// judged37 (keep_one.go): what a keep-one-of-each sweep leaves.
	var kept map[string]bool
	if cfg.PriceKeepOneOfEach && anyKeepsOneOfEach(sweeps) {
		kept = st.keptOneOfEach()
	}
	// takes is the share of c that one sweep removes.
	takes := func(c *protocol.CardView, sw *protocol.SweepView) float64 {
		if spares[c.InstanceID] {
			return 0
		}
		var t float64
		if kept != nil && sw.KeepsOneOfEachType {
			t = st.keepOneShare(c, sw, kept)
		} else {
			t = st.sweepShare(c, sw, x)
		}
		if t > 0 {
			// #7123: an opponent's free save (sweep_saves.go).
			t *= st.freeSaveShare(cfg, c, sw)
		}
		return t
	}
	for i := range cards {
		c := &cards[i]
		// #8523 (emperor_range.go): CR 801.10 spares what is out of range.
		if cfg.EmperorSweepRange && st.outOfMyRange(c.Controller) {
			continue
		}
		var s float64
		for j := range sweeps {
			if t := takes(c, &sweeps[j]); t > s {
				s = t
			}
		}
		if s > 0 {
			share[c.InstanceID] = s
		}
	}
	if len(share) == 0 {
		return 0
	}
	loss := map[string]float64{}
	for i := range cards {
		c := &cards[i]
		s := share[c.InstanceID]
		// An Aura goes with the permanent it enchants (CR 704.5m): the
		// +2/+2 on a dead creature, or the Pacifism that was answering
		// it. An Equipment stays behind, unattached.
		if h := st.attach.hostOf(c); h != nil && !isEquipment(c) && share[h.InstanceID] > s {
			s = share[h.InstanceID]
		}
		if s > 0 {
			// #6924 (passing_control.go): Alexios is the next opponent's.
			// #8512 (sweep_commander.go): a commander at its recast.
			loss[st.sweepLoser(cfg, c)] += s * st.sweptValue(cfg, c)
		}
	}
	// #6793 (symmetric_damage.go): a Descent that kills the bot first is
	// a gain to sweep away, whoever controls it.
	var answers float64
	for i := range cards {
		c := &cards[i]
		if s := share[c.InstanceID]; s > 0 {
			if v := st.symmetricDamageThreat(cfg, c); v > 0 {
				loss[st.sweepLoser(cfg, c)] -= s * st.sweptValue(cfg, c)
				answers += s * v
			}
		}
	}
	// #6658 (engine_growth.go): what the board it takes would have grown.
	for id, g := range st.sweepGrowth(cfg, share) {
		loss[id] += g
	}
	// #7090 (sweep_aftermath.go): the deaths' own tokens and the edicts
	// they set off.
	if cfg.PriceSweepAftermath {
		for id, a := range st.sweepAftermath(sweeps, x, spares) {
			loss[id] += a
		}
	}
	// #8305 (sweep_opposing_tokens.go): the tokens other seats make from
	// their opponents' deaths.
	if cfg.PriceSweepOpposingDeathTokens {
		for id, a := range st.sweepOpposingTokensLoss(sweeps, x, spares) {
			loss[id] += a
		}
	}
	// #7682 (sweep_returns.go): and what the sweep itself gives back.
	for id, g := range st.sweepReturns(cfg, sweeps, takes) {
		loss[id] -= g.value
	}
	after := make(map[string]*SeatEval, len(st.evals))
	for id, e := range st.evals {
		if l := loss[id]; l != 0 && !e.Eliminated {
			// #10064 (sweep_emperor_board.go): an emperor's board once.
			l = sweptBoardOnce(cfg, e, l)
			cp := *e
			cp.Board -= l
			cp.Strength -= l
			e = &cp
		}
		after[id] = e
	}
	return st.w.ScoreEval(after, st.me) - st.w.ScoreEval(st.evals, st.me) + answers
}

// sweepShare is how much of permanent `c` one sweep removes: 1 for all
// of it, 0 for none, a fraction for a bounce or a partial sweep.
func (st *state) sweepShare(c *protocol.CardView, s *protocol.SweepView, x int) float64 {
	if s.OpponentsOnly && c.Controller == st.me {
		return 0
	}
	// #9182 (doomed_twice.go): the copy of a sweep takes what is left.
	if c = st.afterOriginal(c); c == nil {
		return 0
	}
	if e := st.evals[c.Controller]; e == nil || e.Eliminated {
		return 0
	}
	// #8025: below Martial Coup's "X is 5 or more" nothing is destroyed
	// (sweep_x_floor.go; the off path clears MinX before this).
	if sweepBelowXFloor(s, x) {
		return 0
	}
	if s.Matches == coloredXSweep {
		if !coloredUpToX(c, x) {
			return 0
		}
	} else if !sweepMatches(c, s.Matches) {
		return 0
	}
	// #6703: Olivia's Wrath spares the Vampires it counts.
	if s.SparesSubtype != "" && hasAnySubtypeWord(c, s.SparesSubtype) {
		return 0
	}
	spared, exact := st.onlyKeywordSpares(c, s)
	if spared {
		return 0
	}
	var share float64
	switch s.How {
	case "destroy":
		if hasKeyword(c, "indestructible") {
			return 0
		}
		share = 1
	case "exile", "sacrifice":
		share = 1
	case "bounce":
		share = bounceShare
		if c.IsToken {
			share = 1
		}
	case "damage", "minus":
		if !isCreature(c) {
			return 0
		}
		n := s.Amount
		if s.AmountIsX {
			n = x
		}
		if s.How == "damage" {
			n = st.sweepDamageTo(c, n) // #9175 (doubled_pick.go)
		}
		if c.Toughness > n {
			return 0
		}
		if s.How == "damage" && hasKeyword(c, "indestructible") {
			return 0
		}
		share = 1
	default:
		return 0
	}
	if s.Partial && !exact {
		share *= partialShare
	}
	return share
}

// sweepMatches reports whether a permanent is in a sweep's class
// (game.SweepMatches). An unknown class matches nothing, so a value a
// later catalog adds is priced as no sweep rather than as every
// permanent.
func sweepMatches(c *protocol.CardView, m string) bool {
	switch m {
	case "creatures":
		return isCreature(c)
	case "nonland_permanents":
		return !isLand(c)
	case "artifacts":
		return isType(c, "artifact")
	case "enchantments":
		return isType(c, "enchantment")
	case "artifacts_and_enchantments":
		return isType(c, "artifact") || isType(c, "enchantment")
	case "all_permanents":
		return true
	case "creatures_mana_value_3_or_less":
		return isCreature(c) && manaValue(c.ManaCost, 0) <= 3
	case "creatures_mana_value_4_or_greater":
		return isCreature(c) && manaValue(c.ManaCost, 0) >= 4
	case "creatures_power_4_or_greater":
		return isCreature(c) && c.Power >= 4
	case "attacking_creatures":
		return isCreature(c) && c.AttackingTarget != ""
	}
	return false
}

// discardCost is ADR 0126 §7's price for one card discarded to pay a
// spell's additional cost: what that card is worth to the bot
// (cardValue, the price the discard-choice branch already uses), not a
// flat card in hand. A late land costs little and an early one a lot.
//
// On top of it, the last land in hand while the bot is still short of
// LandsWanted costs LastLandDiscard more: it is next turn's land drop,
// and a hand with no land in it may miss one. That is what stops an
// Unexpected Windfall pitching the only land of an early hand.
func (p *Policy) discardCost(st *state, id string, castID string, discards []string) float64 {
	c := st.mine[id]
	if c == nil {
		return st.w.Hand
	}
	// #2457: a card that can turn itself into a card (cycling) is a
	// cheaper discard (self_replacing.go). #7814: priced against every
	// source the bot has, tapped or not (discard_cost_sources.go).
	mana := p.discardMana(st)
	saved := st.myMana
	st.myMana = mana
	v := st.selfReplacingDiscard(p.cfg, c, st.cardValue(p.cfg, c))
	st.myMana = saved
	if p.cfg.DiscardKeepsHeldPick {
		// discard_held.go: a removal card held for a pick costs that pick.
		v = max(v, st.heldPickValue(id))
	}
	// #8232 (discard_dead_sacrifice.go): a card its own sacrifice keeps
	// from being cast is worth less to keep.
	v *= p.deadSacrificeShare(st, c)
	if isLand(c) && p.cfg.LastLandDiscard != 0 && mana < p.cfg.LandsWanted && st.seat != nil {
		kept := 0
		for i := range st.seat.Hand.Cards {
			h := &st.seat.Hand.Cards[i]
			if h.InstanceID == castID || !isLand(h) || contains(discards, h.InstanceID) {
				continue
			}
			kept++
		}
		if kept == 0 {
			v += p.cfg.LastLandDiscard
		}
	}
	return v
}

// discardsCost prices the cards an activated ability's discard cost
// names (#2016): discardCost per card, then each card's discard payoff
// back. With DiscardCostByCard off it is the flat Weights.Hand the cast
// branch charges.
func (p *Policy) discardsCost(st *state, sourceID string, ids []string) float64 {
	var v float64
	for _, id := range ids {
		if p.cfg.DiscardCostByCard {
			v += p.discardCost(st, id, sourceID, ids)
		} else {
			v += st.w.Hand
		}
		v -= st.discardPayoff(p.cfg, st.mine[id])
	}
	// #8544 (discard_cost_gains.go): and what the discards do in the
	// graveyard.
	return v - p.discardCostGains(st, ids)
}

// keywordCounters are the keyword counters (CR 122.1b) whose second
// copy buys nothing. Exalted is NOT one of them (#2538): each exalted
// counter is one more instance of exalted (the Emissary of Soulfire
// ruling of 2024-06-07), so a second one is a second +1/+1.
var keywordCounters = []string{"indestructible", "hexproof", "flying", "first strike", "deathtouch", "lifelink", "menace", "reach", "trample", "vigilance", "double strike"}

// redundantKeywordCounter reports whether the row at index puts a
// keyword counter on its own source that the source already has the
// keyword for. Read off the row's label ("Put an indestructible counter
// on Solphim") and the source's wire abilities: the wire declares no
// structured purpose for it, and CR 122.1b grants the keyword once.
func redundantKeywordCounter(src *protocol.CardView, index int) bool {
	row := rowAt(src, index)
	if row == nil {
		return false
	}
	label := strings.ToLower(row.Label)
	for _, kw := range keywordCounters {
		if (strings.Contains(label, "put a "+kw+" counter on") || strings.Contains(label, "put an "+kw+" counter on")) && hasKeyword(src, kw) {
			return true
		}
	}
	return false
}

func contains(ids []string, id string) bool {
	for _, s := range ids {
		if s == id {
			return true
		}
	}
	return false
}

// legacyAttackerSweeps reads an "attacking creatures" sweep the way the
// catalog declared Aetherize before #3615: every opposing creature,
// partially. Only the arena's `heuristic-noattackersweeps` reads it, to
// measure Config.PriceAttackerSweeps against what it replaced.
func legacyAttackerSweeps(sweeps []protocol.SweepView) []protocol.SweepView {
	var out []protocol.SweepView
	for i, s := range sweeps {
		if s.Matches != "attacking_creatures" {
			continue
		}
		if out == nil {
			out = append([]protocol.SweepView(nil), sweeps...)
		}
		out[i].Matches = "creatures"
		out[i].OpponentsOnly = true
		out[i].Partial = true
	}
	if out == nil {
		return sweeps
	}
	return out
}

// legacyPowerSweeps reads a "power 4 or greater" sweep the way the
// catalog declared Elspeth, Sun's Champion's −3 and Retribution of the
// Meek before #6788: every creature, partially. Only the arena's
// `heuristic-nopowersweeps` reads it, to measure Config.PricePowerSweeps
// against what it replaced.
func legacyPowerSweeps(sweeps []protocol.SweepView) []protocol.SweepView {
	var out []protocol.SweepView
	for i, s := range sweeps {
		if s.Matches != "creatures_power_4_or_greater" {
			continue
		}
		if out == nil {
			out = append([]protocol.SweepView(nil), sweeps...)
		}
		out[i].Matches = "creatures"
		out[i].Partial = true
	}
	if out == nil {
		return sweeps
	}
	return out
}
