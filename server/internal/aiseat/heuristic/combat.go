package heuristic

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat.go plans attacks and blocks.
//
// Both are enumerated PER CREATURE, not per assignment (ADR 0033 §1
// — attack subsets across four opponents are not enumerable), and the
// runner re-enumerates after every applied move. So the planner does
// not build a whole declaration: it picks the single best remaining
// declaration and is asked again. A creature that has already been
// declared is tapped (attackers) or carries a blocking_target
// (blockers) and drops out of the next enumeration by itself, which
// is what makes one-at-a-time composition converge.

// hasKeyword reports whether a card's effective ability list carries
// a keyword. Prefix-matched, so "ward {2}" answers to "ward".
//
// NOT the way to ask about protection. A prefix match answers "has
// some protection" and throws the quality away, which is the question
// nothing in combat actually wants — see protectedFrom below, which
// goes through the engine's one reader (#662).
func hasKeyword(c *protocol.CardView, kw string) bool {
	if c == nil {
		return false
	}
	for _, a := range c.Abilities {
		if keywordPrefix(a, kw) {
			return true
		}
	}
	return false
}

// keywordPrefix is strings.HasPrefix(strings.ToLower(strings.TrimSpace(a)),
// kw), without the allocation (#7962). The crack-back's matchings ask
// couldBlock, and so this, millions of times on a crowded board, and the
// lowered copies were most of a slow decision's time. An all-ASCII a is
// trimmed and folded in place, which is exactly what TrimSpace and
// ToLower do to it; anything else takes the original path.
func keywordPrefix(a, kw string) bool {
	// The common case first: a first byte that is ASCII and no space is
	// neither trimmed nor changed by ToLower except to lowerASCII, whatever
	// follows it, so a kw that starts otherwise is no prefix.
	if len(a) > 0 && len(kw) > 0 && a[0] < utf8.RuneSelf && !asciiSpace(a[0]) && lowerASCII(a[0]) != kw[0] {
		return false
	}
	if !ascii(a) {
		return strings.HasPrefix(strings.ToLower(strings.TrimSpace(a)), kw)
	}
	s, e := 0, len(a)
	for s < e && asciiSpace(a[s]) {
		s++
	}
	for e > s && asciiSpace(a[e-1]) {
		e--
	}
	if e-s < len(kw) {
		return false
	}
	for i := 0; i < len(kw); i++ {
		if lowerASCII(a[s+i]) != kw[i] {
			return false
		}
	}
	return true
}

