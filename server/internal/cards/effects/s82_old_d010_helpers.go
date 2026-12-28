package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d010_helpers.go — Odyssey, gap batch d010 (#5613).

// OldD010BalancingActSteps are Balancing Act's two instructions: permanents,
// then cards in hand, each balanced to the player who has the fewest ("Each
// player chooses a number of permanents they control equal to the number
// controlled by the player who controls the fewest, then sacrifices the rest.
// Each player discards cards the same way."). Balance's own step.
func OldD010BalancingActSteps() []Applier {
	return []Applier{
		balanceStep{label: "Balancing Act — sacrifice permanents down to the fewest any player controls",
			count: func(g *game.Game, player uuid.UUID) int {
				return CountControlled(g, player, func(game.Card) bool { return true })
			},
			spec: SacrificeSpec("a permanent")},
		balanceStep{label: "Balancing Act — discard cards down to the fewest any player holds", discard: true,
			count: CardsInHand},
	}
}

// OldD010AuraGraftHosts are the permanents an Aura could be attached to by
// Aura Graft: every battlefield permanent but its current host that it can
// legally enchant (CR 303.4, game.AttachLegalForEffect).
func OldD010AuraGraftHosts(g *game.Game, aura game.Card) []uuid.UUID {
	var hosts []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.InstanceID == aura.InstanceID || (aura.AttachedTo.Kind == game.TargetCard && c.InstanceID == aura.AttachedTo.ID) {
			continue
		}
		if g.AttachLegalForEffect(aura.InstanceID, c.InstanceID) {
			hosts = append(hosts, c.InstanceID)
		}
	}
	return hosts
}

// OldD010AuraGraft is "Gain control of target Aura that's attached to a
// permanent. Attach it to another permanent it can enchant." Control is taken
// first and for no stated duration, so it is indefinite (CR 611.2a); the host
// is then chosen by the new controller from the permanents the Aura can
// enchant under it. With no such permanent the Aura stays where it is.
func OldD010AuraGraft(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := (GainControl{Target: id, Duration: game.IndefiniteDuration(), Label: "Aura Graft — gain control of the Aura"}).Apply(ctx); err != nil {
		return err
	}
	aura, found := g.LookupCardForEffect(id)
	if !found || !OnBattlefield(g, id) {
		return nil
	}
	hosts := OldD010AuraGraftHosts(g, aura)
	if len(hosts) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Aura Graft — attach " + aura.Name + " to another permanent it can enchant",
		Cards:    hosts,
		Min:      1,
		Max:      1,
		ThenKey:  oldD010AuraGraftAttach,
		LiveZone: game.ZoneBattlefield,
		Carry:    []uuid.UUID{id},
	})
	return nil
}

// oldD010AuraGraftAttach attaches the carried Aura to the permanent picked,
// if it can still enchant it. An on-disk key: never renamed, never reused.
var oldD010AuraGraftAttach = game.RegisterChooseCardsThen("choose-cards/old-d010-aura-graft-attach", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 || len(r.Carry) == 0 || !g.AttachLegalForEffect(r.Carry[0], r.Picked[0]) {
		return nil
	}
	return g.AttachForEffect(r.Carry[0], game.TargetRef{Kind: game.TargetCard, ID: r.Picked[0]})
})

// OldD010BuryTopCards is "<victim> reveals the top n cards of their library.
// You choose <take> of those cards and put them into their graveyard" (Balshan
// Beguiler, Bamboozle): the cards are revealed to every player, then the
// effect's controller picks, from what is there, up to `take` of them. With
// `reorder` the rest go back on top in an order the controller chooses
// (Bamboozle); otherwise they stay where they are (Beguiler).
func OldD010BuryTopCards(ctx *Context, victim uuid.UUID, n, take int, name string, reorder bool) error {
	var revealed []uuid.UUID
	if err := (RevealTopOfLibrary{Player: victim, N: n, Reason: name + " — the top cards of the library", Revealed: &revealed}).Apply(ctx); err != nil {
		return err
	}
	if len(revealed) == 0 {
		return nil
	}
	if take > len(revealed) {
		take = len(revealed)
	}
	key := oldD010BuryPicked
	if reorder {
		key = oldD010BuryPickedAndReorder
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    ctx.Controller(),
		FromPlayer: victim,
		Source:     ctx.Source(),
		Question:   name + " — choose " + NumberWord(take) + " of those cards to put into their owner's graveyard",
		Cards:      revealed,
		Min:        take,
		Max:        take,
		ThenKey:    key,
		LiveZone:   game.ZoneLibrary,
		Carry:      revealed,
	})
	return nil
}

