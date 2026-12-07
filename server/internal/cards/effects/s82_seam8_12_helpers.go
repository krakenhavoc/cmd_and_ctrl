package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_12_helpers.go — shared readers for the S82 gap8 g024 cards on
// seam S8-12 (#6479).

// PlayerHasAConspiracyInCommand reports whether the player has a conspiracy
// card in their command zone (CR 315.2-315.3; ADR 0227 keeps them in the
// player's Emblems container), face up or, for a hidden agenda, face down.
func PlayerHasAConspiracyInCommand(g *game.Game, player uuid.UUID) bool {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Emblems == nil {
		return false
	}
	for _, c := range p.Emblems.Cards {
		if game.IsConspiracy(c) {
			return true
		}
	}
	return false
}

// MiseNamed is Mise once the nonland card name (the tail's Word) is known:
// reveal the top card of your library; if it has the chosen name, draw three
// cards. An on-disk key: never renamed, never reused.
var MiseNamed = CardTail("card-name/s82-gap8-g024-mise", func(ctx *Context, o game.TailOutcome) error {
	revealed := ctx.Game.RevealTopOfLibraryForEffect(ctx.Controller(), ctx.Source(), 1, "Mise — reveal the top card of your library")
	if len(revealed) == 0 {
		return nil
	}
	top, ok := ctx.Game.LookupCardForEffect(revealed[0])
	if !ok || !game.CardNameMatches(top, o.Tail.Word) {
		return nil
	}
	return DrawCards{N: 3}.Apply(ctx)
})

// MoveACounterBecomingAKindItRefersTo registers the body of "Move a counter
// from one permanent onto another. If the second permanent refers to any
// kind of counter, the moved counter becomes one of those counters.
// Otherwise, it becomes a +1/+1 counter." (Giant Fan, Everythingamajig; seam
// S8-12).
//
// Nothing is targeted. As the ability resolves its controller chooses a
// permanent with a counter on it, then another permanent, then (when the
// first holds several kinds) the kind of counter to move. The counter is
// removed from the first and a counter put onto the second (CR 122.5): of a
// kind the second permanent's text refers to (game.CounterKindsReferredToBy,
// its oracle text through its oracle ID), the controller choosing when it
// refers to several, or a +1/+1 counter when it refers to none. With no
// permanent holding a counter, or no other permanent, nothing moves.
//
// The keys are the four on-disk prompt keys, never renamed, never reused.
// Call it once per card, from a package-level var.
func MoveACounterBecomingAKindItRefersTo(name, fromKey, ontoKey, kindKey, becomesKey string) Effect {
	becomes := OptionPickThen(becomesKey, func(ctx *Context, r game.OptionPicked) error {
		if r.Option == nil || len(r.Carry) < 2 || len(r.Words) == 0 {
			return nil
		}
		return moveCounterAs(ctx, r.Carry[0], r.Carry[1], r.Words[0], r.Option.Label)
	})
	kindPicked := OptionPickThen(kindKey, func(ctx *Context, r game.OptionPicked) error {
		if r.Option == nil || len(r.Carry) < 2 {
			return nil
		}
		return moveCounterAskingItsNewKind(ctx, name, becomes, r.Carry[0], r.Carry[1], r.Option.Label)
	})
	onto := AskedPick(ontoKey, func(ctx *Context, r game.CardsChosen) error {
		if len(r.Picked) == 0 || len(r.Carry) == 0 {
			return nil
		}
		from, to := r.Carry[0], r.Picked[0]
		src, ok := ctx.Game.LookupCardForEffect(from)
		if !ok || from == to || !OnBattlefield(ctx.Game, from) || !OnBattlefield(ctx.Game, to) {
			return nil
		}
		kinds := counterKindsOn(src)
		switch len(kinds) {
		case 0:
			return nil
		case 1:
			return moveCounterAskingItsNewKind(ctx, name, becomes, from, to, kinds[0])
		}
		options := make([]game.ChoiceOption, 0, len(kinds))
		for _, k := range kinds {
			options = append(options, game.ChoiceOption{Label: k})
		}
		return PickOption{
			Question: name + " — which kind of counter do you move?",
			Options:  options,
			ThenKey:  kindPicked,
			Carry:    []uuid.UUID{from, to},
		}.Apply(ctx)
	})
	from := AskedPick(fromKey, func(ctx *Context, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return nil
		}
		from := r.Picked[0]
		var others []uuid.UUID
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if c.InstanceID != from {
				others = append(others, c.InstanceID)
			}
		}
		if len(others) == 0 {
			return nil
		}
		ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  ctx.Controller(),
			Source:   ctx.Source(),
			Question: name + " — choose the permanent to move the counter onto",
			Cards:    others,
			Min:      1,
			Max:      1,
			LiveZone: game.ZoneBattlefield,
			AnyOwner: true,
			ThenKey:  onto,
			Carry:    []uuid.UUID{from},
			Asked:    game.NewAskedItem(r.Asked),
		})
		return nil
	})
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		var holders []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if len(counterKindsOn(c)) > 0 {
				holders = append(holders, c.InstanceID)
			}
		}
		if len(holders) == 0 || len(g.BattlefieldCardsForEffect()) < 2 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  ctx.Controller(),
			Source:   item.SourceCardID,
			Question: name + " — choose a permanent to move a counter from",
			Cards:    holders,
			Min:      1,
			Max:      1,
			LiveZone: game.ZoneBattlefield,
			AnyOwner: true,
			ThenKey:  from,
			Asked:    game.NewAskedItem(item),
		})
		return nil
	}
}