// ascii reports whether a is all ASCII.
func ascii(a string) bool {
	for i := 0; i < len(a); i++ {
		if a[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// asciiSpace is the ASCII part of unicode.IsSpace, which TrimSpace trims.
func asciiSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\v' || b == '\f' || b == '\r'
}

// lowerASCII is b as strings.ToLower maps an ASCII byte.
func lowerASCII(b byte) byte {
	if 'A' <= b && b <= 'Z' {
		return b + 'a' - 'A'
	}
	return b
}

// mayLandwalk reports whether some ability of c could be a landwalk
// keyword: every one names "walk", so an all-ASCII ability without it,
// in any case, is none (#7962: landwalkBites asks fourteen keywords of
// every attacker in every couldBlock). An ability that is not all ASCII
// is always a maybe.
func mayLandwalk(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	for _, a := range c.Abilities {
		if containsWalk(a) {
			return true
		}
	}
	return false
}

// containsWalk reports whether a holds "walk" in any ASCII case, or is
// not all ASCII.
func containsWalk(a string) bool {
	for i := 0; i < len(a); i++ {
		if a[i] >= utf8.RuneSelf {
			return true
		}
	}
	for i := 0; i+4 <= len(a); i++ {
		if lowerASCII(a[i]) == 'w' && lowerASCII(a[i+1]) == 'a' && lowerASCII(a[i+2]) == 'l' && lowerASCII(a[i+3]) == 'k' {
			return true
		}
	}
	return false
}

// protectedFrom reports whether `defender` has protection from a
// source with `source`'s characteristics (CR 702.16e).
//
// It reads CardView.Protection — the qualities the ENGINE parsed,
// through its one closed-grammar reader — rather than prefix-matching
// the raw ability token. A policy package may not import
// internal/game (ADR 0033 §3), so the projection is how the one
// reader reaches the bot; a second parser here is exactly the drift
// #662 exists to prevent.
//
// The bot needs the quality, not just the keyword: an attack into a
// pro-red blocker trades nothing if the attacker is red, and a prefix
// match cannot tell that from a pro-black one.
//
// Block LEGALITY (CR 702.16f) is not asked here and must not be — the
// enumerator reaches game.BlockPairRefusalLocked, so a block the
// engine refuses is never offered in the first place (ADR 0045 §3).
// This is the DAMAGE half (CR 702.16e), which decides whether an
// offered exchange is worth making.
func protectedFrom(defender, source *protocol.CardView) bool {
	if defender == nil || source == nil {
		return false
	}
	for _, p := range defender.Protection {
		switch p.Kind {
		case "everything":
			return true
		case "color":
			if slices.Contains(source.Colors, p.Value) {
				return true
			}
		case "colorless":
			// #5650, CR 105.2c: a source with no colour.
			if len(source.Colors) == 0 {
				return true
			}
		case "mana_value_at_most":
			// #2181: the bound against the source's printed cost. A
			// minimal edit; the engine owns the rule (CR 202.3).
			if n, err := strconv.Atoi(p.Value); err == nil && manaValue(source.ManaCost, 0) <= n {
				return true
			}
		case "mana_value_at_least":
			if n, err := strconv.Atoi(p.Value); err == nil && manaValue(source.ManaCost, 0) >= n {
				return true
			}
		case "ring_bearer":
			// #2145: the designation the view already carries.
			if source.RingBearer {
				return true
			}
		case "card_type", "subtype":
			// The view's type line is the EFFECTIVE one, rendered by
			// the projection from the same characteristics the engine
			// matched against, so a word match on it is the same
			// answer the server gives. A whole-word test, so "Demon"
			// does not match "Demonlord": the type line is
			// space-and-dash separated by construction.
			if typeLineWord(source.TypeLine, p.Value) {
				return true
			}
		}
	}
	return false
}

// typeLineWord reports whether a rendered type line carries `word` as
// a whole token, case-insensitively. Supertypes, types and subtypes
// alike — the caller already knows which it is asking about, and no
// word is both.
func typeLineWord(typeLine, word string) bool {
	if word == "" {
		return false
	}
	for _, tok := range strings.FieldsFunc(typeLine, func(r rune) bool {
		return r == ' ' || r == '\u2014' || r == '-'
	}) {
		if strings.EqualFold(tok, word) {
			return true
		}
	}
	return false
}

// effectiveToughness is what is left before a creature dies.
func effectiveToughness(c *protocol.CardView) int {
	return c.Toughness - c.DamageMarked
}

// kills reports whether attacker-or-blocker `a` destroys `b` in one
// combat exchange.
func kills(a, b *protocol.CardView) bool {
	return damageKills(a, b, limitedDamage(b, combatPower(a)))
}

// damageKills reports whether `dmg` damage from `source` destroys
// creature `b`: the combat exchange's test, and the one a declared
// damage entry is priced by (ADR 0126's amendment of 2026-10-08, C1).
// `source` may be nil for a source the view does not show.
func damageKills(source, b *protocol.CardView, dmg int) bool {
	// CR 702.12b: lethal damage does not destroy an indestructible
	// permanent.
	if hasKeyword(b, "indestructible") {
		return false
	}
	if dmg <= 0 {
		return false
	}
	// CR 702.16e: damage from a source with the quality is prevented,
	// so an exchange with a protected creature is not an exchange at
	// all. Deathtouch does not get round it — prevented damage is
	// never dealt (#662).
	if protectedFrom(b, source) {
		return false
	}
	// CR 702.2b: any damage from a deathtouch source is lethal.
	if source != nil && hasKeyword(source, "deathtouch") {
		return true
	}
	// CR 120.6: lethal once the damage marked reaches its toughness.
	return dmg >= effectiveToughness(b)
}

// blockMove reads one KindBlock move as "this attacker, blocked by
// these creatures": one pair for declare_blocker, the whole group for
// declare_blockers (#750). Returns a nil attacker for a move whose
// cards are not on the board the bot can see.
func (st *state) blockMove(m legal.Move) (*protocol.CardView, []*protocol.CardView) {
	var pairs []blockParams
	if m.Type == legal.TypeDeclareBlockers {
		pairs = decode[blocksParams](m.Params).Blocks
	} else {
		pairs = []blockParams{decode[blockParams](m.Params)}
	}
	if len(pairs) == 0 {
		return nil, nil
	}
	atk := st.bf[pairs[0].Attacker]
	if atk == nil {
		return nil, nil
	}
	blockers := make([]*protocol.CardView, 0, len(pairs))
	for _, bp := range pairs {
		blk := st.bf[bp.Blocker]
		// A group is all-or-nothing to the engine, so it is
		// all-or-nothing to the score too.
		if blk == nil || bp.Attacker != pairs[0].Attacker {
			return nil, nil
		}
		blockers = append(blockers, blk)
	}
	return atk, st.flanked(atk, blockers)
}

// losses is the blockers the attacker's damage kills. The attacker's
// controller divides its damage as it likes (CR 510.1a, 510.1c), so an
// estimate has to assume it spends that damage as badly for the
// defender as it can: the most combat value whose lethal damage adds up
// to no more than what it has to assign. A deathtoucher needs one point
// each (lethalFrom), a double striker divides its power twice, and an
// attacker the blockers' first strike destroys before it deals damage
// kills nothing (assignable, #1549).
//
// The most value, not the most bodies (#1548): a block is scored by
// what it adds to the group's losses, and an attacker that killed the
// cheapest first would let a defender "save" the Wurm blocking a Wurm
// by throwing an Ogre in beside it. Nobody assigns damage that way. It
// is a 0/1 knapsack over a few blockers and a few points of damage,
// solved exactly. A tie between two sets of equal value kills the
// earlier blockers, so a group with a new blocker added at the end
// loses the ones it was already losing when nothing is worse off.
func (st *state) losses(atk *protocol.CardView, blockers []*protocol.CardView) []*protocol.CardView {
	return st.lossesBy(atk, blockers, st.w.CombatValue)
}

// lossesBy is losses with the attacker's controller killing the most of
// val rather than of combat value (#7140, Config.BlockSpendsCheapest).
func (st *state) lossesBy(atk *protocol.CardView, blockers []*protocol.CardView, val func(*protocol.CardView) float64) []*protocol.CardView {
	if gone, rest := st.splitFlanked(blockers); len(gone) > 0 {
		return append(gone, st.lossesBy(atk, rest, val)...)
	}
	power := assignable(atk, blockers)
	if power <= 0 || len(blockers) == 0 {
		return nil
	}
	n := len(blockers)
	cost := make([]int, n)
	vals := make([]float64, n)
	for i, b := range blockers {
		cost[i] = lethalFrom(atk, b)
		vals[i] = val(b)
	}
	// No more damage than every killable blocker's lethal damage is
	// worth a column (#7047): a doubled-counters attacker's power would
	// otherwise size the table.
	power = knapsackCapacity(power, cost)
	if power > knapsackTableLimit {
		if n <= maxSubsetItems {
			var out []*protocol.CardView
			for i, killed := range bestSubset(cost, vals, power) {
				if killed {
					out = append(out, blockers[i])
				}
			}
			return out
		}
		power = knapsackTableLimit
	}
	// best[i][c] is the most value killable among blockers[:i] with c
	// damage to assign.
	best := make([][]float64, n+1)
	best[0] = make([]float64, power+1)
	for i := 1; i <= n; i++ {
		best[i] = make([]float64, power+1)
		v := vals[i-1]
		for c := 0; c <= power; c++ {
			best[i][c] = best[i-1][c]
			if k := cost[i-1]; k >= 0 && k <= c {
				if with := best[i-1][c-k] + v; with > best[i][c] {
					best[i][c] = with
				}
			}
		}
	}
	// Walk back from the last blocker: one is killed only when it
	// strictly adds value, so a tie keeps the earlier blockers.
	var out []*protocol.CardView
	c := power
	for i := n; i >= 1; i-- {
		if best[i][c] != best[i-1][c] {
			out = append(out, blockers[i-1])
			c -= cost[i-1]
		}
	}
	slices.Reverse(out)
	return out
}

// --- attacks -------------------------------------------------------

// plainAttack reports whether m is an attack move the heuristic plans
// with: an attack declaration that doesn't exert. The twin move that
// exerts the attacker (ADR 0130 §6) is priced against it separately,
// under Config.PriceExert (exert.go), so every plan still counts each
// attacker once. A twin that enlists a creature (#5658) is left out
// the same way, and nothing prices it yet.
func plainAttack(m legal.Move) bool {
	if m.Kind != legal.KindAttack {
		return false
	}
	ap := decode[attackParams](m.Params)
	return !ap.Exert && ap.Enlist == ""
}

// decideAttack picks one attacker to declare, or reports that the bot
// is done attacking this turn.
func (p *Policy) decideAttack(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	// #8697 (goad_buffer.go): no attack that finishes the goad's buffer,
	// nor a Star kingmaker (star_kingmaker.go).
	safe, back := p.bufferSafeMoves(st, moves)
	// #10396 (attack_self_loss.go): nor one whose own attack trigger
	// takes the bot to 0 life before damage.
	safe, back2 := p.selfLossSafeMoves(st, safe)
	d, ok := p.decideAttackAny(st, safe)
	if ok && back2 != nil {
		d.Index = back2[d.Index]
	}
	if ok && back != nil {
		d.Index = back[d.Index]
	}
	// #8521 (teams_play.go): a commander's attack stays on the opponent
	// its commander damage is on.
	if ok {
		if j := st.commanderTarget(moves, d.Index); j >= 0 {
			d.Index = j
			d.Reason += " (at the opponent its commander damage is on)"
		}
	}
	return d, ok
}

// decideAttackAny is decideAttack before a commander's attack is moved
// onto the opponent its commander damage is on.
func (p *Policy) decideAttackAny(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if len(st.opps) == 0 {
		return aiseat.Decision{}, false
	}
	// #9938 (retaliation.go): a recent attacker's threat is raised.
	focus := p.agg.pick(st.turn, p.focusCandidates(st))

	// Creatures still available to declare, in enumeration order.
	seen := map[string]bool{}
	var available []*protocol.CardView
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		id := decode[attackParams](moves[i].Params).Attacker
		if seen[id] {
			continue
		}
		seen[id] = true
		if c := st.bf[id]; c != nil {
			available = append(available, c)
		}
	}
	if len(available) == 0 {
		return aiseat.Decision{}, false
	}

	// How many bodies to keep home. A bot that alpha-strikes into
	// three opponents' untapped boards dies to the crack-back, and
	// that is the single most common way a naive multiplayer AI
	// loses a game it was winning.
	keepHome := 0
	if st.myEval != nil && st.myEval.Life < p.reserveLife(st) && p.opposingCreatures(st) > 0 {
		keepHome = p.cfg.AttackReserve
	}
	if keepHome > 0 && p.reserveGuardsNothing(st) {
		// #7640 (home_worth.go).
		keepHome = 0
	}
	// #8521 (teams_play.go): the teammate's untapped creatures stand at
	// home too (CR 805.10d).
	if keepHome > 0 {
		keepHome = max(keepHome-len(st.mateHome()), 0)
	}
	// #3615 judged28: the bodies the reserve counts (attack_reserve.go).
	bodies := p.reserveBodies(st, len(available))

	// #7121: the swing at a seat is the creatures offered an attack at
	// it (kill_tax.go).
	p.noteAttackOffers(st, moves)
	// Seats an all-in swing would actually kill. Nothing else the bot
	// could do this turn is worth more.
	push := map[string]bool{}
	for _, o := range st.opps {
		// #10353: not a push the attack-count gate would cut short
		// (attack_punisher_push.go).
		if p.lethalPush(st, o) && !p.punisherCutsPush(st, moves, o) {
			push[o.ID] = true
		}
	}
	// #3615: one kill at a time, and nothing more at a seat that is
	// already dead (lethal_push.go).
	secured := p.trimLethalPush(st, push)
	// #8697: the seat that keeps a goaded army off the bot is no kill
	// (goad_buffer.go). Nor a Star player whose departure wins somebody
	// else the game (star_kingmaker.go).
	for seat := range p.keepAlive(st) {
		delete(push, seat)
		delete(secured, seat)
	}
	// #7450: a creature alone, with Squall's double strike or exalted,
	// kills a seat no all-in swing does (lone_attack.go).
	if len(push) == 0 && len(secured) == 0 {
		if d, stop, ok := p.loneAttack(st, moves); ok {
			return d, !stop
		}
	}
	// #6610: a swing that already kills every opponent left wins the
	// game; the spare attackers join it at the thinnest kill.
	if won := p.winningSwing(st, secured); won != "" {
		if d, ok := p.marginAttack(st, moves, won); ok {
			return d, true
		}
	}
	// #3615 judged99: two or more kills past every blocker are declared
	// as the assignment that makes the most of them (lethal_assign.go).
	if d, ok := p.assignedKill(st, moves, secured); ok {
		return d, true
	}
	// #6970: a kill its defender can still answer keeps the spare
	// attackers as margin (lethal_push.go).
	if seat := p.answerableKill(st, secured, push); seat != "" && (keepHome == 0 || bodies > keepHome) {
		if d, ok := p.marginAttack(st, moves, seat); ok {
			d.Reason = "attack: margin at a kill its defender can still answer"
			return d, true
		}
	}

	// #7381: a token copy whose entry kills a seat (attack_copy_kill.go).
	if d, ok := p.copyKillAttack(st, moves, push, secured); ok {
		return d, true
	}

	// #8117: the creatures the bot's own sweep removes after combat
	// attack, and nothing else does (swing_before_sweep.go).
	if len(push) == 0 && len(secured) == 0 && p.liveSweepSwing(st) != nil {
		return p.sweepSwingAttack(st, moves, focus)
	}

	// #7284: the reserve yields to the priced crack-back while the bot
	// lives through the worst one the table shows (attack_reserve.go).
	if keepHome > 0 && bodies <= keepHome && p.reserveYields(st) {
		keepHome = 0
	}

	// #1409: no kill this turn, but maybe one next turn that nothing
	// can stop in between. A committed race decides the whole attack —
	// who swings, at whom, and that everyone else stays home — because
	// its crack-back check counted on exactly that reserve (race.go).
	if len(push) == 0 && len(secured) == 0 {
		// #6724, #6791: dead to the crack-back whatever stays home, so
		// the swing is the only out (dead_anyway.go).
		if d, ok := p.deadAnywayAttack(st, moves); ok {
			return d, true
		}
		// #7640: an opponent's token burn kills the bot next turn unless
		// the swing kills it or its tokens' makers (attack_enter_burn.go).
		if d, ok := p.burnSwing(st, moves); ok {
			return d, true
		}
		// #6897: a planeswalker near its ultimate before any plan
		// that prices only seats (attack_ultimate.go).
		var walkerHome []*protocol.CardView
		if p.cfg.AttackKeepsBlockers {
			walkerHome = homeBlockers(st)
		}
		race := p.planRace(st, moves, focus)
		// #6724: the last opponent dies first (race_sturdy.go).
		if p.raceOverUltimate(st, race) {
			return p.raceAttack(st, moves, race)
		}
		if d, ok := p.urgentWalkerAttack(st, moves, walkerHome, keepHome, bodies); ok {
			return d, true
		}
		if race != nil {
			d, ok := p.raceAttack(st, moves, race)
			return p.redirectToUltimate(st, moves, d), ok
		}
		// #7611: and one attacker that certainly kills one
		// (attack_walker_sure.go).
		if d, ok := p.sureWalkerKill(st, moves, walkerHome, keepHome, bodies); ok {
			return d, true
		}
		// #7332: a gang that kills an opposing planeswalker past its
		// blockers before an attrition plan, which prices only seats
		// (attack_walker_gang.go).
		if d, ok := p.walkerGangAttack(st, moves, walkerHome, keepHome, bodies); ok {
			return d, true
		}
		// #1548: no race inside two turns, but maybe one after a few
		// even trades that keep the edge (attrition.go). The plan is
		// sent exactly as a race is, reserve and all.
		if plan := p.planAttrition(st, moves, focus); plan != nil {
			d, ok := p.raceAttack(st, moves, plan)
			return p.redirectToUltimate(st, moves, d), ok
		}
	}

	// #6609: an attacker with an open seat goes at an open seat.
	open := p.openSeats(st, moves)
	// #6608: what each attacker is worth at home until the bot untaps.
	var home []*protocol.CardView
	if p.cfg.AttackKeepsBlockers {
		home = homeBlockers(st)
	}

	// #6640: a swing under way at a seat with fewer blockers is
	// finished first (attack_wide.go).
	wideOK := len(push) == 0 && len(secured) == 0
	if wideOK {
		if wp := p.planWide(st, moves, true); wp != nil {
			// #7638: unless a member's own trigger is worth more at
			// another seat (attack_sweep_seat.go).
			if d, ok := p.sweepSeat(st, moves, wp); ok {
				return d, true
			}
			if i, why, ok := p.wideAttack(st, moves, wp); ok {
				return aiseat.Decision{Index: i, Reason: why}, true
			}
		}
	}

	// #6897: attackers with an untaxed seat to hit (attack_ultimate.go).
	var untaxed map[string]bool
	if p.cfg.UntaxedFocus {
		untaxed = untaxedSeatAttackers(st, moves)
	}
	best, bestVal, bestReason := -1, 0.0, ""
	// #6795: the best attack at a seat that cannot block it
	// (attack_open_free.go).
	free, freeVal, freeReason := -1, 0.0, ""
	// #8733: the creatures each pushed seat's kill doesn't need.
	spares := map[string]map[string]bool{}
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk := st.bf[ap.Attacker]
		def := st.evals[ap.Target]
		if atk != nil && def == nil {
			// #9673: the bot's own battle (attack_battle.go).
			if b := st.bf[ap.Target]; b != nil && isType(b, "battle") {
				v, reason, ok := p.battleAttack(st, moves[i], atk, home, push, secured, keepHome, bodies)
				if ok && (best < 0 || v > bestVal) {
					best, bestVal, bestReason = i, v, reason
				}
				continue
			}
			// An opponent's planeswalker (attack_walker.go).
			v, reason, ok := p.walkerAttack(st, moves[i], atk, home, push, secured, keepHome, bodies)
			if ok && (best < 0 || v > bestVal) {
				best, bestVal, bestReason = i, v, reason
			}
			// #7611: sent as a bounce-off is (attack_walker_bounce.go).
			if ok && v > 0 && (free < 0 || v > freeVal) {
				if _, bounce := p.walkerBounceOff(st, moves[i], atk, st.bf[ap.Target]); bounce {
					free, freeVal, freeReason = i, v, reason+", nothing to lose"
				}
			}
			continue
		}
		if atk == nil || def == nil {
			continue
		}
		if secured[ap.Target] || def.NoDamage {
			// locked_life.go: no damage reaches a seat with protection
			// from everything.
			continue
		}
		// look25 (lifelink_starve.go): a kill that needs a lifelink
		// blocker left with nothing to block doesn't send it a body.
		if push[ap.Target] && p.feedsStarvedKill(st, def, atk) {
			continue
		}
		// #6985: a runaway leader is priced even while a seat is open.
		pressed := false
		// #8370 (damage_doubler.go): and a seat the bot's own doubler chose.
		if !push[ap.Target] && blockedWhileOpen(st, open, atk, ap.Target) && !p.ownDoublerChose(st, ap.Target) {
			if ap.Target != p.runawayLeader(st, moves) || !survivesEveryBlocker(st, ap.Target, atk) {
				continue
			}
			pressed = true
		}
		// #8699: an attack trigger whose copy deals damage as it enters is
		// priced against its keepValue instead (attack_copy_entry.go).
		// #8300: or an attacker a free attack trigger untaps
		// (attack_untap_trigger.go).
		if keepHome > 0 && bodies <= keepHome && !hasKeyword(atk, "vigilance") && !push[ap.Target] && p.copyEntryValue(st, atk) <= 0 && !p.untapsAsItAttacks(st, atk) {
			continue
		}
		declared, declaredPower := declaredAgainst(st, ap.Target, p.cfg.FocusNeedsValue)
		v, reason := p.attackValue(st, atk, def, declared, declaredPower)
		// #7351: the attacker's own hit triggers, where it connects
		// (attack_hit_triggers.go).
		hit := p.hitTriggerValue(st, atk, reason)
		// #9967: no damage connects into a seen fog (seen_fog_attack.go).
		fogged := !push[ap.Target] && p.foggedAttack(st, ap.Target)
		if fogged {
			v, hit = min(v, 0), 0
			reason += foggedAttackNote
		}
		// #7644: a creature at home turns it face up (face_up_tapper.go).
		faceUp := p.faceUpAttackGain(st, atk, reason)
		if pressed {
			reason += " (runaway leader)"
		}
		// ADR 0080 / #1063: the CR 508.1h attack tax. The enumerator
		// has already dropped every attack this seat cannot pay for,
		// so what is left to decide is whether the attack is WORTH
		// the mana — a 1/1 into Ghostly Prison spends the turn's two
		// lands for two damage, and the bot should usually pass.
		//
		// Read off MoveCost.Mana rather than re-derived: a policy may
		// not import internal/game (ADR 0033 §3), and the tax is
		// nowhere else on the wire.
		if tax := attackTaxValue(moves[i]); tax > 0 {
			v -= float64(tax) * p.cfg.AttackTaxPenalty
			reason += fmt.Sprintf(" (pays %d)", tax)
			// #8101: and the held removal the tax strands
			// (attack_tax_held.go).
			if !push[ap.Target] {
				if k, name := p.attackTaxHeldCost(st, moves[i]); k > 0 {
					v -= k
					reason += fmt.Sprintf(" (spends the mana held for %s −%.2f)", name, k)
				}
			}
		}
		if push[ap.Target] && p.cfg.PushByKill {
			// #6726: priced by what it adds to the kill (push_value.go).
			v = p.pushAttackValue(st, atk, ap.Target) - float64(attackTaxValue(moves[i]))*p.cfg.AttackTaxPenalty
			reason = "all-in for the kill"
			// #8733: one the kill doesn't need, less the bonus and with
			// its home charges (push_spares.go).
			if p.pushSpare(st, def, atk, spares) {
				v, reason = p.pushSpareValue(st, home, atk, v)
			}
		} else if push[ap.Target] {
			v += p.cfg.LethalBonus
			reason = "all-in for the kill"
		} else if !fogged && (p.cfg.ThreatWeightedAttacks || p.cfg.SpreadAttacks) && !strings.HasPrefix(reason, "lethal") && !p.blockedOutright(reason) {
			// #3615: the damage is worth what it does to the table.
			f := 1.0
			if p.cfg.ThreatWeightedAttacks {
				if f = st.threatDamageScale(ap.Target); f != 1 {
					reason += fmt.Sprintf(" (threat ×%.2f)", f)
				}
			}
			// #7943: and less at a seat the table already hit this
			// round (attack_spread.go).
			if s := p.spreadScale(st, ap.Target); s != 1 {
				f *= s
				reason += fmt.Sprintf(" (hit this round ×%.2f)", s)
			}
			if f != 1 {
				v += float64(combatPower(atk)*p.attackDamageFactor(st, ap.Target)) * p.cfg.DamageToOpponent * (f - 1)
			}
		}
		// #7225: a hit on the monarch or the initiative takes it
		// (crown_attack.go).
		if !push[ap.Target] && !fogged {
			if c, why := p.crownStealValue(st, atk, def, reason); c > 0 {
				v += c
				reason += why
			}
			if hit > 0 {
				v += hit
				reason += fmt.Sprintf(" (hit triggers %+.2f)", hit)
			}
		}
		if !push[ap.Target] {
			if faceUp > 0 {
				v += faceUp
				reason += fmt.Sprintf(" (turned face up %+.2f)", faceUp)
			}
		}
		// #8551: a commander's focus is the seat carrying its damage
		// (commander_track.go).
		seatFocus := focus
		if s := p.commanderTrackSeat(st, atk, focus); s != "" {
			seatFocus = s
		}
		if ap.Target == seatFocus && !fogged && p.focusApplies(v) && !(push[ap.Target] && p.cfg.PushByKill && p.cfg.PushLeastPower) &&
			!(untaxed[ap.Attacker] && attackTaxValue(moves[i]) > 0) {
			fb := p.focusBonus(atk)
			// #7943: the focus is spread as its damage is, short of a
			// kill (attack_spread.go).
			if !push[ap.Target] && !strings.HasPrefix(reason, "lethal") {
				fb *= p.spreadScale(st, ap.Target)
			}
			v += fb
			reason += " (focus)"
		}
		// #6609: damage that brings the seat within next turn's kill.
		if !push[ap.Target] && !fogged {
			if k, why := p.nextKillValue(st, atk, def, available); k > 0 {
				v += k
				reason += why
			}
			// #8551: and the hits its damage already there saves
			// (commander_track.go).
			if k, why := p.commanderTrackValue(st, atk, def); k > 0 {
				v += k
				reason += why
			}
		}
		// #6795: an attack that bounces off a blocker, priced by its
		// attack triggers and, vigilant, by its lack of downside
		// (attack_bounce_off.go).
		bounce := false
		if !push[ap.Target] {
			if t := p.attackTriggerValue(st, atk, ap.Target); t != 0 {
				v += t
				reason += fmt.Sprintf(" (attack triggers %+.2f)", t)
			}
			var bv float64
			var why string
			if bv, why, bounce = p.bounceOffValue(st, moves[i], atk, def, declared); bounce {
				v += bv
				reason += why
			}
		}
		// #6608: last, so it weighs the whole attack price.
		if !push[ap.Target] {
			if k := p.keepValue(st, home, atk); k > 0 {
				v -= k
				reason += fmt.Sprintf(" (needed at home −%.2f)", k)
			}
			// #7191: the casts its mana pays for (attack_cast_mana.go).
			if k := p.castManaCost(st, []*protocol.CardView{atk}); k > 0 {
				v -= k
				reason += fmt.Sprintf(" (its mana −%.2f)", k)
			}
		}
		if best < 0 || v > bestVal {
			best, bestVal, bestReason = i, v, reason
		}
		if v > 0 && (free < 0 || v > freeVal) {
			if p.freeAttack(st, moves[i]) {
				free, freeVal, freeReason = i, v, reason+", free damage"
			} else if bounce && p.bounceOffSafe(st, moves[i], atk) {
				free, freeVal, freeReason = i, v, reason+", nothing to lose"
			}
		}
		// ADR 0130 §9: the twin that exerts this attacker, taken when
		// the exert's gain is worth more than its cost (exert.go).
		if !p.cfg.PriceExert {
			continue
		}
		twin := exertTwin(moves, ap)
		if twin < 0 {
			continue
		}
		ev, ereason := p.exertTwinValue(st, atk, def, declared, declaredPower, push[ap.Target], focus)
		if tax := attackTaxValue(moves[twin]); tax > 0 {
			ev -= float64(tax) * p.cfg.AttackTaxPenalty
		}
		if push[ap.Target] {
			ev += p.cfg.LethalBonus
			ereason = "all-in for the kill, exerted"
		}
		if ap.Target == focus && p.focusApplies(ev) {
			ev += p.focusBonus(atk)
			ereason += " (focus)"
		}
		if ev > bestVal {
			best, bestVal, bestReason = twin, ev, ereason
		}
	}
	if best >= 0 && bestVal > p.cfg.PassThreshold {
		d := aiseat.Decision{
			Index:  best,
			Reason: fmt.Sprintf("attack: %s (+%.2f)", bestReason, bestVal),
		}
		if !push[decode[attackParams](moves[best].Params).Target] {
			d = p.redirectToUltimate(st, moves, d)
		}
		return d, true
	}
	// #6640: no one attacker is worth sending alone, but a swing
	// of several may be (attack_wide.go).
	if wideOK {
		if wp := p.planWide(st, moves, false); wp != nil {
			if i, why, ok := p.wideAttack(st, moves, wp); ok {
				return aiseat.Decision{Index: i, Reason: why}, true
			}
		}
	}
	if free >= 0 {
		return aiseat.Decision{
			Index:  free,
			Reason: fmt.Sprintf("attack: %s (+%.2f)", freeReason, freeVal),
		}, true
	}
	return aiseat.Decision{}, false
}

