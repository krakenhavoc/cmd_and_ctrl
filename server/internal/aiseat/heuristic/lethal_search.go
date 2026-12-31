package heuristic

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_search.go — #6610: a kill this turn that takes two or more
// cards, or a card and the attack.
//
// #6594 priced one finisher by the kill it makes. Judged positions
// showed the bot still missing kills no single card makes, and casting
// a value spell instead: Exsanguinate for 8 with Y'shtola's cast
// trigger, then 12 unblocked power into a seat at 22; Kessig
// Flamebreather and Firebrand Archer, then Lightning Strike doubled by
// Veyran for 7 into a seat at 6; Akroma's Will making three angels
// lethal through the one blocker.
//
// With Config.SearchLethal, in the bot's own main phase with an empty
// stack, lethalLine asks whether some set of the casts on offer kills
// an opponent this turn:
//
//   - The pieces are casts paid with mana alone (planEligible) that do
//     something toward a kill: damage or life loss to an opponent (a
//     target entry), damage to each opponent or an X drain, a team pump
//     (Akroma's Will, Overrun), a pump on one of the bot's creatures, a
//     creature with haste, a creature whose "whenever you cast" row pays
//     (CastPayoff), and any spell the bot's cast payoffs pay on.
//   - Their cast triggers are counted in the order they would be cast:
//     payoff creatures first, then the other creatures, then the rest,
//     team pumps last. A cast payoff pays once per spell of its kind,
//     and once more per InstantSorceryExtraTriggers (Veyran) for an
//     instant or sorcery. A creature cast pays the bot's
//     creature-enter payoffs (Purphoros).
//   - Before combat the whole team swings at the seat (as teamLethal
//     does), pumped by the set, and the defender blocks as well as it
//     can; lethalCombat counts double strike twice and lets no blocker
//     stop an attacker with protection from one of its colours.
//   - The mana is the turn plan's model (plan.go): the set is a kill
//     only if the bot's untapped sources pay for all of it. A line that
//     needs a mana creature's mana counts it tapped, not attacking.
//   - No piece aims at the bot's own permanent except to pump it, and
//     none is priced below nothing by the scorer unless it is the
//     damage itself. A sweep of the bot's own creatures leaves its line
//     no attack, and infect counts no life (lethalCombat).
//
// A set that kills is a line; among lines the one that kills the most
// seats wins, then the one with the most damage to spare (Akroma's Will
// with both modes over Boros Charm's 4 to the face), then the fewest
// cards, and an instant the kill does not need is then left out
// (lethal_spare.go, #7631). The bot casts the line's first piece, and
// the next window searches again. A seat the attack alone already kills is left to the
// attack (lethalPush).
//
// The search is bounded so its cost stays flat per move: nothing runs
// unless every piece together, mana aside, could kill some seat; at
// most lethalMaxCards cards, lethalMaxOptions moves each, and sets of
// at most lethalMaxSet cards are tried, pruned by the mana count.

// lethalMaxCards, lethalMaxOptions, lethalMaxSet and lethalMaxNodes bound
// the search.
const (
	lethalMaxCards   = 8
	lethalMaxOptions = 4
	lethalMaxSet     = 4
	lethalMaxNodes   = 4000
)

// killPiece is one cast move in the search.
type killPiece struct {
	index int
	move  legal.Move
	card  *protocol.CardView
	cost  manaCost
	// face is the damage or life loss it deals each opponent it
	// targets, by seat ID; eachOpp what it deals every opponent.
	face    map[string]int
	eachOpp int
	// pump is a team pump, perCreature when its amounts are per
	// creature (Craterhoof); targetPump a pump on one of the bot's
	// creatures, by instance ID.
	pump        *protocol.PumpView
	perCreature bool
	targetPump  map[string]*protocol.PumpView
	creature    bool
	instSorc    bool
	mv          int
	// payoffs are the cast payoffs of a creature it puts onto the
	// battlefield, which pay for the spells cast after it.
	payoffs []protocol.CastPayoffView
	// body is a creature with haste that joins the attack.
	body *protocol.CardView
	// rank orders the casts in a line (lethalRank).
	rank int
	// wipesOwn is a sweep that removes the bot's creatures too: a line
	// with it attacks with nothing.
	wipesOwn bool
	// spares is the bot's creature that sweep spares and that can still
	// attack after it (sweep_opponent_damage.go, #7655).
	spares string
	// value is the move's own price (valueOf), read only once the search
	// runs.
	value float64
	// drain is the permanent it puts onto the battlefield, as the death
	// count sees it, and tokens the creature tokens it makes: fodder,
	// payoffs, doublers and outlets for a drain line (death_drain.go).
	drain  *drainBody
	tokens int
	// amp is the damage amplifier the cast puts onto the battlefield,
	// and dmgEach and dmgFace the part of eachOpp and face that is
	// damage (not life loss), which an amplifier makes bigger, from a
	// source of colours cols (damage_bonus.go, #6638).
	// selfDamage is the damage it deals the bot's own face (Arc Trail's
	// second pick at its caster, #6848).
	selfDamage int
	amp        *protocol.DamageBonusView
	dmgEach    []int
	dmgFace    map[string]int
	cols       []string
	// noBlocks is a spell after which no opponent's creature can block
	// this turn (Taunt from the Rampart, #6610): the line's attack meets
	// no blockers.
	noBlocks bool
	// removes are the opposing creatures the cast removes before
	// combat (Config.KillRemovesBlockers, #6699): the line's attack
	// meets the defender's blockers without them.
	removes []string
	// lifeGiven is the life that removal hands each removed creature's
	// controller (Swords to Plowshares' life equal to its power,
	// Config.KillCountsRemovalLife, #7059/#7062): the line must deal it
	// on top of that seat's life.
	lifeGiven map[string]int
	// sick is a creature cast without haste, at its entry size, which
	// joins the attack only when a haste of the line picks it; hastes the
	// creatures a haste Equipment cast from hand (and equipped) gives
	// haste to, and hasteHost the one creature an equip on offer names
	// (Config.KillEquipsHaste, lethal_equip_haste.go, #7736).
	sick      *protocol.CardView
	hastes    int
	hasteHost string
	// hasteLeaves is the creature an equip on offer moves the haste
	// Equipment off, when it is sick without it
	// (Config.KillEquipMoveUnhastes, lethal_equip_leaves.go, #10434).
	hasteLeaves string
	// siblings are every option of the same card, before killPieces keeps
	// lethalMaxOptions of them (Config.KillPicksBestTarget,
	// lethal_free_pick.go).
	siblings []*killPiece
}

// lethalPlan is the line lethalLine chose.
type lethalPlan struct {
	pieces []*killPiece
	target string
	kills  int
	margin int
	// cards: the line's cards kill a seat without the attack
	// (Config.SpellKillFirst, #6610).
	cards bool
}

