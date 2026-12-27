package game

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/google/uuid"
)

// commander_damage_counts_as.go — S82 seam S10-20 (#6479), The Good Gamers:
//
//	"All damage dealt by this creature to an opponent counts as commander
//	 damage for your commander (including noncombat damage and even if this
//	 isn't your commander)."
//	"When The Good Gamers enters, create X tokens that are copies of it. Give
//	 this creature and the tokens unique names."
//
// The damage clause is catalog data (CardDef.DamageCountsAsYourCommanderDamage),
// read as damage to a player settles: the damage is added to the CR 903.10a
// tally of the source's controller's commander, through the same multiplier
// combat commander damage goes through (commanderDamageTallyLocked). Combat
// damage the source already counted as its own commander's damage is not
// counted twice. With two commanders CR 702.124e applies: "If an effect causes
// you to perform an action on your commander and it could affect both, you
// choose which it refers to at the time the effect is applied." The engine
// asks the controller with a keyed choose-cards prompt (a restore point, no
// closure), and the tally changes when they answer; the table is parked on the
// prompt, so no player acts before it lands.
//
// Names are owner answer Q28 (b) (s82/GAP10PLAN.md): the engine assigns them,
// "The Good Gamers", "The Good Gamers 2", …, so no one types free text into a
// live game. Each is a ModSetName record (layer 3, CR 612.8: the object has
// only the specified name) pinned to its object, as become_named.go's names
// are; a name is not a copiable value (CR 707.2), so a copy of a renamed token
// is named as the card.

// damageCountsAsCommanderDamageLocked adds damage `ev` dealt to the player p
// to the tally of the source's controller's commander when the source's card
// says it counts as commander damage and p is an opponent of that controller.
//
// Caller must hold g.mu.
func (g *Game) damageCountsAsCommanderDamageLocked(ev *ReplacementEvent, t *damageTail, p *Player) {
	if ev.DamageAmount <= 0 || p == nil || !g.commanderDamageCountsLocked() {
		return
	}
	src := g.findBattlefieldCardLocked(ev.DamageSource)
	if src == nil {
		return
	}
	d := catalogDef(catalogAbilityKeyOf(src))
	if d == nil || !d.DamageCountsAsYourCommanderDamage || src.Controller == uuid.Nil || !g.IsOpponent(src.Controller, p.ID) {
		return
	}
	cmds := g.OwnedCommandersForEffect(src.Controller)
	if t.combat && t.commanderSource != uuid.Nil && slices.Contains(cmds, t.commanderSource) {
		// Already counted as this commander's own combat damage.
		return
	}
	amount := g.commanderDamageTallyLocked(p.ID, ev.DamageAmount)
	switch len(cmds) {
	case 0:
		return
	case 1:
		p.RecordCommanderDamage(cmds[0], amount)
		return
	}
	g.QueueChooseCardsForEffect(ChooseCardsPrompt{
		Chooser:   src.Controller,
		Source:    src.InstanceID,
		Question:  fmt.Sprintf("%s dealt %d damage to %s: which of your commanders does it count for?", src.Name, ev.DamageAmount, p.Name),
		Cards:     cmds,
		Min:       1,
		Max:       1,
		ThenKey:   commanderDamageCountsForAnswer,
		Carry:     []uuid.UUID{p.ID},
		CarryNums: []int{amount},
	})
}

// commanderDamageCountsForAnswer is the chosen commander of a two-commander
// player (CR 702.124e). Carry is the damaged player; Nums the amount. An
// on-disk key: never renamed, never reused. An unanswered prompt (its chooser
// left the game) counts nothing.
var commanderDamageCountsForAnswer = RegisterChooseCardsThen("choose-cards/damage-counts-as-commander-damage", func(g *Game, r CardsChosen) error {
	if !r.Answered || len(r.Picked) != 1 || len(r.Carry) != 1 || len(r.Nums) != 1 || !slices.Contains(r.Candidates, r.Picked[0]) {
		return nil
	}
	if p := g.playerByIDLocked(r.Carry[0]); p != nil {
		p.RecordCommanderDamage(r.Picked[0], r.Nums[0])
	}
	return nil
})

// GiveUniqueNamesForEffect gives `first` and then each of `others` (battlefield
// permanents) a name no other permanent on the battlefield has: `base` when it
// is free, else "<base> 2", "<base> 3", … in order (owner answer Q28 (b)). A
// permanent whose current name is already its assigned name gets no record.
// The records are indefinite and pinned to each object, from `source`.
//
// Caller must hold g.mu in write mode.
func (g *Game) GiveUniqueNamesForEffect(source uuid.UUID, base string, first uuid.UUID, others []uuid.UUID) {
	g.RecomputeLayersIfStaleLocked()
	group := append([]uuid.UUID{first}, others...)
	taken := map[string]bool{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !slices.Contains(group, c.InstanceID) {
			taken[effectiveNameOf(c)] = true
		}
	}
	next := 1
	for _, id := range group {
		c := g.findBattlefieldCardLocked(id)
		if c == nil {
			continue
		}
		name := base
		for {
			if next > 1 {
				name = base + " " + strconv.Itoa(next)
			}
			next++
			if !taken[name] {
				break
			}
		}
		taken[name] = true
		if effectiveNameOf(c) == name {
			continue
		}
		g.RegisterScopedEffectForEffect(source, []AffectedObject{PinObject(c.InstanceID, c.EnteredBattlefieldAt)},
			[]Mod{SetNameMod(name)}, g.PinnedTo(IndefiniteDuration(), c.InstanceID), base+" — named "+name)
	}
}

// effectiveNameOf is the permanent's name through the layers, the printed
// name when no layer pass has run.
func effectiveNameOf(c *Card) string {
	if n := c.Effective().Name; n != "" {
		return n
	}
	return c.Name
}
