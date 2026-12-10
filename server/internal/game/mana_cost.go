package game

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// mana_cost.go parses Scryfall-style mana-cost strings into a ParsedCost
// (moved from cards/effects/cost.go in S15 sub-PR 2 — `game` owns the
// parser now so Player.ManaPool helpers can consume ParsedCost
// without an import cycle through cards/effects, which itself
// depends on `game`).
// the S15 cost validator + auto-tapper can reason about. Regexp-free;
// walks the string token by token. ~80 LoC, single-pass.
//
// Syntax (what the parser accepts):
//
//	{N}       — generic mana, N is a non-negative integer (0 is legal for
//	            uncast-cost artefact records like Mox Diamond-adjacent printings;
//	            parses but contributes zero to ParsedCost.Generic).
//	{W|U|B|R|G|C}
//	          — colored / colorless mana. Case-insensitive; stored uppercase
//	            so the downstream validator matches ManaToken.Color.
//	{X}       — variable cost. Counted into ParsedCost.XSlots. The caller
//	            supplies the XValue announce-time; the auto-tapper solves
//	            for Generic + XSlots * XValue generic mana.
//	{W/U}     — hybrid. Parsed into a ColorRequirement whose Options set
//	            has both halves. Two-mana hybrids ({2/W}), Phyrexian
//	            ({W/P}) and hybrid Phyrexian ({W/U/P} — the ten symbols
//	            of CR 107.4) share the same shape:
//	                - {N/W}:   Options = {"W"}, NumericAlt = N (pay-N-or-W).
//	                - {W/P}:   Options = {"W"}, Phyrexian = true (pay-W-or-2-life).
//	                - {W/U/P}: Options = {"W","U"}, Phyrexian = true
//	                           (pay-W-or-U-or-2-life, CR 107.4f).
//	              A numeric-alt symbol is paid with its colour when a
//	              mana of it can be found and with N mana of any kind
//	              when not (#4177, foldUnpaidTwobrid, solveColored). The life half
//	              of a Phyrexian symbol is announced on the cast
//	              (CastSpellParams.PhyrexianLife, CR 601.2b).
//	{S}       — snow (CR 107.4h): one mana of any type, produced by a
//	            snow source. Parsed into a ColorRequirement with Snow
//	            set; every solver pays it with mana whose
//	            ManaToken.SourceKinds has ManaSourceSnow, whatever its
//	            colour (#5986, ColorRequirement.PaidBy). It is not
//	            generic, so a generic reduction never reaches it.
//
// Unknown symbols return an error rather than silently succeeding.