// lethalBoard is what the bot's battlefield adds to every set: its cast
// payoffs, the extra triggers for an instant or sorcery, and the damage
// each creature entering deals each opponent.
type lethalBoard struct {
	payoffs []protocol.CastPayoffView
	// payoffCols are the colours of each payoff's source, and enterHits
	// each creature-enter payoff's damage with its source's colours,
	// for the bot's amplifiers; amps those amplifiers (damage_bonus.go).
	payoffCols [][]string
	// payoffBodies marks each payoff whose source is a creature, which a
	// sweep of the bot's own creatures takes with it (Config.KillWipeLast).
	payoffBodies []bool
	enterHits    []colouredHit
	amps         []*protocol.DamageBonusView
	extra        int
	onEnter      int
	opps         []*SeatEval
	precomb      bool
	baseHits     map[string]int
	// baseTracks is the seats the attack alone kills by poison or
	// commander damage (Config.KillLineTracks, kill_line_tracks.go).
	baseTracks map[string]bool
	// drains is set when a drain line is worth counting
	// (Config.DeathDrains, a drain row and an outlet in reach);
	// drainBodies is the bot's battlefield in the death count, outlet
	// whether a free sacrifice outlet is on it (death_drain.go).
	drains      bool
	drainBodies []drainBody
	outlet      bool
	// sacGains is the life each opponent gains for each permanent the
	// bot sacrifices, and spareOutlets lets a creature outlet die to
	// another outlet in the count (Config.DrainCountsSacrificeGain,
	// sacrifice_gain.go).
	sacGains     map[string]int
	spareOutlets bool
	// pings is the damage the bot's ping rows deal one seat this turn,
	// and pingers the creatures whose counters pay for it, which then
	// do not attack (pinger.go).
	pings   int
	pingers map[string]bool
	// equipHaste is set when a haste Equipment of the bot's could give a
	// creature cast without haste the attack (Config.KillEquipsHaste).
	equipHaste bool
	// spare is the mana the line leaves for an attack tax
	// (Config.KillPaysAttackTax, kill_tax.go): all of it for the attack
	// alone, set per line by searchKill.
	spare int
}

// lethalLine is the decision a kill line makes in this window, and
// whether there is one.
func (p *Policy) lethalLine(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.SearchLethal || st.view == nil || !st.myTurn || !st.sorcerySpeed {
		return aiseat.Decision{}, false
	}
	if st.step != "precombat_main" && st.step != "postcombat_main" {
		return aiseat.Decision{}, false
	}
	b := p.lethalBoardOf(st)
	if len(b.opps) == 0 {
		return aiseat.Decision{}, false
	}
	if d, ok := p.drainSacrifice(st, moves, b); ok {
		return d, true
	}
	if d, ok := p.outletDeathDrain(st, moves, b); ok {
		return d, true
	}
	pieces := p.killPieces(st, moves, b)
	if len(pieces) == 0 {
		return aiseat.Decision{}, false
	}
	plan, ok := p.searchKill(st, b, pieces)
	if !ok {
		return aiseat.Decision{}, false
	}
	// #10083 (kill_yields_wipe.go): a kill that leaves the game going
	// gives way to the bigger wipe it can't pay for too.
	if p.killYieldsToWipe(st, moves, plan) {
		return aiseat.Decision{}, false
	}
	first := plan.pieces[0]
	names := make([]string, len(plan.pieces))
	for i, k := range plan.pieces {
		names[i] = k.card.Name
	}
	target := plan.target
	if e := st.evals[target]; e != nil && st.view != nil {
		for _, s := range st.view.Seats {
			if s.ID == target {
				target = s.Name
			}
		}
	}
	return aiseat.Decision{
		Index:  first.index,
		Reason: fmt.Sprintf("lethal line: %s kills %s (%d to spare)", strings.Join(names, ", then "), target, plan.margin),
	}, true
}

// lethalBoardOf reads the bot's battlefield for the search.
func (p *Policy) lethalBoardOf(st *state) lethalBoard {
	b := lethalBoard{precomb: st.step == "precombat_main"}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		if c.Purpose != nil {
			b.extra += c.Purpose.InstantSorceryExtraTriggers
		}
		for _, r := range c.AbilityRows {
			if r.Kind != "triggered" || r.Purpose == nil {
				continue
			}
			if cp := r.Purpose.CastPayoff; cp != nil {
				b.payoffs = append(b.payoffs, *cp)
				b.payoffCols = append(b.payoffCols, c.Colors)
				b.payoffBodies = append(b.payoffBodies, isCreature(c))
			}
			if ce := untypedEnterPayoff(r.Purpose); ce != nil {
				b.onEnter += ce.DamageEachOpponent
				b.enterHits = append(b.enterHits, colouredHit{ce.DamageEachOpponent, c.Colors})
			}
		}
	}
	// star_kingmaker.go: no line at a Star player the bot spares.
	kings := p.starSpared(st)
	for _, o := range st.opps {
		if o.Eliminated || o.Life <= 0 || o.CantLoseLife || kings[o.ID] {
			continue
		}
		b.opps = append(b.opps, o)
	}
	b.amps = st.ampsOf(st.me)
	if p.cfg.DeathDrains {
		b.drainBodies, b.outlet = st.drainBoard()
		if p.cfg.DrainCountsReturns {
			// #7737: Reveillark's returns (drain_returns.go).
			b.drainBodies = st.withReturns(b.drainBodies)
		}
		if !p.cfg.PingKills {
			for i := range b.drainBodies {
				b.drainBodies[i].ping = 0
			}
		}
		if !p.cfg.DrainOthersOnly {
			for i := range b.drainBodies {
				b.drainBodies[i].seesOwnDeath()
			}
		}
		if p.cfg.SacrificeKills {
			for i := range b.drainBodies {
				d := &b.drainBodies[i]
				c := st.bf[d.id]
				d.cascade(c)
				if c != nil && d.creature && st.deathStopped(c) {
					d.creature, d.stopped = false, true
				}
			}
		}
		if p.cfg.DrainCountsSacrificeGain {
			b.drainBodies = spareOutlets(b.drainBodies)
			b.sacGains = st.sacrificeGains()
			b.spareOutlets = true
		}
		b.drains = st.drainsInReach(b.drainBodies, b.outlet)
	}
	b.pings, b.pingers = pingTotal(p.pingSources(st))
	b.equipHaste = p.cfg.KillEquipsHaste && b.precomb && st.handHasteEquipment()
	if p.cfg.KillPaysAttackTax {
		mm := p.manaModel(st)
		mm.noCreatures = true
		b.spare = len(st.manaAvailable(mm))
	}
	if b.precomb {
		b.baseHits = map[string]int{}
		for _, o := range b.opps {
			b.baseHits[o.ID] = p.teamDamage(st, o, nil, nil, nil, nil, nil, false, nil, b.spare)
		}
		b.baseTracks = p.baseTracks(st, b)
	}
	return b
}