// focusApplies reports whether an attack valued at v earns FocusBonus.
// With Config.FocusNeedsValue on (#2675) only a positive attack does:
// the bonus is pressure on the seat the rotation settled on, and an
// attack that deals nothing, or that the defender blocks at a profit,
// puts no pressure on anyone. A 0/1 Plant into a 2/4 was +1.00.
func (p *Policy) focusApplies(v float64) bool {
	return !p.cfg.FocusNeedsValue || v > 0
}

// opposingCreatures counts the untapped creatures every opponent
// controls — the crack-back the bot is deciding whether to expose
// itself to.
func (p *Policy) opposingCreatures(st *state) int {
	n := 0
	for _, e := range st.opps {
		n += e.UntappedCreatures
	}
	return n
}

// declaredAgainst counts this seat's creatures already attacking a
// defender, and the damage they carry. Outnumbering blockers creates
// damage opportunities, but the defender still chooses which attackers
// to block; these counts do not reserve blocks for earlier attackers.
//
// With powered set (Config.FocusNeedsValue, #2675) an attacker with no
// power is not counted: it deals no damage, so the defender need not
// spend a blocker on it, and five 0/1 Plants do not make the next
// attacker unblockable.
func declaredAgainst(st *state, defender string, powered bool) (count, power int) {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if powered && combatPower(c) <= 0 {
			continue
		}
		// #8521 (teams_play.go): at a team table the team's attackers at
		// the defending team, one pool of blockers.
		if st.ourAttacker(c) && st.atTeamOf(c.AttackingTarget, defender) {
			count++
			power += combatPower(c)
		}
	}
	return count, power
}

