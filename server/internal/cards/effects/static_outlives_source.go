package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// static_outlives_source.go — the registration guard for two static-row
// declarations (S82, Titania's Song; game/static_outlives_source.go):
//
//   - StaticAbility.SameSetAs (CR 613.6): the row reuses the set an
//     EARLIER-layer row of the same static began with. It must name a
//     row of the same list by its Label, in an earlier layer bucket, and
//     carry no AppliesTo of its own, which the layer pass never asks.
//   - StaticAbility.OutlivesSourceUntilEndOfTurn ("If this enchantment
//     leaves the battlefield, this effect continues until end of turn"):
//     only a battlefield static continues as its source leaves, so the
//     row may not declare another zone, a spell clause, a zone grant, an
//     off-battlefield clause or a designation gate; and a row it shares a
//     set with must declare it too, or the continued effect would lose
//     the set its later parts read.
//
// Either mistake would be a card that registers, looks complete and
// does something else, so it fails at boot with the reason.

// bucketBefore reports whether static a's layer bucket comes before b's
// (CR 613.1, 613.4).
func bucketBefore(a, b game.StaticAbility) bool {
	if a.Layer != b.Layer {
		return a.Layer < b.Layer
	}
	return a.Layer == game.Layer7PT && a.SubLayer < b.SubLayer
}

// CheckOutlivingAndSameSetRows is the guard. what names the list
// ("static") in the message.
func CheckOutlivingAndSameSetRows(card, what string, statics []game.StaticAbility) {
	for i, s := range statics {
		if s.OutlivesSourceUntilEndOfTurn {
			switch {
			case len(s.Zones) > 0 || s.AffectsSpells || s.GrantZone != "" || len(s.AffectsZones) > 0:
				panic(fmt.Sprintf("effects.Register: %q %s %d outlives its source but is not a battlefield static over permanents", card, what, i))
			case s.ActiveWhen.IsGate() || !s.StartsAtCounters.IsZero():
				panic(fmt.Sprintf("effects.Register: %q %s %d outlives its source but is gated on its source's state, which a departed source no longer has", card, what, i))
			}
		}
		if s.SameSetAs == "" {
			continue
		}
		if s.AppliesTo != nil {
			panic(fmt.Sprintf("effects.Register: %q %s %d reuses the set of %q and declares an AppliesTo the layer pass never asks", card, what, i, s.SameSetAs))
		}
		found := false
		for j, o := range statics {
			if j == i || o.Label != s.SameSetAs {
				continue
			}
			found = true
			switch {
			case !bucketBefore(o, s):
				panic(fmt.Sprintf("effects.Register: %q %s %d reuses the set of %q, which is not in an earlier layer", card, what, i, s.SameSetAs))
			case o.SameSetAs != "":
				panic(fmt.Sprintf("effects.Register: %q %s %d reuses the set of %q, which reuses another's: name the first row", card, what, i, s.SameSetAs))
			case o.OutlivesSourceUntilEndOfTurn != s.OutlivesSourceUntilEndOfTurn:
				panic(fmt.Sprintf("effects.Register: %q %s %d and the row whose set it reuses disagree on outliving their source", card, what, i))
			}
		}
		if !found {
			panic(fmt.Sprintf("effects.Register: %q %s %d reuses the set of %q, which names no row of this list", card, what, i, s.SameSetAs))
		}
	}
}