// killPieces is the casts on offer that can add to a kill, at most
// lethalMaxOptions per card and lethalMaxCards cards.
func (p *Policy) killPieces(st *state, moves []legal.Move, b lethalBoard) [][]*killPiece {
	byCard := map[string][]*killPiece{}
	var order []string
	for i := range moves {
		m := moves[i]
		if !planEligible(m) {
			continue
		}
		cp := decode[castParams](m.Params)
		card := st.castCard(cp)
		if card == nil || isType(card, "land") {
			continue
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok {
			continue
		}
		k := p.killPieceOf(st, i, m, card, cp, cost, b)
		if k == nil {
			continue
		}
		if byCard[cp.InstanceID] == nil {
			order = append(order, cp.InstanceID)
		}
		byCard[cp.InstanceID] = append(byCard[cp.InstanceID], k)
	}
	if b.equipHaste {
		// #7736: an equip of a haste Equipment onto a sick creature.
		eq := p.equipHastePieces(st, moves)
		ids := make([]string, 0, len(eq))
		for id := range eq {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		for _, id := range ids {
			order = append(order, id)
			byCard[id] = eq[id]
		}
	}
	out := make([][]*killPiece, 0, len(order))
	for _, id := range order {
		opts := byCard[id]
		if p.cfg.OwnSeatLast {
			opts = spareOwnFace(opts, b)
		}
		sort.SliceStable(opts, func(i, j int) bool { return pieceReach(opts[i], b) > pieceReach(opts[j], b) })
		if p.cfg.KillPicksBestTarget && len(opts) > 1 {
			all := slices.Clone(opts)
			for _, k := range all {
				k.siblings = all
			}
		}
		if len(opts) > lethalMaxOptions {
			opts = opts[:lethalMaxOptions]
		}
		out = append(out, opts)
	}
	sort.SliceStable(out, func(i, j int) bool { return pieceReach(out[i][0], b) > pieceReach(out[j][0], b) })
	if len(out) > lethalMaxCards {
		out = out[:lethalMaxCards]
	}
	return out
}

// spareOwnFace drops each option of one card that damages the bot's own
// face when another option of the card reaches as far without it
// (Config.OwnSeatLast, #6848): M4 30422's kill line sent Arc Trail's 2 at
// its caster while "heuristic2 and heuristic3" was on offer.
func spareOwnFace(opts []*killPiece, b lethalBoard) []*killPiece {
	best := -1 << 30
	for _, k := range opts {
		if k.selfDamage == 0 {
			best = max(best, pieceReach(k, b))
		}
	}
	out := opts[:0]
	for _, k := range opts {
		if k.selfDamage > 0 && best >= pieceReach(k, b) {
			continue
		}
		out = append(out, k)
	}
	return out
}

// pieceReach is a rough size of what a piece adds, for keeping the most
// promising ones.
func pieceReach(k *killPiece, b lethalBoard) int {
	n := k.eachOpp * 2
	for _, d := range k.face {
		n += d
	}
	if k.pump != nil {
		n += 4 + k.pump.Power
	}
	n += 2 * len(k.targetPump)
	if k.body != nil {
		n += k.body.Power
	}
	if d := k.drain; d != nil {
		n += 1 + d.extra*2
		for _, r := range d.rows {
			n += 2 * (r.each + r.target)
		}
		if d.outlet {
			n += 3
		}
	}
	n += k.tokens
	if k.sick != nil {
		n += k.sick.Power / 2
	}
	n += 3 * k.hastes
	if a := k.amp; a != nil {
		n += 2 + a.Plus + 2*a.Times
	}
	if k.noBlocks {
		n += 6
	}
	n += 2 * len(k.removes)
	for _, pay := range k.payoffs {
		n += pay.DamageEachOpponent + pay.LoseLifeEachOpponent
	}
	for _, pay := range b.payoffs {
		if castPays(pay, k) {
			n += pay.DamageEachOpponent + pay.LoseLifeEachOpponent
		}
	}
	return n
}

// killPieceOf reads one cast move, nil when it adds nothing to a kill.
func (p *Policy) killPieceOf(st *state, index int, m legal.Move, card *protocol.CardView, cp castParams, cost manaCost, b lethalBoard) *killPiece {
	// #9047: a spell a Chalice counters adds nothing. #9045: and one whose
	// target's trigger takes the bot's last life never resolves. #9415: and
	// a creature that kills the bot as it enters attacks nobody.
	if p.castCounteredByMV(st, card, cp) || p.targetPunishLethal(st, m) || p.entryPunishLethal(st, m) {
		return nil
	}
	k := &killPiece{
		index:    index,
		move:     m,
		card:     card,
		cost:     cost,
		creature: isCreature(card),
		instSorc: isType(card, "instant") || isType(card, "sorcery"),
		mv:       manaValue(card.ManaCost, cp.XValue),
	}
	k.cols = card.Colors
	for _, pv := range castPurposeViews(card, cp) {
		k.eachOpp += pv.DamageEachOpponent
		if pv.DamageEachOpponent > 0 {
			k.dmgEach = append(k.dmgEach, pv.DamageEachOpponent)
		}
		if pv.LoseLifeEachOpponentX {
			k.eachOpp += max(cp.XValue, 0)
		}
		if sw := pv.Sweep; sw != nil && !sw.OpponentsOnly {
			k.wipesOwn = true
		}
		p.sweepHitsOpponents(st, k, pv, cp) // #7655 (sweep_opponent_damage.go)
		if pv.OpponentsCantBlock && p.cfg.CantBlockSpells {
			k.noBlocks = true
		}
		// #7155: a pump that reaches only some creatures by subtype is
		// left out, not given to every attacker (mode_team_pump.go).
		if tp := pv.TeamPump; tp != nil && !limitedTeamPump(pv) {
			k.pump = mergePump(k.pump, tp)
			k.perCreature = k.perCreature || pv.TeamPumpPerCreature
		}
		k.tokens += pv.CreatureTokens
	}
	// #6724: Gray Merchant's drain counts the bot's devotion with it.
	k.eachOpp += p.devotionDrain(st, card)
	// #8385: Malakir Bloodwitch's counts the bot's Vampires with it.
	k.eachOpp += p.subtypeDrain(st, card)
	for _, t := range cp.Targets {
		if k.spares != "" && t.ID == k.spares {
			// #7655: the bot's creature that deals the sweep's damage.
			continue
		}
		e := entryAtEvenSplit(entryAtX(entryAtKicker(castEntryFor(card, cp, t), cp, p.cfg.PriceKickedDamage), cp.XValue, false), picksFor(cp.Targets, t), p.cfg.PriceEvenSplitDamage)
		if e == nil && t.Kind != "player" {
			if c := st.bf[t.ID]; c != nil && c.Controller == st.me {
				return nil
			}
		}
		if e == nil {
			continue
		}
		if t.Kind == "player" {
			if t.ID == st.me {
				k.selfDamage += e.Damage + e.LifeLoss
			}
			drawn := p.forcedDrawLoss(st, t.ID, e.Draws) // #6610 (forced_draw_kill.go)
			if o := st.evals[t.ID]; o != nil && t.ID != st.me && e.Damage+e.LifeLoss+drawn > 0 {
				if k.face == nil {
					k.face = map[string]int{}
				}
				k.face[t.ID] += e.Damage + e.LifeLoss + drawn
				if e.Damage > 0 {
					if k.dmgFace == nil {
						k.dmgFace = map[string]int{}
					}
					k.dmgFace[t.ID] += e.Damage
				}
			}
			continue
		}
		if c := st.bf[t.ID]; c != nil && c.Controller == st.me && (e == nil || e.Pump == nil) {
			// A pick of the bot's own permanent that is no pump (Mystic
			// Confluence bouncing its own Titan) is no piece of a kill.
			return nil
		}
		if c := st.bf[t.ID]; c != nil && c.Controller == st.me && isCreature(c) && e.Pump != nil {
			if k.targetPump == nil {
				k.targetPump = map[string]*protocol.PumpView{}
			}
			k.targetPump[t.ID] = mergePump(k.targetPump[t.ID], e.Pump)
		}
	}
	if p.cfg.KillRemovesBlockers && b.precomb {
		k.removes, k.lifeGiven = p.blockersRemoved(st, card, cp)
		if !p.cfg.KillCountsRemovalLife {
			k.lifeGiven = nil
		}
	}
	// #6724: an anthem or a team keyword the cast leaves on the
	// battlefield (standing_grants.go).
	if b.precomb {
		p.addStandingGrants(st, k, card, cp)
	}
	if p.cfg.DamageAmplifiers && card.Purpose != nil && card.Purpose.DamageBonus != nil && !card.Unimplemented &&
		st.lifeAmpLive(card.Purpose.DamageBonus, st.me) {
		k.amp = card.Purpose.DamageBonus
	}
	if k.creature {
		for _, r := range card.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.CastPayoff != nil {
				k.payoffs = append(k.payoffs, *r.Purpose.CastPayoff)
			}
		}
		if b.precomb && hasKeyword(card, "haste") {
			c := *card
			c.Controller = st.me
			c.Tapped, c.SummoningSick, c.AttackingTarget = false, false, ""
			if p.cfg.KillEquipsHaste {
				// #7736: at its entry size.
				c = *st.enteringBody(card, true)
				c.SummoningSick = false
			}
			k.body = &c
		} else if b.equipHaste && !hasKeyword(card, "defender") {
			k.sick = st.enteringBody(card, true)
			if k.sick.InstanceID == "" {
				k.sick.InstanceID = "cast:" + cp.InstanceID
			}
		}
	}
	if b.equipHaste {
		if c, ok := equipHasteCost(card, k.cost); ok {
			k.cost, k.hastes = c, 1
		}
	}
	switch {
	case k.amp != nil:
		// #6638: an amplifier goes first, so the damage after it counts.
		k.rank = -1
	case k.wipesOwn && p.cfg.KillWipeLast:
		// #6610 (closeout1, seed 124402): a sweep of the bot's own
		// creatures goes last, so the creatures' cast payoffs pay for
		// every spell before it and for its own cast.
		k.rank = 4
	case k.creature && len(k.payoffs) > 0:
		k.rank = 0
	case k.creature:
		k.rank = 1
	case k.pump != nil || len(k.targetPump) > 0:
		k.rank = 3
	default:
		k.rank = 2
	}
	if b.drains && (k.creature || isPermanentSpell(card)) {
		d := st.bodyOf(card)
		if !p.cfg.PingKills {
			d.ping = 0
		}
		if !p.cfg.DrainOthersOnly {
			d.seesOwnDeath()
		}
		if d.creature || len(d.rows) > 0 || d.extra > 0 || d.outlet {
			k.drain = &d
		}
	}
	if len(k.face) > 0 || k.eachOpp > 0 || len(k.payoffs) > 0 || k.body != nil || k.amp != nil {
		return k
	}
	if k.sick != nil || k.hastes > 0 {
		return k
	}
	if k.drain != nil || (b.drains && k.tokens > 0) {
		return k
	}
	if b.precomb && (k.pump != nil || len(k.targetPump) > 0 || k.noBlocks || len(k.removes) > 0) {
		return k
	}
	if b.onEnter > 0 && (k.creature || p.cfg.KillCountsEnterTokens && k.tokens > 0) {
		return k
	}
	// Fodder for a cast payoff: one on the battlefield, or one in hand
	// that may be cast first. A spell any payoff could pay on is kept;
	// the set's own count decides whether it does.
	if len(b.payoffs) > 0 || p.handHasCastPayoff(st) {
		return k
	}
	return nil
}

// blockersRemoved is the opposing creatures a cast removes before
// combat (Config.KillRemovesBlockers, #6699): each pick removalPick
// reads as removal, an opposing untapped creature that the removal
// really takes. Damage must reach its toughness left; an indestructible
// creature is never counted, whatever the removal (an exile it would
// survive is not told apart from a destroy, so the search stays on the
// safe side), and neither is a removal that hands its controller a
// creature (Pongify; with Config.KillCountsFaceDown, Reality Shift's
// face-down 2/2) or a creature whose trigger makes tokens
// (leavesABlocker). given is the life the removal hands each removed
// creature's controller (Returns.LifeEqualToPower: Swords to
// Plowshares, #7059).
func (p *Policy) blockersRemoved(st *state, card *protocol.CardView, cp castParams) (out []string, given map[string]int) {
	for _, t := range cp.Targets {
		if t.Kind != "card" {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || c.Controller == st.me || !isCreature(c) || c.Tapped || hasKeyword(c, "indestructible") {
			continue
		}
		if !removalPick(card, cp, t) || leavesABlocker(c) {
			continue
		}
		e := castEntryFor(card, cp, t)
		if e != nil && e.Returns != nil && e.Returns.CreatureTokens > 0 {
			// Pongify's 3/3 Ape blocks in its place.
			continue
		}
		if p.cfg.KillCountsFaceDown && e != nil && e.Returns != nil && e.Returns.FaceDown > 0 {
			// Reality Shift's manifest is a 2/2 that blocks in its place
			// (#6724).
			continue
		}
		if e != nil && !e.Exiles && (e.Damage > 0 || e.DamageIsX) {
			dmg := e.Damage
			if e.DamageIsX {
				dmg = max(cp.XValue, 0)
			}
			if dmg < c.Toughness-c.DamageMarked {
				continue
			}
		}
		out = append(out, t.ID)
		if e != nil && e.Returns != nil && e.Returns.LifeEqualToPower && c.Power > 0 {
			if given == nil {
				given = map[string]int{}
			}
			given[c.Controller] += c.Power
		}
	}
	return out, given
}

// leavesABlocker reports whether a creature declares a trigger that
// makes creature tokens (Wurmcoil Engine's death, a Hangarback's
// Thopters): removing it may leave new blockers, so the search does not
// count it as a blocker gone. Its own attack (#8698) leaves none.
func leavesABlocker(c *protocol.CardView) bool {
	if c.Purpose != nil && c.Purpose.CreatureTokens > 0 && c.Purpose.Fires != "" {
		return true
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.CreatureTokens > 0 && r.Purpose.Fires != "self_attacks" {
			return true
		}
	}
	return false
}

// handHasCastPayoff reports whether a creature card in the bot's hand
// declares a cast payoff.
func (p *Policy) handHasCastPayoff(st *state) bool {
	if st.seat == nil || st.seat.Hand.Cards == nil {
		return false
	}
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if !isCreature(c) {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.CastPayoff != nil {
				return true
			}
		}
	}
	return false
}

// castPurposeViews is the declared purposes a cast does: the chosen
// modes' for a modal cast that declares them, else the card's, and what
// a paid kicker adds.
func castPurposeViews(c *protocol.CardView, cp castParams) []*protocol.PurposeView {
	var out []*protocol.PurposeView
	if c.Modes != nil && len(cp.Modes) > 0 {
		for _, m := range cp.Modes {
			if m >= 0 && m < len(c.Modes.Options) && c.Modes.Options[m].Purpose != nil {
				out = append(out, c.Modes.Options[m].Purpose)
			}
		}
	} else if c.Purpose != nil {
		out = append(out, c.Purpose)
	}
	if c.Purpose != nil && c.Purpose.Kicked != nil && len(cp.OptionalCosts) > 0 {
		out = append(out, c.Purpose.Kicked)
	}
	return out
}

// mergePump is a and b given together.
func mergePump(a, b *protocol.PumpView) *protocol.PumpView {
	out := protocol.PumpView{}
	if a != nil {
		out = *a
		out.Keywords = slices.Clone(a.Keywords)
	}
	out.Power += b.Power
	out.Toughness += b.Toughness
	out.CantBeBlocked = out.CantBeBlocked || b.CantBeBlocked
	for _, kw := range b.Keywords {
		if !slices.Contains(out.Keywords, kw) {
			out.Keywords = append(out.Keywords, kw)
		}
	}
	return &out
}

// castPays reports whether payoff pay pays on the cast of k.
func castPays(pay protocol.CastPayoffView, k *killPiece) bool {
	if k.mv < pay.MinManaValue {
		return false
	}
	switch pay.Spells {
	case "noncreature":
		return !k.creature
	case "instant_or_sorcery":
		return k.instSorc
	}
	return true
}

// searchKill tries the sets of pieces, one move per card, for the best
// line (see the file comment). Every piece but a sweep of the bot's own
// creatures only adds damage, so the line is searched only when the
// bound (every piece at once, mana aside) kills some seat.
func (p *Policy) searchKill(st *state, b lethalBoard, cards [][]*killPiece) (lethalPlan, bool) {
	// Everything at once, mana aside: if even that kills nobody, no set
	// does, since no piece takes damage away.
	// A sweep of the bot's own creatures is the one piece that takes
	// damage away (the attack), so the bound is asked with and without
	// the sweeps.
	all := make([]*killPiece, 0, len(cards))
	var noWipe []*killPiece
	for _, opts := range cards {
		all = append(all, opts...)
		for _, k := range opts {
			if !k.wipesOwn {
				noWipe = append(noWipe, k)
			}
		}
	}
	if !p.anyKill(st, b, noWipe, true) && (len(noWipe) == len(all) || !p.anyKill(st, b, all, true)) && !p.anySparingKill(st, b, noWipe, all) {
		return lethalPlan{}, false
	}
	// Only now, with a kill in reach, is each move priced: a move the
	// scorer prices below nothing (Generous Gift at the bot's own
	// creature, a spell aimed at its own face) is no piece, unless it
	// is the damage itself, and among a card's moves that add the same
	// the one the scorer likes best is tried first.
	kept := cards[:0]
	for _, opts := range cards {
		var ok []*killPiece
		for _, k := range opts {
			k.value, _ = p.valueOf(st, k.move)
			if k.value >= 0 || len(k.face) > 0 || k.eachOpp > 0 {
				ok = append(ok, k)
			}
		}
		sort.SliceStable(ok, func(i, j int) bool {
			ri, rj := pieceReach(ok[i], b), pieceReach(ok[j], b)
			if ri != rj {
				return ri > rj
			}
			return ok[i].value > ok[j].value
		})
		if len(ok) > 0 {
			kept = append(kept, ok)
		}
	}
	cards = kept
	mm := p.manaModel(st)
	base := st.manaAvailable(mm)
	// A line that attacks pays without the bot's mana creatures where it
	// can; one that needs them is priced with them tapped, not swinging
	// (a Craterhoof paid for by the Halfling the Hoof then counted).
	mm.noCreatures = true
	lands := st.manaAvailable(mm)
	dorks := map[string]bool{}
	if b.precomb && len(lands) < len(base) {
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && isCreature(c) && !c.Tapped && !c.ActivationSick() && len(c.ManaAbilities) > 0 {
				dorks[c.InstanceID] = true
			}
		}
	}
	scratch := make([]manaUnit, 0, len(base)+8)
	var best lethalPlan
	found := false
	nodes := 0
	// price is what a line kills, with the mana that pays for it.
	price := func(line []*killPiece) (lethalPlan, bool) {
		need := 0
		for _, k := range line {
			need += k.cost.total()
		}
		// #7121: the tax is paid from what the line leaves.
		lb := b
		lb.spare = len(lands) - need
		plan, kills := p.lineKills(st, lb, line, nil)
		if kills && !lineFeasible(lands, line, scratch) {
			kills = false
			if len(dorks) > 0 && lineFeasible(base, line, scratch) {
				lb.spare = len(base) - need
				plan, kills = p.lineKills(st, lb, line, dorks)
			}
		}
		return plan, kills
	}
	set := make([]*killPiece, 0, lethalMaxSet)
	var walk func(from, mana int)
	walk = func(from, mana int) {
		for ci := from; ci < len(cards); ci++ {
			for _, k := range cards[ci] {
				if nodes >= lethalMaxNodes {
					return
				}
				need := mana + k.cost.total()
				if need > len(base) {
					continue
				}
				nodes++
				set = append(set, k)
				ordered := orderLine(set)
				plan, kills := price(ordered)
				if kills {
					// #9291: betterLine's last tests read the cards each
					// line takes, so this one is judged with its own.
					if p.cfg.KillPicksBestTarget {
						plan.pieces = ordered
					}
					if !found || betterLine(plan, best) {
						best = plan
						best.pieces = slices.Clone(ordered)
						found = true
					}
				} else if !kills && len(set) < lethalMaxSet {
					walk(ci+1, need)
				}
				set = set[:len(set)-1]
			}
		}
	}
	walk(0, 0)
	if found {
		// #7631 (lethal_spare.go): an instant the kill does not need.
		best = p.withoutSpareInstants(best, price)
		// lethal_free_pick.go: the first piece at its card's best pick.
		best = p.bestFreePick(st, best, price)
	}
	return best, found
}

