package game

import "github.com/google/uuid"

// mana_unplain_sources.go names, for the legal enumerator's keep-mana locks
// (#9915), every source a plan for this controller could spend that is
// not a plain one: the dear sources ManaSourcesAllCheapForEffect (#9916)
// asks about (more than a tap and a point of life), and the sources the
// ordinary planner does not plan as plain taps (a mana cost to activate,
// as a Signet's; another permanent tapped or sacrificed; counters
// removed). legal sets them all aside to ask the planner's probe whether
// plain sources alone pay. They are named together because the ordinary
// planner reaches for a Treasure before it builds a Signet's chain: with
// a Signet and a Treasure beside one blue painland, {U}{U} was paid with
// the Treasure, so a probe that kept the Signet answered yes where the
// plan spent a Treasure.
//
// It walks what ManaSourcesAllCheapForEffect walks, in the same order,
// and names a source wherever that function would answer false, so the
// list is empty only when that function answers true
// (TestDearManaSourcesAgreeWithAllCheap in legal pins it). A source with
// a plain row beside its other one (a land with a sacrifice ability too)
// is named whole: setting it aside costs the probe its plain row as well,
// which can only make the probe answer no and send the caller to the
// full plan.

// UnplainManaSourcesForEffect lists the instance IDs of the sources a
// plan for controller could spend that are not plain: a permanent (the
// controller's, or any land) with a dear or unplain mana row or a
// borrowed ability, and a card in a mana zone with a row that works from
// there. Caller must hold g.mu.
func (g *Game) UnplainManaSourcesForEffect(controller uuid.UUID) []uuid.UUID {
	var ids []uuid.UUID
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller != controller && !c.IsLand() {
				continue
			}
			if len(layeredBorrows(c)) > 0 {
				ids = append(ids, c.InstanceID)
				continue
			}
			rows, _ := ManaAbilitiesWithOriginsOf(c)
			for j := range rows {
				if dearManaRow(&rows[j]) || unplainManaRow(&rows[j]) {
					ids = append(ids, c.InstanceID)
					break
				}
			}
		}
	}
	p := g.playerByIDLocked(controller)
	if p == nil {
		return ids
	}
	for _, kind := range supportedManaAbilityZones {
		pile := playerManaZone(p, kind)
		if pile == nil {
			continue
		}
		for i := range pile.Cards {
			rows := manaAbilitiesOf(&pile.Cards[i])
			for j := range rows {
				if ManaAbilityFunctionsFromZone(rows[j], kind) {
					ids = append(ids, pile.Cards[i].InstanceID)
					break
				}
			}
		}
	}
	return ids
}

// unplainManaRow is a battlefield row the ordinary planner doesn't plan
// as a plain tap: one with a mana cost to activate, or one that taps,
// sacrifices or spends something besides its own source.
func unplainManaRow(ab *ManaAbilityShape) bool {
	return ab.ManaCost != "" || ab.TapOthers != nil || ab.SacrificeOther != nil || ab.RemoveCounters != nil
}
