package game

import "github.com/google/uuid"

// autotap_cheap_sources.go answers one question for the legal
// enumerator's keep-mana locks (#9916): could any plan the auto-tapper
// makes for this controller spend a source that costs more than a tap
// and a point of life? legal's paymentDear counts exactly those, read
// off describePlanLocked's entries: a sacrifice (the row's own, or the
// last counter of a source that is sacrificed when it runs out), an
// exile, energy, a free once-each-turn row, or a card that pays from
// outside the battlefield.
//
// When the answer is no, every plan counts 0 and the probe's "is there a
// plan" is all paymentDear needs, and the probe skips the held-card
// climb (autoTapTopUpMemoLocked: "the answer is the same either way").
//
// The answer over-approximates: it reads every mana row of every
// permanent the controller controls and of every land, whether or not the
// planner would offer the row (gatherTapSources skips the permanents of
// others, but for lands under a piracy static), and
// every card in the piles gatherManaZoneSources walks, so a source it
// misses would be a source the planner cannot see either. A borrowed
// ability (layered borrows, which the planner reads beside the card's
// own rows) counts as dear without being read.

// ManaSourcesAllCheapForEffect reports that no plan for controller can
// spend a dear source. Caller must hold g.mu.
func (g *Game) ManaSourcesAllCheapForEffect(controller uuid.UUID) bool {
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			// gatherTapSources reads another player's land under a
			// piracy static, so foreign lands are read too.
			if c.Controller != controller && !c.IsLand() {
				continue
			}
			if len(layeredBorrows(c)) > 0 {
				return false
			}
			rows, _ := ManaAbilitiesWithOriginsOf(c)
			for j := range rows {
				if dearManaRow(&rows[j]) {
					return false
				}
			}
		}
	}
	p := g.playerByIDLocked(controller)
	if p == nil {
		return true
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
					return false
				}
			}
		}
	}
	return true
}

// dearManaRow is a battlefield row describePlanLocked could mark as more
// than a tap: it sacrifices or exiles its source, may use the source up,
// costs energy, or is a free once-each-turn row.
func dearManaRow(ab *ManaAbilityShape) bool {
	return ab.SacrificeCost || ab.ExileSelf || ab.EnergyCost > 0 ||
		ab.RiderSacrificeWhenOutOf != "" || autoTapFreeOncePerTurn(*ab)
}