// betterLine orders two kill lines: more seats killed, then one whose
// cards do it without the attack (lethalPlan.cards), then more damage to
// spare, then fewer cards, then the higher-priced moves.
func betterLine(a, b lethalPlan) bool {
	if a.kills != b.kills {
		return a.kills > b.kills
	}
	if a.cards != b.cards {
		return a.cards
	}
	if a.margin != b.margin {
		return a.margin > b.margin
	}
	if len(a.pieces) != len(b.pieces) {
		return len(a.pieces) < len(b.pieces)
	}
	// #9291: then the line whose moves the scorer prices higher, so equal
	// kills don't go by the order the cards were found in.
	return linePrice(a) > linePrice(b)
}

// linePrice is the scorer's price of a line's moves, summed.
func linePrice(l lethalPlan) float64 {
	v := 0.0
	for _, k := range l.pieces {
		v += k.value
	}
	return v
}

// orderLine is a set in the order it is cast: lethalRank, then as found.
func orderLine(set []*killPiece) []*killPiece {
	out := slices.Clone(set)
	sort.SliceStable(out, func(i, j int) bool { return out[i].rank < out[j].rank })
	return out
}

// lineFeasible reports whether the bot's mana pays for the line in
// order (plan.go's model).
func lineFeasible(base []manaUnit, line []*killPiece, scratch []manaUnit) bool {
	cands := make([]*planCandidate, len(line))
	for i, k := range line {
		cands[i] = &planCandidate{index: k.index, card: k.card, cost: k.cost}
	}
	return planFeasible(base, cands, identityOrder(len(cands)), uint(1)<<len(cands)-1, scratch)
}

