package heuristic

import (
	"math"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order.go — the order the bot puts its own simultaneous
// triggers on the stack (CR 603.3b, #6676).
//
// Until this file every ordering scored 0.5 and the declared order won,
// so the bot drew before it scried (Tatyova's landfall draw ahead of
// Temple of Mystery's scry), and at 1 life it took City of Brass's 1
// damage before Y'shtola's 2 life. The engine already orders a batch
// itself when nothing in it can change what another does (#2884,
// trigger_independence.go), so a prompt the bot sees is one where the
// order may matter.
//
// The answer lists the triggers in RESOLUTION order, first resolves
// first (Game.ResolveTriggerOrder): the last one put on the stack is the
// first to resolve, and the answer already says it the player's way
// round. Each trigger is read from what the table can see: its source's
// ability row (matched by label, for the declared purpose), its label
// ("Tatyova — gain 1 life and draw a card (landfall)"), and the printed
// effect clause after the trigger condition when the view carries one
// (StackItemView.AbilityText; a pending trigger's is usually empty). An
// ordering's price is the sum, over every pair, of how much the earlier
// one should resolve first:
//
//   - a token or creature maker before what counts the board or pumps
//     the team until end of turn (the new bodies are counted or pumped);
//   - +1/+1 counters before what reads a creature's power;
//   - a draw before a discard ("you may discard", a loot's second half)
//     and before "put a land from your hand" (the new card may be one);
//   - a scry or surveil before a draw (the draw takes the kept card);
//   - life gain before life the bot loses or damage dealt to it, by far
//     when the loss would otherwise take it to 0, and before what reads
//     its life total;
//   - what destroys or sacrifices before what counts the creatures that
//     died this turn.
//
// Nothing here changes what any trigger does, only which resolves
// first, so a batch it cannot read keeps the declared order.

// triggerTraits is what one pending trigger does and reads, for ordering.
type triggerTraits struct {
	makesTokens    bool
	makesCreatures bool
	makesCounters  bool
	countsBoard    bool
	readsPower     bool
	draws          bool
	discards       bool
	landFromHand   bool
	filters        bool
	gainsLife      int
	losesLife      int
	readsLife      bool
	causesDeaths   bool
	countsDeaths   bool
}

// triggerOrderValue prices one answer to a trigger_order prompt: 0.5 for
// the declared order, more for an order that resolves producers before
// what reads them. ok is false when the Config does not price it.
func (p *Policy) triggerOrderValue(st *state, order []string) (float64, string, bool) {
	if !p.cfg.OrderTriggers || st.view == nil || len(order) < 2 {
		return 0, "", false
	}
	traits := make([]triggerTraits, len(order))
	known := false
	for i, id := range order {
		t, ok := st.pendingTriggerTraits(id)
		traits[i] = t
		known = known || ok
	}
	if !known {
		return 0, "", false
	}
	life := st.myLife()
	var score float64
	for i := range traits {
		for j := i + 1; j < len(traits); j++ {
			score += triggerPrecedence(traits[i], traits[j], life) - triggerPrecedence(traits[j], traits[i], life)
		}
	}
	// Bounded, so an ordering never outbids an answer of another kind,
	// and a tie (score 0) keeps the declared order, the first offered.
	v := 0.5 + 0.4*score/(1+math.Abs(score))
	if score > 0 {
		return v, "order triggers: producers before what reads them", true
	}
	return v, "declared order", true
}

// triggerPrecedence is how much a should resolve before b.
func triggerPrecedence(a, b triggerTraits, life int) float64 {
	var w float64
	if (a.makesTokens || a.makesCreatures) && b.countsBoard {
		w++
	}
	if a.makesCounters && b.readsPower {
		w++
	}
	if a.draws && (b.discards || b.landFromHand) {
		w++
	}
	if a.filters && b.draws && !a.draws {
		w++
	}
	if a.gainsLife > 0 && b.losesLife > 0 {
		w += 0.5
		if life <= b.losesLife {
			// Without the gain first the loss is lethal (CR 704.5a).
			w += 10
		}
	}
	if a.gainsLife > 0 && b.readsLife {
		w++
	}
	if a.causesDeaths && b.countsDeaths {
		w++
	}
	return w
}

// pendingTriggerTraits reads the pending trigger id: its source's ability
// row with the same label (declared purpose), and its label and printed
// effect text. ok is false when the trigger is not in the view.
func (st *state) pendingTriggerTraits(id string) (triggerTraits, bool) {
	var item *protocol.StackItemView
	for i := range st.view.PendingTriggers {
		if st.view.PendingTriggers[i].ID == id {
			item = &st.view.PendingTriggers[i]
			break
		}
	}
	if item == nil {
		return triggerTraits{}, false
	}
	var t triggerTraits
	if pu := st.pendingTriggerPurpose(item); pu != nil {
		t.makesTokens = pu.Tokens > 0
		t.makesCreatures = pu.CreatureTokens > 0
		t.makesCounters = pu.SourceCounters > 0 || pu.EnteringCounters > 0
		t.countsBoard = pu.TeamPump != nil || pu.TokensPerControlled != "" || pu.DrawsCounted != ""
		t.readsPower = pu.DrawsAtPower > 0
		t.draws = pu.Draws > 0
		t.discards = pu.Discards > 0
		t.filters = pu.Scry > 0
		t.gainsLife = pu.LifeGain
		t.losesLife = pu.ControllerLosesLife
		t.causesDeaths = pu.Sweep != nil
	}
	text := strings.ToLower(item.Label + " " + triggerEffectText(item.AbilityText))
	has := func(s ...string) bool {
		for _, x := range s {
			if !strings.Contains(text, x) {
				return false
			}
		}
		return true
	}
	if has("create") || has("investigate") || has("amass") {
		t.makesTokens = true
		if hasPowerToughness(text) || has("creature token") || has("amass") {
			t.makesCreatures = true
		}
	}
	if has("+1/+1 counter") && !has("remove") {
		t.makesCounters = true
	}
	if has("for each creature") || has("for each artifact") || has("for each token") ||
		has("for each other creature") || has("number of creatures") || has("number of artifacts") ||
		has("creatures you control get") || has("each creature you control") {
		t.countsBoard = true
	}
	if has("equal to its power") || has("equal to that creature's power") || has("equal to the greatest power") ||
		has("equal to its toughness") {
		t.readsPower = true
	}
	if (has("draw ") || has("draws ")) && !has("opponent draws") && !has("player draws") {
		t.draws = true
	}
	if has("discard") && !has("opponent discards") && !has("player discards") && !has("each opponent") {
		t.discards = true
	}
	if has("land", "from your hand") {
		t.landFromHand = true
	}
	if has("scry") || has("surveil") {
		t.filters = true
	}
	if n := lifeAmount(text, "gain "); n > t.gainsLife && !has("opponent gains") {
		t.gainsLife = n
	}
	if n := lifeAmount(text, "damage to you"); n > t.losesLife {
		t.losesLife = n
	}
	if n := lifeAmount(text, "you lose "); n > t.losesLife {
		t.losesLife = n
	}
	if has("life total") || has("or more life") || has("or less life") {
		t.readsLife = true
	}
	if has("sacrifice") && !has("sacrifice it unless") || has("destroy") {
		t.causesDeaths = true
	}
	if has("died this turn") {
		t.countsDeaths = true
	}
	return t, true
}

// pendingTriggerPurpose is the declared purpose of the ability row on the
// trigger's source whose label is the trigger's, or nil.
func (st *state) pendingTriggerPurpose(item *protocol.StackItemView) *protocol.PurposeView {
	src := st.bf[item.SourceCardID]
	if src == nil {
		src = st.graveyard[item.SourceCardID]
	}
	if src == nil {
		src = st.mine[item.SourceCardID]
	}
	if src == nil {
		return nil
	}
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "triggered" && r.Label == item.Label {
			return r.Purpose
		}
	}
	return nil
}

