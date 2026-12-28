package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f221_helpers.go — shared shapes of the GAP7 Archenemy scheme
// batches f221–f224 (ADR 0231, seam S7-19, #6479).

// F221PreventOneDamageToYou is "If a source an opponent controls would deal
// damage to you, prevent 1 of that damage" (Nothing Can Stop Me Now): Valkmira's
// prevention (CR 615.1a) over the scheme controller alone. The source is read
// as the damage event snapshotted it (CR 608.2h).
func F221PreventOneDamageToYou(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,
		PreventionNames: game.PreventionNamesBoth, // CR 801.13b
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageTarget != src.Controller {
				return false
			}
			ch, ok := DamageSourceCharacteristics(ev, g)
			return ok && g.IsOpponent(src.Controller, ch.Controller) && ch.Controller != uuid.Nil
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.DamageAmount--
			return nil
		},
		Modification: game.ModifyPrevent(1),
		Controller:   func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		Label:        label + " — prevent 1 of that damage",
		RowLabel:     "If a source an opponent controls would deal damage to you, prevent 1 of that damage.",
	}
}

// F221EachOpponentTokenAttacksThatPlayer is "for each opponent, create <a
// token> that attacks that player each combat if able" (Rotted Ones, Lay
// Siege; For Each of You, a Gift): one token per opponent still in the game,
// each bound to its own opponent by a CR 508.1d requirement that lasts as long
// as that token does (CR 611.2a, pinned to the object so a token that leaves
// is no longer bound, CR 400.7). An opponent the token cannot attack leaves
// the requirement impossible, which is ignored.
func F221EachOpponentTokenAttacksThatPlayer(ctx *Context, template game.Card, label string) error {
	var groups []game.TokenGroup
	for _, opp := range ctx.Opponents() {
		groups = append(groups, game.TokenGroup{Template: ctx.TextToken(template), Count: 1, Tag: opp})
	}
	if len(groups) == 0 {
		return nil
	}
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(), Source: ctx.Source(), Groups: groups,
	}, ctx.ItemTail(F221BindTokensToTheirOpponent))
}

// F221BindTokensToTheirOpponent is the requirement half of the creation: each
// token made for an opponent attacks that opponent each combat if able. An
// on-disk key: never renamed, never reused.
var F221BindTokensToTheirOpponent = CardTail("scheme/f221-bind-tokens-to-their-opponent", func(ctx *Context, o game.TailOutcome) error {
	tags := game.TokenTags(o, 0)
	for _, tok := range o.IDs {
		opp, ok := tags[tok]
		if !ok {
			continue
		}
		if err := (ScopedEffectFor{
			Target:   tok,
			Mods:     []game.Mod{game.AttackPlayerIfAbleMod(opp)},
			Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), tok),
			Label:    "attacks that player each combat if able",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// F221HorrorToken is the 3/3 black Horror creature token (Delight in the Hunt,
// For Each of You, a Gift, My Forces Are Innumerable, There Is No Refuge).
func F221HorrorToken() game.Card { return TokenCard("3/3 black Horror") }

// F221AskSelfOrOthers is "target opponent chooses self or others" (Surrender
// Your Thoughts, The Fate of the Flammable): the targeted opponent answers as
// the ability resolves, and `then` (a registered OptionPickThen) acts on the
// answer with F221ChoseSelf and F221OtherOpponents. Self is the first option, the
// one a chooser can always take.
func F221AskSelfOrOthers(ctx *Context, opp uuid.UUID, question string, then game.OptionPickThen) error {
	return PickOption{
		Player:   opp,
		Question: question,
		Options:  []game.ChoiceOption{{Label: "Self"}, {Label: "Others"}},
		ThenKey:  then,
	}.Apply(ctx)
}

// F221ChoseSelf reports the answer to F221AskSelfOrOthers: true for self,
// false for others. ok is false when nothing was chosen (the chooser left the
// game), which does nothing.
func F221ChoseSelf(r game.OptionPicked) (self, ok bool) {
	if r.Option == nil {
		return false, false
	}
	return r.Option.Label == "Self", true
}

// F221OtherOpponents is "each of your other opponents": every opponent of the
// scheme's controller still in the game except `chosen`.
func F221OtherOpponents(ctx *Context, chosen uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, opp := range ctx.Opponents() {
		if opp != chosen {
			out = append(out, opp)
		}
	}
	return out
}

// F221OpponentGraveyardCreatureClauses is "for each opponent, up to one target
// creature card from that player's graveyard" (The Dead Shall Serve): one
// optional clause per seat after the controller in turn order, each narrowed
// to the creature cards in that seat's graveyard. A seat that is the
// controller or has left the game has no legal card.
func F221OpponentGraveyardCreatureClauses() *game.TargetSpec {
	var clauses []*game.TargetSpec
	for k := 1; k < game.MaxTableSeats; k++ {
		k := k
		spec := TargetCardInGraveyard("up to one target creature card from the graveyard of opponent "+strconv.Itoa(k)+" from you", Creature())
		inner := spec.CardOK
		spec.CardOK = func(g *game.Game, caster uuid.UUID, c game.Card, z game.ZoneKind) bool {
			seat := cmdr2S38SeatFrom(g, caster, k)
			if seat == uuid.Nil || !g.IsOpponent(caster, seat) || c.Owner != seat {
				return false
			}
			if p := g.PlayerByIDForEffect(seat); p == nil || p.Eliminated {
				return false
			}
			return inner(g, caster, c, z)
		}
		spec.Min, spec.Max = 0, 1
		clauses = append(clauses, spec)
	}
	return Clauses(clauses[0], clauses[1:]...)
}

// F221ReanimateAttackingTheirOwners is The Dead Shall Serve's resolution: each
// legal target creature card goes onto the battlefield under the scheme
// controller's control, and each of those creatures attacks its owner each
// combat if able (CR 508.1d; bound to the object, CR 400.7).
func F221ReanimateAttackingTheirOwners(ctx *Context) error {
	return ReturnFromGraveyardTogether{
		Targets:    LegalTargetCardIDs(ctx),
		Controller: ctx.Controller(),
		ThenTail:   f221AttackTheirOwners,
	}.Apply(ctx)
}

// f221AttackTheirOwners binds each creature that entered to its owner. An
// on-disk key.
var f221AttackTheirOwners = TogetherTail("the-dead-shall-serve/attack-their-owners", func(ctx *Context, entered []uuid.UUID, _ int) error {
	for _, id := range entered {
		c, ok := BattlefieldCardForEffect(ctx.Game, id)
		if !ok {
			continue
		}
		if err := (ScopedEffectFor{
			Target:   id,
			Mods:     []game.Mod{game.AttackPlayerIfAbleMod(c.Owner)},
			Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
			Label:    "attacks its owner each combat if able",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
