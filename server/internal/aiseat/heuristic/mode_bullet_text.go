package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_bullet_text.go is #7306's Config.ModeBulletsReadText: a modal
// trigger's bullet that declares no purpose is priced by its printed
// text when every sentence of it is a plain one the policy can read.
//
// #4674's mode_pick pricing (mode_pick.go) reads a bullet's declared
// purpose and its target clauses. 219 catalog cards with a modal trigger
// declare no per-mode purpose, so their bullets were worth nothing and
// the enumerator's first answer won. data33 (#3615) found Black Market
// Connections taking Sell Contraband alone at 33–37 life with up to six
// cards in hand (seed 733501 A, seat 1, turns 4–7): never the card for 2
// life, never the 3/2 for 3.
//
// With the switch, a bullet with no declared purpose and no target
// clause is split into sentences (after its flavour-word name, "Sell
// Contraband — "). When every sentence is one of
//
//   - "create a Treasure token" (or N of them): a token;
//   - "draw a card" / "draw N cards": the draw;
//   - "scry N": the scry, as riders.go prices a declared one;
//   - "create a P/T … creature token" (or N of them, "with flying" and
//     the like read as the token's keywords): a token with that body;
//   - "you gain N life": the life, at Weights.Life a point;
//   - "you lose N life": the life, charged as declared_life.go charges a
//     row's life, on the curve at the life the strongest opponent's
//     attack leaves (LifeCostValue below DangerLife is quadratic);
//
// the bullet is priced as the same declared purpose would be
// (purposeValue), plus the life. Any other sentence leaves the bullet at
// nothing, as before. Off (BaselineConfig and the arena's
// `heuristic-modebulletsblind`) every undeclared bullet is worth nothing.

var (
	bulletTreasureRe = regexp.MustCompile(`^create (a|an|one|two|three|four|five|\d+) treasure tokens?$`)
	bulletDrawRe     = regexp.MustCompile(`^draw (a|one|two|three|four|five|\d+) cards?$`)
	bulletTokenRe    = regexp.MustCompile(`^create (a|an|one|two|three|four|five|\d+) (\d+)/(\d+) [a-z ,-]*?creature tokens?(?: with ([a-z ,]+?))?$`)
	bulletLifeRe     = regexp.MustCompile(`^you (gain|lose) (one|two|three|four|five|\d+) life$`)
	bulletScryRe     = regexp.MustCompile(`^scry (one|two|three|four|five|\d+)$`)
)

// bulletKeywords are the token keywords a bullet's "with …" is read for;
// a "with" naming anything else is kept off the body.
var bulletKeywords = map[string]bool{
	"flying": true, "haste": true, "vigilance": true, "trample": true, "lifelink": true,
	"deathtouch": true, "menace": true, "reach": true, "first strike": true, "defender": true,
}

// bulletCount reads a small number word or numeral.
func bulletCount(s string) int {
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
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// bulletText is what an undeclared bullet's label declares when every
// sentence is read: the purpose and the life its controller gains (less
// than zero for a loss). ok is false for a bullet it cannot read whole.
func bulletText(label string) (pv protocol.PurposeView, life int, ok bool) {
	text := strings.ToLower(strings.TrimSpace(label))
	// A flavour-word name ("Sell Contraband — ") is not text.
	if i := strings.Index(text, " — "); i >= 0 {
		text = text[i+len(" — "):]
	}
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	if text == "" {
		return pv, 0, false
	}
	for _, s := range strings.Split(text, ". ") {
		s = strings.TrimSpace(s)
		switch {
		case bulletTreasureRe.MatchString(s):
			pv.Tokens += bulletCount(bulletTreasureRe.FindStringSubmatch(s)[1])
		case bulletDrawRe.MatchString(s):
			pv.Draws += bulletCount(bulletDrawRe.FindStringSubmatch(s)[1])
		case bulletTokenRe.MatchString(s):
			m := bulletTokenRe.FindStringSubmatch(s)
			n := bulletCount(m[1])
			if pv.CreatureTokens > 0 {
				// Two token bodies in one bullet: not one body to price.
				return pv, 0, false
			}
			pv.Tokens += n
			pv.CreatureTokens += n
			pv.CreatureTokenPower, _ = strconv.Atoi(m[2])
			pv.CreatureTokenToughness, _ = strconv.Atoi(m[3])
			var kws []string
			for _, k := range strings.FieldsFunc(strings.ReplaceAll(m[4], " and ", ","), func(r rune) bool { return r == ',' }) {
				if k = strings.TrimSpace(k); bulletKeywords[k] {
					kws = append(kws, k)
				}
			}
			pv.CreatureTokenKeywords = strings.Join(kws, ",")
		case bulletScryRe.MatchString(s):
			pv.Scry += bulletCount(bulletScryRe.FindStringSubmatch(s)[1])
		case bulletLifeRe.MatchString(s):
			m := bulletLifeRe.FindStringSubmatch(s)
			n := bulletCount(m[2])
			if m[1] == "lose" {
				n = -n
			}
			life += n
		default:
			return pv, 0, false
		}
	}
	return pv, life, true
}

// bulletTextValue is an undeclared bullet's price under
// Config.ModeBulletsReadText, less its life, and the life it gains (below
// zero for a loss). ok is false for a bullet it does not read.
func (p *Policy) bulletTextValue(st *state, b *protocol.ModeOptionView) (v float64, life int, ok bool) {
	if !p.cfg.ModeBulletsReadText || b == nil || b.Purpose != nil || b.LegalTargets != nil || len(b.Clauses) > 0 {
		return 0, 0, false
	}
	pv, life, ok := bulletText(b.Label)
	if !ok {
		return 0, 0, false
	}
	var ps purposeSet
	ps.add(&pv)
	if p.purposePriced(ps) {
		v += p.purposeValue(st, ps, 0, nil, false)
	}
	v += p.unpricedRiderValue(st, ps, nil)
	return v, life, true
}

// bulletLifeValue is what an answer's read bullets' life is worth, on
// their total: a gain at Weights.Life a point, a loss on the life curve
// at the life the strongest opponent's attack leaves (declared_life.go's
// reading), so three bullets' six life at 12 is charged as six points
// below DangerLife, not as three separate payments from 12.
func (p *Policy) bulletLifeValue(st *state, life int) float64 {
	switch {
	case life > 0:
		return st.w.Life * float64(life)
	case life < 0 && st.myEval != nil && !st.myEval.CantLoseLife:
		loss := -life
		left := max(st.myEval.Life-p.attackReach(st), loss)
		return -st.w.LifeCostValue(left, loss)
	}
	return 0
}
