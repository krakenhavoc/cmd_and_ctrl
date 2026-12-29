package game

import "github.com/google/uuid"

// mana_keep.go — mana a player does not lose as steps and phases end
// (CR 106.4, CR 500.5; #2166, ADR 0040 amendment 2026-10-05).
//
// emptyAllManaPoolsLocked used to drop every token at every step entry.
// Two shapes of printed text change that, and they are two readers over
// the same sweep:
//
//   - A STATIC over a player's pool, derived from the battlefield and
//     never stored (CatalogManaPool, the CatalogHandSize pattern):
//     Upwelling "players don't lose unspent mana", Omnath "unspent green
//     mana", Leyline Tyrant "unspent red mana", and Kruphix, God of
//     Horizons' "if you would lose unspent mana, that mana becomes
//     colorless instead". The static leaving ends it at once, so the next
//     boundary empties normally.
//
//   - MANA MARKED when it is produced: "until end of turn, you don't lose
//     this mana as steps and phases end" (Karn, Legacy Reforged, Savage
//     Ventmaw). The mark is a ManaRiderKeepUntilEndOfTurn rider on the
//     token, so it rides every mint route and the snapshot. It expires
//     when the cleanup step begins (CR 514.2 ends "until end of turn"
//     effects there) — or at the next untap, for a turn that ended
//     without one — and the mana is then an ordinary token, lost (or
//     converted) like any other.
//
// A granted statement with a duration ("until end of turn, you don't
// lose unspent red mana", The Last Agni Kai) is a third source:
// PlayerStatic.KeepManaColors, read through the same duration test every
// player-level grant uses.
//
// Kruphix's conversion keeps the token's restrictions and riders: only
// its colour changes, so a Karn-style restricted mana stays restricted.

// ManaPoolPlayers is who a mana-pool static reaches, relative to the
// controller of the permanent that has it.
type ManaPoolPlayers int

const (
	// ManaPoolYou — "you don't lose …". The zero value.
	ManaPoolYou ManaPoolPlayers = iota
	// ManaPoolEachPlayer — "players don't lose …" (Upwelling).
	ManaPoolEachPlayer
)

// ManaPoolKind is what a mana-pool static does to mana that would be lost.
type ManaPoolKind int

const (
	// ManaPoolKeep — the mana stays. Colors narrows it; nil is all mana,
	// colourless included.
	ManaPoolKeep ManaPoolKind = iota
	// ManaPoolBecomesColorless — the mana that would be lost becomes
	// colourless and stays (Kruphix). Colors is unused.
	ManaPoolBecomesColorless
	// ManaPoolBecomesRed — the mana that would be lost becomes red and
	// stays (Ozai, the Phoenix King). Red mana stays red, so it is kept
	// too. Colors is unused. Like Kruphix's, the conversion keeps the
	// token's restrictions and riders (the Ozai ruling).
	ManaPoolBecomesRed
	// ManaPoolBecomesBlack — the mana that would be lost becomes black and
	// stays (Omnath, Locus of All). Black mana stays black, so it is kept
	// too. Colors is unused. Like Kruphix's, the conversion keeps the
	// token's restrictions and riders.
	ManaPoolBecomesBlack
	// ManaPoolLosesLife — "a player losing unspent mana causes that player
	// to lose that much life" (Yurlok of Scorch Thrash, the old "mana
	// burn"). It keeps and converts nothing: the mana is lost as it always
	// is, and the player then loses that many life. Read for every player
	// when the static is ManaPoolEachPlayer. Colors is unused.
	ManaPoolLosesLife
)

// ManaPoolStatic is ONE printed static over a player's mana pool.
// Catalog data, declared on effects.Spec.ManaPool; never serialised.
type ManaPoolStatic struct {
	Players ManaPoolPlayers
	Kind    ManaPoolKind
	// Colors are the colours a ManaPoolKeep covers ("G", "R", …); empty
	// is every mana.
	Colors []string
	// When is the designation gate (ADR 0071); the zero value is none.
	When Designation
}

// reaches reports whether the static, on a permanent `controller`
// controls, applies to player `p`.
func (s ManaPoolStatic) reaches(controller, p uuid.UUID) bool {
	if s.Players == ManaPoolEachPlayer {
		return true
	}
	return p == controller
}

// CatalogManaPool returns the mana-pool statics a catalog entry
// declares. A nil hook means no catalog is wired and nothing is kept.
var CatalogManaPool func(oracleID string) []ManaPoolStatic

// manaPoolRules is what the battlefield and the player's grants say
// about a pool right now.
type manaPoolRules struct {
	keepAll    bool
	keepColors map[string]bool
	// convertTo is the colour mana that would be lost becomes ("C" for
	// Kruphix, "R" for Ozai, "B" for Omnath, Locus of All); empty converts nothing. With two converting
	// statics live, the first on the battlefield wins.
	convertTo string
	// burn is Yurlok's "a player losing unspent mana causes that player to
	// lose that much life": the player loses life equal to the mana lost.
	burn bool
}

