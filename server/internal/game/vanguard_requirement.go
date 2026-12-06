package game

// vanguard_requirement.go — a vanguard's "Requirement —" line (S82 GAP7
// f225, ADR 0232).
//
// Ral's Vanguard prints "Requirement — Your starting deck contains only
// instant, sorcery, and land cards." The Comprehensive Rules have no rule
// for it; the card's own text is the rule, so a vanguard whose requirement
// a seat's starting deck does not meet is not dealt to that seat. The line
// is a closed key on the card's catalog row (CardDef.VanguardRequirement),
// never parsed from text.

// VanguardRequirement names a vanguard's printed requirement.
type VanguardRequirement string

// VanguardRequireOnlyInstantsSorceriesLands is "Your starting deck
// contains only instant, sorcery, and land cards." A commander in the
// command zone is part of the starting deck, so a Commander deck led by a
// creature never meets it.
const VanguardRequireOnlyInstantsSorceriesLands VanguardRequirement = "starting-deck-only-instants-sorceries-lands"

// vanguardRequirementMetLocked reports whether p's starting deck meets the
// requirement of the vanguard template t. A vanguard with no requirement
// is met by every deck; one whose key this build does not know is met by
// none.
//
// Caller must hold g.mu.
func (g *Game) vanguardRequirementMetLocked(t Card, p *Player) bool {
	def := catalogDef(CatalogKey(t))
	if def == nil || def.VanguardRequirement == "" {
		return true
	}
	if def.VanguardRequirement != VanguardRequireOnlyInstantsSorceriesLands {
		return false
	}
	for _, z := range []*Zone{p.Library, p.Hand, p.Command} {
		if z == nil {
			continue
		}
		for _, c := range z.Cards {
			if !c.IsLand() && !c.IsInstant() && !c.IsSorcery() {
				return false
			}
		}
	}
	return true
}