// triggerEffectText is a printed trigger's effect clause: the text after
// its condition ("Whenever another creature you control enters, Purphoros
// deals 2 damage to each opponent." → "Purphoros deals 2 damage to each
// opponent."). A clause with no condition is returned whole.
func triggerEffectText(s string) string {
	l := strings.ToLower(s)
	for _, cond := range []string{"when", "whenever", "at the beginning", "at "} {
		if strings.HasPrefix(l, cond) {
			if i := strings.Index(s, ", "); i >= 0 {
				return s[i+2:]
			}
			return s
		}
	}
	// "Landfall — Whenever a land you control enters, ..."
	if i := strings.Index(l, "— whenever"); i >= 0 {
		if j := strings.Index(s[i:], ", "); j >= 0 {
			return s[i+j+2:]
		}
	}
	return s
}

// hasPowerToughness reports whether text names a creature's size, "1/1",
// "2/2", "x/x": a token the trigger makes is a creature.
func hasPowerToughness(text string) bool {
	for i := 1; i+1 < len(text); i++ {
		if text[i] != '/' || text[i+1] == '+' {
			continue
		}
		if isDigitOrX(text[i-1]) && isDigitOrX(text[i+1]) {
			return true
		}
	}
	return false
}

func isDigitOrX(b byte) bool { return b >= '0' && b <= '9' || b == 'x' }

// lifeAmount is the number around key in text: after "gain " ("gain 3
// life", "gain 1 life"), before "damage to you" ("1 damage to you").
// One when the key is there with no number, zero when it is not.
func lifeAmount(text, key string) int {
	i := strings.Index(text, key)
	if i < 0 {
		return 0
	}
	if key == "gain " || key == "you lose " {
		rest := text[i+len(key):]
		if !strings.Contains(rest, "life") {
			return 0
		}
		n := leadingInt(rest)
		if n == 0 {
			return 1
		}
		return n
	}
	// The number before the key: "deals 1 damage to you".
	j := i - 1
	for j >= 0 && text[j] == ' ' {
		j--
	}
	end := j + 1
	for j >= 0 && text[j] >= '0' && text[j] <= '9' {
		j--
	}
	if n := atoiSafe(text[j+1 : end]); n > 0 {
		return n
	}
	return 1
}

func leadingInt(s string) int {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	return atoiSafe(s[:end])
}

func atoiSafe(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int(s[i]-'0')
		if n > 1000 {
			return 1000
		}
	}
	return n
}
