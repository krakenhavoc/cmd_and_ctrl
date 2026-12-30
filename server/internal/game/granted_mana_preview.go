package game

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// granted_mana_preview.go — #9899's cast half: what a permanent card's
// mana grant would reach once it resolved.
//
// On the battlefield each granted mana row already names its grantor
// (ManaAbilityView.GrantedBy, ADR 0093 Decision 8). Off it, a card's
// grant reaches nothing, so a reader of Ring of Unity in a hand ("Artifacts
// you control have '{T}: Add {C}{C}.'") saw a seven-mana artifact with no
// ability at all. GrantedManaIfEntered asks the grant's own recipient
// predicate who it would reach now, with the card as its source under
// `controller` (a permanent spell resolves under its caster's control,
// CR 608.3a), and the card itself counted as one of them when the
// predicate takes it.

// GrantedManaPreview is one granted mana row and the permanents it would
// reach.
type GrantedManaPreview struct {
	// Produced is the granted row's fixed output ("{C}{C}").
	Produced string
	// Self is true when the card itself would carry the row.
	Self bool
	// Recipients are the controller's permanents, other than the card,
	// that would carry it, in battlefield order.
	Recipients []uuid.UUID
	// Adds is, beside each of Recipients, the mana a tap of it would make
	// with the row over the best its own rows make now (a tap pays for
	// one row): 2 on a plain artifact under Ring of Unity, 1 on a Signet
	// ("{1}, {T}: Add two"), 0 on a permanent that already taps for more.
	Adds []int
}

// GrantedManaIfEntered is, for each mana row card's battlefield statics
// grant (StaticAbility.GrantAbilities) whose only cost is {T} and whose
// output is fixed, the permanents it would reach if card entered the
// battlefield now under controller. Rows with any other cost, or a
// computed output, are left out: what they add is not a count of
// recipients. Nil when card grants no such row. Caller holds g's read
// lock.
func GrantedManaIfEntered(g *Game, card *Card, controller uuid.UUID) []GrantedManaPreview {
	if g == nil || card == nil {
		return nil
	}
	var out []GrantedManaPreview
	var src *Card
	for _, ab := range staticAbilitiesOf(card) {
		if ab.Layer != Layer6Ability || len(ab.GrantAbilities) == 0 || ab.AppliesTo == nil ||
			ab.GrantZone != "" || ab.AffectsSpells || len(ab.AffectsZones) > 0 ||
			!StaticFunctionsFromZone(ab, ZoneBattlefield) {
			continue
		}
		for _, key := range ab.GrantAbilities {
			def := catalogDef(GrantKey(key))
			if def == nil {
				continue
			}
			for _, row := range def.ManaAbilities {
				if !tapOnlyFixedManaRow(row) {
					continue
				}
				if src == nil {
					cp := *card
					cp.Controller = controller
					src = &cp
				}
				p := GrantedManaPreview{Produced: row.Produced, Self: ab.AppliesTo(src, g, src)}
				if g.Battlefield != nil {
					for i := range g.Battlefield.Cards {
						c := &g.Battlefield.Cards[i]
						if c.InstanceID == card.InstanceID || c.Controller != controller {
							continue
						}
						if ab.AppliesTo(c, g, src) {
							p.Recipients = append(p.Recipients, c.InstanceID)
							p.Adds = append(p.Adds, max(ProducedManaCount(row.Produced)-bestTapMana(c), 0))
						}
					}
				}
				if p.Self || len(p.Recipients) > 0 {
					out = append(out, p)
				}
			}
		}
	}
	return out
}

// tapOnlyFixedManaRow reports whether row's whole cost is {T} and its
// output is the fixed string Produced names.
func tapOnlyFixedManaRow(row ManaAbilityShape) bool {
	return row.TapCost && row.Produced != "" && row.ProducedFunc == nil && row.ManaCost == "" &&
		!row.SacrificeCost && row.SacrificeOther == nil && !row.ExileSelf && !row.ReturnSelf && !row.UntapCost &&
		row.LifeCost == 0 && row.EnergyCost == 0 && !row.ExertCost && len(row.Zones) == 0 && row.TapOthers == nil &&
		row.RemoveCounters == nil && row.AddCounter == nil
}

// bestTapMana is the most mana one tap of c makes now through any of its
// mana rows, each row's own mana cost taken off: 1 for a Signet's
// "{1}, {T}: Add {U}{B}", 0 for a permanent with no tap row. A row whose
// output is computed counts as one mana.
func bestTapMana(c *Card) int {
	best := 0
	for _, row := range ManaAbilitiesOf(c) {
		if !row.TapCost || row.SacrificeCost || row.ExileSelf || row.ReturnSelf || len(row.Zones) > 0 {
			continue
		}
		n := 1
		if row.ProducedFunc == nil && row.Produced != "" {
			n = ProducedManaCount(row.Produced)
		}
		if row.ManaCost != "" {
			if pc, err := ParseCost(row.ManaCost); err == nil {
				n -= pc.ManaValue()
			}
		}
		best = max(best, n)
	}
	return best
}

// ProducedManaCount is how much mana a fixed Produced string adds: one
// for each symbol, "{C}{C}" two, "{W|U|B|R|G}" one, and a symbol with a
// count its count: "{W|U|B|R|G:2}" (two mana of different colours) and
// "{W3|U3|B3|R3|G3}" (three of one colour). The heuristic's manaAmount
// reads the same grammar.
func ProducedManaCount(produced string) int {
	total := 0
	for {
		i := strings.IndexByte(produced, '{')
		if i < 0 {
			return total
		}
		j := strings.IndexByte(produced[i:], '}')
		if j < 0 {
			return total
		}
		sym := produced[i+1 : i+j]
		produced = produced[i+j+1:]
		if k := strings.LastIndexByte(sym, ':'); k >= 0 {
			if m, err := strconv.Atoi(sym[k+1:]); err == nil && m > 0 {
				total += m
				continue
			}
		}
		if k := strings.IndexByte(sym, '|'); k >= 0 {
			sym = sym[:k]
		}
		n := 1
		if k := strings.IndexAny(sym, "0123456789"); k > 0 {
			if m, err := strconv.Atoi(sym[k:]); err == nil && m > 0 {
				n = m
			}
		}
		total += n
	}
}
