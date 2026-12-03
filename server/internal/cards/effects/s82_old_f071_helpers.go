package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_f071_helpers.go — shared pieces for gap7 batch f071 (#6479).

// PairedWithADwarf is "each of those creatures" for a clause that also
// needs the partner to be a Dwarf (Tarelily, Lovestruck Archer's "If that
// creature is a Dwarf, both creatures have lifelink"): the source and its
// soulbond partner, only while that partner is a Dwarf (read through the
// layers).
func PairedWithADwarf(target *game.Card, g *game.Game, source *game.Card) bool {
	if source == nil {
		return false
	}
	p := g.PairedPartner(source)
	if p == nil || !p.HasSubtypeWord("Dwarf") {
		return false
	}
	return target.InstanceID == source.InstanceID || target.InstanceID == p.InstanceID
}
