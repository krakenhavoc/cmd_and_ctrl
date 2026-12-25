package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// waitmain_graveyard.go is Config.WaitForMainFromGraveyard: waitmain.go's
// gate for an instant-speed activation of a card in the bot's own
// graveyard.
//
// activationWaitsForMain reads an activation off a battlefield permanent
// and handPlayWaitsForMain one off a card in hand, so a graveyard row
// that costs mana and may be activated any time was neither, and spent
// the main phase's mana as before the gate. data98 (seed 9898102,
// lcc-ahoy-mateys, the bot's own upkeep in round 13): at 3 life, with
// eight mana and Commit in hand, the bot paid Skeleton Crew's {5}{B}
// "return this card from your graveyard to the battlefield tapped"
// (+5.26). Commit at the untapped 16/16 Genesis Hydra (+27.44) had been
// set aside by this very gate, and the activation left 2 mana, so
// neither the main phase nor the next opponent's turn could cast it. The
// Hydra killed the bot in that next turn. It made the same trade in round
// 10, over Commit at Silent-Blade Oni (+11.88).
//
// The premise is the gate's: a land tapped before the bot's first main
// phase stays tapped through both, and the card stays in the graveyard,
// so the same activation is on offer in the main phase beside every
// sorcery-speed use of that mana. An activation the main phase would not
// offer is not held: a row its label says is only for the bot's upkeep,
// and, in the upkeep, one aimed at a permanent that punishes the bot's
// draw (answersDrawPunisher). Unearth, encore and scavenge are sorcery
// speed, so the main phase is their only window anyway.

// graveyardPlayWaitsForMain reports whether m activates a card in the
// bot's own graveyard at instant speed, for mana, and waits for the bot's
// main phase.
func (p *Policy) graveyardPlayWaitsForMain(st *state, m legal.Move) bool {
	if !p.cfg.WaitForMainFromGraveyard || !p.beforeMain(st) || m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	if st.bf[ap.SourceCardID] != nil {
		return false
	}
	c := st.graveyard[ap.SourceCardID]
	if c == nil || (c.Owner != "" && c.Owner != st.me) {
		return false
	}
	for i := range c.ZoneAbilities {
		row := &c.ZoneAbilities[i]
		if row.Index != ap.AbilityIndex {
			continue
		}
		return !row.SorcerySpeed && costsMana(row.ManaCost) &&
			!strings.Contains(strings.ToLower(row.Label), "only during your upkeep") &&
			!p.answersDrawPunisher(st, ap)
	}
	return false
}
