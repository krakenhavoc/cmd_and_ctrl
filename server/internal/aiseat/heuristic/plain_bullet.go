package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// plain_bullet.go is #7306's Config.PricePlainBullets: a modal trigger's
// bullet that declares no purpose is read from its label when every
// sentence of it is a plain one.
//
// modeBulletValue prices a bullet by its declared purpose and its target
// clauses. 219 catalog cards with a modal trigger declare no per-mode
// purpose, so on a "choose one or more" every answer scored 0 or less and
// the enumerator's first won: Black Market Connections took Sell
// Contraband alone every turn, at 37 life as at 5 (data33, seed 733501 A).
// Many such bullets are plain: "Create a Treasure token.", "Draw a card.",
// "Create a 1/1 white Bird creature token with flying.", "You lose 2
// life."
//
// With the switch on, a bullet with no declared purpose and no target
// clause whose sentences are all plain ones is priced as the same declared
// purpose would be (purposeValue: the tokens, their printed body, the
// cards). Life it gains is worth what losing it from the higher total
// would cost; life it loses is charged at the life the opposing board
// leaves, as declaredRowLife charges a row's life (the total after the
// strongest opponent's attack), and a loss that takes the bot's last life
// is never taken while a bullet that doesn't is on offer. A bullet with
// any other sentence ("Scry 2.", "Each player sacrifices a creature")
// stays at nothing, as before.

// plainLifeLethal is what a bullet that loses the bot's last life is worth:
// below every other answer, so one is taken only when nothing else is
// legal.
const plainLifeLethal = -1000.0

var (
	plainNumber    = `(a|an|one|two|three|four|five|six|seven|eight|nine|ten|\d+)`
	plainTreasure  = regexp.MustCompile(`^create ` + plainNumber + ` treasure tokens?$`)
	plainDraw      = regexp.MustCompile(`^draw ` + plainNumber + ` cards?$`)
	plainLife      = regexp.MustCompile(`^you (gain|lose) ` + plainNumber + ` life$`)
	plainCreature  = regexp.MustCompile(`^create ` + plainNumber + ` (\d+)/(\d+) [a-z ,-]*?creature tokens?(?: with ([a-z ,]+))?$`)
	plainReminder  = regexp.MustCompile(`\s*\([^)]*\)`)
	plainKeywordOK = map[string]bool{
		"flying": true, "haste": true, "vigilance": true, "trample": true, "lifelink": true, "deathtouch": true,
		"reach": true, "menace": true, "first strike": true, "double strike": true, "changeling": true,
		"defender": true, "hexproof": true, "indestructible": true, "ward 1": true, "ward 2": true,
	}
)

// plainCount reads a printed number word.
func plainCount(s string) int {
	switch s {
	case "a", "an", "one":
		return 1
	case "two":
		return 2
	case "three":
		return 3
	case "four":
		return 4
	case "five":
		return 5
	case "six":
		return 6
	case "seven":
		return 7
	case "eight":
		return 8
	case "nine":
		return 9
	case "ten":
		return 10
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// plainBulletPurpose reads a bullet's label as a purpose: the tokens and
// cards it gives, and the life it gains and loses. ok is false when any
// sentence is not a plain one. A bullet's name before " — " (Black Market
// Connections' "Sell Contraband — ") and reminder text are left out.
func plainBulletPurpose(label string) (pv *protocol.PurposeView, gain, loss int, ok bool) {
	text := strings.ToLower(label)
	if i := strings.Index(text, " — "); i >= 0 {
		text = text[i+len(" — "):]
	}
	if strings.ContainsAny(text, "\"“”") {
		return nil, 0, 0, false
	}
	text = strings.TrimSpace(plainReminder.ReplaceAllString(text, ""))
	text = strings.TrimSuffix(text, ".")
	if text == "" {
		return nil, 0, 0, false
	}
	pv = &protocol.PurposeView{}
	for _, s := range strings.Split(text, ". ") {
		s = strings.TrimSpace(s)
		switch {
		case plainTreasure.MatchString(s):
			pv.Tokens += plainCount(plainTreasure.FindStringSubmatch(s)[1])
		case plainDraw.MatchString(s):
			pv.Draws += plainCount(plainDraw.FindStringSubmatch(s)[1])
		case plainLife.MatchString(s):
			m := plainLife.FindStringSubmatch(s)
			if m[1] == "gain" {
				gain += plainCount(m[2])
			} else {
				loss += plainCount(m[2])
			}
		case plainCreature.MatchString(s):
			m := plainCreature.FindStringSubmatch(s)
			n := plainCount(m[1])
			power, _ := strconv.Atoi(m[2])
			tough, _ := strconv.Atoi(m[3])
			kws, kwOK := plainKeywords(m[4])
			if n <= 0 || tough <= 0 || !kwOK || pv.CreatureTokens > 0 {
				// Two token bodies in one bullet are one more reading
				// than the declared purpose has.
				return nil, 0, 0, false
			}
			pv.Tokens += n
			pv.CreatureTokens += n
			pv.CreatureTokenPower, pv.CreatureTokenToughness = power, tough
			pv.CreatureTokenKeywords = kws
		default:
			return nil, 0, 0, false
		}
	}
	return pv, gain, loss, true
}

// plainKeywords reads "flying", "flying and haste", "flying, vigilance,
// and lifelink" as a keyword list; ok is false for anything else.
func plainKeywords(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", true
	}
	s = strings.ReplaceAll(s, ", and ", ", ")
	s = strings.ReplaceAll(s, " and ", ", ")
	var out []string
	for _, k := range strings.Split(s, ",") {
		k = strings.TrimSpace(k)
		if !plainKeywordOK[k] {
			return "", false
		}
		out = append(out, k)
	}
	return strings.Join(out, ","), true
}

// plainBulletValue is what an undeclared, untargeted bullet is worth when
// its label is plain (#7306); ok is false when the switch is off or the
// bullet is not one plainBulletPurpose reads.
func (p *Policy) plainBulletValue(st *state, b *protocol.ModeOptionView) (float64, bool) {
	if !p.cfg.PricePlainBullets || b.Purpose != nil || b.LegalTargets != nil || len(b.Clauses) > 0 {
		return 0, false
	}
	pv, gain, loss, ok := plainBulletPurpose(b.Label)
	if !ok {
		return 0, false
	}
	var v float64
	var ps purposeSet
	ps.add(pv)
	if p.purposePriced(ps) {
		v += p.purposeValue(st, ps, 0, nil, false)
	}
	life := st.myLife()
	if st.myEval == nil || st.myEval.CantLoseLife {
		return v + st.w.Life*float64(gain-loss), true
	}
	if gain > 0 {
		v += st.w.LifeCostValue(life+gain, gain)
	}
	if loss > 0 {
		if loss >= life+gain {
			return plainLifeLethal, true
		}
		left := max(life+gain-p.attackReach(st), loss)
		v -= st.w.LifeCostValue(left, loss)
	}
	return v, true
}