// ParsedCost is the result of parsing a Scryfall mana-cost string. Pass
// to the validator / auto-tapper by value; it is not mutated in place.
type ParsedCost struct {
	// Generic is the total generic-mana requirement (the sum of all
	// {N} tokens). {X} is tracked separately in XSlots.
	Generic int

	// LandDrops is the number of {D} symbols (S10-15, #6479, Boulder
	// Jockey's "{D} is a land drop. You may give up one potential land
	// drop this turn to pay for {D}."): paid by giving up land plays left
	// this turn (land_drop_cost.go), never by mana, so no solver reads it
	// and it adds nothing to the mana value (Scryfall prints {2}{R}{D} as
	// 3). Zero for every other cost.
	LandDrops int

	// Required is one ColorRequirement per colored-mana slot in the
	// cost, in the order they appear in the string. A {1}{R}{R} cost
	// produces two entries in Required, both with Options = {"R"}.
	//
	// After the spend-only fold, more coloured requirements follow
	// these, counted rather than listed: see folded.
	Required []ColorRequirement

	// folded is the mana a "spend only <colour> mana" clause restricts,
	// as one counted run of identical requirements that comes after
	// Required (#3909). Only foldSpendOnly writes it, so only a cost as
	// paid (costAsPaidByLocked) has one; every other cost has the zero
	// run. A reader of a paid cost's requirements reads the run too
	// (requirementRuns, requiredCount, or the run itself, which is one
	// requirement n times), or writes it out first with unfolded
	// (spend_only.go). One that read Required alone would undercharge.
	folded reqRun

	// XSlots is the count of {X} tokens (always 0 or 1 for real
	// printings, but the parser admits N — deduplication is the
	// caller's job). The cost solver multiplies this by the announced
	// XValue to produce the total generic-mana demand.
	XSlots int

	// VarSlots counts the cost's other announced variables, {Y} and the
	// {Z} that follows it (The Ultimate Nightmare of Wizards of the Coast®
	// Customer Service's {X}{Y}{Z}{R}{R}; S82 seam S11-08). CR 107.3p: "Y
	// follows the same rules as X", and the card prints {Z} as the next
	// variable of the same series, so a cost that prints {Y} reads its {Z}
	// as one too; a cost without {Y} reads {Z} as rainbow mana (S8-19).
	// Like X they are 0 everywhere but the stack (CR 107.3g), so the parse
	// adds nothing for them; what a cast announces for them is priced as
	// generic mana by the card's own rule (cost_variables.go).
	VarSlots int

	// XReduced is generic mana a cost reduction will take off the mana
	// announced for {X} (#2701). CR 601.2f totals the cost with X at its
	// announced value (CR 107.3a) before it takes the reductions off, and
	// CR 118.7a lets a generic reduction eat any generic mana in that
	// total — X's included. So a {X}{G} spell announced at X = 3 under a
	// {2} reduction costs {1}{G}.
	//
	// The pricer cannot fold X into Generic, because it often runs
	// before X is known: the legal-move enumerator prices a cost once
	// and then searches for the largest affordable X against it, and an
	// activation's row is priced before the activator picks X. So
	// reduceGeneric spends the printed generic first and puts what is
	// left of the reduction here, and every reader of "how much generic
	// does this cost at X = x" asks GenericWithX, which takes it off
	// XSlots*x and stops at zero (a reduction never reaches a coloured
	// symbol, CR 118.7a, and never goes below {0}, CR 601.2f).
	//
	// It lowers what is PAID, never X itself: the announced X on the
	// stack item, the mana value on the stack (CR 202.3e) and anything
	// that reads "the value of X" are untouched. Like SpendOnly,
	// String() and ManaValue() ignore it, so a row priced before X is
	// announced still reads {X} — an honest upper bound.
	//
	// The printed generic goes first so that a "Spend only black mana
	// on X" restriction (spend_only.go) keeps as much of the cost
	// restricted as it can: the weaker direction for the payer.
	XReduced int

	// HasPhyrexian is true if any Phyrexian token was parsed — {W/P}
	// or a hybrid Phyrexian {W/U/P} (CR 107.4). The "pay 2 life
	// instead" half is announced on the cast
	// (CastSpellParams.PhyrexianLife, CR 601.2b); see
	// phyrexian_mana.go. PhyrexianSymbols() counts them.
	HasPhyrexian bool

	// HasSnow is true if any {S} token was parsed: a cost-level "at
	// least one" bit. The payment reads the per-symbol
	// ColorRequirement.Snow instead (#5986).
	HasSnow bool

	// SpendOnly is a COST-side spend restriction, resolved: "Spend
	// only mana of the chosen color to activate this ability" (Throne
	// of Eldraine), "Spend only black mana on X" (Crypt Rats). Nil for
	// every cost that does not print one, which is nearly all of them.
	//
	// It is stamped by the pricer that owns the printed clause
	// (AbilityManaCostForTargetsForEffect, from AbilityCost.SpendOnly)
	// with the colours already resolved — a chosen colour read off the
	// source — and it changes neither the price shown nor the mana
	// value: String() and ManaValue() ignore it, because the cost is
	// still {3}. What it changes is which mana PAYS, and that is read
	// at the one place every payment and every affordability probe
	// already reads "how may this player pay" (costAsPaidByLocked,
	// spend_only.go), which folds the restricted part into coloured
	// requirements the solvers already understand.
	SpendOnly *ManaSpendOnly

	// SourceOnly is the source half of a cast permission's own payment
	// rule (S82 seam S11-08, cost_source_only.go): "Only mana produced by
	// abilities that caused you to lose life may be spent to cast spells
	// this way" (Yawgmoth's Day Planner). When set, only mana whose
	// recorded source kinds (ManaToken.Kinds) include one of these may pay
	// any part of this cost. Stamped by the cast pricer from the
	// permission the cast claims (CastPermission.SpendOnlySources), so it
	// rides the cost into every payment and probe; the pool solver and the
	// auto-tapper read it beside the spend context's own SourceOnly
	// (ManaSpendContext.narrowedBy). String() and ManaValue() ignore it.
	SourceOnly ManaSourceKinds
}

