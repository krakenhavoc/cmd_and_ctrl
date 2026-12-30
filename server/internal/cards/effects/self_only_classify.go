package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// self_only_classify.go — #10123: a static whose AppliesTo is SelfOnly
// itself applies to no object but its own source, which is what
// game.StaticAbility.SelfOnly declares. Card files that wrote AppliesTo:
// SelfOnly without the declaration (Smoldering Stagecoach's power, a
// characteristic-defining ability, CR 604.3) left the trigger-order check
// reading them as statics that could change any permanent's toughness, so a
// finality counter elsewhere on the board made every card-moving batch ask
// (CR 122.1h; staysOnBattlefieldLocked's boardProps.open).

var selfOnlyPC = closurePC(SelfOnly)

// classifySelfOnly declares SelfOnly on each static whose AppliesTo is
// SelfOnly. It only adds the declaration, and an ActiveWhen or anything
// else the static narrows by still applies to the source alone. The slice
// is copied before it is changed, so the card file's own is untouched.
func classifySelfOnly(d *game.CardDef) {
	if d == nil {
		return
	}
	copied := false
	for i := range d.Static {
		st := d.Static[i]
		if st.SelfOnly || st.AppliesTo == nil || closurePC(st.AppliesTo) != selfOnlyPC {
			continue
		}
		if !copied {
			d.Static = append([]game.StaticAbility(nil), d.Static...)
			copied = true
		}
		d.Static[i].SelfOnly = true
	}
}