// anyKill reports whether the pieces, cast in their order, kill some
// seat the attack alone does not.
func (p *Policy) anyKill(st *state, b lethalBoard, pieces []*killPiece, _ bool) bool {
	_, ok := p.lineKills(st, b, orderLine(pieces), nil)
	return ok
}

// lineKills prices one ordered line: the seats it kills, the best
// seat's margin, and whether it kills one the attack alone does not.
// tapped is the creatures the line's mana taps, which do not attack.
func (p *Policy) lineKills(st *state, b lethalBoard, line []*killPiece, tapped map[string]bool) (lethalPlan, bool) {
	eachOpp := 0
	face := map[string]int{}
	payoffs := slices.Clone(b.payoffs)
	payoffCols := slices.Clone(b.payoffCols)
	payoffBodies := slices.Clone(b.payoffBodies)
	var pump *protocol.PumpView
	perCreature := false
	var targetPump map[string]*protocol.PumpView
	var bodies []*protocol.CardView
	noBlocks := false
	var removed map[string]bool
	// #6638: the amplifiers on the battlefield and the line's, which go
	// first (lethalRank), make every damage event after them bigger.
	amps := b.amps
	var lineAmps []*protocol.DamageBonusView
	for _, k := range line {
		if k.amp != nil {
			lineAmps = append(lineAmps, k.amp)
		}
	}
	if len(lineAmps) > 0 {
		amps = append(slices.Clip(amps), lineAmps...)
	}
	for _, k := range line {
		eachOpp += k.eachOpp
		for id, d := range k.face {
			face[id] += d
		}
		if len(amps) > 0 {
			for _, d := range k.dmgEach {
				eachOpp += ampExtra(d, k.cols, amps)
			}
			for id, d := range k.dmgFace {
				face[id] += ampExtra(d, k.cols, amps)
			}
		}
		times := 1
		if k.instSorc {
			times += b.extra
		}
		for i, pay := range payoffs {
			if castPays(pay, k) {
				dmg := pay.DamageEachOpponent
				if len(amps) > 0 && i < len(payoffCols) {
					dmg = ampDamage(dmg, payoffCols[i], amps)
				}
				eachOpp += times * (dmg + pay.LoseLifeEachOpponent)
			}
		}
		entering := 0
		if k.creature {
			entering = 1
		}
		if p.cfg.KillCountsEnterTokens {
			// #7576: each creature token entering is another creature
			// the bot's creature-enter payoffs pay on.
			entering += k.tokens
		}
		for range entering {
			eachOpp += b.onEnter
			if len(amps) > 0 {
				for _, h := range b.enterHits {
					eachOpp += ampExtra(h.dmg, h.cols, amps)
				}
			}
		}
		payoffs = append(payoffs, k.payoffs...)
		for range k.payoffs {
			payoffCols = append(payoffCols, k.cols)
			payoffBodies = append(payoffBodies, true)
		}
		if k.wipesOwn && p.cfg.KillWipeLast {
			// #6610: the sweep takes the creatures whose payoffs it
			// triggered; no spell after it is paid for by them.
			payoffs, payoffCols, payoffBodies = withoutBodies(payoffs, payoffCols, payoffBodies)
		}
		if k.pump != nil {
			pump = mergePump(pump, k.pump)
			perCreature = perCreature || k.perCreature
		}
		for id, pm := range k.targetPump {
			if targetPump == nil {
				targetPump = map[string]*protocol.PumpView{}
			}
			targetPump[id] = mergePump(targetPump[id], pm)
		}
		if k.body != nil {
			bodies = append(bodies, k.body)
		}
		noBlocks = noBlocks || k.noBlocks
		for id, n := range k.lifeGiven {
			face[id] -= n
		}
		for _, id := range k.removes {
			if removed == nil {
				removed = map[string]bool{}
			}
			removed[id] = true
		}
	}
	if perCreature && pump != nil {
		n := len(bodies)
		for i := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && isCreature(c) {
				n++
			}
		}
		pm := *pump
		pm.Power *= n
		pm.Toughness *= n
		pump = &pm
	}
	if b.equipHaste {
		// #7736: the creatures the line's hastes let attack (a
		// Craterhoof's count above leaves them out).
		bodies = append(bodies, st.hastedBodies(line)...)
		// #10434: the creature an equip moves the haste off stays home.
		tapped = lineUnhasted(line, tapped)
	}
	wiped := false
	for _, k := range line {
		wiped = wiped || k.wipesOwn
	}
	if id := sparedByAll(line); wiped && id != "" {
		// #7655: the creature the sweep spares still attacks.
		wiped, tapped = false, st.othersTapped(id, bodies, tapped)
	}
	combatChanged := pump != nil || targetPump != nil || bodies != nil || tapped != nil || lineAmps != nil || noBlocks || removed != nil
	var plan lethalPlan
	newKill := false
	// #9573 (team_each_loss.go): a team's one life takes eachOpp for each
	// player, and what is aimed at either.
	hitOf := func(o *SeatEval) int { return eachOpp*st.eachLossOn(o.ID, true) + st.sumOnLife(face, o.ID) }
	var dead map[string]bool
	for _, o := range b.opps {
		hit := hitOf(o)
		combat := 0
		if b.precomb && !wiped {
			combat = b.baseHits[o.ID]
			if combatChanged {
				combat = p.teamDamage(st, o, pump, targetPump, bodies, tapped, lineAmps, noBlocks, removed, b.spare)
			}
		}
		total := hit + combat
		if total < o.Life && b.precomb && !wiped && combatChanged && p.cfg.KillLineTracks {
			// #6724: ten poison, or 21 from one commander.
			attackers, blockers := p.teamSwing(st, o, pump, targetPump, bodies, tapped, noBlocks, removed, b.spare)
			if p.lineTrackKill(st, b, o, attackers, blockers) {
				total = o.Life
			}
		}
		if total < o.Life {
			continue
		}
		if dead == nil {
			dead = map[string]bool{}
		}
		if !st.anyOnLife(o.ID, func(id string) bool { return dead[id] }) {
			plan.kills++
		}
		dead[o.ID] = true
		if b.attackKills(st, o) {
			continue
		}
		newKill = true
		plan.cards = plan.cards || (p.cfg.SpellKillFirst && hit >= o.Life)
		if m := total - o.Life; plan.target == "" || m > plan.margin {
			plan.target, plan.margin = o.ID, m
		}
	}
	// #6610: the pings finish one more seat, the one closest to dead,
	// with the creatures that pay for them kept out of the attack.
	if b.pings > 0 {
		var pt map[string]bool
		if b.precomb && len(b.pingers) > 0 {
			pt = make(map[string]bool, len(tapped)+len(b.pingers))
			for id := range tapped {
				pt[id] = true
			}
			for id := range b.pingers {
				pt[id] = true
			}
		}
		var pick *SeatEval
		need := 0
		for _, o := range b.opps {
			combat := 0
			if b.precomb && !wiped {
				combat = p.teamDamage(st, o, pump, targetPump, bodies, pt, lineAmps, noBlocks, removed, b.spare)
			}
			n := o.Life - hitOf(o) - combat
			if n <= 0 || n > b.pings {
				continue
			}
			if st.anyOnLife(o.ID, func(id string) bool { return dead[id] }) || b.attackKills(st, o) {
				continue
			}
			if pick == nil || n < need {
				pick, need = o, n
			}
		}
		if pick != nil {
			plan.kills++
			newKill = true
			if m := b.pings - need; plan.target == "" || m > plan.margin {
				plan.target, plan.margin = pick.ID, m
			}
		}
	}
	// The drain sacrifices the creatures instead of swinging them, so
	// it is the other way the line can go (death_drain.go): it is a
	// kill when it ends more seats than the attack alone does.
	if each, target, bodies, ok := lineDrain(b, line); ok {
		dp := st.drainKills(b.opps, st.drainHit(hitOf, b.sacGains, bodies), each, target)
		alone := b.attackKillCount(st)
		if dp.kills > alone && (!newKill || dp.kills > plan.kills || (dp.kills == plan.kills && dp.margin > plan.margin)) {
			return dp, true
		}
	}
	return plan, newKill
}

