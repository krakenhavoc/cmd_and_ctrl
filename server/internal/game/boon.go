package game

import "github.com/google/uuid"

// boon.go — "if you have a boon" (S82 GAP7 f101, #6479; ADR 0099
// amendment 2026-11-24). A one-time boon is an EmblemDef with Boon set; it
// sits among its owner's emblems until its one trigger has triggered, so a
// player "has a boon" exactly while one of those objects is still there.

// PlayerHasBoonForEffect reports whether the player has a one-time boon that
// has not been used yet (Underbridge Warlock's "if you have a boon").
//
// Caller must hold g.mu (read or write).
func (g *Game) PlayerHasBoonForEffect(playerID uuid.UUID) bool {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Emblems == nil {
		return false
	}
	for _, c := range p.Emblems.Cards {
		if def := catalogDef(CatalogKey(c)); def != nil && def.Emblem != nil && def.Emblem.Boon {
			return true
		}
	}
	return false
}
