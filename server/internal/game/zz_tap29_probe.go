package game

import "strings"

// tap29 probe only: tags a cast payment by the costs it pays. NEVER MERGE.
func tap29Kind(card Card, params CastSpellParams) string {
	var tags []string
	if len(params.OptionalCosts) > 0 {
		tags = append(tags, "K"+itoaActs(len(params.OptionalCosts)))
	}
	if params.AlternativeCost != "" {
		tags = append(tags, "A="+params.AlternativeCost)
	}
	if params.FromZone != "" && params.FromZone != "hand" {
		tags = append(tags, "Z="+params.FromZone)
	}
	if params.CostBranch != nil {
		tags = append(tags, "B")
	}
	if len(params.Splices) > 0 {
		tags = append(tags, "S")
	}
	if len(tags) == 0 {
		return "cast"
	}
	return "cast[" + strings.Join(tags, ",") + "]:" + card.Name
}
