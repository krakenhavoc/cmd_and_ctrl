package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_wait.go is #7217's Config.ActivationsWaitOffTurn: an
// activation that costs no mana, works at instant speed and gives the bot
// nothing it can use this turn waits in the bot's own main phase.
//
// Round 11's judged22 study (#3615) found three of them taken in the
// bot's own precombat main:
//
//   - Woe Strider sacrificed an untapped Goat to scry 1 with every land
//     tapped (`judged-96a8ac2f-762-s3`). The outlet works at instant
//     speed: the Goat can chump an attacker first and be sacrificed after
//     for the same death triggers.
//   - Temple Bell tapped with every land tapped and the land drop used
//     (`judged-5822daf4-1420-s1`): the card is the same at the end step
//     before the bot's turn (ADR 0126 §5's leftover window takes it
//     there), and the opponents get theirs a turn cycle later.
//   - Bloodstained Mire cracked for a Swamp or Mountain whose mana made
//     nothing castable (`judged-af6bbc96-565-s1`): the 1 life paid on the
//     bot's own turn fed an opponent's Valgavoth.
//
// So, in the bot's own main phase with the stack empty, with the switch
// on:
//
//   - a card-flow activation (its effect only scries, surveils or draws)
//     that costs only a tap waits while the bot has no untapped mana and
//     no land to play, so a drawn card could not be used now: the end
//     step before the bot's turn takes it (ADR 0126 §5), where a row that
//     also costs life would wait for good; and one whose cost sacrifices
//     a creature waits while that creature is untapped, a blocker the bot
//     keeps (and may sacrifice once it has blocked);
//   - a fetch (a land of the bot's that sacrifices itself for lands) waits
//     unless the land it puts down untapped makes a card in hand or the
//     command zone castable that is not on offer now, or a landfall payoff
//     is on the battlefield or on offer.
//
// A waiting fetch is cracked in the end step before the bot's turn, at
// PassThreshold: the last window before it would wait again, with the
// shuffle before the bot's draw.

// ActivationsWaitOffTurn's effect clauses: a card-flow row's effect is a
// run of these sentences and nothing else.
//
// #9785 (tap_draw_wait.go): "you and target opponent each draw a card"
// (Loran of the Third Path) is card flow too. waitsOffTurn still leaves
// out every row with a target.
var cardFlowClause = regexp.MustCompile(`^(?:(?:you |each player )?(?:scry|surveil) (?:\d+|x)|(?:you |each player |you and target (?:opponent|player) each )?draws? (?:a card|\w+ cards))$`)

// cardFlowEffect reports whether row's effect, the text after its cost,
// only scries, surveils or draws.
func cardFlowEffect(row *protocol.ActivatedAbilityView) bool {
	if row == nil {
		return false
	}
	label := strings.ToLower(row.Label)
	i := strings.Index(label, ": ")
	if i < 0 {
		return false
	}
	effect := strings.TrimSpace(label[i+2:])
	effect = strings.TrimSuffix(effect, ".")
	if effect == "" {
		return false
	}
	for _, s := range strings.Split(effect, ". ") {
		for _, part := range strings.Split(strings.TrimSpace(s), ", then ") {
			if !cardFlowClause.MatchString(strings.TrimSpace(part)) {
				return false
			}
		}
	}
	return true
}