// ColorRequirement is one colored-mana slot — ONE symbol, whatever
// its printed shape. Options is the set of colors that may satisfy
// it; a monocolored {R} has Options = {"R"}, a hybrid {W/U} has
// Options = {"W", "U"}. Phyrexian flags the "or 2 life" alternative
// (CR 107.4f); NumericAlt flags the "{N/COLOR}" two-mana hybrid
// alternative (Reaper King). The two flags COMPOSE rather than naming
// separate symbol kinds, and that is what makes CR 107.4's ten hybrid
// Phyrexian symbols expressible without a fourth kind:
//
//	{W}      Options {"W"}
//	{W/U}    Options {"W","U"}
//	{W/P}    Options {"W"}      Phyrexian
//	{W/U/P}  Options {"W","U"}  Phyrexian
//	{2/W}    Options {"W"}      NumericAlt 2
//	{S}      Options {"C"}      Snow
//
// The pool solver and the auto-tapper pay a NumericAlt symbol with its
// colour when they can and with N mana of any kind when they cannot
// (#4177, CR 107.4e), and the mana value reads it too (CR 202.3f,
// ColorRequirement.ManaValue).
//
// Snow (#1190) marks a requirement that was printed as the snow symbol
// {S} rather than plain colorless {C}. The two parse to the same
// Options set, kept for the restore points and wire shapes that
// already carry it, so Snow is what tells them apart: String reads it
// to print the right glyph back, and since #5986 every payment path
// reads it through PaidBy. A snow slot is paid by one mana of ANY type
// produced by a snow source (CR 107.4h), and its Options are not
// consulted: a {G} from a Snow-Covered Forest pays it and a {C} from a
// Sol Ring does not. Snow is neither a colour nor a type of mana
// (CR 107.4h), so a "spend mana as though it were mana of any
// color/type" grant never widens it (widenSlots, widenForAnyColorSpend).
type ColorRequirement struct {
	Options       []string
	Phyrexian     bool
	NumericAlt    int
	HasNumericAlt bool
	// Snow marks a requirement parsed from {S} rather than {C}: one
	// mana of any type from a snow source pays it (CR 107.4h). See the
	// type doc above and PaidBy.
	Snow bool
	// Legendary marks a requirement parsed from {L} (Keeper of the Crown,
	// S82 #6479): one mana of any type from a LEGENDARY source pays it,
	// and nothing else, as Snow is paid by a snow source. Options read
	// {"C"} like a snow slot's; every reader asks SourceOnly first.
	Legendary bool `json:",omitempty"`
	// Rainbow marks a requirement parsed from {Z}, rainbow mana (S82 seam
	// S8-19, the Unknown Event playtest cards): "one mana from any source
	// that could add two or more colors of mana" pays it, and nothing
	// else, as a legendary source pays {L}. Options read {"C"} like a
	// snow slot's; every reader asks SourceOnly first.
	Rainbow bool `json:",omitempty"`
	// AnyMana marks a slot whose MANA half a "spend mana as though it
	// were mana of any color / any type" grant has widened to any mana:
	// a cast permission's (spendAsThoughAny, #1928), or a player static
	// read at the payment (widenForAnyColorSpend, #1600). Never set by
	// ParseCost. Options, Phyrexian and String still describe the
	// printed symbol, so the price still renders as printed, a
	// Phyrexian slot keeps its "or 2 life" half (#1589), and convoke
	// still pays the slot by the printed colour rule, because a
	// creature is not mana (CR 702.51a, payerCoversRequirement). What
	// changes is Admits.
	AnyMana bool
	// LifeGranted marks a slot whose "or 2 life" half is a GRANT rather
	// than a printed Phyrexian symbol: K'rrik's "for each {B} in a cost,
	// you may pay 2 life rather than pay that mana" (ADR 0131,
	// life_for_mana.go). Never set by ParseCost; set on a copy at the
	// payment by grantLifeForManaLocked. Options and String still
	// describe the printed symbol, so the price renders as printed and
	// the mana value is unchanged (CR 202.3). PaysWithLife reads it.
	LifeGranted bool
	// SnowAny marks a coloured slot that also takes any mana a SNOW source
	// produced, whatever its colour: "you may spend mana from snow sources
	// as though it were mana of any color to cast those spells" (Draugr
	// Necromancer, #6161, CR 609.4b). Set on a copy at the payment by a
	// cast permission's AnyColorFromSnow (widenSnowAny); never by
	// ParseCost. Options and String still describe the printed symbol.
	// Unlike AnyMana it is paid in the coloured passes, because which
	// mana pays it depends on the mana's source (PaidBy), as {S} does.
	SnowAny bool
}