func (r manaPoolRules) keeps(color string) bool {
	return r.keepAll || r.keepColors[color]
}

// manaPoolRulesLocked derives the rules for `p`. Derived on every call
// and stored nowhere, so a static that leaves stops applying at the very
// next boundary. endOfTurn is true when the boundary is the one that ends
// "until end of turn" grants.
func (g *Game) manaPoolRulesLocked(p *Player, endOfTurn bool) manaPoolRules {
	var r manaPoolRules
	add := func(s ManaPoolStatic) {
		switch s.Kind {
		case ManaPoolBecomesColorless:
			if r.convertTo == "" {
				r.convertTo = "C"
			}
		case ManaPoolBecomesRed:
			if r.convertTo == "" {
				r.convertTo = "R"
			}
		case ManaPoolBecomesBlack:
			if r.convertTo == "" {
				r.convertTo = "B"
			}
		case ManaPoolLosesLife:
			r.burn = true
		case ManaPoolKeep:
			if len(s.Colors) == 0 {
				r.keepAll = true
				return
			}
			if r.keepColors == nil {
				r.keepColors = map[string]bool{}
			}
			for _, c := range s.Colors {
				r.keepColors[c] = true
			}
		}
	}
	if CatalogManaPool != nil && g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			// CatalogAbilityKey: these are static abilities, and a
			// permanent that has lost its abilities gives nothing.
			key := catalogAbilityKeyOf(c)
			if key == "" {
				continue
			}
			for _, s := range CatalogManaPool(key) {
				if s.reaches(c.Controller, p.ID) && s.When.Active(*c) {
					add(s)
				}
			}
		}
	}
	// S10-06: and the face-up planar cards, whose static abilities function
	// from the command zone (CR 901.7) under the planar controller (CR
	// 901.6): Jace's Zendikar's "A player losing unspent mana causes that
	// player to lose that much life."
	if CatalogManaPool != nil && g.Planechase != nil && g.PlanarFaceUp != nil {
		for i := range g.PlanarFaceUp.Cards {
			c := &g.PlanarFaceUp.Cards[i]
			key := catalogAbilityKeyOf(c)
			if key == "" {
				continue
			}
			for _, s := range CatalogManaPool(key) {
				if s.reaches(c.Controller, p.ID) && s.When.Active(*c) {
					add(s)
				}
			}
		}
	}
	for _, s := range p.Statics {
		if len(s.KeepManaColors) == 0 || g.durationExpiredLocked(s.Duration, endOfTurn) {
			continue
		}
		add(ManaPoolStatic{Kind: ManaPoolKeep, Colors: s.KeepManaColors})
	}
	return r
}

// KeepsUnspentMana reports whether anything stops p's unspent mana from
// being lost as this step ends (Upwelling, Omnath, Kruphix): some colour
// is kept, or lost mana becomes another. Caller must hold g.mu.
func (g *Game) KeepsUnspentMana(player uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	if p == nil {
		return false
	}
	r := g.manaPoolRulesLocked(p, false)
	return r.keepAll || len(r.keepColors) > 0 || r.convertTo != ""
}

// GrantKeepManaForEffect is "until <duration>, you don't lose unspent
// <colours> mana as steps and phases end" (The Last Agni Kai). Caller
// must hold g.mu (write). Empty colours is a no-op.
func (g *Game) GrantKeepManaForEffect(player uuid.UUID, colors []string, label string, source uuid.UUID, d Duration) {
	p := g.playerByIDLocked(player)
	if p == nil || len(colors) == 0 {
		return
	}
	p.Statics = append(p.Statics, PlayerStatic{
		KeepManaColors: append([]string(nil), colors...),
		Source:         source,
		Label:          label,
		Duration:       d,
	})
}

// hasKeepMark reports whether the token carries the keep-until-end-of-turn
// mark.
func (t ManaToken) hasKeepMark() bool {
	for _, r := range t.Riders {
		if r.Kind == ManaRiderKeepUntilEndOfTurn {
			return true
		}
	}
	return false
}

// withoutKeepMark returns the token with the mark stripped (fresh rider
// slice), for the moment it expires.
func (t ManaToken) withoutKeepMark() ManaToken {
	return t.withoutRider(ManaRiderKeepUntilEndOfTurn)
}

// hasKeepUntilEndOfCombatMark reports whether the token carries the
// "lasts until end of combat" mark (firebending).
func (t ManaToken) hasKeepUntilEndOfCombatMark() bool {
	for _, r := range t.Riders {
		if r.Kind == ManaRiderKeepUntilEndOfCombat {
			return true
		}
	}
	return false
}

// lasting ranks how long the token stays in the pool on its own mark: 0
// until the step ends, 1 until end of combat, 2 until end of turn. What the
// player's statics keep goes by colour, so it never tells two mana of one
// colour apart and isn't counted.
func (t ManaToken) lasting() int {
	switch {
	case t.hasKeepMark():
		return 2
	case t.hasKeepUntilEndOfCombatMark():
		return 1
	}
	return 0
}