// defenderBlockers lists a seat's untapped creatures — everything it
// could put in front of an attacker. At a team table that is its
// teammate's too: the defending team blocks together, any of its
// creatures in front of an attacker at either defending player (CR
// 805.10d, teams.go).
func defenderBlockers(st *state, seat string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if (c.Controller == seat || st.shareTeam(c.Controller, seat)) && isCreature(c) && !c.Tapped {
			out = append(out, c)
		}
	}
	return out
}

// lethalPush asks the question a creature-at-a-time planner cannot:
// if everything swung at once, would this seat survive it?
//
// Without it two low-life bots sit across an even board forever. Each
// individual attack is unprofitable — the defender blocks it, and at
// two life the damage a block saves them is worth more than any
// creature — so neither ever declares the first attacker, and a game
// that should end on turn 20 grinds to a library-out. The defender
// can only block as many attackers as it has creatures, and the
// overflow is what kills; that is a property of the whole attack, not
// of any one creature in it.
func (p *Policy) lethalPush(st *state, def *SeatEval) bool {
	return p.lethalPushAs(st, def, nil)
}

// lethalPushNow is lethalPush, remembered while st shares its pushes.
func (p *Policy) lethalPushNow(st *state, def *SeatEval) bool {
	s := st.pushes
	if s == nil || s.owner != st || s.view != st.view {
		return p.lethalPush(st, def)
	}
	kills, ok := s.kills[def.ID]
	if !ok {
		kills = p.lethalPush(st, def)
		s.kills[def.ID] = kills
	}
	return kills
}

// pushShare is lethalPushNow's answers per seat, for the state and view
// they were asked on: a copy of the state does not read them.
type pushShare struct {
	owner *state
	view  *protocol.GameView
	kills map[string]bool
}

// sharePushes has lethalPushNow remember its answers until the function it
// returns is called (#7962). A caller that prices one grant on every host in
// turn changes nothing the push reads in between, and on a board that already
// kills a seat the push was most of the price.
func (st *state) sharePushes() (done func()) {
	was := st.pushes
	st.pushes = &pushShare{owner: st, view: st.view, kills: map[string]bool{}}
	return func() { st.pushes = was }
}

// lethalPushAs is lethalPush with `as` standing in for the bot's creature
// of the same instance ID (a flip that pumps it, face_up_pump.go). A nil
// `as` is the board as it is.
func (p *Policy) lethalPushAs(st *state, def *SeatEval, as *protocol.CardView) bool {
	return p.lethalPushFrom(st, def, as, p.cfg.PushStarvesLifelink)
}

// lethalPushFrom is lethalPushAs, trying the swing without the attackers
// a lifelink blocker could block when starve is set (lifelink_starve.go).
func (p *Policy) lethalPushFrom(st *state, def *SeatEval, as *protocol.CardView, starve bool) bool {
	if def.Life <= 0 || def.NoDamage {
		return false
	}
	// #9262 (seen_fog.go): a fog the bot has seen in def's hand.
	if p.cfg.AttackReadsSeenFog && st.seenFog(def.ID) {
		return false
	}
	blockers := defenderBlockers(st, def.ID)
	// #9457 (seen_attack.go): and a flash creature seen in def's hand.
	if p.cfg.AttackReadsSeenFlash {
		blockers = append(blockers, st.seenFlashBlockers(def.ID)...)
	}
	// The swing is what is already committed to this seat plus
	// everything still able to join it. elsewhere is the team's attackers
	// at def's teammate (#8521): they take the same life but no commander
	// damage or poison from def.
	var attackers, elsewhere []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		// The stand-in is read for whether it can join too: a pump that
		// grants haste lets a summoning-sick creature swing (#4302).
		if as != nil && as.InstanceID == c.InstanceID {
			c = as
		}
		committed := c.AttackingTarget == def.ID
		joinable := c.AttackingTarget == "" && !c.Tapped && !c.SummoningSick && !hasKeyword(c, "defender")
		if joinable && !st.offeredAttack(p.cfg, def.ID, c.InstanceID) {
			joinable = false
		}
		if committed || joinable {
			attackers = append(attackers, c)
		} else if st.atTeamOf(c.AttackingTarget, def.ID) {
			// #8521 (teams_play.go): at def's teammate, off one life.
			elsewhere = append(elsewhere, c)
		}
	}

	// #6723: a "whenever you attack" row's tokens join the swing
	// (attack_tokens.go).
	if p.cfg.AttackTokensInKill && len(attackers) > 0 {
		attackers = append(attackers, st.attackTokens(def.ID)...)
		// #6723: Adeline's power counts the tokens the attack makes.
		if p.cfg.ProtectionEvasion {
			attackers = grownByAttackTokens(attackers, st.attackTokensMade())
		}
	}
	// #7205: and an attacker's own (self_attack_tokens.go).
	if p.cfg.SelfAttackTokensInKill {
		attackers = append(attackers, st.selfAttackTokens(def.ID, attackers)...)
	}
	// #7121: only the attackers the bot's mana pays the seat's attack
	// tax for (kill_tax.go). The pumps below read the same open mana; a
	// seat with both a tax and a pump row is rare, and the trim comes
	// first so the pumps never pump an attacker that cannot go.
	attackers = p.payableSwing(st, def.ID, attackers, p.spareMana(st))
	unpumped := attackers
	// #7058: the activated team pumps its open mana pays for
	// (activated_pumps_kill.go).
	attackers = st.withActivatedPumps(attackers)
	// #8521 (teams_play.go): and the teammate's, declared or still able
	// to join the team's one attack (CR 805.10b).
	if st.teamPlay() {
		for i := range st.view.Battlefield.Cards {
			if c := &st.view.Battlefield.Cards[i]; st.mate(c.Controller) && isCreature(c) {
				switch {
				case c.AttackingTarget == def.ID:
					attackers = append(attackers, c)
				case st.atTeamOf(c.AttackingTarget, def.ID):
					elsewhere = append(elsewhere, c)
				}
			}
		}
		attackers = append(attackers, st.mateSwing()...)
	}
	// #9457 (seen_attack.go): less what def's seen instant removal takes.
	if p.cfg.AttackReadsSeenRemoval {
		attackers = st.withoutSeenRemovalTargets(def.ID, attackers)
	}
	// #9101: and with each attacker's own pump the mana pays for
	// (self_pumps.go): the swing kills when any one of them does.
	swings := st.selfPumpSwings(attackers)
	// #6728: commander damage and poison kill a seat this turn too
	// (kill_tracks.go), whatever its life.
	for _, sw := range swings {
		if p.trackKill(st, def, sw) {
			return true
		}
	}
	// ADR 0057 Decision 6: damage can't finish a seat whose life
	// can't make it lose, so an all-in swing at it is never lethal.
	if def.CantLoseLife {
		return false
	}
	for _, sw := range swings {
		sw = slices.Concat(sw, elsewhere)
		dealt := func(set []*protocol.CardView) int { return unblockedPower(st, def.ID, set, blockers) }
		if p.cfg.SearchLethal {
			// #6610: double strike and protection count (lethal_search.go).
			dealt = func(set []*protocol.CardView) int { return lethalCombat(st, def.ID, set, blockers) }
		}
		// bot315: less the defender's own attack-count life gain
		// (push_punisher_gain.go).
		if through := dealt(sw); through >= def.Life && !p.pushGainShort(st, def, sw, through, dealt) {
			return true
		}
	}
	// look42 (push_pings.go): and with the pings the open mana pays for.
	if p.pushPingsKill(st, def, unpumped, elsewhere, blockers) {
		return true
	}
	// look25 (lifelink_starve.go): the kill without the attackers that
	// hand a lifelink blocker its block.
	if starve && p.cfg.SearchLethal {
		for _, sw := range swings {
			if starved, ok := starveLifelink(st, def.ID, sw, blockers); ok && lethalCombat(st, def.ID, slices.Concat(starved, elsewhere), blockers) >= def.Life {
				return true
			}
		}
	}
	return false
}

// unblockedPower is the damage that connects when the defender blocks
// as well as it can: each blocker stops at most one attacker, and only
// an attacker it could legally block (couldBlock).
//
// The defender stops the biggest threats it is ABLE to stop. That is a
// matching, not a count, and #1261 is what counting got wrong: the old
// model let every untapped creature stand in front of any attacker, so
// 22 attackers into 22 defenders connected for nothing even when seven
// of the attackers were Drakes and five of the defenders could fly. A
// Bear cannot block a Drake. Two heuristic seats sat behind exactly
// that board, each with lethal on it, until the turn budget ran out.
//
// Greedy over attackers by power, keeping one only if the blocks
// chosen so far can be re-matched to make room for it (Kuhn's
// augmenting path). With the weight on the attacker side alone this
// is exact — the blockable sets form a transversal matroid, where
// greedy by weight is optimal — so the answer is the defender's true
// best, never a guess in either direction. Boards are a few dozen
// creatures a side, so the cubic worst case is nothing.
//
// Trample (#1504): a blocked trampler still connects for whatever its
// blockers do not absorb (CR 702.19b), and a matching that counts it
// as stopped never sees a one-Wurm edge — a Bear in front of a 7/7 is
// 5 to the face, every turn. When the swing has a trampler, the answer
// is the larger of two lower bounds: the matching's (every block holds
// in full, which a blocked trampler's overflow can only add to) and
// trampleBound's (the overflow, with the defender's blocks relaxed so
// that it can only be undercounted). Both are lower bounds on the
// defender's true best, so their maximum is too, and a swing without a
// trampler never computes the second.
//
// Still deliberately simple about the rest of combat: menace is read
// only where it leaves a single eligible blocker (Config.MenaceBlocks,
// matchBlocks); two blockers on one menace attacker would only make
// the defender's job harder, and damage prevention is not modelled, so
// it errs toward "not lethal" wherever it errs.
func unblockedPower(st *state, defender string, attackers, blockers []*protocol.CardView) int {
	return st.unblockedMemo(defender, attackers, blockers)
}

