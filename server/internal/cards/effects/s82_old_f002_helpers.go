package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f002_helpers.go holds the shapes of the March of the Machine
// Commander planes of S82 gap7 batch f002 (#6479) that are bigger than a
// card file: Kharasha Foothills' token copies attacking the other
// opponents and its sacrifice-for-damage chaos ability, and Ketria's
// "exile until a nonland permanent card, then battlefield or hand".
// Append-only.

// --- Kharasha Foothills: "Whenever a creature you control attacks a player,
// for each other opponent, you may create a token that's a copy of that
// creature, tapped and attacking that opponent. Exile those tokens at the
// beginning of the next end step." ---------------------------------------

// F002CreatureYouControlAttacksAPlayer is one trigger per creature the
// source's controller declares as an attacker against a player (not a
// planeswalker or a battle). The attacker, as the object it was, and the
// player it attacks ride the item's Params (ADR 0041 P9), so a restore
// names them.
func F002CreatureYouControlAttacksAPlayer(label string, effect Effect) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventAttack},
		Key:     label,
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			return AttackDeclaredByYou(ev, source.Controller) &&
				g.ClassifyAttackTargetForEffect(ev.Target) == game.AttackTargetPlayer
		},
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Object, _ = g.PermanentRefForEffect(ev.CardID)
			item.Params.Player = ev.Target
			return item
		},
		Effect: effect,
	}
}

// F002CopiesAttackingEachOtherOpponent is the trigger's body: for each
// opponent of the controller other than the attacked player, in turn
// order, a "you may" (one keyed yes/no each, a restore point), then one
// creation of a tapped token copy attacking each opponent who was chosen
// (CR 508.4: put onto the battlefield attacking, they never "attacked").
// The copy is of the attacker's copiable values, or their last-known
// information if it has left (CR 608.2h, 707.2). `name` is the card the
// prompts and the delayed exile are named for.
func F002CopiesAttackingEachOtherOpponent(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		obj := item.Params.Object
		if _, ok := g.TokenCopyTemplateForObjectForEffect(obj); !ok {
			return nil
		}
		return f002AskCopyFor(NewContext(g, item), name, obj, B27OtherOpponents(g, item.Controller, item.Params.Player), nil)
	}
}

// f002AskCopyFor asks about the first of `queue` still in the game;
// `chosen` are the opponents already accepted. With nobody left to ask
// the copies are created.
func f002AskCopyFor(ctx *Context, name string, obj game.ObjectRef, queue, chosen []uuid.UUID) error {
	for len(queue) > 0 {
		p := ctx.Game.PlayerByIDForEffect(queue[0])
		if p != nil && !p.Eliminated {
			return (MayChoice{
				Question: name + " — create a token copy of the attacker, tapped and attacking " + p.Name + "?",
				YesLabel: "Create the copy", NoLabel: "Skip " + p.Name,
				Then:    f002CopyAnswered,
				Carry:   JoinCarry(chosen, queue),
				Word:    name,
				Objects: []game.ObjectRef{obj},
			}).Apply(ctx)
		}
		queue = queue[1:]
	}
	tmpl, ok := ctx.Game.TokenCopyTemplateForObjectForEffect(obj)
	if !ok || len(chosen) == 0 {
		return nil
	}
	groups := make([]game.TokenGroup, 0, len(chosen))
	for _, opponent := range chosen {
		groups = append(groups, game.TokenGroup{Template: CopiedToken(tmpl), Count: 1, Entry: game.TokenEntryOptions{Tapped: true}, Attacking: opponent})
	}
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(), Source: ctx.Source(), Groups: groups, Together: true,
	}, WithWord(ctx.ItemTail(f002ExileCopiesAtNextEndStep), name))
}

// f002CopyAnswered is one opponent's answer: a yes adds them to the
// chosen, and the next is asked. On-disk key: never renamed, never
// reused. It has no initialiser and is set by the value below, so the
// question and its answer may call each other (s82_old_b206's shape).
var f002CopyAnswered game.ConfirmThen

var _ = func() bool {
	f002CopyAnswered = MayAnswer("confirm/kharasha-foothills-copy", f002CopyAnswer)
	return true
}()

func f002CopyAnswer(ctx *Context, r game.ConfirmAnswer) error {
	if len(r.Objects) == 0 {
		return nil
	}
	chosen, queue := SplitCarry(r)
	if len(queue) == 0 {
		return nil
	}
	if r.Accepted {
		chosen = append(chosen, queue[0])
	}
	return f002AskCopyFor(ctx, r.Word, r.Objects[0], queue[1:], chosen)
}