// moveCounterAskingItsNewKind moves a `kind` counter from `from` onto `to`,
// asking which kind it becomes when `to` refers to more than one.
func moveCounterAskingItsNewKind(ctx *Context, name string, becomes game.OptionPickThen, from, to uuid.UUID, kind string) error {
	dest, ok := ctx.Game.LookupCardForEffect(to)
	if !ok {
		return nil
	}
	refs := game.CounterKindsReferredToBy(dest)
	switch len(refs) {
	case 0:
		return moveCounterAs(ctx, from, to, kind, game.CounterPlusOne)
	case 1:
		return moveCounterAs(ctx, from, to, kind, refs[0])
	}
	options := make([]game.ChoiceOption, 0, len(refs))
	for _, k := range refs {
		options = append(options, game.ChoiceOption{Label: k})
	}
	return PickOption{
		Question: name + " — which kind of counter does the moved counter become?",
		Options:  options,
		ThenKey:  becomes,
		Carry:    []uuid.UUID{from, to},
		Words:    []string{kind},
	}.Apply(ctx)
}

// moveCounterAs is CR 122.5's move: a `kind` counter comes off `from` and a
// `as` counter goes onto `to`, or nothing happens when either is impossible
// (the same object, the counter gone, either permanent gone).
func moveCounterAs(ctx *Context, from, to uuid.UUID, kind, as string) error {
	if from == to || !OnBattlefield(ctx.Game, from) || !OnBattlefield(ctx.Game, to) {
		return nil
	}
	src, ok := ctx.Game.LookupCardForEffect(from)
	if !ok || !slices.Contains(counterKindsOn(src), kind) {
		return nil
	}
	if err := (AddCounter{Target: from, Kind: kind, N: -1}).Apply(ctx); err != nil {
		return err
	}
	return AddCounter{Target: to, Kind: as, N: 1}.Apply(ctx)
}

// ByGnomeMeansKindPicked puts one counter of the chosen kind on the permanent
// carried. An on-disk key: never renamed, never reused.
var ByGnomeMeansKindPicked = OptionPickThen("option-pick/s82-gap8-by-gnome-means-kind", putChosenCounterOnCarried)

func putChosenCounterOnCarried(ctx *Context, r game.OptionPicked) error {
	if r.Option == nil || len(r.Carry) == 0 || !OnBattlefield(ctx.Game, r.Carry[0]) {
		return nil
	}
	return AddCounter{Target: r.Carry[0], Kind: r.Option.Label, N: 1}.Apply(ctx)
}