// unblockedPowerNow is unblockedPower, asked afresh.
func unblockedPowerNow(st *state, defender string, attackers, blockers []*protocol.CardView) int {
	through, _ := matchBlocks(st.menaceBlocks, attackers, blockers, func(a, b *protocol.CardView) bool {
		return couldBlock(st, defender, a, b)
	})
	for _, a := range attackers {
		if hasKeyword(a, "trample") && combatPower(a) > 0 {
			through = max(through, trampleBound(st, defender, attackers, blockers))
			break
		}
	}
	// #6610: what the blocked team deals on (reflected_damage.go).
	through = max(through, reflectedBound(st, defender, attackers, blockers))
	// judged106: what the blocked attackers' deaths drain
	// (attack_death_drains.go).
	through = max(through, deathDrainBound(st, defender, attackers, blockers))
	// #6727: a lifelink blocker's gain (lifelink_blocks.go). #8233: what
	// a free outlet gains it (sacrifice_gain_blocks.go).
	return netOfSacrificeGain(st, defender, netOfLifelink(st, defender, through, attackers, blockers))
}

// matchBlocks is unblockedPower's matching with the edge test as a
// parameter, so the two-turn race (race.go) can ask the same question
// about a narrower set of blocks — the ones a blocker survives, or the
// ones that hold a trampler in full. It returns the power that goes
// unblocked and, per attacker, the index of the blocker stopping it
// (-1 when none does).
func matchBlocks(menace bool, attackers, blockers []*protocol.CardView, can func(a, b *protocol.CardView) bool) (int, []int) {
	edges := make([][]int, len(attackers))
	for ai, a := range attackers {
		for bi, b := range blockers {
			if can(a, b) {
				edges[ai] = append(edges[ai], bi)
			}
		}
	}
	if menace {
		// CR 702.111b: a menace attacker can't be blocked except by two
		// or more creatures. One that fewer than two of these blockers
		// could block goes through (Config.MenaceBlocks, #6610).
		for ai, a := range attackers {
			if len(edges[ai]) < 2 && hasKeyword(a, "menace") {
				edges[ai] = nil
			}
		}
	}
	blockerOf := make([]int, len(blockers)) // blocker index → attacker it stops, or -1
	for i := range blockerOf {
		blockerOf[i] = -1
	}
	var augment func(ai int, seen []bool) bool
	augment = func(ai int, seen []bool) bool {
		for _, bi := range edges[ai] {
			if seen[bi] {
				continue
			}
			seen[bi] = true
			if blockerOf[bi] < 0 || augment(blockerOf[bi], seen) {
				blockerOf[bi] = ai
				return true
			}
		}
		return false
	}
	through := 0
	seen := make([]bool, len(blockers))
	for _, ai := range byPower(attackers) {
		clear(seen)
		if !augment(ai, seen) {
			through += combatPower(attackers[ai])
		}
	}
	stoppedBy := make([]int, len(attackers))
	for i := range stoppedBy {
		stoppedBy[i] = -1
	}
	for bi, ai := range blockerOf {
		if ai >= 0 {
			stoppedBy[ai] = bi
		}
	}
	return through, stoppedBy
}

// byPower is the attackers' indexes, biggest threat first; stable, so
// equal powers keep board order and no answer depends on a sort's whim.
func byPower(attackers []*protocol.CardView) []int {
	order := make([]int, len(attackers))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return combatPower(attackers[order[i]]) > combatPower(attackers[order[j]])
	})
	return order
}

// attackValue prices one attacker against one defending seat. The
// model is deliberately shallow: what does the defender's best block
// do to this creature, and is the damage worth it.
//
// With Config.GangAwareAttacks off the best block is the best single
// block. With it on (#2690) the defender may also block with any group
// of its free blockers, and does when the group kills the attacker for
// less than it is worth (gangJoin): Y'shtola and a Soldier on a 3/3
// commander kill it and lose the Soldier, and neither kills it alone.
// A commander attacker that dies also costs its next cast's tax.
func (p *Policy) attackValue(st *state, atk *protocol.CardView, def *SeatEval, declared, declaredPower int) (float64, string) {
	// #7499 (attack_sweep.go): the creatures its own attack trigger kills.
	defenders, swept := p.ownSweep(st, def.ID, st.attackingSeat(def.ID), []*protocol.CardView{atk})
	// #7638 (attack_own_pump.go): and the pump it sets off.
	up, pumpGain := p.ownPumpedAttack(st, atk)
	v, reason := p.attackValueOf(st, up, def, defenders, declared, declaredPower)
	if pumpGain > 0 {
		v += pumpGain
		reason += ownPumpReason(pumpGain)
	}
	if swept > 0 {
		v += swept
		reason += fmt.Sprintf("%s%+.2f)", sweepNote, swept)
	}
	// #6868 (attack_ping_price.go): Hellrider's ping lands whatever blocks.
	if ping, _ := p.pingPrice(st, def, []*protocol.CardView{atk}); ping > 0 {
		v += ping
	}
	return v, reason
}

// attackValueOf is attackValue without the attacker's pings and sweep,
// against the defender's untapped creatures in defenders.
func (p *Policy) attackValueOf(st *state, atk *protocol.CardView, def *SeatEval, defenders []*protocol.CardView, declared, declaredPower int) (float64, string) {
	// #8370 (damage_doubler.go): a Sawhorn Nemesis that chose the seat.
	dbl := p.attackDamageFactor(st, def.ID)
	power := combatPower(atk) * dbl
	damage := float64(power) * p.cfg.DamageToOpponent
	if hasKeyword(atk, "lifelink") && st.myEval != nil {
		damage += float64(power) * st.w.MarginalLife(st.myEval.Life)
	}

	// The defender's untapped creatures that could legally block THIS
	// attacker are their answer. A tapped board, or a ground board
	// against a flier, is an open door.
	var blockers []*protocol.CardView
	for _, c := range defenders {
		if couldBlock(st, def.ID, atk, c) {
			blockers = append(blockers, c)
		}
	}
	// #7630: one creature cannot block a menace attacker (attack_menace.go).
	blockers = p.blockersForMenace(atk, blockers)
	// Earlier attackers can draw blocks, but do not reserve them. With
	// PriceOutnumberLoss, a defender that kills THIS attacker for free
	// still gets that choice even when attackers outnumber blockers.
	free := len(blockers) - declared
	// #8501 (attack_gang_declared.go): only the declared attackers these
	// blockers could stop draw them.
	var blockable []*protocol.CardView
	if p.cfg.AttackGangPastDeclared {
		blockable = blockableDeclared(st, def.ID, atk, blockers, p.cfg.FocusNeedsValue)
		if len(blockable) > declared {
			// A caller that prices the attacker as if fewer were declared
			// (the extra combat's swing) keeps its count.
			blockable = blockable[:declared]
		}
		free = len(blockers) - len(blockable)
	}
	// #10003 (attack_exchange_amps.go): who a block kills, with the
	// damage amplifiers on both creatures.
	amps := p.attackExchangeAmps(st, def.ID)
	exposed := false
	if free <= 0 && p.cfg.PriceOutnumberLoss {
		for _, b := range blockers {
			ax, bx := amps.pair(st, atk, b)
			if bk, ak := st.soloExchange(ax, bx, p.cfg.AttackStrikeOrder); bk && !ak {
				exposed = true
				break
			} else if bk && p.tradeExposes(st, atk, b) {
				// #7851 (attack_outnumber_trade.go): a trade it takes.
				exposed = true
				break
			}
		}
	}
	// #8317 (held_steals.go): a Sower holding a card is worth a block.
	if free <= 0 && !exposed {
		exposed = p.holderExposed(st, atk, blockers)
	}
	// #8501: a gang that kills it is worth letting a declared one by.
	if free <= 0 && !exposed && p.cfg.AttackGangPastDeclared {
		killed := st.w.CombatValue(atk) + p.commanderDeath(st, atk)
		if p.cfg.AttackKeepsBlockers {
			killed = max(st.w.CombatValue(atk), st.permanentValue(atk)) + p.commanderDeath(st, atk)
		}
		if g, ok := p.gangPastDeclared(st, atk, def, blockers, blockable, free, killed); ok && g > 0 {
			exposed = true
		}
	}
	if free <= 0 && !exposed {
		if (declaredPower+combatPower(atk))*dbl >= def.Life && !(p.cfg.ReadLockedLife && def.CantLoseLife) {
			return damage + p.cfg.LethalBonus, "lethal, unblockable"
		}
		if len(blockers) == 0 {
			return damage, "undefended"
		}
		return damage, "outnumbers their blockers"
	}

	// What the defender gains by killing the attacker.
	killed := st.w.CombatValue(atk) + p.commanderDeath(st, atk)
	if p.cfg.AttackKeepsBlockers {
		// #6608: an engine (Zulaport Cutthroat) is lost at its board
		// value, not its body.
		killed = max(st.w.CombatValue(atk), st.permanentValue(atk)) + p.commanderDeath(st, atk)
	}
	// #6609: what my death triggers pay for it (attack_blocks.go).
	killed -= p.attackerDeathValue(st, atk)
	// #8317 (held_steals.go): and the card a holder of the bot's holds.
	killed += st.ownHeldValue(p.cfg, atk)

	// The defender blocks with whichever creature profits them most.
	worst := 0.0
	blockGain := func(b *protocol.CardView) float64 {
		gain := 0.0
		ax, bx := amps.pair(st, atk, b)
		blockerKills, attackerKills := st.soloExchange(ax, bx, p.cfg.AttackStrikeOrder)
		// #10066 (attack_defender_grant.go): a grant the defender can
		// give b after blocks saves it.
		if attackerKills && p.defenderGrantSaves(st, def, atk, b) {
			attackerKills = false
		}
		if blockerKills {
			gain += killed
		}
		if attackerKills {
			gain -= p.tradedBlockerLoss(st, b, p.defenderBlockerLoss(st, b))
		}
		// …and the damage the block saves them: all of it, with
		// Config.AttackFreeBlocks, when the blocker lives
		// (attack_blocks.go).
		return gain + p.freeBlockSaves(damage, float64(power)*st.w.MarginalLife(def.Life), attackerKills)
	}
	// #8362 look-ahead (attack_trick.go): the best block with a pump on
	// the blocker, for a defender that holds one.
	pumped := 0.0
	for _, b := range blockers {
		// #10067 (attack_cast_pump.go): its own cast trigger's pump.
		b = p.castPumped(st, b, def)
		gain := blockGain(b)
		if gain > worst {
			worst = gain
		}
		if pb := p.trickPumped(st, atk, b, def); pb != nil {
			gain = max(gain, blockGain(pb))
		}
		pumped = max(pumped, gain)
	}
	if pumped > worst {
		worst += p.attackTrickShare(def) * (pumped - worst)
	}
	reason := "blocked at a loss"
	if p.cfg.GangAwareAttacks && free >= 2 {
		// The cheapest group that kills it, from blockers the declared
		// attackers leave free.
		worth := st.w.CombatValue(atk)
		if p.cfg.AttackGangFullWorth {
			// #7611: the same worth the gain below counts.
			worth = killed
		}
		if join, ok := st.gangJoinUnder(atk, nil, blockers, worth); ok && len(join) >= 2 && len(join) <= free {
			gang := make([]*protocol.CardView, 0, len(join))
			for _, i := range join {
				gang = append(gang, blockers[i])
			}
			gain := killed - st.lossValue(atk, gang) + float64(power)*st.w.MarginalLife(def.Life)
			if gain > worst {
				worst, reason = gain, "gang-blocked at a loss"
			}
		}
	}
	// #8501: a gang that takes blockers the declared attackers draw.
	if g, ok := p.gangPastDeclared(st, atk, def, blockers, blockable, free, killed); ok && g > worst {
		worst, reason = g, "gang-blocked at a loss"
	}
	if worst <= 0 {
		// Nothing they can do about it profitably.
		return damage, "blockers can't profit"
	}
	return damage - worst, reason
}