// oldD010BuryPicked puts the picked cards into their owner's graveyard. An
// on-disk key.
var oldD010BuryPicked = game.RegisterChooseCardsThen("choose-cards/old-d010-bury-picked", func(g *game.Game, r game.CardsChosen) error {
	return RestIntoGraveyard(g, r.Picked)
})

// oldD010BuryPickedAndReorder is oldD010BuryPicked, then the rest of the
// revealed cards still on top of the library go back in the order the chooser
// picks. An on-disk key.
var oldD010BuryPickedAndReorder = game.RegisterChooseCardsThen("choose-cards/old-d010-bury-picked-reorder", func(g *game.Game, r game.CardsChosen) error {
	if err := RestIntoGraveyard(g, r.Picked); err != nil {
		return err
	}
	picked := map[uuid.UUID]bool{}
	for _, id := range r.Picked {
		picked[id] = true
	}
	var rest []uuid.UUID
	for _, id := range CardsStillInALibrary(g, r.Carry) {
		if !picked[id] {
			rest = append(rest, id)
		}
	}
	if len(rest) == 0 {
		return nil
	}
	return g.PutInLibraryInChosenOrderThenForEffect(game.PutInLibrarySpec{
		Chooser:   r.Chooser,
		Source:    r.Source,
		Cards:     rest,
		From:      game.ZoneLibrary,
		Placement: game.LibraryPlaceTop,
		Reason:    "Bamboozle — put the rest on top of their library in any order",
	})
})

// OldD010BlazingSalvo is "Blazing Salvo deals 3 damage to target creature
// unless that creature's controller has Blazing Salvo deal 5 damage to them":
// the creature's controller, read as the spell resolves, is asked.
func OldD010BlazingSalvo(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	creature, found := g.LookupCardForEffect(id)
	if !found {
		return nil
	}
	words, action := DamagePayment(5).Prompt()
	return UpkeepPayUnless{
		Chooser:  creature.Controller,
		Cost:     words,
		Action:   action,
		Question: "Blazing Salvo — have it deal 5 damage to you, or it deals 3 damage to " + creature.PublicName() + "?",
		Else:     oldD010SalvoDeals3,
		Carry:    []uuid.UUID{id},
	}.Apply(ctx)
}

// oldD010SalvoDeals3 is the decline: Blazing Salvo deals 3 damage to the
// creature it targeted. An on-disk key.
var oldD010SalvoDeals3 = PayUnlessBranches("pay-unless/old-d010-blazing-salvo-3", nil,
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 {
			return nil
		}
		return DealDamage{Source: ctx.Source(), Target: r.Carry[0], Amount: 3}.Apply(ctx)
	})

// OldD010AvenShrineGain is "that player gains X life, where X is the number of
// cards in all graveyards with the same name as that spell", counted as the
// trigger resolves.
func OldD010AvenShrineGain(g *game.Game, item *game.StackItem) error {
	ev := item.Trigger.Event
	spell, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || ev.Actor == uuid.Nil {
		return nil
	}
	n := 0
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if c.Name == spell.Name {
				n++
			}
		}
	}
	return GainLife{Player: ev.Actor, Amount: n}.Apply(NewContext(g, item))
}

// OldD010BattleStrainPing is "this enchantment deals 1 damage to that
// creature's controller" for the creature that blocked: whoever controls it as
// this resolves, or last controlled it (CR 608.2h).
func OldD010BattleStrainPing(g *game.Game, item *game.StackItem) error {
	player, ok := TriggeringPermanentsController(g, item)
	if !ok {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: player, Amount: 1}.Apply(NewContext(g, item))
}

// OldD010AuraAttachedToAPermanent is "Aura that's attached to a permanent": an
// Aura on the battlefield whose host is a permanent there.
func OldD010AuraAttachedToAPermanent(g *game.Game, _ uuid.UUID, c game.Card) bool {
	if !c.IsAura() || c.AttachedTo.Kind != game.TargetCard {
		return false
	}
	_, ok := g.LookupCardForEffect(c.AttachedTo.ID)
	return ok && OnBattlefield(g, c.AttachedTo.ID)
}