// Admits reports whether one mana of `color` ("W" … "G", or "C") can
// pay this slot: any mana at all when a spend grant widened it
// (AnyMana), otherwise a colour in Options. Every payment path —
// the pool solver, the auto-tapper, the Phyrexian strike's ranking
// and convoke — asks this rather than reading Options, so a widened
// slot cannot be payable to one of them and not another.
//
// It is a question about COLOUR only, so it cannot answer for a snow
// slot, which is paid by where the mana came from (CR 107.4h): the
// solvers ask PaidBy, which knows the source, and the executor's
// colour ledger leaves snow slots out (materializePlanInLocked).
func (r ColorRequirement) Admits(color string) bool {
	return r.AnyMana || matchColor(color, r.Options)
}

// PaidBy reports whether one mana of `color` whose source was `snow`
// (ManaToken.SourceKinds has ManaSourceSnow) can pay this slot by what
// the slot PRINTS — the question the coloured passes of the pool solver
// and the auto-tapper ask (#5986). A snow slot is paid by any mana a
// snow source produced, of any colour or colourless, and by nothing
// else (CR 107.4h); every other slot is paid by a colour in Options,
// whatever its source. A widened slot's any-mana half is not asked
// here: it is paid in the generic pass (#1600).
func (r ColorRequirement) PaidBy(color string, kinds ManaSourceKinds) bool {
	if r.Snow {
		return kinds.Has(ManaSourceSnow)
	}
	if r.Legendary {
		// S82 #6479: {L}, one mana from a legendary source.
		return kinds.Has(ManaSourceLegendary)
	}
	if r.Rainbow {
		// S8-19: {Z}, one mana from a source that could add two or more
		// colours.
		return kinds.Has(ManaSourceRainbow)
	}
	// #6161: a slot widened to snow mana of any colour.
	return matchColor(color, r.Options) || (r.SnowAny && kinds.Has(ManaSourceSnow))
}

// SourceOnly reports whether the slot is paid by the SOURCE of the mana
// rather than its colour: {S} (a snow source) or {L} (a legendary
// source). Such a slot is never reduced, widened or paid by a creature
// (convoke) — every reader that skips an {S} skips an {L} too.
func (r ColorRequirement) SourceOnly() bool { return r.Snow || r.Legendary || r.Rainbow }

// sameAdmitted reports whether two slots are paid by exactly the same
// mana (PaidBy): the same printed colours and the same snow bit. A {C}
// and an {S} share their Options and are not the same slot.
func sameAdmitted(a, b ColorRequirement) bool {
	return a.Snow == b.Snow && a.Legendary == b.Legendary && a.Rainbow == b.Rainbow && a.SnowAny == b.SnowAny && slices.Equal(a.Options, b.Options)
}

// width is how many kinds of mana can pay the slot — the "fewest
// ways to be satisfied" the restriction-first solvers sort on. A
// widened slot admits all six (WUBRG and C), so it is satisfied last.
func (r ColorRequirement) width() int {
	if r.AnyMana || len(r.Options) == 0 {
		return 6
	}
	if r.SnowAny {
		// #6161: snow mana of any colour pays it too.
		return len(r.Options) + 1
	}
	return len(r.Options)
}

// ManaValue is what one coloured-mana slot contributes to a mana
// value: the largest component of the symbol (CR 202.3f). That is 1
// for {W}, {C}, snow, a two-colour or colourless hybrid ({W/U},
// {C/W}) and a Phyrexian symbol (CR 202.3g), and N for a monocoloured
// hybrid {N/W} — 2 for every printed one.
func (r ColorRequirement) ManaValue() int {
	if r.HasNumericAlt && r.NumericAlt > 1 {
		return r.NumericAlt
	}
	return 1
}

// String renders one colored-mana slot back into its Scryfall brace
// body (without the braces) — the inverse of the hybrid / Phyrexian /
// numeric-alt / snow arms of absorbToken. Symbol by symbol:
//
//	{"W"}                       → "W"
//	{"C"}, Snow                 → "S"          (never "C" — see Snow)
//	{"W","U"}                   → "W/U"
//	{"W"}, Phyrexian            → "W/P"
//	{"W","U"}, Phyrexian        → "W/U/P"
//	{"W"}, NumericAlt 2         → "2/W"
func (r ColorRequirement) String() string {
	if r.Snow {
		return "S"
	}
	if r.Legendary {
		return "L"
	}
	if r.Rainbow {
		return "Z"
	}
	if r.HasNumericAlt {
		return strconv.Itoa(r.NumericAlt) + "/" + firstOption(r.Options)
	}
	body := strings.Join(r.Options, "/")
	if r.Phyrexian {
		body += "/P"
	}
	return body
}

