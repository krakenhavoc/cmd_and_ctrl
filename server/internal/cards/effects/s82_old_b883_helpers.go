package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b883_helpers.go — shared pieces of S82 OLD batch 883 (Legends, #5639).

// OldB883InstantOrAuraSpellTargetingYourPermanent is "target instant or Aura
// spell that targets a permanent you control" (Avoid Fate, Ring of Immortals):
// an instant spell, or an Aura spell (an enchantment with the Aura subtype),
// with at least one target that is a permanent on the battlefield the counterer
// controls (Rebuff the Wicked's reading). Checked as the counter is announced
// and again as it resolves (CR 608.2b).
func OldB883InstantOrAuraSpellTargetingYourPermanent() CardPredicate {
	return And(
		Or(Instant(), And(Enchantment(), HasSubtype("Aura"))),
		B14SpellTargetsAPermanentYouControl(),
	)
}

// OldB883CounterTheTargetSpell is the whole resolution of "Counter target
// spell …" for a spell whose one target is the object to counter.
func OldB883CounterTheTargetSpell(item *game.StackItem, ctx *Context) error {
	return CounterTheChosenSpell(ctx.Game, item)
}

// OldB883InstantOrEnchantmentSpell passes on an instant or an enchantment spell
// (Mana Matrix).
func OldB883InstantOrEnchantmentSpell() CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.IsInstant() || q.Card.IsEnchantment() }
}

// OldB883CounterActivatedAbilityUnlessItsControllerPays is Ayesha Tanaka's
// "Counter target activated ability from an artifact source unless that
// ability's controller pays {W}": the ability's controller is asked as this
// resolves, and the ability is countered unless they pay.
func OldB883CounterActivatedAbilityUnlessItsControllerPays(cost, name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, t := range ctx.LegalTargets() {
			return CounterUnlessPaid{
				StackID:  t.ID,
				Cost:     cost,
				Question: name + " — pay " + cost + " or the ability is countered",
			}.Apply(ctx)
		}
		return nil
	}
}

// OldB883BronzeHorseGuard is Bronze Horse's replacement: "As long as you control
// another creature, prevent all damage that would be dealt to this creature by
// spells that target it." A damage event to the Horse whose source is the spell
// resolving now (CR 608.2n puts it in the graveyard only as its last step) and
// whose targets include the Horse is prevented (CR 615.1a); so is a spell
// copy (CR 707.10). The "another creature" condition is read as the damage
// would be dealt.
func OldB883BronzeHorseGuard() game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,                     // CR 615.1a
		PreventionNames: game.PreventionNamesBoth, // CR 801.13b
		PreventsAll:     true,
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventDamage || ev.DamageTarget != src.InstanceID {
				return false
			}
			if !controlsAnotherCreature(g, src) {
				return false
			}
			_, spell, ok := g.ResolvingSpellForEffect(ev.DamageSource)
			if !ok || spell.Kind != game.StackItemSpell {
				return false
			}
			for _, t := range spell.Targets {
				if t.Kind == game.TargetCard && t.ID == src.InstanceID {
					return true
				}
			}
			return false
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.Cancel()
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: "Bronze Horse — prevent all damage that would be dealt to it by spells that target it",
	}
}

// controlsAnotherCreature reports whether src's controller controls a creature
// other than src.
func controlsAnotherCreature(g *game.Game, src *game.Card) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.InstanceID != src.InstanceID && c.Controller == src.Controller && c.IsCreature() {
			return true
		}
	}
	return false
}

// OldB883StanggEnters is "When Stangg enters, create Stangg Twin, a legendary
// 3/4 red and green Human Warrior creature token": the Twin is made and Stangg
// records it as its linked permanent, as the object it became (CR 607.2e).
func OldB883StanggEnters(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	self, ok := ctx.SourceRef()
	if ok {
		g.SetLinkedPermanentForEffect(self.ID, game.ObjectRef{})
	}
	tmpl := ctx.TextToken(TokenCard("3/4 red and green Legendary Human Warrior named Stangg Twin"))
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: item.Controller,
		Source:     item.SourceCardID,
		Groups:     []game.TokenGroup{{Template: tmpl, Count: 1}},
	}, ctx.ItemTail(oldB883StanggTwinCreated))
}

// oldB883StanggTwinCreated links the Twin to the Stangg that made it, while that
// Stangg is still the same object on the battlefield. An on-disk key: never
// renamed, never reused.
var oldB883StanggTwinCreated = CardTail("old-b883/stangg-twin-created", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	self, ok := ctx.SourceRef()
	if !ok || !OnBattlefield(ctx.Game, self.ID) {
		return nil
	}
	twin, found := ctx.Game.LookupCardForEffect(o.IDs[0])
	if !found || !OnBattlefield(ctx.Game, twin.InstanceID) {
		return nil
	}
	ctx.Game.SetLinkedPermanentForEffect(self.ID, game.ObjectRef{ID: twin.InstanceID, Epoch: twin.ObjectEpoch})
	return nil
})

