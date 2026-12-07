package game

import (
	"fmt"

	"github.com/google/uuid"
)

// player_mana_emblem.go — an emblem's mana ability (You Compleat Me, a
// Mystery Booster 2 playtest card):
//
//	"You get an emblem with "Pay 2 life: Add one mana of any color" ..."
//
// An emblem's ability functions from the command zone (CR 114.4), and this
// one is a mana ability (CR 605.1a: it has no target, it could add mana, and
// it is not a loyalty ability), so it uses no stack and resolves at once
// (CR 605.3b). An emblem is no card a mana activation can name (the card
// index does not hold it, ADR 0064), so its mana ability is offered the way
// Channel's player mana ability is (#4885, player_mana_ability.go): one
// PlayerManaAbilityOffer per emblem row, its Source the emblem's instance
// ID, activated by the same activate_mana_ability {player_ability} verb.
// Nothing is stored: the offer is read off the player's emblems and the
// catalog row (CardDef.ManaAbilities under the emblem's key) on every
// query, and an emblem lasts for the rest of the game (CR 114.2).
//
// Only a cost of life alone is offered: the registration guard
// (effects.CheckEmblemSpec) refuses any other component, since an emblem
// has nothing to tap or sacrifice (CR 114.5). "One mana of any color" is a
// pick, asked as a card's Birds of Paradise pick is (PendingChoiceMana) once
// the life is paid.

// emblemManaRow is one emblem's mana ability as an offer reads it.
type emblemManaRow struct {
	emblem uuid.UUID
	label  string
	ab     ManaAbilityShape
}

// emblemManaAbilitiesLocked lists the mana abilities of p's emblems, in
// emblem order. Caller must hold g.mu.
func (g *Game) emblemManaAbilitiesLocked(p *Player) []emblemManaRow {
	if p == nil || p.Emblems == nil {
		return nil
	}
	var out []emblemManaRow
	for i := range p.Emblems.Cards {
		c := &p.Emblems.Cards[i]
		if IsConspiracy(*c) || IsScheme(*c) || IsVanguard(*c) || IsRank(*c) {
			continue
		}
		def := catalogDef(CatalogKey(*c))
		if def == nil || def.Emblem == nil || len(def.ManaAbilities) == 0 {
			continue
		}
		ab := def.ManaAbilities[0]
		if ab.LifeCost <= 0 || ab.Produced == "" {
			continue
		}
		label := def.Emblem.Label
		if label == "" {
			label = c.Name
		}
		out = append(out, emblemManaRow{emblem: c.InstanceID, label: label, ab: ab})
	}
	return out
}

// emblemManaAbilityLocked is the mana ability of p's emblem `id`.
func (g *Game) emblemManaAbilityLocked(p *Player, id uuid.UUID) (emblemManaRow, bool) {
	for _, e := range g.emblemManaAbilitiesLocked(p) {
		if e.emblem == id {
			return e, true
		}
	}
	return emblemManaRow{}, false
}

// activateEmblemManaAbilityLocked pays the emblem row's life and adds its
// mana, or asks the colour of a pick. Refused, with nothing paid, under the
// same gates a granted player mana ability is: Word of Command's "only mana
// abilities of lands" (ADR 0166), "can't activate abilities" (#5922), and a
// life total too small to pay (CR 119.4) or one that can't change (CR 119.8).
//
// Caller must hold g.mu (write).
func (g *Game) activateEmblemManaAbilityLocked(p *Player, e emblemManaRow) error {
	if g.LandManaOnlyLocked(p.ID) {
		return ErrCantActivate
	}
	if _, _, banned := g.playerActivationBanLocked(p.ID); banned {
		return ErrCantActivate
	}
	slots, err := ParseProducedMana(e.ab.Produced)
	if err != nil || len(slots) != 1 || slots[0].DifferentColors() || len(slots[0].Options) == 0 {
		return ErrInvalidParam
	}
	if !g.CanPayLifeForManaAbilityLocked(p, e.ab.LifeCost) {
		return fmt.Errorf("%w: %s cannot pay %d life (CR 119.4)", ErrInvalidParam, p.Name, e.ab.LifeCost)
	}
	if err := g.PayLifeForEffect(e.emblem, p.ID, e.ab.LifeCost); err != nil {
		return err
	}
	// Paying down to 0 is legal; the state-based actions end the player
	// after the mana is in the pool.
	defer g.runStateChecksLocked()
	slot := slots[0]
	if len(slot.Options) == 1 {
		g.produceManaLocked(p, e.emblem, repeatColor(slot.Options[0], slot.AmountFor(slot.Options[0])), nil, nil, 0, false, nil)
		return nil
	}
	g.QueueChoiceForEffect(PendingChoice{
		Kind:         PendingChoiceMana,
		Chooser:      p.ID,
		FromPlayer:   p.ID,
		Count:        1,
		Source:       e.emblem,
		Reason:       e.ab.Label,
		ManaLabel:    e.ab.Label,
		ColorOptions: append([]string(nil), slot.Options...),
		ManaAmounts:  copyManaAmounts(slot.Amounts),
	})
	return nil
}
