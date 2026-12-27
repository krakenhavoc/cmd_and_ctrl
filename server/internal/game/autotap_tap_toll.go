package game

import "github.com/google/uuid"

// autotap_tap_toll.go — tap55 (#8386, #8387): what another permanent's
// trigger charges for a tap for mana.
//
// City of Brass's own "whenever this becomes tapped" damage has been pain
// since #6994 (TriggeredAbility.TapSelfDamage). The same toll can sit on
// another permanent or on a face-up plane: Manabarbs and Tember City deal 1
// damage to whoever taps a land for mana, Price of Glory destroys a land
// tapped off its controller's turn, and an opponent's Vorinclex keeps it
// tapped through the next untap step. The planner read every such land as
// free and spent it ahead of a Mind Stone that pays the same for nothing.
//
// A row declares its toll (TriggeredAbility.TapToll). The planner adds the
// damage to the candidate's Pain, so it ranks with the painlands and counts
// against the plan's life budget (#2392), and ranks a lost or locked
// permanent with #1242's Frozen, behind every source that costs only its
// tap. ORDERING ONLY: the trigger fires by its own AppliesTo, as it always
// has, on the tap the executor makes, and a land that alone makes a colour
// is still tapped for it.

// TapTollObject is what a TapToll watches being tapped for mana.
type TapTollObject uint8

const (
	// TapTollLand is a land (the zero value: Manabarbs).
	TapTollLand TapTollObject = iota
	// TapTollArtifact is an artifact (Haunting Wind, Treasure Nabber).
	TapTollArtifact
)

// TapToll is TriggeredAbility.TapToll: data, no func, so the closure
// census does not move.
type TapToll struct {
	// Damage is the damage dealt to the player who tapped it.
	Damage int
	// Loss marks a toll that takes the tapped permanent or keeps it
	// tapped: destroyed, returned to hand, stolen, or kept from untapping.
	Loss bool
	// Of is what is watched; Nonbasic narrows a land to one without the
	// basic supertype (Burning Earth), Subtype to one with that subtype
	// (Scald's Island).
	Of       TapTollObject
	Nonbasic bool
	Subtype  string
	// OpponentsOnly: only a tap by an opponent of the row's controller
	// (Vorinclex, Mana Web, War's Toll, Treasure Nabber).
	OpponentsOnly bool
	// OffTurnOnly: only a tap made when it is not the tapping player's
	// turn (Price of Glory).
	OffTurnOnly bool
	// Gift marks a toll that gives each opponent of the tapper something
	// (tap70 #8651: Forbidden Peach Orchard's Food). The planner tiers
	// such a tap as it tiers a source's own trigger that acts on an
	// opponent (tapSource.Table, #8432).
	Gift bool
	// ControllerOnly: only a tap by the row's controller ("whenever you
	// tap": Forbidden Peach Orchard, whose controller is the planar
	// controller, CR 901.6).
	ControllerOnly bool
}

func (t TapToll) declared() bool { return t.Damage > 0 || t.Loss || t.Gift }

// boundTapToll is a declared toll with the controller of its source.
type boundTapToll struct {
	toll       TapToll
	controller uuid.UUID
	// mate: the controller is the tapper's teammate, so no opponent of
	// theirs (CR 102.3; tap73, #8696). Bound per gather, for its tapper.
	mate bool
}

// tapTollsLocked is every declared toll in play: the battlefield's rows,
// a face-up vanguard's or conspiracy's (CR 902.7) and a face-up plane's
// (CR 901.7), each bound for `tapper`. Nil on nearly every board.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) tapTollsLocked(tapper uuid.UUID) []boundTapToll {
	if g.Battlefield == nil {
		return nil
	}
	var out []boundTapToll
	add := func(c *Card) {
		for _, t := range triggersOf(c) {
			if t.TapToll.declared() {
				out = append(out, boundTapToll{toll: t.TapToll, controller: c.Controller, mate: g.AreTeammates(tapper, c.Controller)})
			}
		}
	}
	for i := range g.Battlefield.Cards {
		add(&g.Battlefield.Cards[i])
	}
	for _, c := range g.commandZoneRuleSourcesLocked() {
		add(c)
	}
	for _, c := range g.planarManaTriggerSourcesLocked() {
		add(c)
	}
	return out
}

// tapTollOf is what tapping `c` for mana costs `tapper` under `tolls`: the
// damage it takes, whether the permanent is lost or kept tapped, and
// whether each opponent is given something. `ownTurn` is whether it is
// `tapper`'s turn (CR 805.4a: a teammate's too under shared team turns).
func tapTollOf(tolls []boundTapToll, c *Card, tapper uuid.UUID, ownTurn bool) (damage int, loss, gift bool) {
	for _, b := range tolls {
		t := b.toll
		switch t.Of {
		case TapTollLand:
			if !c.IsLand() {
				continue
			}
		case TapTollArtifact:
			if !c.IsArtifact() {
				continue
			}
		}
		if t.Nonbasic && c.HasSupertype("basic") {
			continue
		}
		if t.Subtype != "" && !c.HasSubtype(t.Subtype) {
			continue
		}
		if t.OpponentsOnly && (b.controller == tapper || b.mate) {
			continue
		}
		if t.ControllerOnly && b.controller != tapper {
			continue
		}
		if t.OffTurnOnly && ownTurn {
			continue
		}
		damage += t.Damage
		loss = loss || t.Loss
		gift = gift || t.Gift
	}
	return damage, loss, gift
}

// tapTollDamage is the damage the tolls deal `controller` for tapping `c`
// with `picked`: zero unless the ability taps it (CR 106.12: only an
// ability with {T} in its cost taps a permanent for mana). `c` by value,
// as sourceFrozenLocked takes it, so the gather's loop copy stays off the
// heap.
func tapTollDamage(tolls []boundTapToll, c Card, picked *ManaAbilityShape, controller uuid.UUID, ownTurn bool) int {
	if len(tolls) == 0 || picked == nil || !picked.TapCost {
		return 0
	}
	d, _, _ := tapTollOf(tolls, &c, controller, ownTurn)
	return d
}

// tapTollLoss reports whether a toll takes `c` or keeps it tapped when
// `controller` taps it for mana. The caller asks only of a tap.
func tapTollLoss(tolls []boundTapToll, c Card, controller uuid.UUID, ownTurn bool) bool {
	if len(tolls) == 0 {
		return false
	}
	_, loss, _ := tapTollOf(tolls, &c, controller, ownTurn)
	return loss
}

// tapTollGift reports whether a toll gives each opponent something when
// `controller` taps `c` with `picked` (tap70 #8651): zero unless the
// ability taps it, as tapTollDamage.
func tapTollGift(tolls []boundTapToll, c Card, picked *ManaAbilityShape, controller uuid.UUID, ownTurn bool) bool {
	if len(tolls) == 0 || picked == nil || !picked.TapCost {
		return false
	}
	_, _, gift := tapTollOf(tolls, &c, controller, ownTurn)
	return gift
}
