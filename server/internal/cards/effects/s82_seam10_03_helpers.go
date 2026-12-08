package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_03_helpers.go — S82 GAP10 seam S10-03 (#6479), commanders
// III: helpers its cards share with the catalog.

// RoleOnACreatureYouControl is "create a <Role> token attached to a
// creature you control" with no target (The Companion of the Wilds): the
// host is chosen as the effect resolves, among the creatures its
// controller controls then. With one there is nothing to choose; with none
// the Role is not created (CR 303.4i: an Aura with nothing to enchant
// never enters).
func RoleOnACreatureYouControl(ctx *Context, role RoleKind, question string) error {
	g, you := ctx.Game, ctx.Controller()
	var hosts []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == you && c.IsCreature() {
			hosts = append(hosts, c.InstanceID)
		}
	}
	switch len(hosts) {
	case 0:
		return nil
	case 1:
		return CreateRoleToken{Role: role, Host: hosts[0], Controller: you}.Apply(ctx)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    you,
		FromPlayer: you,
		Source:     ctx.Source(),
		Question:   question,
		Cards:      hosts,
		Min:        1,
		Max:        1,
		LiveZone:   game.ZoneBattlefield,
		ThenKey:    roleOnACreatureYouControlPick,
		CarryWord:  string(role),
	})
	return nil
}

// roleOnACreatureYouControlPick attaches the Role named by the prompt's
// word to the picked creature. An on-disk key: never renamed, never
// reused.
var roleOnACreatureYouControlPick = game.RegisterChooseCardsThen("choose-cards/role-on-a-creature-you-control", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || r.Word == "" {
		return nil
	}
	ctx := NewContext(g, &game.StackItem{Kind: game.StackItemTriggered, Controller: r.Chooser, Owner: r.Chooser, SourceCardID: r.Source})
	return CreateRoleToken{Role: RoleKind(r.Word), Host: r.Picked[0], Controller: r.Chooser}.Apply(ctx)
})

// GrantedDisguiseAtManaCostForCommandersYouOwn is Disguise Agent's static:
// "Commanders you own have disguise. Their disguise cost is equal to their
// mana cost." (CR 702.168a). Each commander its controller owns may be
// cast face down for {3}, from any zone it could be cast from (the command
// zone with the commander tax, CR 903.8), as a 2/2 with ward {2}; the
// permanent turns face up for the card's mana cost, and CR 611.3d keeps
// that on it after the Agent is gone (game.FaceDownDisguisedGranted).
func GrantedDisguiseAtManaCostForCommandersYouOwn() game.GrantedAlternativeCost {
	return game.GrantedAlternativeCost{
		Offer: game.AlternativeCost{
			Key:      game.GrantedAltCostDisguiseAtManaCost,
			Label:    "Disguise {3} (face down, ward {2}; turn face up for its mana cost)",
			ManaCost: "{3}",
			FaceDown: &game.FaceDownCast{Kind: game.FaceDownDisguisedGranted},
		},
		CommandersYouOwn: true,
	}
}

// grantedDisguiseAtManaCost reports whether a granted offer is exactly
// Disguise Agent's: the one granted offer allowed to cast face down
// (checkGrantedAlternativeCosts).
func grantedDisguiseAtManaCost(gr game.GrantedAlternativeCost) bool {
	o := gr.Offer
	return o.Key == game.GrantedAltCostDisguiseAtManaCost && o.ManaCost == "{3}" && gr.CommandersYouOwn &&
		o.FaceDown != nil && *o.FaceDown == (game.FaceDownCast{Kind: game.FaceDownDisguisedGranted})
}
