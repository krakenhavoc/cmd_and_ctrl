package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_exile_hold.go is Config.HoldGraveyardExileRows (#8219,
// bot122): a one-shot graveyard exile waits for a graveyard worth it.
//
// Tormod's Crypt's "{T}, Sacrifice: Exile target player's graveyard"
// targets a player, so targetsValue priced its target as damage at a
// player (DamageToPlayer by leaderBoost: +0.70 at the leader) whatever
// the graveyard held. Relic of Progenitus's "{1}, Exile this artifact:
// Exile all graveyards. Draw a card." was priced as its draw alone. In
// bot122's 24 games the Crypt was sacrificed 12 of 12 times on the turn
// it was cast, six of them into four empty graveyards (seed 12212102 T1),
// and Relic's exile-all took the bot's own Three Visits and nothing else
// on turn 3 (12212300). Each row is the deck's answer to a reanimator,
// and it gives up its source.
//
// With the switch, an activation of the bot's own that declares the
// graveyard answer (answers: graveyard) and sacrifices or exiles its
// source is priced by the graveyards it exiles, in graveyardHateValue's
// units, the bot's own graveyard a cost:
//
//   - a player target: that player's graveyard (Tormod's Crypt);
//   - no target, "each opponent's graveyard" (Soul-Guide Lantern): every
//     living opponent's;
//   - no target, "all graveyards" (Relic, Sentinel Totem): every living
//     opponent's less the bot's own.
//
// Its declared draws are added. While no living opponent's graveyard
// the row exiles clears exileLandHoldBar (#8031's bar: five cards, or
// three creature cards), holds a creature card of landDropExileMinMV or
// more, or holds a dredge card, it is priced at emptyActivation, below
// passing. An opposing stack item aimed at a card in a graveyard the row
// exiles ends the hold, and adds stackGraveyardPick plus the card's mana
// value: the exile answers it.

// graveyardExileHold prices m's activation per the comment above. ok is
// false when the switch is off or the row is not such a row.
func (p *Policy) graveyardExileHold(st *state, cp activateParams) (float64, string, bool) {
	if !p.cfg.HoldGraveyardExileRows {
		return 0, "", false
	}
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return 0, "", false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || row.Purpose == nil || !row.Purpose.Declares("graveyard") || !(row.SacrificeSelf || row.ExileSelf) {
		return 0, "", false
	}
	var seats []string
	self := false
	switch label := strings.ToLower(row.Label); {
	case len(cp.Targets) > 0:
		for _, t := range cp.Targets {
			if t.Kind != "player" {
				return 0, "", false
			}
			if t.ID == st.me {
				self = true
				continue
			}
			seats = append(seats, t.ID)
		}
	case strings.Contains(label, "each opponent's graveyard"):
		seats = st.livingOpponentIDs()
	case strings.Contains(label, "all graveyards"):
		seats, self = st.livingOpponentIDs(), true
	default:
		return 0, "", false
	}
	var v float64
	worth := false
	for _, id := range seats {
		w := st.graveyardHateValue(p.cfg, []targetRef{{Kind: "player", ID: id}})
		v += w
		s := st.seatByID(id)
		if s == nil {
			continue
		}
		if a := st.stackAimsAtGraveyard(p.cfg, s); a > 0 {
			v += a
			worth = true
		}
		if w >= exileLandHoldBar || bigCreatureCard(s) || dredgeCard(s) {
			worth = true
		}
	}
	if self {
		// graveyardHateValue charges the bot's own graveyard (and, for a
		// target, SelfTargetPenalty).
		own := st.graveyardHateValue(p.cfg, []targetRef{{Kind: "player", ID: st.me}})
		if len(cp.Targets) == 0 {
			own += p.cfg.SelfTargetPenalty
		}
		v += own
	}
	if !worth {
		return emptyActivation, "activate: hold the graveyard exile, no graveyard is worth it yet", true
	}
	v += st.w.Hand * float64(row.Purpose.Draws)
	// #8220 (graveyard_exile_payoffs.go): and what the owners' permanents
	// deal the bot for the cards leaving.
	leaving := map[string][]*protocol.CardView{}
	for _, id := range seats {
		if s := st.seatByID(id); s != nil {
			for j := range s.Graveyard.Cards {
				leaving[id] = append(leaving[id], &s.Graveyard.Cards[j])
			}
		}
	}
	cost, refuse := p.graveyardLeaveCost(st, leaving)
	if refuse {
		return v + suicideValue, "activate: the graveyards it exiles would kill the bot", true
	}
	v -= cost
	return v, "activate: the graveyards it exiles", true
}

// livingOpponentIDs is every opponent still in the game.
func (st *state) livingOpponentIDs() []string {
	var out []string
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID != st.me && !st.mate(s.ID) && !s.Eliminated && s.Life > 0 {
			out = append(out, s.ID)
		}
	}
	return out
}

// stackAimsAtGraveyard is what exiling seat s's graveyard answers on the
// stack: for each opposing stack item aimed at a card in it (a
// reanimation spell, an escape's or a return's pick, and with
// StackExileIsNoReanimation not an exile of the card),
// stackGraveyardPick plus the card's mana value. Zero when none is.
func (st *state) stackAimsAtGraveyard(cfg Config, s *protocol.PlayerView) float64 {
	gy := map[string]*protocol.CardView{}
	for j := range s.Graveyard.Cards {
		gy[s.Graveyard.Cards[j].InstanceID] = &s.Graveyard.Cards[j]
	}
	var v float64
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me {
			continue
		}
		// #9677 (graveyard_exile_stack.go): an item that is itself a
		// graveyard exile is no reanimation to answer.
		if cfg.StackExileIsNoReanimation && st.itemExilesItsPick(it) {
			continue
		}
		for _, t := range it.Targets {
			if c := gy[t.ID]; c != nil {
				v += stackGraveyardPick + float64(manaValue(c.ManaCost, 0))
			}
		}
	}
	return v
}

// stackGraveyardPick is the least an answered graveyard pick is worth.
const stackGraveyardPick = 2.0