// ChooseAPrintedCounterKindForTheTarget is "Choose any kind of counter a
// printed card refers to, then put one of that counter on target permanent"
// (By Gnome Means; S8-12): the kinds are the card database's
// (game.OracleTextFacts.PrintedCounterKinds), asked as the ability resolves
// with the target carried to `then`. A target no longer legal, or no
// database to name kinds from, does nothing (CR 608.2b).
func ChooseAPrintedCounterKindForTheTarget(name string, then game.OptionPickThen) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		var target uuid.UUID
		for _, t := range ctx.LegalTargets() {
			if t.Kind == game.TargetCard {
				target = t.ID
				break
			}
		}
		if target == uuid.Nil || game.OracleTextFacts == nil {
			return nil
		}
		kinds := game.OracleTextFacts.PrintedCounterKinds()
		if len(kinds) == 0 {
			return nil
		}
		options := make([]game.ChoiceOption, 0, len(kinds))
		for _, k := range kinds {
			options = append(options, game.ChoiceOption{Label: k})
		}
		return PickOption{
			Question: name + " — choose a kind of counter a printed card refers to",
			Options:  options,
			ThenKey:  then,
			Carry:    []uuid.UUID{target},
		}.Apply(ctx)
	}
}

// DifferentlyNamedTokensControlledBy is how many different names the tokens
// `player` controls have (The Brewing Chef): a face-down token has none. It
// walks the battlefield directly, as a layer-7 Apply must.
func DifferentlyNamedTokensControlledBy(g *game.Game, player uuid.UUID) int {
	seen := map[string]bool{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != player || c.FaceDown || !c.IsToken() {
			continue
		}
		if n := strings.ToLower(strings.TrimSpace(c.Name)); n != "" {
			seen[n] = true
		}
	}
	return len(seen)
}

// SpellSharesNoKeywordWithYourBoard is Second Stage of Magic Design's "a
// spell with a keyword or ability word ... [that] doesn't share a keyword or
// ability word with a permanent you control or a card in your graveyard":
// the spell has at least one keyword or ability word (S8-12's
// game.KeywordAndAbilityWordNames: its oracle text's, through its oracle ID,
// and any it was given), and none of them is one of a permanent `you`
// control (layered, granted ones included) or of a card in your graveyard.
func SpellSharesNoKeywordWithYourBoard(g *game.Game, you uuid.UUID, spell game.Card) bool {
	mine := game.KeywordAndAbilityWordNames(spell)
	if len(mine) == 0 {
		return false
	}
	shares := func(c game.Card) bool {
		for _, k := range game.KeywordAndAbilityWordNames(c) {
			if slices.Contains(mine, k) {
				return true
			}
		}
		return false
	}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && c.InstanceID != spell.InstanceID && shares(c) {
			return false
		}
	}
	if p := g.PlayerByIDForEffect(you); p != nil && p.Graveyard != nil {
		for _, c := range p.Graveyard.Cards {
			if c.InstanceID != spell.InstanceID && shares(c) {
				return false
			}
		}
	}
	return true
}

// DifferentKeywordsAmongYourPermanentsAndGraveyardSpells is The Horizon
// Seeker's count: the different named keywords and ability words among the
// permanents `you` control and the instant and sorcery cards in your
// graveyard. "Enchant creature" is a game term, the card says, not a named
// keyword, so enchant is not counted. It walks the battlefield directly and
// reads each permanent's keywords as the last layer pass left them, as a
// layer-7 Apply must.
func DifferentKeywordsAmongYourPermanentsAndGraveyardSpells(g *game.Game, you uuid.UUID) int {
	seen := map[string]bool{}
	add := func(c game.Card) {
		for _, k := range game.KeywordAndAbilityWordNames(c) {
			if k != "enchant" {
				seen[k] = true
			}
		}
	}
	for i := range g.Battlefield.Cards {
		if c := g.Battlefield.Cards[i]; c.Controller == you {
			add(c)
		}
	}
	if p := g.PlayerByIDForEffect(you); p != nil && p.Graveyard != nil {
		for _, c := range p.Graveyard.Cards {
			if c.IsInstant() || c.IsSorcery() {
				add(c)
			}
		}
	}
	return len(seen)
}