// f002ExileCopiesAtNextEndStep is "Exile those tokens at the beginning of
// the next end step": a delayed trigger over the tokens the creation
// made, named for the tail's Word. An on-disk key.
var f002ExileCopiesAtNextEndStep = CardTail("kharasha-foothills/exile-copies-at-next-end-step", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return (ScheduleDelayedTrigger{At: game.StepEnd, Controller: ctx.Item.Controller,
		Label: o.Tail.Word + " — exile the token copies", Cards: o.IDs, Body: ExileListedCardsBody}).Apply(ctx)
})

// --- Kharasha Foothills' chaos: "you may sacrifice any number of
// creatures. If you do, ~ deals that much damage to target creature." ---

// F002SacrificeCreaturesForDamageToTarget asks the controller, as the
// ability resolves, for any number of creatures they control (zero is the
// "may" declined); the chosen ones are sacrificed together and the source
// deals that much damage to the ability's target. With its only target
// gone the ability does not resolve (CR 608.2b), so nothing is
// sacrificed.
func F002SacrificeCreaturesForDamageToTarget(question string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		if _, ok := B16FirstLegalTargetCard(ctx); !ok {
			return nil
		}
		return ChoosePermanents{
			Question:   question,
			Keyed:      f002CreaturesSacrificed,
			Candidates: OldB718AnyNumberOfYourCreatures,
		}.Apply(ctx)
	}
}

var f002CreaturesSacrificed = RegisterPermanentsPick("prompt-run/kharasha-foothills-sacrifice", PermanentsDef{
	Sacrifice: true,
	Then: func(ctx *Context, picked game.PromptedPicks) error {
		n := picked.Count()
		target, ok := B16FirstLegalTargetCard(ctx)
		if n == 0 || !ok {
			return nil
		}
		return DealDamage{Source: ctx.Source(), Target: target, Amount: n}.Apply(ctx)
	},
})

// --- Ketria's chaos: "exile cards from the top of your library until you
// exile a nonland permanent card. Put that card onto the battlefield or
// into your hand." ---------------------------------------------------------

// F002ExileUntilNonlandPermanentThenBattlefieldOrHand is the whole chaos
// ability: the shared exile-until run (a restore point at every leg)
// stops on the first nonland permanent card, and the controller then
// picks battlefield or hand for it (a keyed yes/no). The cards exiled on
// the way stay in exile; a library with no such card exiles all of itself
// and puts nothing anywhere.
func F002ExileUntilNonlandPermanentThenBattlefieldOrHand(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	return MillToZone{
		Player:   ctx.Controller(),
		To:       game.ZoneExile,
		Until:    game.MillUntil{Ref: f002UntilNonlandPermanent},
		ThenTail: ctx.ItemTail(f002ExiledHit),
	}.Apply(ctx)
}

// f002NonlandPermanentCard is "a nonland permanent card".
func f002NonlandPermanentCard(c game.Card) bool { return !c.IsLand() && c.IsPermanent() }

// f002UntilNonlandPermanent stops the run on a nonland permanent card. An
// on-disk key.
var f002UntilNonlandPermanent = game.RegisterMillUntil("until/ketria-nonland-permanent-card", func(landed []game.Card, _ int) bool {
	if n := len(landed); n > 0 {
		return f002NonlandPermanentCard(landed[n-1])
	}
	return false
})

// f002ExiledHit asks where the card the run stopped on goes, if it is
// still that card in exile. An on-disk key.
var f002ExiledHit = CardTail("ketria/after-exile", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	last := o.IDs[len(o.IDs)-1]
	card, found := ctx.Game.LookupCardForEffect(last)
	zone := ctx.Game.FindCardZoneForEffect(last)
	if !found || zone == nil || zone.Kind != game.ZoneExile || !f002NonlandPermanentCard(card) {
		return nil
	}
	_, err := ctx.Game.QueueConfirmKeyedForEffect(game.ConfirmPrompt{
		Chooser:      ctx.Controller(),
		Source:       ctx.Source(),
		Question:     "Ketria — put " + card.Name + " onto the battlefield? Otherwise it goes into your hand.",
		AcceptLabel:  "Onto the battlefield",
		DeclineLabel: "Into my hand",
	}, f002BattlefieldOrHand, []uuid.UUID{last})
	return err
})

// f002BattlefieldOrHand is the answer: the battlefield under the chooser's
// control, or the hand. A card that left exile meanwhile is left alone.
// An on-disk key: never renamed, never reused.
var f002BattlefieldOrHand = game.RegisterConfirmThen("confirm/ketria-battlefield-or-hand", func(g *game.Game, r game.ConfirmAnswer) error {
	if len(r.Carry) != 1 {
		return nil
	}
	if z := g.FindCardZoneForEffect(r.Carry[0]); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	if !r.Accepted {
		return g.BounceToHandForEffect(r.Carry[0])
	}
	_, err := g.ReturnFromExileToBattlefieldForEffect(r.Carry[0], r.Chooser, false)
	return err
})