// teamDamage is what an all-in swing of the bot's whole team at def
// connects for, each creature given pump and its own targetPump, with
// bodies beside them, against def's best blocks (lethalCombat), or no
// blocks at all when noBlocks, and without the blockers removed takes.
//
// spare is the mana left for def's attack tax (kill_tax.go).
func (p *Policy) teamDamage(st *state, def *SeatEval, pump *protocol.PumpView, targetPump map[string]*protocol.PumpView, bodies []*protocol.CardView, tapped map[string]bool, amps []*protocol.DamageBonusView, noBlocks bool, removed map[string]bool, spare int) int {
	attackers, blockers := p.teamSwing(st, def, pump, targetPump, bodies, tapped, noBlocks, removed, spare)
	return lethalCombatWith(st, def.ID, attackers, blockers, amps)
}

// teamSwing is teamDamage's attackers and the blockers they meet.
func (p *Policy) teamSwing(st *state, def *SeatEval, pump *protocol.PumpView, targetPump map[string]*protocol.PumpView, bodies []*protocol.CardView, tapped map[string]bool, noBlocks bool, removed map[string]bool, spare int) (attackers, blockers []*protocol.CardView) {
	add := func(c *protocol.CardView) {
		if tapped[c.InstanceID] {
			return
		}
		if pm := targetPump[c.InstanceID]; pm != nil {
			c = pumped(c, []*protocol.PurposeView{{Pump: pm}})
			if p.cfg.KillCountsStandingGrants && slices.Contains(pm.Keywords, "haste") {
				c.SummoningSick = false
			}
		}
		if pump != nil {
			c = pumped(c, []*protocol.PurposeView{{Pump: pump}})
			if slices.Contains(pump.Keywords, "haste") {
				c.SummoningSick = false
			}
		}
		committed := c.AttackingTarget == def.ID
		joinable := c.AttackingTarget == "" && !c.Tapped && !c.SummoningSick && !hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack")
		if committed || joinable {
			attackers = append(attackers, c)
		}
	}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && isCreature(c) {
			add(c)
		}
	}
	for _, c := range bodies {
		add(c)
	}
	attackers = p.payableSwing(st, def.ID, attackers, spare)
	blockers = defenderBlockers(st, def.ID)
	if noBlocks {
		// #6610: a line's Taunt from the Rampart leaves none.
		blockers = nil
	}
	if len(removed) > 0 {
		// #6699: a line's removal takes its blockers first.
		kept := blockers[:0:0]
		for _, c := range blockers {
			if !removed[c.InstanceID] {
				kept = append(kept, c)
			}
		}
		blockers = kept
	}
	return attackers, blockers
}

