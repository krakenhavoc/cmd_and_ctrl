package effects

import (
	"reflect"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// keyword_blind.go is which statics read no keyword ability
// (game.StaticAbility.KeywordBlind, #8089, #8488, ADR 0018's ninety-fourth
// amendment). The trigger-order check asks it of every static in play
// before it reads past a keyword grant.
//
// A static's AppliesTo and Apply are closures, so the registry knows only
// the ones the shared constructors build: a TribeFilter's Matches (types,
// controller and the source's own text) or AttachedToSource for whom it
// applies to, and a fixed pump or a keyword grant for what it gives. A card
// file that swaps either closure for its own ("as long as you control a
// creature with flying, …") is no longer one of them, and gets no
// declaration. One whose own closure reads no keyword may set KeywordBlind
// itself.

// closurePC is the code pointer every closure of one func literal shares.
// The constructors named below are marked noinline, as Do is, so an
// inlined copy cannot have a different one; if it ever did, the static
// would go undeclared and keep its prompt.
func closurePC(f any) uintptr { return reflect.ValueOf(f).Pointer() }

var keywordBlindAppliesPCs = map[uintptr]bool{
	closurePC(TribeFilter{}.Matches): true,
	closurePC(AttachedToSource):      true,
}

var keywordBlindApplyPCs = map[uintptr]bool{
	closurePC(TribalAnthem(TribeFilter{}, 1, 1).Apply):             true,
	closurePC(PumpAttached(1, 1).Apply):                            true,
	closurePC(KeywordGrant(TribeFilter{}.Matches, "flying").Apply): true,
	closurePC(GrantToAttached("flying").Apply):                     true,
}

// classifyKeywordBlind declares KeywordBlind on each static the shared
// constructors built and no card file changed. It only adds the
// declaration. The slice is copied before it is changed, so the card
// file's own is untouched.
func classifyKeywordBlind(d *game.CardDef) {
	if d == nil {
		return
	}
	copied := false
	for i := range d.Static {
		st := d.Static[i]
		if st.KeywordBlind || st.AppliesTo == nil || st.Apply == nil ||
			!keywordBlindAppliesPCs[closurePC(st.AppliesTo)] || !keywordBlindApplyPCs[closurePC(st.Apply)] {
			continue
		}
		if !copied {
			d.Static = append([]game.StaticAbility(nil), d.Static...)
			copied = true
		}
		d.Static[i].KeywordBlind = true
	}
}
