package game

import "github.com/google/uuid"

// granted_replicate.go — CR 702.56, the replicate a PERMANENT gives the
// spells its controller casts ("Each instant and sorcery spell you cast has
// replicate.", Djinn Illuminatus):
//
//	702.56a Replicate is a keyword that represents two abilities. […] The
//	        second is a triggered ability that functions while the spell
//	        with replicate is on the stack. "Replicate [cost]" means "As
//	        an additional cost to cast this spell, you may pay [cost] any
//	        number of times" and "When you cast this spell, if a replicate
//	        cost was paid for it, copy it for each time its replicate cost
//	        was paid. If the spell has any targets, you may choose new
//	        targets for any of the copies."
//
// A PRINTED replicate is a catalog row on the card (effects.Replicate). A
// granted one has no row on the spell, and the trigger is the ENGINE's, as
// casualty's and conspire's are: it belongs to the spell, not to whatever
// granted the cost. So the copies are made when the granting permanent was
// sacrificed to pay for the spell, and an effect that doubles the triggered
// abilities of permanents (Veyran, Voice of Duality) does not double it. It
// is read off the paid record on the spell's EventCast (an intervening
// "if", CR 603.4) and copies from last-known information (CR 608.2h).
//
// The trigger used to be a row of the granting permanent. Those rows are
// kept for a restore only (effects.RetiredGrantedReplicateRow).

// KeywordReplicate names the trigger.
const KeywordReplicate = "replicate"

// grantedReplicateTrigger is the keyword's "when you cast this spell" half.
var grantedReplicateTrigger = TriggeredAbility{
	Keyword:   KeywordReplicate,
	FromStack: true,
	Watches:   []EventKind{EventCast},
	AppliesTo: func(ev Event, source *Card, _ Characteristic, g *Game) bool {
		return ev.CardID == source.InstanceID && grantedReplicatePaidLocked(g, source) > 0
	},
	Build: func(ev Event, source *Card, _ Characteristic, g *Game) *StackItem {
		item := NewKeyedTriggeredItem(source, source.Name+" — replicate: copy it", replicateCopyBody,
			EffectParams{Amount: grantedReplicatePaidLocked(g, source)})
		if ev.Actor != uuid.Nil {
			item.Controller, item.Owner = ev.Actor, ev.Actor
		}
		return item
	},
}

// replicateCopyBody is registered under "replicate/copy" (ADR 0041 P9), so
// a granted replicate trigger waiting on the stack is a restore point. The
// key is an on-disk identity: never renamed, never reused.
var replicateCopyBody = SimpleDelayedBody("replicate/copy", resolveGrantedReplicate)

// grantedReplicatePaidLocked is how many times a replicate cost a permanent
// granted was paid for the spell `spell`.
func grantedReplicatePaidLocked(g *Game, spell *Card) int {
	if g == nil || spell == nil {
		return 0
	}
	return GrantedOptionalTimesPaid(g.StackItemPaidForEffect(spell.InstanceID), ReplicateKey)
}

// resolveGrantedReplicate copies the spell once per payment, as one copy
// instruction (spell_copy_event.go), offering new targets for each copy.
func resolveGrantedReplicate(g *Game, item *StackItem) error {
	if item.Params.Amount <= 0 {
		return nil
	}
	err := g.CopySpellTimesForEffect(SpellCopy{
		Spell:               item.SourceCardID,
		Controller:          item.Controller,
		Times:               item.Params.Amount,
		MayChooseNewTargets: true,
		FromLastKnown:       true,
	})
	if err == ErrCardNotFound {
		return nil
	}
	return err
}

// harvestGrantedReplicateLocked fires the granted replicate trigger for the
// spell an EventCast names, beside its catalog FromStack triggers.
//
// Caller must hold g.mu in write mode.
func (g *Game) harvestGrantedReplicateLocked(pass *harvestPass, card *Card, lki Characteristic) {
	if !grantedReplicateTrigger.AppliesTo(pass.ev, card, lki, g) {
		return
	}
	g.harvestMatchLocked(pass, *card, lki, grantedReplicateTrigger, triggerOfSpell)
}