// lethalCombat is unblockedPower with two more rules (#6610): a double
// striker deals its power twice (combatDamage), and no blocker stops an
// attacker that has protection from it (CR 702.16f), whether the
// protection is the engine's parse (protectedFrom) or a keyword this
// turn's grant adds ("protection from white", Akroma's Will).
func lethalCombat(st *state, defender string, attackers, blockers []*protocol.CardView) int {
	return lethalCombatWith(st, defender, attackers, blockers, nil)
}

// lethalCombatWith is lethalCombat with the attackers' damage amplified
// by their controllers' amplifiers and extra on the bot's own: a line's
// Torbran cast before the swing (damage_bonus.go, #6638).
func lethalCombatWith(st *state, defender string, attackers, blockers []*protocol.CardView, extra []*protocol.DamageBonusView) int {
	// #10287 (equip_dry_run_cap.go): a dry run's matchings count on its meter.
	if st != nil {
		st.crackMemory.tick(attackers, blockers)
	}
	// #6724: the bot's own attack triggers pump before the amplifiers
	// read power (own_attack_pumps.go).
	// #6724: Beastmaster Ascension's anthem first, as its controller
	// would order the triggers so Goreclaw reads the bigger power
	// (counter_anthem.go).
	attackers = counterAnthemPumped(st, attackers)
	// look25: Kalonian Hydra's doubling before the pumps read power
	// (own_attack_doubling.go).
	attackers = ownAttackDoubled(st, attackers)
	attackers = ownAttackPumped(st, attackers)
	// #6724: Drana's first-strike hit puts its counters on the rest
	// before the regular damage step (first_strike_counters.go).
	attackers = firstStrikeHitCountered(st, defender, attackers, blockers)
	lifeTimes := lifeLossTimes(st, defender, attackers, extra)
	// #10229: a trampler's blockers absorb its own power, before the
	// amplifiers (trample_amps.go).
	scale := trampleAmpScale(st, attackers, extra)
	attackers = ampAttackers(st, attackers, extra)
	weighted := make([]*protocol.CardView, len(attackers))
	for i, a := range attackers {
		switch {
		case hasKeyword(a, "infect"):
			// Poison, not life (CR 702.90b): it still draws a block.
			c := *a
			c.Power = 0
			a = &c
		case hasKeyword(a, "double strike"):
			c := *a
			c.Power = combatDamage(a)
			a = &c
		}
		weighted[i] = a
	}
	can := func(a, b *protocol.CardView) bool {
		return couldBlock(st, defender, a, b) && !grantedProtection(a, b) && !protectedFrom(a, b)
	}
	through, _ := matchBlocks(st.menaceBlocks, weighted, blockers, can)
	if st.menaceBlocks && st.menaceTwo {
		// #6724: each menace attacker takes two blockers (menace_two.go).
		through = max(through, menaceThrough(weighted, blockers, can))
	}
	for _, a := range weighted {
		if hasKeyword(a, "trample") && combatPower(a) > 0 {
			through = max(through, trampleBoundScaled(st, defender, weighted, blockers, scale))
			break
		}
	}
	// #6610: what the blocked team deals on (reflected_damage.go).
	through = max(through, reflectedBound(st, defender, weighted, blockers))
	// judged106: what the blocked attackers' deaths drain
	// (attack_death_drains.go).
	through = max(through, deathDrainBound(st, defender, weighted, blockers))
	// #7841: what connects is lost twice over under Bloodletter in its
	// controller's turn (life_amps.go).
	through *= lifeTimes
	// #8234: an attack trigger's damage to this defender, counted on its
	// permanents, lands before any block (attack_defender_damage.go).
	through += selfAttackDefenderDamage(st, defender, attackers, extra)
	// #6727: a lifelink blocker's gain (lifelink_blocks.go). #6724:
	// Hellrider's pings land before any block (attack_pings.go).
	// #8233: what a free outlet gains it (sacrifice_gain_blocks.go).
	return netOfSacrificeGain(st, defender, netOfLifelink(st, defender, through, attackers, blockers)) + attackPingsAt(st, defender, attackers, extra) + selfAttackDamage(st, attackers, extra)*st.eachLossOn(defender, true)
}

