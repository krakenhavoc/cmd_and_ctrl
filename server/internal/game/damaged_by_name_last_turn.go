package game

import (
	"slices"

	"github.com/google/uuid"
)

// damaged_by_name_last_turn.go — "each permanent you don't control that has
// the same name as a permanent that dealt damage to you last turn" (Herald
// of Vengeance, S8-30, #6479).
//
// The question is asked a turn later, when the permanent that dealt the
// damage may have died, changed its name or left: so the NAME is recorded
// as the damage is dealt, with the player it was dealt to, and the turn's
// list becomes PrevPermanentDamagers as the next turn begins
// (resetTurnTallyLocked), like PrevLifeLosers. Only a permanent's damage
// counts: a spell, or a card dealing damage from another zone, is no
// permanent. A face-down permanent has no name (CR 708.2) and records none.

// PermanentDamagerRecord is one permanent that dealt damage to a player this
// turn, by the name it had as it dealt it.
type PermanentDamagerRecord struct {
	// Victim is the player who was dealt the damage.
	Victim uuid.UUID `json:"victim"`
	// Name is the permanent's name as it dealt the damage.
	Name string `json:"name"`
}

// recordPermanentDamagerLocked notes the name of the permanent that dealt
// the EventDealDamage `ev` to a player, once per victim and name. Caller
// must hold g.mu.
func (g *Game) recordPermanentDamagerLocked(ev Event) {
	if ev.Source == uuid.Nil || ev.Target == uuid.Nil {
		return
	}
	i := findCardOnBattlefield(g, ev.Source)
	if i < 0 {
		return
	}
	name := g.Battlefield.Cards[i].Effective().Name
	if name == "" {
		return
	}
	rec := PermanentDamagerRecord{Victim: ev.Target, Name: name}
	if slices.Contains(g.TurnTally.PermanentDamagers, rec) {
		return
	}
	g.TurnTally.PermanentDamagers = append(g.TurnTally.PermanentDamagers, rec)
}

// PermanentNamesThatDamagedLastTurnForEffect is the names of the permanents
// that dealt damage to `victim` during the previous turn, each once, in the
// order first dealt. Caller must hold g.mu.
func (g *Game) PermanentNamesThatDamagedLastTurnForEffect(victim uuid.UUID) []string {
	var out []string
	for _, r := range g.TurnTally.PrevPermanentDamagers {
		if r.Victim == victim && !slices.Contains(out, r.Name) {
			out = append(out, r.Name)
		}
	}
	return out
}