func firstOption(options []string) string {
	if len(options) == 0 {
		return ""
	}
	return options[0]
}

// String renders a ParsedCost back into Scryfall brace syntax — the
// renderer ParseCost needed since #1184 gave the engine a post-
// modifier cost to show instead of the printed one (#1190): the
// activated-ability row and the mana-ability row both stamp what the
// engine actually charges, computed from a ParsedCost rather than a
// printed string, and this is how that ParsedCost becomes a string
// again.
//
// Order: {X} once per XSlots, then the generic component (omitted
// when zero — ParseCost("{0}") and no generic component at all
// already parse to the same Generic, so there is nothing left to
// distinguish), then each colored requirement in the order ParseCost
// produced it. A cost with only a {T} or a non-mana component (a
// mana ability's tap-only cost, an activated ability's sacrifice-only
// cost) renders "".
//
// Round-trips {S}: Required carries a Snow bit per requirement (see
// ColorRequirement), so ParseCost("{1}{S}{C}").String() prints the
// snow symbol and the plain colorless symbol as the two different
// glyphs they were printed as, rather than folding both into "{C}"
// the way a ParsedCost with only the cost-level HasSnow bit would
// have to.
func (c ParsedCost) String() string {
	var b strings.Builder
	for i := 0; i < c.XSlots; i++ {
		b.WriteString("{X}")
	}
	if c.Generic > 0 {
		b.WriteByte('{')
		b.WriteString(strconv.Itoa(c.Generic))
		b.WriteByte('}')
	}
	for _, r := range c.Required {
		b.WriteByte('{')
		b.WriteString(r.String())
		b.WriteByte('}')
	}
	for range c.folded.n {
		b.WriteByte('{')
		b.WriteString(c.folded.req.String())
		b.WriteByte('}')
	}
	for range c.LandDrops {
		b.WriteString("{D}")
	}
	return b.String()
}

// XMana is the generic mana the {X} symbols ask for at the announced
// x, less what a cost reduction took off them (XReduced, #2701), and
// never below zero. A negative x reads as zero, and the product
// saturates at maxManaDemand rather than wrapping (x_bound.go, #3895).
func (c ParsedCost) XMana(x int) int {
	if x < 0 {
		x = 0
	}
	n := satMulMana(c.XSlots, x) - c.XReduced
	if n < 0 {
		return 0
	}
	return n
}

// GenericWithX is the whole generic demand of the cost at the
// announced x: the generic component plus XMana. The one way every
// payment solver, affordability probe and fold reads it, so none of
// them can forget XReduced.
//
// Saturates at maxManaDemand rather than wrapping (#3895).
func (c ParsedCost) GenericWithX(x int) int {
	return satAddMana(c.Generic, c.XMana(x))
}

// SettleX is the cost with X settled at the announced x: XMana(x)
// joins Generic, and XSlots and XReduced are cleared. Solving the
// result at any X is solving `c` at x. Pure.
func (c ParsedCost) SettleX(x int) ParsedCost {
	out := c
	out.Generic = c.GenericWithX(x)
	out.XSlots = 0
	out.XReduced = 0
	return out
}

// Empty reports whether the cost has nothing left to pay — no
// generic mana, no {X}, no colored requirement. A cost modifier can
// discount a mana ability's own component all the way to this
// (#1191); the auto-tapper treats such a source exactly as it treats
// one with no printed mana component at all, since there is nothing
// left for the planner to decide.
func (c ParsedCost) Empty() bool {
	return c.Generic == 0 && c.XSlots == 0 && c.requiredCount() == 0
}

// ParseCost walks s and produces a ParsedCost. Returns an error on
// any malformed token (unbalanced braces, unknown symbol, non-numeric
// generic). Empty input is not an error — it parses to the zero
// ParsedCost (matches land behaviour).
func ParseCost(s string) (ParsedCost, error) {
	var out ParsedCost
	i := 0
	for i < len(s) {
		if s[i] == ' ' || s[i] == '\t' {
			i++
			continue
		}
		if s[i] != '{' {
			return ParsedCost{}, fmt.Errorf("cost: expected '{' at position %d in %q", i, s)
		}
		// Find the matching '}'.
		end := i + 1
		for end < len(s) && s[end] != '}' {
			end++
		}
		if end >= len(s) {
			return ParsedCost{}, fmt.Errorf("cost: unterminated '{' at position %d in %q", i, s)
		}
		token := s[i+1 : end]
		if isCostVariableToken(token, s) {
			out.VarSlots++
			i = end + 1
			continue
		}
		if err := absorbToken(token, &out); err != nil {
			return ParsedCost{}, fmt.Errorf("cost: %w (token %q in %q)", err, token, s)
		}
		i = end + 1
	}
	return out, nil
}