// protectionColorWords maps a colour word of a "protection from <colour>"
// keyword to the colour letter a CardView's Colors carries.
var protectionColorWords = map[string]string{"white": "W", "blue": "U", "black": "B", "red": "R", "green": "G"}

// grantedProtection reports whether a carries a "protection from
// <colour>" keyword naming one of b's colours: a grant this turn that
// the engine's parse (CardView.Protection) does not show yet.
func grantedProtection(a, b *protocol.CardView) bool {
	for _, kw := range a.Abilities {
		w, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(kw)), "protection from ")
		if !ok {
			continue
		}
		if l := protectionColorWords[w]; l != "" && slices.Contains(b.Colors, l) {
			return true
		}
	}
	return false
}

// lineDrain is what sacrificing every creature the bot has after the
// line drains (each opponent's loss, and the target drains), and
// whether a free sacrifice outlet is on the battlefield or among the
// line's casts to do it. Nothing when no drain line is in reach
// (death_drain.go).
func lineDrain(b lethalBoard, line []*killPiece) (each, target int, bodies []drainBody, ok bool) {
	if !b.drains {
		return 0, 0, nil, false
	}
	outlet := b.outlet
	bodies = b.drainBodies
	grown := false
	for _, k := range line {
		if k.drain == nil && k.tokens == 0 {
			continue
		}
		if !grown {
			bodies = slices.Clone(bodies)
			grown = true
		}
		if k.drain != nil {
			bodies = append(bodies, *k.drain)
			outlet = outlet || k.drain.outlet
		}
		for range k.tokens {
			bodies = append(bodies, drainBody{creature: true})
		}
	}
	if !outlet {
		return 0, 0, nil, false
	}
	if grown && b.spareOutlets {
		// #6724: an outlet the line casts dies to another
		// (sacrifice_gain.go).
		bodies = spareOutlets(bodies)
	}
	each, target = drainOut(bodies)
	return each, target, bodies, each+target > 0
}

// colouredHit is a damage amount to each opponent and the colours of
// its source (damage_bonus.go).
type colouredHit struct {
	dmg  int
	cols []string
}

// withoutBodies drops the cast payoffs whose source is a creature
// (Config.KillWipeLast): what is left after a sweep of the bot's own
// creatures. cols and bodies run beside payoffs.
func withoutBodies(payoffs []protocol.CastPayoffView, cols [][]string, bodies []bool) ([]protocol.CastPayoffView, [][]string, []bool) {
	var p []protocol.CastPayoffView
	var c [][]string
	var b []bool
	for i := range payoffs {
		if i < len(bodies) && bodies[i] {
			continue
		}
		p = append(p, payoffs[i])
		if i < len(cols) {
			c = append(c, cols[i])
		}
		b = append(b, false)
	}
	return p, c, b
}
