package game

import "github.com/google/uuid"

// growing_copy_footprint_10406.go — #10406 (trig204's audit, seed 204000
// T14–T15): a batch beside the offspring Zinnia, Valley's Voice gave
// Skycat Sovereign asked "can't yet compare Skycat Sovereign's trigger".
// The offspring copy carries Skycat's "This creature gets +1/+1 for each
// other creature you control with flying", and the check refused any
// static a token copy brings but a keyword grant or an activated-ability
// grant (addTokenCopyLocked).
//
// Such a static applies to nothing but the copy (SelfOnly) and reads
// nothing but the permanents on the battlefield, growing as one enters
// (GrowsWithPermanents, #9494). It is read continuously (CR 611.3a), so
// after the batch the copy's size is the same whichever order it
// resolved in. Two things could still see the order:
//   - another item that reads a characteristic, the board or the set of
//     creatures as it resolves: with the copy in play first, the copy's
//     size (or its static's count) is part of what it reads;
//   - a static on the board that could lower the copy's toughness as it
//     enters (enteringToughnessStaticLocked): whether it survives (CR
//     704.5f) can turn on the permanents that have entered by then.
// Either keeps the batch asking.

// allSelfGrowingWithPermanents reports statics that are each a layer-7
// power and toughness static declared SelfOnly and GrowsWithPermanents.
func allSelfGrowingWithPermanents(sts []StaticAbility) bool {
	for i := range sts {
		st := &sts[i]
		if st.Layer != Layer7PT || !st.SelfOnly || !st.GrowsWithPermanents || st.RemovesAbilities {
			return false
		}
	}
	return true
}

// growingCopyOrderShowsLocked reports whether a can see the order against
// b, an item that makes a token copy with a growing self-only static.
//
// Caller must hold g.mu.
func (g *Game) growingCopyOrderShowsLocked(a, b *triggerAccess) (triggerOrderWhy, bool) {
	if card, ok := g.enteringToughnessStaticLocked(); ok {
		return triggerOrderWhy{reason: TriggerOrderReasonCharacteristic, card: card, token: true}, true
	}
	if a.charReads || a.boardReads || a.creatureSetReads || a.artifactCreatureSetReads || a.ownedSetReads ||
		a.traitReads || a.powerCompared != [2]uuid.UUID{} || a.attackingSetReads {
		return triggerOrderWhy{reason: TriggerOrderReasonCharacteristic, card: g.whyCardNameLocked(b.source), token: true}, true
	}
	return triggerOrderWhy{}, false
}