// withoutRider returns the token with every rider of `kind` stripped
// (fresh rider slice).
func (t ManaToken) withoutRider(kind ManaRiderKind) ManaToken {
	var riders []ManaSpendRider
	for _, r := range t.Riders {
		if r.Kind != kind {
			riders = append(riders, r)
		}
	}
	t.Riders = copyManaRiders(riders)
	return t
}

// sweepManaPoolLocked is the CR 106.4 step-boundary sweep for one
// player: it keeps what the player's rules and marks allow, converts
// what Kruphix converts, and returns how many mana were LOST (a
// converted mana is not lost). Each run (#3041) is kept, converted or
// lost whole: every rule here reads the run's colour and marks, which
// its mana share. Caller must hold g.mu (write).
func (g *Game) sweepManaPoolLocked(p *Player) int {
	// The boundary that ends "until end of turn": cleanup begins (CR
	// 514.2), or a new turn's untap when no cleanup ran in between.
	endOfTurn := g.Turn.Step == StepCleanup || g.Turn.Step == StepUntap
	rules := g.manaPoolRulesLocked(p, endOfTurn)
	var kept ManaPool
	lost := 0
	inCombat := stepPhase[g.Turn.Step] == PhaseCombat
	for _, t := range p.ManaPool {
		if out, ok := sweepToken(t, rules, endOfTurn, inCombat); ok {
			kept = append(kept, out)
			continue
		}
		lost += t.N()
	}
	p.ManaPool = kept
	// A sweep that only kept or converted emits no emptied event, but
	// a conversion changes the colour counts a pool-reading static sees.
	invalidateLayersForManaPoolLocked(g)
	return lost
}

// sweepToken is one token's fate at a step boundary: the token as it
// goes on (a mark expired, a colour converted) and true when it stays,
// or false when it is lost. endOfTurn and inCombat describe the step
// being entered. The sweep and ManaKeptAtStepEndLocked's forecast share
// it, so the pool view can't promise what the sweep won't keep.
func sweepToken(t ManaToken, rules manaPoolRules, endOfTurn, inCombat bool) (ManaToken, bool) {
	if t.hasKeepUntilEndOfCombatMark() {
		// "Until end of combat": kept while the new step is still in
		// the combat phase, an ordinary token the moment it is not.
		if inCombat {
			return t, true
		}
		t = t.withoutRider(ManaRiderKeepUntilEndOfCombat)
	}
	if t.hasKeepMark() {
		if !endOfTurn {
			return t, true
		}
		t = t.withoutKeepMark()
	}
	switch {
	case rules.keeps(t.Color):
		return t, true
	case rules.convertTo != "":
		t.Color = rules.convertTo
		return t, true
	}
	return t, false
}

// ManaKeptAtStepEndLocked forecasts the sweep that runs when the current
// step ends (CR 106.4, CR 500.5): for each token of `player`'s pool, in
// order, whether that mana stays (kept by a mark or a static, or
// converted by Kruphix, Ozai or Omnath, Locus of All) rather than being
// lost. It is what the pool view tells a player before passing (#9866).
//
// The forecast takes the next step to be the one that ordinarily follows
// (turnSequence, the untap after the cleanup). A skipped or added step (an
// extra combat, a skipped combat phase) can make it wrong for that one
// boundary; the sweep itself never reads it. Nil for an empty pool or an
// unknown player. Caller must hold g.mu (read).
func (g *Game) ManaKeptAtStepEndLocked(player uuid.UUID) []bool {
	p := g.playerByIDLocked(player)
	if p == nil || len(p.ManaPool) == 0 {
		return nil
	}
	next := ordinaryNextStep(g.Turn.Step)
	endOfTurn := next == StepCleanup || next == StepUntap
	inCombat := stepPhase[next] == PhaseCombat
	rules := g.manaPoolRulesLocked(p, endOfTurn)
	out := make([]bool, len(p.ManaPool))
	for i, t := range p.ManaPool {
		_, out[i] = sweepToken(t, rules, endOfTurn, inCombat)
	}
	return out
}

// ordinaryNextStep is the step turnSequence puts after `s`: the untap
// after the cleanup, and the untap for a step it doesn't know.
func ordinaryNextStep(s Step) Step {
	for i, t := range turnSequence {
		if t == s && i+1 < len(turnSequence) {
			return turnSequence[i+1]
		}
	}
	return StepUntap
}

// manaBurnLocked is ManaPoolLosesLife's effect: a player who lost `n`
// unspent mana loses that much life, if a static on the battlefield says
// so. Run after the mana is gone, by both ways a pool is emptied (the CR
// 106.4 step-boundary sweep and "loses all unspent mana"). Caller must hold
// g.mu (write).
func (g *Game) manaBurnLocked(p *Player, n int) {
	if n <= 0 || p == nil || p.Eliminated || !g.manaPoolRulesLocked(p, false).burn {
		return
	}
	_ = g.changePlayerLifeWithTailLocked(uuid.Nil, p.ID, -n, nil)
}