// absorbToken mutates out with the effect of one "{…}" token body.
func absorbToken(token string, out *ParsedCost) error {
	if token == "" {
		return fmt.Errorf("empty token")
	}
	// Uppercase ASCII in-place (single pass).
	buf := make([]byte, len(token))
	for i := 0; i < len(token); i++ {
		b := token[i]
		if b >= 'a' && b <= 'z' {
			b -= 'a' - 'A'
		}
		buf[i] = b
	}
	u := string(buf)

	// Pure color / colorless / X / S.
	if len(u) == 1 {
		switch u[0] {
		case 'W', 'U', 'B', 'R', 'G', 'C':
			out.Required = append(out.Required, ColorRequirement{Options: []string{u}})
			return nil
		case 'X':
			out.XSlots++
			return nil
		case 'S':
			out.HasSnow = true
			out.Required = append(out.Required, ColorRequirement{Options: []string{"C"}, Snow: true})
			return nil
		case 'L':
			// S82 #6479: {L}, one mana from a legendary source.
			out.Required = append(out.Required, ColorRequirement{Options: []string{"C"}, Legendary: true})
			return nil
		case 'Z':
			// S8-19: {Z}, rainbow mana: one mana from a source that could
			// add two or more colours.
			out.Required = append(out.Required, ColorRequirement{Options: []string{"C"}, Rainbow: true})
			return nil
		case 'D':
			// S10-15: {D}, a land drop given up (land_drop_cost.go).
			out.LandDrops++
			return nil
		}
	}

	// Generic integer: "0", "1", "12", "16", "100"? All digits.
	if allDigits(u) {
		n := 0
		for i := 0; i < len(u); i++ {
			n = n*10 + int(u[i]-'0')
		}
		out.Generic += n
		return nil
	}

	// Hybrid Phyrexian — "{W/U/P}" and the other nine symbols of CR
	// 107.4. One symbol carrying two colour options AND the life
	// option, which is the two existing flags composed rather than a
	// third symbol kind.
	if len(u) == 5 && u[1] == '/' && u[3] == '/' && u[4] == 'P' &&
		isColor(u[0]) && isColor(u[2]) {
		out.Required = append(out.Required, ColorRequirement{
			Options:   []string{string(u[0]), string(u[2])},
			Phyrexian: true,
		})
		out.HasPhyrexian = true
		return nil
	}

	// Three-way hybrid — "{G/W/U}": one symbol payable with mana of any of
	// its three colours. No card prints it; it is how "pay {G}, {W}, or {U}"
	// (Isu the Abominable) is one payment of one mana of three colours.
	if len(u) == 5 && u[1] == '/' && u[3] == '/' && isColor(u[0]) && isColor(u[2]) && isColor(u[4]) {
		out.Required = append(out.Required, ColorRequirement{
			Options: []string{string(u[0]), string(u[2]), string(u[4])},
		})
		return nil
	}

	// Hybrid forms — "{W/U}", "{2/W}", "{W/P}".
	if len(u) == 3 && u[1] == '/' {
		left, right := u[0], u[2]
		// Phyrexian: colored / P.
		if right == 'P' && isColor(left) {
			out.Required = append(out.Required, ColorRequirement{
				Options:   []string{string(left)},
				Phyrexian: true,
			})
			out.HasPhyrexian = true
			return nil
		}
		// {N/COLOR}: numeric-alt hybrid (Reaper King's printings).
		if left >= '0' && left <= '9' && isColor(right) {
			out.Required = append(out.Required, ColorRequirement{
				Options:       []string{string(right)},
				NumericAlt:    int(left - '0'),
				HasNumericAlt: true,
			})
			return nil
		}
		// Plain hybrid: two colors or a color + colorless.
		if isColor(left) && isColor(right) {
			out.Required = append(out.Required, ColorRequirement{
				Options: []string{string(left), string(right)},
			})
			return nil
		}
	}

	return fmt.Errorf("unknown token")
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isColor(b byte) bool {
	switch b {
	case 'W', 'U', 'B', 'R', 'G', 'C':
		return true
	}
	return false
}

// ProducedManaEntry is one "slot" parsed out of a ManaAbility.Produced
// string. Options lists the colors the controller may pick from (one
// entry for `"{W}"`, one per color for `"{W|U|B|R|G}"`). A slot with
// multiple Options is materialised into a PendingChoiceMana at
// activation time; a single-option slot drops straight into the pool.
type ProducedManaEntry struct {
	Options []string

	// Amounts is how many mana the slot adds for each option, for
	// "N mana of any one color" (#742): one pick, N tokens of the
	// picked colour. nil means one of whichever colour is picked, which
	// is every slot the grammar had before. Only a MULTI-option slot
	// carries it — a single-option "{G3}" is expanded by the parser
	// into three ordinary {G} slots, so nothing downstream of the
	// parser has to learn about amounts for the common case.
	Amounts map[string]int

	// Distinct is N for "Add N mana of different colors" (#2558):
	// the controller picks N DIFFERENT colours from Options and the
	// slot adds one mana of each. Zero on every other slot, which picks
	// one colour (or, with Amounts, N of one colour).
	//
	// It is one slot rather than N pipe slots because the constraint
	// runs ACROSS the picks: "{W|U|B|R|G}{W|U|B|R|G}" answers each pick
	// independently and would add {U}{U}, which is stronger than the
	// printed card (#259). A reader that has not learned the field
	// treats the slot as one ordinary pick and adds ONE mana — the
	// weaker direction, never the stronger one.
	//
	// Written ":N" after the options: "{W|U|B|R|G:2}". The parser
	// refuses a count below two, an option with an amount, colourless
	// (not a colour, CR 106.1a), and fewer options than N; exactly N
	// options is no choice at all and expands to one fixed slot each.
	// Only a multi-option slot carries it, so len(Options) > Distinct.
	Distinct int
}

// DifferentColors reports whether the slot is an "N mana of different
// colors" pick (#2558): Distinct colours, one mana each.
func (e ProducedManaEntry) DifferentColors() bool {
	return e.Distinct >= 2
}

// DistinctCount is how many different colours the slot picks given the
// colours actually on offer: Distinct, or fewer when a narrowing has
// left fewer options than that (CR 609.3, as much as possible). Zero
// for a slot that is not a different-colours pick.
func (e ProducedManaEntry) DistinctCount(options []string) int {
	if !e.DifferentColors() {
		return 0
	}
	if len(options) < e.Distinct {
		return len(options)
	}
	return e.Distinct
}

// AmountFor is how many mana this slot adds when `color` is picked.
func (e ProducedManaEntry) AmountFor(color string) int {
	if n, ok := e.Amounts[color]; ok {
		return n
	}
	return 1
}

// OneColorAmounts reports whether the slot is a "N mana of any one
// color" pick — several options, at least one adding more than one
// mana. Its tokens must all share one colour, which the planner's
// one-slot-one-mana model cannot express in a single candidate, so
// #779's appendTapSource expands such a slot into one candidate PER
// COLOUR and the plan carries the chosen one to the executor.
func (e ProducedManaEntry) OneColorAmounts() bool {
	return len(e.Options) > 1 && len(e.Amounts) > 0
}

// ParseProducedMana walks a produced-mana declaration (the
// Spec.ManaAbilities.Produced string) and returns one
// ProducedManaEntry per colored brace. Syntax is a superset of
// ParseCost — adds the pipe operator to express "controller picks
// one of these colors":
//
//	"{C}{C}"          → two colorless slots (Sol Ring)
//	"{G}"             → one green slot (basic Forest synthetic)
//	"{W|U|B|R|G}"     → one any-color slot (Birds of Paradise)
//	"{W3|U3|B3|R3|G3}" → one pick adding three mana of the picked
//	                     colour (Gilded Lotus, #742)
//	"{G2|U5}"         → per-option amounts (Nyx Lotus's devotion)
//	"{G3}"            → expanded to three {G} slots
//	"{G0|U2}"         → a zero-amount option is dropped, so this is
//	                     two {U} slots
//	"{W|U|B|R|G:2}"   → one pick of two DIFFERENT colours, one mana
//	                     each (Firemind Vessel, #2558); see Distinct
//
// A count follows the colour letter inside the brace. It is a
// produced-mana extension only — ParseCost has no such form, since a
// cost's "{2}" already means something else.
//
// Generic / X / phyrexian / snow tokens aren't meaningful in produced
// mana and return an error. Empty input parses to a nil slice — a
// "produces nothing" ability, which isn't expected in live catalog
// but is useful for tests.
func ParseProducedMana(s string) ([]ProducedManaEntry, error) {
	out, _, err := parseProducedMana(s)
	return out, err
}

// parseProducedMana is ParseProducedMana plus whether the declaration
// had to be cut to MaxProducedMana (#3040) — a single slot's "{G9999}"
// amount, or the sum across slots. The two callers that put mana in a
// pool use `capped` to announce the cut; every other reader (planning,
// "could produce") just takes the bounded result.
func parseProducedMana(s string) (out []ProducedManaEntry, capped bool, err error) {
	i := 0
	for i < len(s) {
		if len(out) >= MaxProducedMana {
			// Anything still to read is past the ceiling.
			capped = true
			break
		}
		if s[i] == ' ' || s[i] == '\t' {
			i++
			continue
		}
		if s[i] != '{' {
			return nil, false, fmt.Errorf("produced mana: expected '{' at position %d in %q", i, s)
		}
		end := i + 1
		for end < len(s) && s[end] != '}' {
			end++
		}
		if end >= len(s) {
			return nil, false, fmt.Errorf("produced mana: unterminated '{' at position %d in %q", i, s)
		}
		token := s[i+1 : end]
		if token == "" {
			return nil, false, fmt.Errorf("produced mana: empty token in %q", s)
		}
		// Uppercase + pipe-split.
		buf := make([]byte, len(token))
		for j := 0; j < len(token); j++ {
			b := token[j]
			if b >= 'a' && b <= 'z' {
				b -= 'a' - 'A'
			}
			buf[j] = b
		}
		u := string(buf)
		// #2558: ":N" closes a different-colours slot.
		distinct := 0
		if k := strings.LastIndexByte(u, ':'); k >= 0 {
			if k+1 == len(u) || !allDigits(u[k+1:]) {
				return nil, false, fmt.Errorf("produced mana: bad different-colors count in %q", s)
			}
			v, err := strconv.Atoi(u[k+1:])
			if err != nil || v < 2 {
				return nil, false, fmt.Errorf("produced mana: a different-colors count must be at least 2 in %q", s)
			}
			distinct = v
			u = u[:k]
		}
		var options []string
		amounts := map[string]int{}
		counted := false
		start := 0
		for j := 0; j <= len(u); j++ {
			if j == len(u) || u[j] == '|' {
				seg := u[start:j]
				start = j + 1
				if len(seg) == 0 || !isColor(seg[0]) {
					return nil, false, fmt.Errorf("produced mana: unknown token %q in %q", seg, s)
				}
				n := 1
				if len(seg) > 1 {
					if !allDigits(seg[1:]) {
						return nil, false, fmt.Errorf("produced mana: unknown token %q in %q", seg, s)
					}
					v, perr := strconv.Atoi(seg[1:])
					if errors.Is(perr, strconv.ErrRange) {
						v, perr = MaxProducedMana+1, nil
					}
					if perr != nil {
						return nil, false, fmt.Errorf("produced mana: bad amount in %q: %w", s, perr)
					}
					if v > MaxProducedMana {
						v, capped = MaxProducedMana, true
					}
					n, counted = v, true
				}
				if n <= 0 {
					continue
				}
				color := seg[:1]
				if _, dup := amounts[color]; dup {
					// A derived pipe that names a colour twice
					// offers it once.
					continue
				}
				options = append(options, color)
				amounts[color] = n
			}
		}
		i = end + 1
		if distinct > 0 {
			if counted {
				return nil, false, fmt.Errorf("produced mana: a different-colors slot takes no amounts in %q", s)
			}
			if containsColor(options, "C") {
				return nil, false, fmt.Errorf("produced mana: colorless is not a color in %q", s)
			}
			switch {
			case len(options) < distinct:
				return nil, false, fmt.Errorf("produced mana: %d different colors from %d options in %q", distinct, len(options), s)
			case len(options) == distinct:
				// Every option is taken: no choice, one fixed slot each.
				for _, c := range options {
					out = append(out, ProducedManaEntry{Options: []string{c}})
				}
			default:
				out = append(out, ProducedManaEntry{Options: options, Distinct: distinct})
			}
			continue
		}
		switch {
		case len(options) == 0:
			// Every option counted zero: the slot adds nothing.
		case len(options) == 1:
			// "{G3}" is three ordinary {G} slots.
			for k := 0; k < amounts[options[0]]; k++ {
				out = append(out, ProducedManaEntry{Options: []string{options[0]}})
			}
		default:
			entry := ProducedManaEntry{Options: options}
			if counted {
				for _, c := range options {
					if amounts[c] != 1 {
						entry.Amounts = amounts
						break
					}
				}
			}
			out = append(out, entry)
		}
	}
	out, over := capProducedMana(out)
	return out, capped || over, nil
}
