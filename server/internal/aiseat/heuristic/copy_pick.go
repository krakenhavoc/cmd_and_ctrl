package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_pick.go is Config.PriceTokenCopyPicks (#3615 judged22): a trigger
// that creates a token copy of one of the bot's own permanents copies the
// one whose copy is worth the most.
//
// Such a pick ("create a tapped and attacking token that's a copy of up
// to one other target nontoken creature you control", Satya, Aetherflux
// Genius; "create a token that's a copy of target token you control, or
// two if it's a Squirrel", Hazel of the Rootbloom) had no rule that read
// it. own_pick_gain.go leaves any wording with "copy" alone, because a
// copy does not help the creature it names, so every candidate kept the
// flat OwnPermanentTarget and the enumerator's first offer won. judged22
// saw Satya copy Ledger Shredder over Wurmcoil Engine at 4 life
// (judged-727b229f-1458-s3), and judged21 saw Hazel copy a Treasure over
// a Squirrel that makes two 3/3s (judged-b8c63973-1844-s3).
//
// With the switch each candidate is priced by the copy it makes: the
// permanent's board value as an untapped, unsick body without the
// counters on it (a copy copies the copiable values, CR 707.2, and no
// counters), times the copies the wording makes ("or two if it's a
// Squirrel" when the pick has that subtype). A copy of a legendary
// permanent adds nothing: the legend rule keeps one of the two (CR
// 704.5j; judged18's judged-b75645cb-1126-s0, Echoing Assault on Bello,
// Bard of the Brambles). The gain is a tiebreak
// below OwnPermanentTarget (copyPickTie), so ownership still decides
// first, as in own_pick_gain.go. Every candidate must be a permanent the
// bot controls. Off, as the arena's `heuristic-copypickflat`, the pick
// keeps the flat price.
//
// copy_value.go is the sibling for a copy of a spell or an ability on
// the stack, which the row declares (TargetPurpose.Copies); a token copy
// of a permanent declares nothing, so this rule reads the wording, as
// own_pick_gain.go does.

// copyPickText reports whether a pick's wording makes token copies of
// what it picks: "a token that's a copy of" (Hazel's row), "token copy"
// (Satya's trigger key), or the plural "tokens that are copies of"
// (Rionya, Fire Dancer; #8072).
func copyPickText(text string) bool {
	return strings.Contains(text, "token copy") ||
		(strings.Contains(text, "token") && (strings.Contains(text, "copy of") || strings.Contains(text, "copies of")))
}

// becomeCopyText reports whether a pick's wording makes its source
// become a copy of what it picks: Sunfrill Imitator's "become a copy of
// another target Dinosaur you control" (Config.PriceBecomeCopyPicks, #7315,
// #3615 judged31). The source ends up as one more of the picked body, as
// a token copy adds one, so the pick is priced the same way.
func becomeCopyText(text string) bool {
	return strings.Contains(text, "become a copy of") || strings.Contains(text, "becomes a copy of")
}

// copyPickCount is how many copies the wording makes of c: two when it
// says "or two if it's a <subtype>" and c has that subtype, else one.
func copyPickCount(text string, c *protocol.CardView) int {
	_, after, ok := strings.Cut(text, "or two if it's a ")
	if !ok {
		return 1
	}
	end := strings.IndexFunc(after, func(r rune) bool { return r < 'a' || r > 'z' })
	if end < 0 {
		end = len(after)
	}
	if sub := after[:end]; sub != "" && hasSubtypeWord(c, sub) {
		return 2
	}
	return 1
}

// copyBody is the permanent a copy of c starts as: untapped, not
// summoning sick to price (Satya's copy enters attacking; a sick copy's
// worth is its body over the turns it stays), and without the counters
// on c, whose +1/+1 counters leave its power and toughness.
func copyBody(c *protocol.CardView) protocol.CardView {
	b := *c
	b.Tapped, b.SummoningSick = false, false
	if n := c.Counters["+1/+1"]; n > 0 {
		b.Power -= n
		b.Toughness -= n
	}
	if n := c.Counters["-1/-1"]; n > 0 {
		b.Power += n
		b.Toughness += n
	}
	b.Counters = nil
	return b
}

// copyPickTie scales a copy's worth to a tiebreak under half of
// OwnPermanentTarget, as ownPickTie does, but without its cap at 10: a
// copy's worth is a large body's whole value (Wurmcoil Engine), and the
// cap would tie it with any other large body. g/(g+copyPickScale) keeps
// every difference in order.
func copyPickTie(cfg Config, g float64) float64 {
	if g <= 0 {
		return 0
	}
	return cfg.OwnPermanentTarget / 2 * g / (g + copyPickScale)
}

// copyPickScale is the worth at which a copy's tiebreak reaches half its
// ceiling: about a 4/4's body.
const copyPickScale = 5.0

// tokenCopyPickValue prices a pick among the bot's own permanents for a token
// copy by the copies it makes. ok is false when the prompt is not one.
func (p *Policy) tokenCopyPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceTokenCopyPicks || ch == nil || ch.PickTarget == nil || ch.PickTarget.Harmful ||
		len(ch.PickTarget.Cards) == 0 || len(ch.PickTarget.Players) > 0 {
		return 0, false
	}
	for _, id := range ch.PickTarget.Cards {
		if c := st.bf[id]; c == nil || c.Controller != st.me {
			return 0, false
		}
	}
	text := st.ownPickText(ch)
	if !copyPickText(text) && !(p.cfg.PriceBecomeCopyPicks && becomeCopyText(text)) {
		return 0, false
	}
	becomes := !copyPickText(text)
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil {
			continue
		}
		// A copy of a legendary permanent shares the original's name, so
		// the legend rule (CR 704.5j) puts one of the two into the
		// graveyard at once: the copy adds nothing.
		if isLegendaryLine(c.TypeLine) {
			v += p.cfg.OwnPermanentTarget
			continue
		}
		body := copyBody(c)
		// data28 (#7286): a creature whose toughness is all counters,
		// Walking Ballista, copies as a 0/0 and dies at once (CR
		// 704.5f): the copy adds nothing.
		if p.cfg.CopyPickSeesToughness && isCreature(&body) && body.Toughness <= 0 {
			v += p.cfg.OwnPermanentTarget
			continue
		}
		worth := st.w.permanentValue(&body)
		// #7621: a token copy enters, so it does what its original did as
		// it entered (copy_enter_trigger.go). A permanent that becomes a
		// copy does not enter.
		if !becomes {
			worth += p.copyEnterValue(st, c)
		}
		v += p.cfg.OwnPermanentTarget + copyPickTie(p.cfg, float64(copyPickCount(text, c))*worth)
	}
	return v, true
}
