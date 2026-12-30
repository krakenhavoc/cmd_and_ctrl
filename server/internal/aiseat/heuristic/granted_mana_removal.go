package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// granted_mana_removal.go is Config.RemovalReadsGrantedMana, #9899's
// removal half. SacrificeReadsGrantedMana (granted_mana.go) charges the
// bot's own sacrifice of a grantor for the mana rows it grants. The same
// rows go when an opponent's grantor is removed: destroying Ring of Unity
// beside two Signets takes its own {C}{C} and each Signet's granted {C}{C},
// six mana a turn, where destroying one of the Signets takes two. The
// removal price read only the grantor's own rows, so a Disenchant priced
// the Ring like any other rock. With the switch on, an opposing grantor's
// removal is worth Weights.ManaPerExtra more for each mana a turn its
// controller's other permanents lose with it (grantedManaLost).

// grantedManaRemoval is what removing c, an opposing permanent, takes
// from its controller in the mana rows c grants, 0 with the switch off.
func (st *state) grantedManaRemoval(cfg Config, c *protocol.CardView) float64 {
	if !cfg.RemovalReadsGrantedMana || c == nil || c.Controller == st.me {
		return 0
	}
	return st.w.ManaPerExtra * float64(st.grantedManaLost(c, nil))
}
