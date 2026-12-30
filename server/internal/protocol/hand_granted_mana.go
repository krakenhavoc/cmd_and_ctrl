package protocol

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hand_granted_mana.go — #9899's cast half: a card in its owner's hand
// says what mana its grant would give out once it resolved.

// GrantedManaView is one mana row a hand card's static would grant
// (game.GrantedManaIfEntered).
type GrantedManaView struct {
	// Produced is the row's fixed output, in ManaAbilityView.Produced's
	// grammar ("{C}{C}").
	Produced string `json:"produced"`
	// Self is true when the card itself would carry the row.
	Self bool `json:"self,omitempty"`
	// To are the owner's permanents, the card left out, that would carry
	// it now.
	To []GrantedManaRecipientView `json:"to,omitempty"`
}

// GrantedManaRecipientView is one permanent a hand card's mana grant
// would reach.
type GrantedManaRecipientView struct {
	ID string `json:"id"`
	// Adds is the mana a tap of it would make with the row over the
	// best its own rows make now: 2 on a plain artifact under Ring of
	// Unity, 1 on a Signet, 0 on one that already taps for as much.
	Adds int `json:"adds"`
}

// stampHandGrantedMana sets CardView.GrantsMana on each card in a hand
// whose statics grant a mana row, as stampHandLandProducesNow stamps a
// land's computed row: what it would be once the card was on the
// battlefield under its owner. FilterViewFor strips every other seat's
// hand. Runs under the read lock ViewOfGame already holds.
func stampHandGrantedMana(g *game.Game, seats []PlayerView) {
	for si := range seats {
		seat := &seats[si]
		owner, err := uuid.Parse(seat.ID)
		if err != nil {
			continue
		}
		p := g.PlayerByIDForEffect(owner)
		if p == nil || p.Hand == nil || len(p.Hand.Cards) == 0 {
			continue
		}
		byID := make(map[string]int, len(seat.Hand.Cards))
		for ci := range seat.Hand.Cards {
			byID[seat.Hand.Cards[ci].InstanceID] = ci
		}
		for hi := range p.Hand.Cards {
			card := &p.Hand.Cards[hi]
			if card.IsLand() {
				continue
			}
			ci, ok := byID[card.InstanceID.String()]
			if !ok {
				continue
			}
			for _, gm := range game.GrantedManaIfEntered(g, card, owner) {
				v := GrantedManaView{Produced: gm.Produced, Self: gm.Self}
				for i, id := range gm.Recipients {
					v.To = append(v.To, GrantedManaRecipientView{ID: id.String(), Adds: gm.Adds[i]})
				}
				seat.Hand.Cards[ci].GrantsMana = append(seat.Hand.Cards[ci].GrantsMana, v)
			}
		}
	}
}
