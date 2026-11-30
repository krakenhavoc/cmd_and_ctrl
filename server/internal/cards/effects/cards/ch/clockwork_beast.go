package cardsch

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"

// Clockwork Beast — Artifact Creature — Beast {6}, 0/4 (Limited Edition Alpha,
// S82 OLD batch 905, #5642):
//
//	"This creature enters with seven +1/+0 counters on it.
//	 At end of combat, if this creature attacked or blocked this combat, remove
//	 a +1/+0 counter from it.
//	 {X}, {T}: Put up to X +1/+0 counters on this creature. This ability can't
//	 cause the total number of +1/+0 counters on this creature to be greater
//	 than seven. Activate only during your upkeep."
//
// Clockwork Steed's body with seven counters (OldB905ClockworkBeastSpec): the
// entry counters are a CR 614.1c replacement, the end-of-combat trigger carries
// its intervening "if" (CR 603.4) and the refill is a chosen number up to the
// room left under seven, paid with {X} and {T} in your upkeep.
//
// No simplification.
func init() {
	effects.Register(effects.OldB905ClockworkBeastSpec("eb97c8db-ac6c-476c-b14d-87785e9c82f0", "Clockwork Beast"))
}