// commanderDeath is what the bot loses beyond the body when its
// commander dies in combat (#2690, Config.GangAwareAttacks): the next
// cast costs {2} more, priced as the board evaluation
// prices each cast already made, Weights.CommanderTax. With
// Config.AttackChargesCommanderRecast (#8815) that is one for this death
// and one for each cast already made, which the recast pays again, as
// attackerWorth prices it. Zero for any other creature, and with the
// knob off.
func (p *Policy) commanderDeath(st *state, atk *protocol.CardView) float64 {
	if !p.cfg.GangAwareAttacks || !atk.IsCommander {
		return 0
	}
	if p.cfg.AttackChargesCommanderRecast && st != nil {
		return p.cfg.Weights.CommanderTax * float64(1+st.commanderCastsOf(atk))
	}
	return p.cfg.Weights.CommanderTax
}

// attackTaxValue is what this attack move charges at CR 508.1h, as a
// mana value. Zero for every move at a table with no attack tax on it,
// which is the overwhelming majority (ADR 0080, #1063).
//
// The X is zero because an attack tax never carries {X}: a card whose
// price scales renders the count as a generic number before the cost
// string leaves the engine (Sphere of Safety's "{3}"), for exactly
// this reason — a declaration has nowhere to announce an X.
func attackTaxValue(mv legal.Move) int {
	if mv.Cost == nil || mv.Cost.Mana == "" {
		return 0
	}
	return manaValue(mv.Cost.Mana, 0)
}

// couldBlock is the evasion check the defender has to beat. The
// enumerator already applies the real CR 509.1b test to the blocks it
// OFFERS; this is the attacker's side of the same question, where
// there is no move list to read it off, so it re-derives the
// restrictions that matter at this catalog's level. It is an estimate
// (ADR 0045 addendum Decision 17): it only ranks moves the enumerator
// has already made legal, so being wrong costs a worse attack, never
// an illegal one.
//
// `defender` is the seat the attack would hit; landwalk reads that
// seat's lands off the public view. Fear, intimidate, shadow,
// horsemanship, skulk, and restriction tokens read the same effective
// public characteristics the engine projects.
//
// The answer comes from st's pairTable when it has one (pair_table.go).
func couldBlock(st *state, defender string, atk, blk *protocol.CardView) bool {
	if st == nil || !st.pairs.reads(st) {
		return couldBlockNow(st, defender, atk, blk)
	}
	cell := st.pairs.cell(defender, atk, blk)
	if cell == nil {
		return couldBlockNow(st, defender, atk, blk)
	}
	if *cell == 0 {
		*cell = 2
		if couldBlockNow(st, defender, atk, blk) {
			*cell = 1
		}
	}
	return *cell == 1
}

// couldBlockNow is couldBlock, asked afresh.
func couldBlockNow(st *state, defender string, atk, blk *protocol.CardView) bool {
	if st != nil {
		// #10287 (equip_dry_run_cap.go): a dry run's block tests count on its meter.
		st.crackMemory.tick(nil, nil)
	}
	if hasKeyword(atk, "flying") && !hasKeyword(blk, "flying") && !hasKeyword(blk, "reach") {
		return false
	}
	if hasRestriction(blk, "cant_block") || hasRestriction(atk, "cant_be_blocked") {
		return false
	}
	if st != nil && blk != nil && st.noBlock[blk.InstanceID] {
		// #4977: priced as though a "can't block" had resolved.
		return false
	}
	if landwalkBites(st, defender, atk) {
		return false
	}
	if st != nil && st.protectionEvades && protectedFrom(atk, blk) {
		// #6723 (protection_evasion.go): CR 702.16f.
		return false
	}
	if st != nil && st.blockerBars && barredFromBlocking(atk, blk) {
		// #7550 (blocker_bars.go): "can't be blocked by creatures with
		// power 2 or less".
		return false
	}
	if st != nil && st.attackerBars && blockerBarredFrom(blk, atk) {
		// #8392 (blocker_bars.go): "can't block creatures with power 2
		// or less".
		return false
	}
	if hasKeyword(atk, "fear") && !isArtifact(blk) && !hasColor(blk, "B") {
		return false
	}
	if hasKeyword(atk, "intimidate") && !isArtifact(blk) && !sharesColor(atk, blk) {
		return false
	}
	if hasKeyword(atk, "shadow") != hasKeyword(blk, "shadow") {
		return false
	}
	if hasKeyword(atk, "horsemanship") && !hasKeyword(blk, "horsemanship") {
		return false
	}
	if hasKeyword(atk, "skulk") && powerForComparison(blk) > powerForComparison(atk) {
		return false
	}
	return true
}

func powerForComparison(c *protocol.CardView) int {
	if c.NegativePower < 0 {
		return c.NegativePower
	}
	return c.Power
}

// hasRestriction reads the server-projected restriction set. Restrictions
// are effects on a card, not keywords in its ability list.
func hasRestriction(c *protocol.CardView, want string) bool {
	return c != nil && slices.Contains(c.Restrictions, want)
}

func hasColor(c *protocol.CardView, want string) bool {
	if c == nil {
		return false
	}
	// "C" is the colourless answer of a prompt that offers it (#5650):
	// it asks whether the card has no colour at all.
	if want == colorlessAnswer {
		return len(c.Colors) == 0
	}
	return slices.Contains(c.Colors, want)
}

// colorlessAnswer is the wire letter of the colourless answer on a
// choose_color prompt (game.ColorlessChoice; this package may not import
// internal/game).
const colorlessAnswer = "C"

func sharesColor(a, b *protocol.CardView) bool {
	if a == nil || b == nil {
		return false
	}
	for _, color := range a.Colors {
		if hasColor(b, color) {
			return true
		}
	}
	return false
}

func isArtifact(c *protocol.CardView) bool { return isType(c, "artifact") }

// landwalkLand is what one landwalk keyword asks of a land (CR
// 702.14c): a land subtype, a supertype it must have (snow, legendary),
// or, for nonbasic landwalk, the absence of the basic supertype. The
// engine's own table is game/landwalk.go; this package may not import
// it (ADR 0033 §3), so the estimate keeps the tokens it knows.
var landwalkLand = []struct {
	keyword   string
	subtype   string
	supertype string
	nonbasic  bool
}{
	{"plainswalk", "plains", "", false},
	{"islandwalk", "island", "", false},
	{"swampwalk", "swamp", "", false},
	{"mountainwalk", "mountain", "", false},
	{"forestwalk", "forest", "", false},
	{"desertwalk", "desert", "", false},
	{"nonbasic landwalk", "", "", true},
	{"snow landwalk", "", "snow", false},
	{"legendary landwalk", "", "legendary", false},
	{"snow plainswalk", "plains", "snow", false},
	{"snow islandwalk", "island", "snow", false},
	{"snow swampwalk", "swamp", "snow", false},
	{"snow mountainwalk", "mountain", "snow", false},
	{"snow forestwalk", "forest", "snow", false},
}

// landwalkBites reports whether `atk` has a landwalk keyword that a
// land `defender` controls switches on, reading each land's effective
// type line from the view ("Snow Land — Island").
func landwalkBites(st *state, defender string, atk *protocol.CardView) bool {
	if !mayLandwalk(atk) {
		return false
	}
	for _, lw := range landwalkLand {
		if !hasKeyword(atk, lw.keyword) {
			continue
		}
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != defender || !isLand(c) {
				continue
			}
			left, right, _ := strings.Cut(strings.ToLower(c.TypeLine), "—")
			supers := strings.Fields(left)
			if lw.nonbasic {
				if !slices.Contains(supers, "basic") {
					return true
				}
				continue
			}
			if lw.supertype != "" && !slices.Contains(supers, lw.supertype) {
				continue
			}
			if lw.subtype == "" || slices.Contains(strings.Fields(right), lw.subtype) {
				return true
			}
		}
	}
	return false
}

// --- blocks --------------------------------------------------------

