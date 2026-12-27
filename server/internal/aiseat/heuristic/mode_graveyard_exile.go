package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_graveyard_exile.go is Config.ModeGraveyardExileReadsYard (#8710,
// bot222).
//
// A modal spell's "Exile target player's graveyard." bullet (Titania's
// Command, Jund Charm, Rakdos Charm, Riveteers Charm, Unite the
// Coalition) declares no purpose, so targetsValue priced its player pick
// as damage at that player: the pick followed the threat read and not
// the graveyards. Seed 222200 (m3c-graveyard-overdrive, dsc-death-toll,
// esper-control, simic-ramp), turn 6: Tatyova's Titania's Command
// exiled Y'shtola's two instants (+7.20) over Winter's six cards, Grist
// among them (+4.20); 5 of 10 such casts in 40 games took a graveyard
// smaller than another opponent's.
//
// With the switch on, such a pick is priced as the same exile on a
// trigger is (Bojuka Bog, target_outcomes.go): graveyardHateValue, the
// bot's own graveyard a cost, plus Weights.Life a card when the bullet
// also gains a life for each card it exiles. The damage price is taken
// back.

// exileGraveyardBullet reports whether a bullet's label exiles its
// target player's graveyard, and whether it gains a life a card.
func exileGraveyardBullet(label string) (exiles, gains bool) {
	text := strings.ToLower(strings.TrimSpace(label))
	if !strings.HasPrefix(text, "exile target player's graveyard") {
		return false, false
	}
	return true, strings.Contains(text, "you gain 1 life for each card exiled this way")
}

// modeGraveyardExileDelta is what the cast's graveyard-exile player picks
// are worth less what the ordinary target price gave them, for the
// caller to add.
func (p *Policy) modeGraveyardExileDelta(st *state, card *protocol.CardView, cp castParams, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView) float64 {
	if !p.cfg.ModeGraveyardExileReadsYard || card == nil || card.Modes == nil || len(cp.Modes) == 0 {
		return 0
	}
	var delta float64
	for _, t := range targets {
		if t.Kind != "player" || !plainPick(entryOf(t)) || t.Mode < 0 || t.Mode >= len(cp.Modes) {
			continue
		}
		opt := cp.Modes[t.Mode]
		if opt < 0 || opt >= len(card.Modes.Options) {
			continue
		}
		exiles, gains := exileGraveyardBullet(card.Modes.Options[opt].Label)
		if !exiles {
			continue
		}
		gross, _ := p.pricedTargetsGross(st, []targetRef{t}, entryOf, card, card)
		v := st.graveyardHateValue(p.cfg, []targetRef{t})
		if gains {
			v += st.w.Life * float64(graveyardCount(st, t.ID))
		}
		delta += v - gross
	}
	return delta
}

// graveyardCount is the number of cards in a player's graveyard.
func graveyardCount(st *state, player string) int {
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == player {
			return len(st.view.Seats[i].Graveyard.Cards)
		}
	}
	return 0
}