// waitsOffTurn reports whether m is an activation that waits for a later
// window under Config.ActivationsWaitOffTurn.
func (p *Policy) waitsOffTurn(st *state, moves []legal.Move, m legal.Move) bool {
	if p.decayedTokensWait(st, m) {
		// #10172 (decayed_tokens_wait.go): tokens that could neither
		// attack this turn nor ever block.
		return true
	}
	if !p.cfg.ActivationsWaitOffTurn || !st.sorcerySpeed || st.seat == nil || m.Kind != legal.KindActivate {
		return false
	}
	if c := m.Cost; c != nil && (c.Mana != "" || c.Loyalty != 0) {
		return false
	}
	ap := decode[activateParams](m.Params)
	if len(ap.Targets) > 0 {
		return false
	}
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || src.Controller != st.me || row.SorcerySpeed || row.ManaCost != "" || isType(src, "planeswalker") {
		return false
	}
	if row.Purpose != nil {
		var ps purposeSet
		ps.add(row.Purpose)
		if st.fetchRow(src, row, ps) {
			return !p.fetchNeededNow(st, moves, src, row, ps)
		}
		if p.cfg.RampCreatureWaits && st.rampCreatureRow(src, row, ps) {
			return !src.Tapped && !p.fetchNeededNow(st, moves, src, row, ps)
		}
	}
	if !cardFlowEffect(row) {
		return false
	}
	if _, ok := p.recurredOutletValue(st, src, row, ap); ok {
		// #7150 (recurred_sacrifice.go): the end step brings it back, so
		// the blocker is there on the opponents' turns.
		return false
	}
	for _, id := range ap.SacrificeIDs {
		if c := st.bf[id]; c != nil && isCreature(c) && !c.Tapped {
			return true
		}
	}
	if len(ap.SacrificeIDs) > 0 && !row.TapCost {
		// A sacrifice of what the bot would not block with: nothing kept.
		return false
	}
	// Only a row the end step before the bot's turn takes (ADR 0126 §5:
	// it costs only taps) waits; another would wait for good.
	if !p.cfg.LeftoverWindows || !p.costsOnlyManaAndTaps(st, m) {
		return false
	}
	return st.myMana == 0 && indexOfKind(moves, legal.KindLand) < 0 && !st.landDropFindable(moves)
}

// fetchNeededNow reports whether the fetch row's land is wanted this
// turn: a landfall payoff is out or on offer, or the land's mana pays for
// a card in hand or the command zone that no cast on offer names. Such a
// card counts when it is castable beside the cheapest cast on offer, or
// in place of the casts on offer (#6903's bigger play), unless it is a
// mana source and a mana source's cast is already on offer: the land's
// mana would only swap one for the other. Colours are read off the
// basic land types the fetch names and the bot's untapped mana sources.
func (p *Policy) fetchNeededNow(st *state, moves []legal.Move, src *protocol.CardView, row *protocol.ActivatedAbilityView, ps purposeSet) bool {
	if st.landfallPayoff(p.cfg) > 0 || st.landfallCastOnOffer(moves) {
		return true
	}
	// #8482 (fetch_untap_at_lands.go): Fabled Passage's at four lands.
	n := p.fetchLandsUntapped(st, src, row, ps)
	if n <= 0 {
		return false
	}
	mana := st.myMana
	if producesMana(src) {
		// The count of untapped mana makers counts the fetch itself,
		// which the activation sacrifices.
		mana--
	}
	offered := map[string]bool{}
	cheapest, sourceOffered := -1, false
	for _, m := range moves {
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		offered[cp.InstanceID] = true
		if c := st.castSource(cp.InstanceID); c != nil && len(c.ManaAbilities) > 0 {
			sourceOffered = true
		}
		if m.Cost != nil {
			if mv := manaValue(m.Cost.Mana, cp.XValue); cheapest < 0 || mv < cheapest {
				cheapest = mv
			}
		}
	}
	mana = max(0, mana)
	spare := mana
	if cheapest > 0 {
		spare = max(0, spare-cheapest)
	}
	fetched := fetchColours(row.Label)
	have := map[string]bool{}
	for k := range fetched {
		have[k] = true
	}
	for _, c := range st.bfCards() {
		id := c.InstanceID
		if c.Controller == st.me && id != src.InstanceID && producesMana(c) {
			for k := range producedColors(c) {
				have[k] = true
			}
		}
	}
	for _, zone := range [][]protocol.CardView{st.seat.Hand.Cards, st.seat.Command.Cards} {
		for i := range zone {
			c := &zone[i]
			if isLand(c) || c.ManaCost == "" || offered[c.InstanceID] {
				continue
			}
			mv := manaValue(c.ManaCost, 0) - st.costReduction(c)
			if mv > mana+n {
				continue
			}
			pips := colorPips(c.ManaCost)
			if mv <= spare+n && spare == 0 {
				// Beside the cheapest cast, on the fetched land alone.
				k, fits := 0, true
				for col, x := range pips {
					k += x
					fits = fits && fetched[col]
				}
				if fits && k <= n {
					return true
				}
				continue
			}
			fits := true
			for col := range pips {
				fits = fits && have[col]
			}
			if !fits {
				continue
			}
			if mv <= spare+n || !(sourceOffered && len(c.ManaAbilities) > 0) {
				return true
			}
		}
	}
	return false
}

