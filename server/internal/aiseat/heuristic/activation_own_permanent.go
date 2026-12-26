package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activation_own_permanent.go is #8350's Config.ActivationWaitsForOwnPermanent:
// on the bot's own turn, a paid activation waits while the stack holds only
// the bot's own items and one of them is a permanent spell.
//
// The turn plan casts one card at a time. While its first permanent spell is
// on the stack, the plan's next casts are sorcery-speed and not on offer, so
// an instant-speed activation was weighed against nothing and taken, and its
// mana was the next cast's. In data99's 24 precon games it happened five
// times in two games: Laurine, the Diversion's {2} goad, sacrificing Thought
// Vessel, with Graywater's Fixer on the stack, which stranded the plan's
// Captivating Crew and Misfortune Teller (seed 9999100, round 14); Steelbane
// Hydra's {2}{G} with Rose Room Treasurer on the stack, which stranded
// Alchemist's Talent (round 9); and Wolfwillow Haven's {4}{G} with Squirrel
// Sovereign on the stack, which stranded Marrow-Gnawer (9999201, round 8).
//
// #7671 (activation_own_stack.go) holds a row that targets the bot's own
// graveyard, or makes tokens under an item that adds mana or cards, and
// leaves a sacrifice cost alone, since a response may be its last chance. A
// permanent spell gives no such chance: it does nothing as it resolves but
// enter, and what it does on entering is a trigger, put on the stack with
// priority to the bot again (CR 117.3b, CR 603.3). So the same row is on
// offer once the spell resolves, beside the casts it was taking the mana of,
// and is priced there against them.
//
// Not held: a row of a source the stack is about to remove, or one whose
// target, source or sacrificed permanent an item of the bot's targets. An
// Aura spell (it targets) holds nothing, nor does a land, which is never a
// spell. Nor does a permanent spell with a conditional trigger, its row
// labelled by an ability word ("Coven: return target permanent card ...").
// An enters trigger's "if" is checked as the permanent enters (CR 603.4), so
// the token or pump before it may be what turns it on: Redemption Choir's
// coven wants a third power on the battlefield before it resolves
// (judged-400063c3-2033-s3).

// activationWaitsForOwnPermanent reports whether m waits for the bot's own
// permanent spell on the stack to resolve.
func (p *Policy) activationWaitsForOwnPermanent(st *state, m legal.Move) bool {
	if !p.cfg.ActivationWaitsForOwnPermanent || m.Kind != legal.KindActivate || !st.myTurn || len(st.view.StackItems) == 0 {
		return false
	}
	permanent := false
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			return false
		}
		if it.Kind != "spell" || len(it.Targets) > 0 {
			continue
		}
		c := st.stackCard(it.SourceCardID)
		if c == nil || !isPermanentSpell(c) || isLand(c) {
			continue
		}
		if conditionalTrigger(c) {
			return false
		}
		permanent = true
	}
	if !permanent {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || src.Controller != st.me || row.ManaCost == "" {
		return false
	}
	if p.dyingAnyway(st, src) > 0 || st.ownStackTargets(src.InstanceID) {
		return false
	}
	for _, t := range ap.Targets {
		if st.ownStackTargets(t.ID) {
			return false
		}
	}
	for _, id := range ap.SacrificeIDs {
		if st.ownStackTargets(id) {
			return false
		}
	}
	return true
}

// stackCard is the card of the stack's spell with instance id, or nil.
func (st *state) stackCard(id string) *protocol.CardView {
	if id == "" {
		return nil
	}
	for i := range st.view.Stack.Cards {
		if c := &st.view.Stack.Cards[i]; c.InstanceID == id {
			return c
		}
	}
	return nil
}

// conditionalTrigger reports whether card c has a triggered row whose label
// starts with an ability word ("Coven: ", "Raid: ", "Max speed: "): a
// trigger with a condition the board meets or not as it fires.
func conditionalTrigger(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "triggered" && abilityWordLabel(r.Label) {
			return true
		}
	}
	return false
}

// abilityWordLabel reports whether label starts with a short capitalised
// word or two and a colon, as an ability word's row label does.
func abilityWordLabel(label string) bool {
	word, _, ok := strings.Cut(label, ": ")
	if !ok || word == "" || len(word) > 20 || word[0] < 'A' || word[0] > 'Z' {
		return false
	}
	for _, r := range word {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == ' ' || r == '\'' || r == '-') {
			return false
		}
	}
	return true
}
