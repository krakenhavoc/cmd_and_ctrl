package game

import "github.com/google/uuid"

// activate_by_effect.go — S82 GAP11 seam S11-13 (#6479): an effect that
// activates another permanent's activated ability. The one printed case is
// The Kinnan Hirer's
//
//	"{5}{G}{U}: Activate the 5GU ability of each creature named Kinnan,
//	 Bonder Prodigy you control."
//
// Owner answer Q30 (docs/rulings/un-readings.md, "The Kinnan Hirer"): each
// activation is a real activation and its {5}{G}{U} is paid again (CR 602.2:
// to activate an ability is to put it on the stack and pay its costs); one
// you can't pay is not activated.
//
// So the effect runs the ordinary activation (activateCatalogAbilityLocked),
// the same path a player's activate_ability takes: every gate, every cost,
// the stack item under the activator (CR 602.2a), EventActivateAbility for
// "whenever you activate" triggers. Nothing new is stored, and no func is
// reachable from Game. The mana is paid from the activator's pool first and
// then by the auto-tapper (ActivateAbilityParams.AutoTap), since nobody holds
// priority mid-resolution to tap by hand; a player who wants to choose their
// sources floats the mana before the ability resolves (CR 605.3a). An
// activation the engine refuses — no way to pay, a "can't be activated"
// effect (CR 602.5), split second — is not made, and the rest still are.

// ActivateAbilityCostingForEffect activates, for `player`, each activated
// ability of the battlefield permanent `source` whose mana cost is exactly
// `manaCost` ("the 5GU ability"), one after another. It returns how many were
// activated. A row the activation path refuses is skipped (Q30: "one you
// can't pay is not activated").
//
// Caller must hold g.mu in write mode (a resolving effect).
func (g *Game) ActivateAbilityCostingForEffect(player, source uuid.UUID, manaCost string) int {
	src := findBattlefieldCard(g, source)
	if src == nil || player == uuid.Nil {
		return 0
	}
	rows, origins := activatedAbilityRows(src, true)
	var refs []string
	var idx []int
	for i, ab := range rows {
		if ab.Cost.Mana == manaCost {
			refs = append(refs, origins.Ref(i))
			idx = append(idx, i)
		}
	}
	n := 0
	for k := range idx {
		if findBattlefieldCard(g, source) == nil {
			break
		}
		if err := g.activateCatalogAbilityLocked(player, source, idx[k], ActivateAbilityParams{Ref: refs[k], AutoTap: true}); err == nil {
			n++
		}
	}
	return n
}
