package game

// tap_subtype_pump_hit_footprint_10321.go — what the trigger-order check
// makes of Myr Battlesphere's attack trigger (#10321): "you may tap X
// untapped Myr you control. If you do, this creature gets +X/+0 until end
// of turn and deals X damage to the player or planeswalker it's
// attacking." (FootprintTapSubtypePumpAndHitAttacked).
//
// THE PICK. The controller chooses, as the item resolves, any number of the
// untapped creatures of the subtype they control (none is a legal answer):
// an optional item that picks (optionalOrderShows), so an item that shows
// that player a hidden card first, or that itself decides something, keeps
// the prompt.
//
// THE CREATURES. Every creature of the subtype (as the source's text names
// it, CR 612.2) the controller controls is read through the layers, and
// every untapped one is written: any may be tapped. The set is read too
// (subtypeReads): a creature of the subtype that another item puts onto
// the battlefield under that player may join it, and a type grant may add
// one. A tapped one that another item untaps is a write of it, so it ties.
//
// THE PUMP AND THE DAMAGE. The source is pumped (FootprintPumpSource's
// record), and the player it attacks is declared to lose, at worst, one
// for each untapped creature of the subtype, for the elimination rules
// (FootprintDamageAttackedPlayer's player). An attack on a planeswalker or
// a battle, a player who has left, or a source whose damage does more than
// cost life (footprintDamageSourceLocked) is refused. So is a static that
// could change card types or subtypes on the board, which could make
// another creature one of the subtype partway through the batch.
//
// It emits EventCardsChosen, EventTapCard, EventDealDamage and
// EventChangeLife.

// FootprintTapSubtypePumpAndHitAttacked: the item's controller may tap any
// number of untapped creatures of Subtype they control, chosen as it
// resolves; the source gets +X/+0 and deals X damage to the player it is
// attacking, X the number tapped (Myr Battlesphere, #10321). See
// tap_subtype_pump_hit_footprint_10321.go.
const FootprintTapSubtypePumpAndHitAttacked FootprintKind = "tap_subtype_pump_and_hit_attacked"

// addTapSubtypePumpAndHitLocked adds a FootprintTapSubtypePumpAndHitAttacked
// step.
//
// Caller must hold g.mu.
func (g *Game) addTapSubtypePumpAndHitLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	you := t.Controller
	if s.Subtype == "" || g.Battlefield == nil {
		return false
	}
	if p := g.playerByIDLocked(you); p == nil || p.Eliminated {
		return false
	}
	if t.Trigger == nil || t.Trigger.Event.Kind != EventAttack {
		return false
	}
	defender := g.playerByIDLocked(t.Trigger.Event.Target)
	if defender == nil || defender.Eliminated {
		return false
	}
	word := g.TextReaderForEffect(t).TextSubtype(s.Subtype)
	if tc := g.boardTypeChangesLocked(); tc.cardTypes || tc.mayGive([]string{word}) {
		return false
	}
	if z := g.findCardZoneLocked(t.SourceCardID); z == nil || z.Kind != ZoneBattlefield {
		return false
	}
	if !g.footprintDamageSourceLocked(a, t.SourceCardID) {
		return false
	}
	most := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != you || !c.IsCreature() || !c.HasSubtype(word) {
			continue
		}
		if c.FaceDown {
			return false
		}
		a.reads[c.InstanceID] = true
		if !c.Tapped {
			a.writes[c.InstanceID] = true
			most++
		}
	}
	a.traitReads = true
	a.subtypeReads = append(a.subtypeReads, word)
	// The pump of the source, FootprintPumpSource's.
	a.reads[t.SourceCardID] = true
	a.pumped[t.SourceCardID] = true
	if most > 0 {
		a.life[defender.ID] |= lifeDown
		a.lifeLoss[defender.ID] += most
	}
	// The pick is the controller's, made as it resolves, and none is a
	// legal answer: an optional item that picks.
	a.optional = true
	a.picks = true
	a.emit(EventCardsChosen, EventTapCard, EventDealDamage, EventChangeLife)
	return true
}