// decideBlock picks one block to declare, or reports that the bot is
// done blocking.
func (p *Policy) decideBlock(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	// #7141 (Config.BlockOwnDamageBonus): the bot's own damage bonus
	// and halving in who dies (block_own_amps.go).
	st = p.blockAmpState(st)
	// #7141 (Config.BlockReadsFlanking): blockers at -1/-1 in front of a
	// flanking attacker (block_flanking.go).
	st = p.blockFlankState(st)
	// #7477 (Config.BlockEarlyGrowth): the counters the first-strike
	// step's deaths put on an attacker (block_early_growth.go).
	st = p.earlyGrowthState(st)
	// Everything currently pointed at this seat, with whatever already
	// blocks it (#1706: a creature blocking several attackers is in
	// front of each).
	incoming := map[string]*protocol.CardView{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if st.atUs(c.AttackingTarget) {
			incoming[c.InstanceID] = c
		}
	}
	// What still connects: every unblocked attacker's power, and every
	// blocked trampler's overflow (#1548) — a chumped Wurm is still 5
	// to the face, and a seat on 4 is as dead to it as to an unblocked
	// one.
	through := 0
	for id, c := range incoming {
		// #7142 (Config.BlockToxicPoison): infect takes no life.
		through += p.lifeThrough(c, blockersOn(st, id))
	}
	life := StartingLife
	if st.myEval != nil {
		life = st.myEval.Life
	}
	// #7750 (Config.BlockIncomingAmps): under the attacker's Bloodletter
	// each point costs two (block_incoming_amps.go).
	life = p.blockLife(st, life)
	// #6791 (Config.BlockLifeGainDrains): the life the attackers'
	// lifelink drains take, whatever is blocked.
	sureDrain, pickedDrain := p.combatLifeGainDrains(st)
	life -= sureDrain
	// #6791 (Config.BlockDeathTriggers): and what the opposing death
	// triggers take as creatures die in the blocks already made
	// (block_death_triggers.go).
	deaths := p.newDeathTriggers(st)
	deathLoss, deathPicked := deaths.declared()
	life -= deathLoss
	pickedDrain += deathPicked
	// Config.BlockTargetDrains: a "target opponent loses that much" row
	// whose controller can kill the bot with it picks the bot.
	if pickedDrain > 0 && life-through-pickedDrain <= 0 {
		life -= pickedDrain
	}
	// #6791 (Config.BlockHalvingHits): Shredder's hit halves what the
	// damage leaves (block_halving.go).
	hv := p.halvingHits(st, incoming, life, through)
	through = hv.loss(0, 0)
	// #7728 (Config.BlockReadsPlayerShields): a shield already up that
	// prevents all combat damage to the bot leaves none to block for
	// (block_player_shield.go).
	shielded := p.combatShielded(st)
	if shielded {
		through = 0
	}
	// Config.BlockHeldFog (block_fog.go): lethal damage a held Fog will
	// prevent is not chumped.
	fogCovers := life-through <= 0 && p.heldCombatFog(st)
	// #7639 (Config.BlockReadsDeathDrains): an opponent's death drain
	// already on the battlefield (block_death_drains.go).
	life -= p.drainedToChump(st, life, through)
	desperate := life-through <= st.lifeBar(p.cfg.BlockChumpLife) && !fogCovers
	// #6791 (Config.BlockNextAttack): spare tokens chump when what this
	// combat leaves is inside the attackers' next swing.
	nextLethal := !desperate && !fogCovers && p.nextAttackLethal(life, through, incoming)

	// #3066 (Config.BlockSetSurvives): when finishing now would kill
	// the bot, a block after which no way of spending the free
	// creatures survives is ruled out, as long as some block on offer
	// leaves one (blockset.go).
	var set *blockSet
	if fogCovers {
		deaths = nil // no damage, no deaths
	}
	// #8231 (Config.BlockSetReadsShields): nor under a shield already up.
	if p.cfg.BlockSetSurvives && !fogCovers && !(shielded && p.cfg.BlockSetReadsShields) {
		b := newBlockSet(st, moves)
		b.life = p.blockLife(st, b.life)
		b.fsTramples = p.cfg.BlockFirstStrikeTramples
		if deaths != nil {
			b.deaths = deaths
			b.life -= sureDrain
		}
		if b.dies() {
			set = b
		}
	}
	// #7140 (Config.BlockBeforeOwnSweep): bodies my sweeper takes next.
	if !desperate && !nextLethal {
		st.blockSweep = p.ownNextSweep(st)
	}
	// #7637 (Config.BlockCountsEnterBurn): block_enter_burn.go.
	burn := st.enterBurnNextTurn()
	// #7962: from here nothing sets anything on st the prices read.
	st.readBlocks(moves)
	defer func() { st.blockReads = nil }()
	best, bestVal, bestReason, bestLead := -1, 0.0, "", 0.0
	saving, savingVal, savingReason := -1, 0.0, ""
	var cands []blockCand
	// #6701 (Config.BlockPairKills): a first pass records each
	// creature's best single block by attacker, so a double block is
	// charged what its partner would have done elsewhere.
	passes := 1
	var single map[string]map[string]float64
	if p.cfg.BlockPairKills {
		passes, single = 2, map[string]map[string]float64{}
	}
	for pass := 0; pass < passes; pass++ {
		record := passes == 2 && pass == 0
		for i := range moves {
			if moves[i].Kind != legal.KindBlock {
				continue
			}
			// #750: a block move is either one pair (declare_blocker) or
			// a whole group (declare_blockers) that is legal only
			// together, such as the two creatures a menace attacker
			// takes. Both are scored as ONE block of one attacker by the
			// creatures named, which is what they are.
			atk, adding := st.blockOffer(moves, i)
			if atk == nil || len(adding) == 0 {
				continue
			}
			// ADR 0224: a creature in a band is blocked only to survive
			// (banding.go). The first block on it stops every member.
			bandSaved := 0
			if atk.AttackBand != 0 {
				if !desperate {
					continue
				}
				if len(blockersOn(st, atk.InstanceID)) == 0 {
					bandSaved = bandDamageSaved(st, atk)
				}
			}
			// #1548: the move adds to whatever already blocks the
			// attacker, and is scored as the whole group against it, less
			// what the group without it already did. A second Ogre on a
			// Wurm one Ogre is chumping turns the chump into a kill, and
			// the Wurm's damage still kills only one of them.
			have := blockersOn(st, atk.InstanceID)
			gang := append(append(make([]*protocol.CardView, 0, len(have)), have...), adding...)
			atk = st.beforeGrowth(atk, gang)
			v := 0.0
			walker := false
			calmed, chump := 0.0, false
			reason := "trade"
			if len(adding) > 1 {
				reason = "menace block"
			}
			if len(have) > 0 {
				// Ganging up only pays if it changes the outcome: a kill,
				// fewer losses, or less trample damage over the top.
				reason = "gang block"
			}
			// #6791 (Config.BlockDeathTriggers): what the deaths this
			// block adds cost, off the life it saves.
			deathCost := deaths.added(atk, gang, deathLoss)
			rawSaved := hv.saved(atk, have, gang, p.lifeThrough(atk, have)-p.lifeThrough(atk, gang)+bandSaved)
			if wv, ok := p.walkerSaved(st, atk, have, gang); ok {
				// #6899 (Config.BlockSavesWalkers): loyalty, not life.
				if wv > 0 {
					v += wv
					walker = true
					reason = "block for my planeswalker"
				}
			} else if saved := netOfDeaths(rawSaved, deathCost, life-through <= 0); saved > 0 && !shielded {
				deathCost = 0
				if fogCovers {
					// The Fog comes only while the damage left is
					// lethal; a block that ends that is not taken.
					if life-(through-saved) > 0 {
						continue
					}
					saved = 0
				}
				sv := 0.0
				switch {
				case fogCovers:
					// No life to save: the Fog prevents it.
				case desperate && p.chumpWaitsForSwing(st, atk, gang, adding, life, through, saved):
					// #10052: kept home for a seat before my untap.
					reason = "kept home for the swing before my untap"
				case desperate:
					sv = p.desperateSaved(st, life, through, saved)
					// #7502 (Config.BlockCalmTrade).
					calmed = sv - (st.w.LifeCostValue(life, through) - st.w.LifeCostValue(life, through-saved))
					chump = len(have) == 0
					if len(have) == 0 {
						reason = "chump to survive"
					}
				case nextLethal && (allSpareTokens(adding) || p.allCashed(st, adding)) && !p.trampleChumpWaits(st, atk, have, gang):
					// #8840 (Config.BlockNextAttackTrampleWaits): not a
					// trampler's chump the token makes as well later.
					sv = p.desperateSaved(st, life, through, saved)
					reason = "chump before the next attack"
				case nextLethal && p.evasiveSwingKills(st, atk, adding, life, through):
					sv = p.desperateSaved(st, life, through, saved)
					reason = "chump: kept home it does not stop the next attack"
				case nextLethal && p.deadEitherWay(st, atk, adding, life, through, saved):
					sv = p.desperateSaved(st, life, through, saved)
					reason = "chump: the next attack kills either way"
				case p.burnNeedsLife(st, atk, burn, life, through, saved):
					sv = p.desperateSaved(st, life, through, saved)
					reason = "chump before the next turn's burn"
				case nextLethal && p.chumpsNowNotNext(st, atk, adding, life, through, saved):
					sv = p.desperateSaved(st, life, through, saved)
					reason = "chump now, not next turn"
				case nextLethal && p.chumpsBeforeUntap(st, adding, life, through, saved):
					sv = p.desperateSaved(st, life, through, saved)
					reason = "chump now: the seats before my untap swing next"
				case !nextLethal && p.spareTokenBlock(st, atk, adding, incoming, life, saved):
					sv = p.spareTokenSaved(saved)
					reason = "chump with a spare token"
				case p.halverChumpPays(hv, atk, have, gang, adding, life, saved):
					// #10137 (block_halving_chump.go).
					sv = p.desperateSaved(st, life, through, saved)
					reason = "chump: its hit halves my life"
				default:
					sv = float64(saved) * st.w.MarginalLife(life)
				}
				// #6796 (Config.BlockCommanderDamage): the commander's
				// own track, when it is the nearer.
				connects := p.blockConnects(atk, have)
				waits := p.commanderChumpWaits(st, atk, adding, gang, connects)
				if cv := p.commanderSaved(st, atk, connects, saved, waits); cv > sv {
					sv = cv
					calmed, chump = 0, false
					reason = "block for commander damage"
				}
				v += sv
			} else if rawSaved > 0 && !shielded && !fogCovers {
				// #10046: the damage the block stops pays for that much of
				// the deaths it adds. Only the rest is charged below:
				// charging all of deathCost dropped the saved damage and
				// counted the part it covered twice.
				deathCost = max(deathCost-rawSaved, 0)
			}
			if deathCost > 0 {
				// No life saved, or less than the deaths take.
				if desperate || nextLethal {
					v -= p.desperateSaved(st, life, through+deathCost, deathCost)
				} else {
					v -= float64(deathCost) * st.w.MarginalLife(life)
				}
			}
			// #9600 (Config.BlockLifelinkGain): the life my lifelink
			// blockers gain (block_lifelink_gain.go). None under a Fog.
			if g := p.blockLifelinkGain(st, atk, gang, adding, desperate); g > 0 && !fogCovers {
				// #10038: from the life the block's own saved damage leaves.
				left := through - max(p.lifeThrough(atk, have)-p.lifeThrough(atk, gang)+bandSaved, 0)
				v += p.lifelinkGainPrice(st, incoming, adding, life, max(left, 0), g, desperate)
			}
			// #7142 (Config.BlockToxicPoison): the poison counters the
			// block keeps off the bot.
			if pv := p.blockPoisonSaved(st, incoming, atk, have, gang); pv > 0 && !shielded {
				v += pv
				chump = false
				if reason == "trade" || reason == "menace block" {
					reason += " against poison"
				}
			}
			// #7226 (Config.BlockForCrown): the monarch or the
			// initiative this block keeps (crown_block.go).
			if cv := p.crownKeptValue(st, moves, incoming, atk, have, gang, adding); cv > 0 && !shielded {
				v += cv
				chump = false
				reason += ", keeps the crown"
			}
			// #7142 (Config.BlockSpareKill): a kill with no damage to
			// spare made safe against a pump or a draw.
			if sk := p.spareKillValue(st, atk, have, gang); sk > 0 {
				v += sk
				reason = "gang block, a kill with damage to spare"
			}
			kills := gangKills(atk, gang) && !gangKills(atk, have)
			if kills {
				chump = false
				v += p.tradeKillValue(st, atk)
				// #6701: the attacking player's death triggers.
				v -= p.attackerDeathCost(st, atk, deaths == nil)
				// #10154 (Config.BlockGangRemovalRisk): a member removed
				// after blocks (block_gang_removal.go).
				v -= p.gangRemovalRisk(st, atk, gang, desperate)
				if len(have) > 0 {
					reason = "gang block to kill"
				}
			}
			// #7141 (Config.BlockFreeGangKills): a step of a gang whose
			// deaths the bot's payoffs pay for (block_free_gang.go).
			if fv := p.freeGangKill(st, moves, atk, gang, adding); fv > 0 {
				v += fv
				reason = "gang block to kill, its deaths paid for"
			}
			// The attacker assigns its damage among the whole group, so
			// the group loses whichever of them that damage can kill
			// (losses), and this block costs what that adds to the loss
			// the group without it was already taking.
			//
			// #6637 (Config.GrantCombatSaves): a lone new blocker that a
			// grant the bot holds would save is not lost.
			var kept []*protocol.CardView
			if len(adding) == 1 && containsCard(p.blockLosses(st, atk, gang), adding[0]) && p.heldGrantSaves(st, atk, adding[0]) {
				kept = adding
				reason += ", saved by a grant"
			}
			v -= p.blockLossValue(st, atk, gang, kept...) - p.blockLossValue(st, atk, have)
			// #6899 (Config.BlockDeathGrowth): the counters the deaths
			// this block adds put on an opposing team. Not while the
			// bot's life is at stake: surviving this attack, or the next,
			// comes first.
			if p.cfg.BlockDeathGrowth && !desperate && !nextLethal {
				v -= p.deathGrowthCost(st, blockDeaths(st, atk, have, gang, kept))
			}
			// #7140 (Config.BlockReadsClampDeaths): the clamp on a creature
			// this block loses, and what its draws cost.
			clamp := func(have, gang, kept []*protocol.CardView) float64 {
				if fogCovers {
					return 0
				}
				before := p.blockLosses(st, atk, have)
				var dying []*protocol.CardView
				for _, c := range p.blockLosses(st, atk, gang) {
					if !containsCard(before, c) && !containsCard(kept, c) {
						dying = append(dying, c)
					}
				}
				var killed *protocol.CardView
				if gangKills(atk, gang) {
					killed = atk
				}
				left := life - through + max(p.lifeThrough(atk, have)-p.lifeThrough(atk, gang), 0)
				v := p.clampDeathValue(st, dying, killed, left)
				// #7141 (Config.BlockKillPaysBack): the attacker's own
				// death drain (block_dies_rows.go).
				if killed != nil && !gangKills(atk, have) {
					v -= p.ownDrainCost(st, killed, left)
				}
				return v
			}
			v += clamp(have, gang, kept)
			// #7140 (Config.BlockSpendsCheapest): a chump by a creature
			// that would stop other damage and live.
			if bandSaved == 0 {
				left := through - max(p.lifeThrough(atk, have)-p.lifeThrough(atk, gang), 0)
				v -= p.neededElsewhere(st, moves, atk, adding, gang, func(s int) float64 {
					if shielded {
						return 0
					}
					if desperate || nextLethal {
						return p.desperateSaved(st, life, left, s)
					}
					return float64(s) * st.w.MarginalLife(life)
				})
			}
			// #6797 (Config.BlockTradeCosts): a card traded at a
			// comfortable total, and a blocker a pump would kill.
			v -= p.cardTradeCost(st, atk, gang, have, desperate, kept...)
			// #7235 (Config.BlockFreeSurvivors): a free block is not
			// charged a trick nothing on the board shows (block_free.go).
			if !p.freeBlockSkipsTrick(st, atk, have, adding, gang) {
				v -= p.trickRisk(st, atk, gang, adding, desperate)
			}
			// #7235 (block_salvage.go): a lost blocker's worth the bot can
			// keep, and the hit triggers the block stops.
			sv, why := p.blockSalvage(st, atk, have, gang, adding, kept, desperate)
			v += sv
			reason += why
			// #6701 (Config.BlockPairKills): the first of two blockers
			// that kill the attacker together.
			// #7729 (Config.BlockGangPairKills): and the first of two
			// that join a block and complete its kill together.
			if !record && p.cfg.BlockPairKills && (len(have) == 0 || p.cfg.BlockGangPairKills) && len(adding) == 1 && bandSaved == 0 {
				pairSaved := func(s int) float64 {
					if shielded {
						return 0
					}
					if fogCovers {
						// A pair that ends the lethal sends the Fog home.
						if life-(through-s) > 0 {
							return -shieldLethalSave
						}
						return 0
					}
					if desperate {
						return p.desperateSaved(st, life, through, s)
					}
					if !nextLethal && p.spareTokenBlock(st, atk, adding, incoming, life, s) {
						return p.spareTokenSaved(s)
					}
					return float64(s) * st.w.MarginalLife(life)
				}
				pv, partner := p.pairBlockValue(st, moves, atk, have, adding[0], pairSaved, func(q *protocol.CardView) float64 {
					alt := 0.0
					for a, sv := range single[q.InstanceID] {
						if a != atk.InstanceID {
							alt = max(alt, sv)
						}
					}
					return alt
				}, func(have, pair []*protocol.CardView) float64 {
					v := clamp(have, pair, nil)
					// #8435 (Config.BlockPairTradeCosts): the trade
					// costs the partner's own block is charged when it
					// completes the pair (block_pair_costs.go).
					v -= p.pairTradeCost(st, atk, have, adding[0], pair, desperate)
					// #10154 (Config.BlockGangRemovalRisk): and the removal
					// of one of the pair after blocks.
					v -= p.gangRemovalRisk(st, atk, pair, desperate)
					// #8435 (Config.BlockPairDeathCosts): and the
					// opposing death triggers its deaths set off.
					if p.cfg.BlockPairDeathCosts && !fogCovers {
						v += p.pairDeathAdjust(st, atk, have, pair, deaths, deathLoss, life, through, desperate || nextLethal, shielded, pairSaved)
					}
					return v
				})
				if partner != nil && pv > v {
					v = pv
					chump, kills = false, false
					reason = "double block to kill, with " + partner.Name
					if len(have) > 0 {
						reason = "gang block to kill, with " + partner.Name
					}
				}
			}
			// ADR 0221 / #5375: the CR 509.1d block tax (Archangel of
			// Tithes attacking). The enumerator only offers blocks the seat
			// can still pay for, so what is left is whether this one is
			// worth its mana — priced like an attack tax, off the move's
			// MoveCost.Mana, the same weight. A chump that saves the game
			// still outweighs {1}.
			if tax := attackTaxValue(moves[i]); tax > 0 {
				v -= float64(tax) * p.cfg.AttackTaxPenalty
				reason += fmt.Sprintf(" (pays %d)", tax)
			}
			if record {
				if len(have) == 0 && len(adding) == 1 {
					if single[adding[0].InstanceID] == nil {
						single[adding[0].InstanceID] = map[string]float64{}
					}
					if old, ok := single[adding[0].InstanceID][atk.InstanceID]; !ok || v > old {
						single[adding[0].InstanceID][atk.InstanceID] = v
					}
				}
				continue
			}
			// #6899 (Config.BlockPairLeadsBest): the two halves of one
			// double block tie; the better blocker alone goes first.
			lead := 0.0
			if p.cfg.BlockPairLeadsBest && len(have) == 0 && len(adding) == 1 && single != nil {
				lead = single[adding[0].InstanceID][atk.InstanceID]
			}
			cands = append(cands, blockCand{i: i, atk: atk, adding: adding, v: v, lead: lead, reason: reason, walker: walker, calm: v - calmed, chump: chump, kills: kills})
		}
	}
	// #7139 (Config.BlockKeepsWalkerAlive): the one creature that can keep
	// a planeswalker is not spent where another will do (block_walker.go).
	if p.cfg.BlockKeepsWalkerAlive && !desperate && !nextLethal {
		chargeWalkerKeepers(cands)
	}
	// #7502 (Config.BlockCalmTrade): a chump gives way to the same
	// creatures' kill of another attacker (block_calm_trade.go).
	if desperate && set == nil {
		p.calmTrades(st, cands, life, through)
		// #7141 (Config.BlockSurvivorOverChump, block_survivor.go).
		p.survivorsOverChumps(st, cands, life, through)
	}
	for _, c := range cands {
		if best < 0 || c.v > bestVal+pairTie || c.v > bestVal-pairTie && c.lead > bestLead {
			best, bestVal, bestReason, bestLead = c.i, c.v, c.reason, c.lead
		}
	}
	if set != nil {
		if i := set.firstSaving(cands); i >= 0 {
			saving, savingVal, savingReason = cands[i].i, cands[i].v, cands[i].reason
		}
	}
	if saving >= 0 && (saving != best || bestVal <= 0) {
		// Finishing now dies, and the best-scored block either leaves
		// no way to live or is not worth declaring on its own. This one
		// leaves a way: the best-scored such block, whatever its score.
		return aiseat.Decision{
			Index:  saving,
			Reason: fmt.Sprintf("block: %s, a set that survives (%+.2f)", savingReason, savingVal),
		}, true
	}
	if best >= 0 && bestVal > 0 {
		return aiseat.Decision{
			Index:  best,
			Reason: fmt.Sprintf("block: %s (+%.2f)", bestReason, bestVal),
		}, true
	}
	return aiseat.Decision{}, false
}