// OldB883StanggTwinLeft is the condition of "Sacrifice Stangg when that token
// leaves the battlefield": the permanent leaving is the Twin Stangg is linked to.
func OldB883StanggTwinLeft(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	l := source.LinkedPermanent
	return l.ID != uuid.Nil && ev.CardID == l.ID
}

// OldB883SacrificeStangg sacrifices the source while it is still on the
// battlefield as the object that was linked.
func OldB883SacrificeStangg(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if ctx.IsNewSourceObject(item.SourceCardID) || !OnBattlefield(g, item.SourceCardID) {
		return nil
	}
	return SacrificePermanent{Target: item.SourceCardID}.Apply(ctx)
}

// OldB883ExileTheLinkedPermanent is "Exile that token when Stangg leaves the
// battlefield" (and Diabolic Servitude's "exile the creature put onto the
// battlefield with this enchantment"): the permanent the source is linked to,
// read as the source last existed (CR 608.2h), exiled only while it is still
// that object on the battlefield.
func OldB883ExileTheLinkedPermanent(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	self, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	linked := g.LinkedPermanentForEffect(self)
	if linked == nil {
		return nil
	}
	return ExileTarget{Target: linked.InstanceID}.Apply(ctx)
}

// OldB883HazezonEnters is "When Hazezon enters, create X 1/1 Sand Warrior
// creature tokens that are red, green, and white at the beginning of your next
// upkeep, where X is the number of lands you control at that time": a delayed
// trigger of Hazezon's controller for their next upkeep (CR 603.7), which reads
// X as it resolves.
func OldB883HazezonEnters(g *game.Game, item *game.StackItem) error {
	return ScheduleDelayedTrigger{
		At:                 game.StepUpkeep,
		ControllerTurnOnly: true,
		Label:              "Hazezon Tamar — create X 1/1 red, green, and white Sand Warrior creature tokens, where X is the number of lands you control",
		Body:               oldB883HazezonTokensBody,
	}.Apply(NewContext(g, item))
}

var oldB883HazezonTokensBody = game.SimpleDelayedBody("old-b883/hazezon-sand-warriors", func(g *game.Game, item *game.StackItem) error {
	n := len(PermanentsControlledByMatching(g, item.Controller, Land()))
	if n <= 0 {
		return nil
	}
	return CreateToken{Template: TokenCard("1/1 red and green and white Sand Warrior"), N: n}.Apply(NewContext(g, item))
})

// oldB883IsSandWarrior is "a Sand Warrior": the engine reads a type line word
// by word, so the creature type Sand Warrior is the two words Sand and Warrior.
func oldB883IsSandWarrior(_ *game.Game, _ uuid.UUID, c game.Card) bool {
	return c.IsCreature() && c.HasSubtypeWord("Sand") && c.HasSubtypeWord("Warrior")
}

// OldB883ExileAllSandWarriors is "When Hazezon leaves the battlefield, exile
// all Sand Warriors": every permanent with the Sand Warrior creature type,
// whoever controls it, as the ability resolves.
func OldB883ExileAllSandWarriors(g *game.Game, item *game.StackItem) error {
	return ExileAllMatching{Match: oldB883IsSandWarrior}.Apply(NewContext(g, item))
}

// OldB883Recall is Recall's resolution: "Discard X cards, then return a card
// from your graveyard to your hand for each card discarded this way. Exile
// Recall." The caster chooses the cards to discard (all of a smaller hand), and
// as the discard ends picks that many cards from their graveyard, the discarded
// ones included, to return. Recall is exiled as it finishes resolving, so it is
// not a card in the graveyard to pick and it never reaches the graveyard.
func OldB883Recall(item *game.StackItem, ctx *Context, x int) error {
	if x > 0 {
		if err := ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
			Player:   item.Controller,
			Source:   item.SourceCardID,
			N:        x,
			Question: "Recall — discard X cards, then return that many cards from your graveyard to your hand",
		}, oldB883RecallReturn, nil); err != nil {
			return err
		}
	}
	return ctx.Game.ExileCardForEffect(ctx.Item.SourceCardID)
}

// oldB883RecallReturn is the discard ended: one graveyard card back for each
// card that really left the hand. An on-disk key: never renamed, never reused.
var oldB883RecallReturn = game.RegisterDiscardThen("choose-cards/old-b883-recall-return", func(g *game.Game, r game.DiscardsDone) error {
	n := r.Discarded.Count()
	if n <= 0 {
		return nil
	}
	return S82OldB117ChooseFromGraveyardToHand(g, r.Player, r.Source,
		"Recall — return a card from your graveyard to your hand for each card discarded this way",
		func(game.Card) bool { return true }, n, n)
})
