package game

import "github.com/google/uuid"

// head_chef.go — S82 seam S9-06 (#6479): the head chef, a player
// designation defined only by Ms. Bumbleflower, No Longer Kind's reminder
// text: "you become the head chef. (It's like the monarch but you create a
// Food token rather than draw a card.)"
//
// "Like the monarch" is read as CR 725 with the draw swapped for a Food:
//
//   - 725.2's two inherent triggered abilities, with no source and
//     controlled by the head chef as they trigger: at the beginning of the
//     head chef's end step, they create a Food token; whenever a creature
//     deals combat damage to the head chef, its controller becomes the head
//     chef.
//   - 725.3: one head chef at a time; becoming it takes it from whoever had
//     it.
//   - 725.4: if the head chef leaves the game, the active player becomes the
//     head chef, or the next player in turn order if the active player is
//     the one leaving.
//
// The head chef and the monarch are separate designations: a player can be
// both, and an effect that stops a player becoming the monarch does not
// stop them becoming the head chef. The triggers ride monarchTriggers, the
// listener the monarch's own ride (no new listener), and are queued as
// keyed bodies, so a table with one waiting is a restore point.

// EventHeadChefChanged is emitted when the head chef changes. Actor is the
// new head chef (uuid.Nil when nobody is), Target the previous one.
const EventHeadChefChanged EventKind = "head_chef_changed"

// headChefFood is the Food token the head chef creates: the printed Food,
// whose abilities the catalog files under its token key.
func headChefFood() Card {
	return Card{Name: "Food", TypeLine: "Token Artifact — Food", TokenKey: TokenKey("food")}
}

// headChefOnEventLocked is the head chef's share of monarchTriggers.
func (g *Game) headChefOnEventLocked(ev Event) {
	switch ev.Kind {
	case EventDealDamage:
		g.headChefCombatDamageTriggerLocked(ev)
	case EventBeginEndStep:
		g.headChefEndStepTriggerLocked(ev)
	case EventPlayerEliminated:
		g.headChefLeftTheGameLocked()
	}
}

// headChefCombatDamageTriggerLocked is "whenever a creature deals combat
// damage to the head chef, its controller becomes the head chef".
func (g *Game) headChefCombatDamageTriggerLocked(ev Event) {
	if !ev.Combat || g.HeadChef == uuid.Nil || ev.Target != g.HeadChef {
		return
	}
	claimant := ev.Actor
	if claimant == uuid.Nil || claimant == g.HeadChef {
		return
	}
	if src := findBattlefieldCard(g, ev.Source); src != nil && !src.IsCreature() {
		return
	}
	p := g.playerByIDLocked(claimant)
	if p == nil || p.Eliminated {
		return
	}
	params := EffectParams{Player: claimant}
	g.queueHarvestedTriggerLocked(&StackItem{
		Kind:       StackItemTriggered,
		Controller: g.HeadChef,
		Owner:      g.HeadChef,
		Label:      "the head chef — " + p.Name + " becomes the head chef",
		Body:       headChefCrownBody.Key(),
		Params:     params,
		Effect:     bodyEffect(headChefCrownBody.Key(), params),
	})
}

// headChefCrownBody makes the item's player the head chef. An on-disk key.
var headChefCrownBody = DelayedBody("head-chef/crown", func(g *Game, _ *StackItem, p EffectParams) error {
	g.becomeHeadChefLocked(p.Player)
	return nil
})

// headChefEndStepTriggerLocked is "at the beginning of the head chef's end
// step, they create a Food token".
func (g *Game) headChefEndStepTriggerLocked(ev Event) {
	if g.HeadChef == uuid.Nil || ev.Actor != g.HeadChef {
		return
	}
	p := g.playerByIDLocked(g.HeadChef)
	if p == nil || p.Eliminated {
		return
	}
	params := EffectParams{Player: g.HeadChef}
	g.queueHarvestedTriggerLocked(&StackItem{
		Kind:       StackItemTriggered,
		Controller: g.HeadChef,
		Owner:      g.HeadChef,
		Label:      "the head chef — create a Food token",
		Body:       headChefFoodBody.Key(),
		Params:     params,
		Effect:     bodyEffect(headChefFoodBody.Key(), params),
	})
}

// headChefFoodBody creates the Food for the item's player. An on-disk key.
var headChefFoodBody = DelayedBody("head-chef/food", func(g *Game, _ *StackItem, p EffectParams) error {
	return g.CreateTokenForEffect(p.Player, headChefFood(), 1)
})

// headChefLeftTheGameLocked is the CR 725.4 mirror: a head chef who has
// left passes the designation to the active player, or the next player in
// turn order still in the game.
func (g *Game) headChefLeftTheGameLocked() {
	if g.HeadChef == uuid.Nil {
		return
	}
	if p := g.playerByIDLocked(g.HeadChef); p != nil && !p.Eliminated {
		return
	}
	start := g.Turn.ActiveSeat
	if start < 0 || start >= len(g.Seats) {
		start = 0
	}
	for offset := 0; offset < len(g.Seats); offset++ {
		if s := g.Seats[g.SeatInTurnOrderForEffect(start, offset)]; s != nil && !s.Eliminated {
			g.becomeHeadChefLocked(s.ID)
			return
		}
	}
	g.becomeHeadChefLocked(uuid.Nil)
}

// becomeHeadChefLocked makes playerID the head chef (uuid.Nil: nobody),
// emitting EventHeadChefChanged when it changes. A player not in the game
// cannot become it.
func (g *Game) becomeHeadChefLocked(playerID uuid.UUID) {
	if playerID != uuid.Nil {
		p := g.playerByIDLocked(playerID)
		if p == nil || p.Eliminated {
			return
		}
	}
	previous := g.HeadChef
	if previous == playerID {
		return
	}
	g.HeadChef = playerID
	g.EmitEvent(Event{Kind: EventHeadChefChanged, Actor: playerID, Target: previous})
}

// BecomeHeadChefForEffect is "you become the head chef". Caller must hold
// g.mu.
func (g *Game) BecomeHeadChefForEffect(playerID uuid.UUID) error {
	if playerID == uuid.Nil || g.playerByIDLocked(playerID) == nil {
		return ErrPlayerNotFound
	}
	g.becomeHeadChefLocked(playerID)
	return nil
}

// IsHeadChefForEffect reports whether playerID is the head chef.
func (g *Game) IsHeadChefForEffect(playerID uuid.UUID) bool {
	return playerID != uuid.Nil && g.HeadChef == playerID
}