// reducerRow reads a static "<type> spells you cast cost {N} less" row,
// The Ur-Dragon's eminence among them.
var reducerRow = regexp.MustCompile(`(?i)\b([a-z]+) spells you cast cost \{(\d+)\} less`)

// costReduction is the generic mana the bot's own permanents and command
// zone take off card c's cast by a static "<type> spells you cast cost
// {N} less" row whose type c has. The fetch's check (fetchNeededNow) is
// otherwise blind to a discount only the engine applies (#6903's Tiamat
// under The Ur-Dragon, `judged-62464427-713-s2`).
func (st *state) costReduction(c *protocol.CardView) int {
	if st.seat == nil || c == nil {
		return 0
	}
	tl := strings.ToLower(c.TypeLine)
	total := 0
	read := func(r *protocol.CardView) {
		if r == nil || r.InstanceID == c.InstanceID {
			return
		}
		for _, row := range r.AbilityRows {
			if row.Kind != "static" {
				continue
			}
			mm := reducerRow.FindStringSubmatch(row.Label)
			if mm == nil || !strings.Contains(tl, strings.ToLower(mm[1])) {
				continue
			}
			k := 0
			for _, d := range mm[2] {
				k = k*10 + int(d-'0')
			}
			total += k
		}
	}
	for _, r := range st.bfCards() {
		if r.Controller == st.me {
			read(r)
		}
	}
	for i := range st.seat.Command.Cards {
		read(&st.seat.Command.Cards[i])
	}
	return total
}

// fetchColours is the colours a fetch row's land can make, read off the
// basic land types it names. "basic land" or "land card" with no type
// named is any colour.
func fetchColours(label string) map[string]bool {
	l := strings.ToLower(label)
	out := map[string]bool{}
	for t, c := range map[string]string{"plains": "W", "island": "U", "swamp": "B", "mountain": "R", "forest": "G"} {
		if strings.Contains(l, t) {
			out[c] = true
		}
	}
	if len(out) == 0 {
		for _, c := range []string{"W", "U", "B", "R", "G"} {
			out[c] = true
		}
	}
	return out
}

// crackBeforeMyTurn reports whether m is a fetch that waited
// (ActivationsWaitOffTurn) in the end step before the bot's turn with the
// stack empty: its last window before the bot's main phase.
func (p *Policy) crackBeforeMyTurn(st *state, m legal.Move) bool {
	if !p.cfg.ActivationsWaitOffTurn || !st.beforeMyUntap || m.Kind != legal.KindActivate ||
		len(st.view.Stack.Cards) > 0 || len(st.view.StackItems) > 0 {
		return false
	}
	if c := m.Cost; c != nil && c.Mana != "" {
		return false
	}
	ap := decode[activateParams](m.Params)
	if len(ap.Targets) > 0 {
		return false
	}
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || row.Purpose == nil || row.ManaCost != "" {
		return false
	}
	var ps purposeSet
	ps.add(row.Purpose)
	return st.fetchRow(src, row, ps) || (p.cfg.RampCreatureWaits && st.rampCreatureRow(src, row, ps))
}