// pairTie is how close two block scores are to count as a tie for
// Config.BlockPairLeadsBest.
const pairTie = 1e-9

// desperateSaved prices the damage a desperate block saves: a flat
// DesperateDamage a point, or with Config.BlockLifeCurve (#6570) at
// least what those points are worth on the evaluation's own life curve
// (Weights.LifeCostValue) at the total this combat leaves. The flat
// price made every point alike, so at 10 life facing exactly 10, a
// 2/2 flier chumping a 1/1 Spirit (saving 1, killing the Spirit) tied
// with chumping Kokusho (saving 5): it took the Spirit, ended on 1 life
// and died to a one-point drain. On the curve the first is 3.9 and the
// second 15.6, because the points that keep a seat off 1 life are worth
// more than the points that keep it off 6.
func (p *Policy) desperateSaved(st *state, life, through, saved int) float64 {
	v := float64(saved) * p.cfg.DesperateDamage
	if p.cfg.BlockLifeCurve {
		v = max(v, st.w.LifeCostValue(life, through)-st.w.LifeCostValue(life, through-saved))
	}
	return v
}

// combatPower is the combat damage a creature assigns (CR 510.1a): its
// power, or 0 for a creature that assigns no combat damage this turn
// (ADR 0187 §4, Carrion Rats). The attack and block scorers read this
// wherever Power means "damage it deals", so a creature with the mark is
// priced as the 0-power attacker it is, and a blocker is not asked to
// stop damage that will never be assigned. Power read as a size
// (skulk's comparison, the cheaper-body tie-break) stays Power.
func combatPower(c *protocol.CardView) int {
	if c == nil || c.AssignsNoCombatDamage {
		return 0
	}
	return c.Power
}
