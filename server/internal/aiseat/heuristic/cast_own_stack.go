package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_own_stack.go is #6696's Config.CastWaitsForOwnStack: a cast waits
// while the stack holds only the bot's own items.
//
// #6692 (sink_stack.go) made a mana sink wait for the stack. A cast had
// no such rule, and in round 9's judged priority windows the bot cast
// with only its own items on the stack, before they changed what the
// cast was worth: Dig Through Time with its own Mana Drain trigger (six
// colourless mana) still to resolve, where the judge let the mana arrive
// and cast Consecrated Sphinx; Beast Within at Vile Entomber with its own
// Hydroid Krasis trigger (draw ten) on the stack, where the judge kept
// the instant.
//
// With only the bot's items on the stack there is nothing to answer: no
// opponent's spell or ability is there to respond to. Priority comes
// back once they resolve (CR 117.3b; the step does not end until every
// player passes in succession with the stack empty, CR 500.2), with the
// same casts on offer and the mana or cards the items add. So a cast
// waits, and the bot passes when nothing else clears the bar, while one
// of the bot's own abilities on the stack adds mana or draws cards: the
// two things the done-when of #6696 names, and the two that only make a
// later cast better. Not every own item does: Havoc Eater's trigger puts
// +1/+1 counters on it, and a Showstopping Surprise aimed at it after
// that kills the bot's own commander too (counted-sweep-5b90cd0c-1019-s1),
// so the cast is made now. Neither Mana Drain's delayed trigger nor
// Hydroid Krasis's cast trigger declares a purpose on the wire; the
// item's label and printed ability text say what it does ("add {C} ×
// 6", "draw half X cards"), and that is what is read. Activations are
// left alone: a sacrifice in response to the bot's own trigger can be
// its point.
//
// #7015 (Config.CastWaitsForOwnLandSearch): a land search that puts a
// land onto the battlefield changes the turn's mana just as "add {" does,
// and the reading above missed it. FetchBeforeCasts (fetch_first.go,
// #6903) cracks a fetch land before the casts, so the bot is left holding
// priority in its own main phase with only that ability on the stack, and
// round 14's judged study had it cast there 6 times in 104 games: Cyclonic
// Rift overloaded's best pick, then Despark, in response to its own Prismatic
// Vista, where the plan the fetch was cracked for was "Damnation first,
// hold up Cyclonic Rift" (583832c7, seed 52008). The plan that cracked the
// fetch is the line to keep, and nothing on the stack is there to answer.
// So an own ability that searches for a land (a basic, a land card, or a
// basic land type) and puts it onto the battlefield holds the cast too:
// fetch lands, Prismatic Vista, Evolving Wilds, Myriad Landscape, Wood
// Elves's and Solemn Simulacrum's entry triggers.

// castWaitsForOwnStack reports whether cast m waits for the bot's own
// items on the stack to resolve.
func (p *Policy) castWaitsForOwnStack(st *state, m legal.Move) bool {
	if !p.cfg.CastWaitsForOwnStack || m.Kind != legal.KindCast || len(st.view.StackItems) == 0 {
		return false
	}
	adds := false
	var cast *protocol.CardView
	var cp castParams
	if p.cfg.CastWaitsForOwnPayoffSpell {
		cp = decode[castParams](m.Params)
		cast = st.castCard(cp)
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			return false
		}
		if it.Kind != "spell" && (addsManaOrCards(it) || p.cfg.CastWaitsForOwnLandSearch && searchesForLand(it)) {
			adds = true
		}
		// #8035 (own_mana_spell.go): a mana rock or dork the bot is casting.
		if it.Kind == "spell" && p.cfg.CastWaitsForOwnManaSpell && st.manaPermanentSpell(it) {
			adds = true
		}
		// #9284 (own_payoff_spell.go): a permanent spell that pays on
		// this cast, or a creature spell its team pump reaches.
		if it.Kind == "spell" && cast != nil && st.payoffPermanentSpell(it, m, cast, cp) {
			adds = true
		}
		// #8397 (own_ramp.go): an item that makes Treasures or untapped
		// lands as it resolves.
		if p.cfg.CastWaitsForOwnRamp && st.itemAddsRamp(it) {
			adds = true
		}
	}
	// #10162 (own_spell_tax.go): and beside the bot's own spell while an
	// opponent could still tax it. #10269 (own_plan_stack.go): and while
	// it would strand the turn plan's next member.
	return adds || p.ownSpellTaxWaits(st, m) || p.castStrandsOwnPlan(st, m)
}

// addsManaOrDraws matches an ability's text that adds mana or draws
// cards: "add {C} × 6", "Add {G}{G}", "draw a card", "draws two cards",
// "draw half X cards".
var addsManaOrDraws = regexp.MustCompile(`\badd \{|\bdraws? (a|an|one|two|three|four|five|six|seven|x|half|that many|cards)\b`)

// addsManaOrCards reports whether stack item it, an ability, says it
// adds mana or draws cards.
func addsManaOrCards(it *protocol.StackItemView) bool {
	return addsManaOrDraws.MatchString(strings.ToLower(it.Label + " " + it.AbilityText))
}

// landSearchText matches an ability's text that searches a library for a
// land and puts it onto the battlefield: "search your library for a basic
// land card, put it onto the battlefield", "for an island or swamp card,
// put it onto the battlefield", "for up to two basic land cards ... put
// them onto the battlefield tapped", "for a forest card and put that card
// onto the battlefield".
var landSearchText = regexp.MustCompile(`\bsearch(?:es)? (?:your|their|his or her) library for [^.]*\b(?:lands?|plains|islands?|swamps?|mountains?|forests?)\b[^.]*\bonto the battlefield`)

// searchesForLand reports whether stack item it, an ability, says it
// puts a land from its controller's library onto the battlefield.
func searchesForLand(it *protocol.StackItemView) bool {
	return landSearchText.MatchString(strings.ToLower(it.Label + " " + it.AbilityText))
}
