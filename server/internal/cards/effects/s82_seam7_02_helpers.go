package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam7_02_helpers.go — shapes the playtest and Secret Lair planes of
// GAP7 batches f197–f200 (seam S7-02, #6479) share. Append-only.

// PutCounterOnEachMatching is "put a <kind> counter on each <permanent
// matching>" as one instruction: the set is read once, as it resolves
// (CR 608.2h), and every object in it gets N counters of the kind.
type PutCounterOnEachMatching struct {
	Match CardPredicate
	Kind  string
	N     int
}

func (p PutCounterOnEachMatching) Apply(ctx *Context) error {
	var ids []uuid.UUID
	for _, c := range MatchingBattlefield(ctx, p.Match) {
		ids = append(ids, c.InstanceID)
	}
	for _, id := range ids {
		if !OnBattlefield(ctx.Game, id) {
			continue
		}
		if err := (AddCounter{Target: id, Kind: p.Kind, N: p.N}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// TriggeringPlayerCreates is "that player creates <token>" in a trigger
// whose event's actor is the player (an upkeep's active player, a spell's
// caster): the ability is the source's controller's, the token the
// actor's.
func TriggeringPlayerCreates(tmpl game.Card, n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return CreateToken{Controller: TriggeringActor(item), Template: tmpl, N: n}.Apply(NewContext(g, item))
	}
}

// UpToNCardsInYourGraveyard is "up to N target <cards> in your graveyard":
// TargetCardInGraveyard with zero to N picks.
func UpToNCardsInYourGraveyard(label string, n int, preds ...CardPredicate) *game.TargetSpec {
	spec := TargetCardInGraveyard(label, preds...)
	spec.Min, spec.Max = 0, n
	return spec
}

// S702PizzaToken is That's Enough Slices' Pizza: "a Food artifact with
// '{2}, {T}, Sacrifice this token: You gain 6 life.'" No Pizza token card
// was printed; the template follows the card's reminder text.
func S702PizzaToken() game.Card { return TokenFromCatalog(printedS702PizzaToken) }

// printedS702PizzaToken is that token as the card describes it. Its slug
// is an on-disk identity.
func printedS702PizzaToken() TokenTemplate {
	return TokenTemplate{
		Slug: "s702-pizza",
		Card: game.Card{
			Name:     "Pizza",
			TypeLine: "Token Artifact — Food",
		},
		Text: "{2}, {T}, Sacrifice this token: You gain 6 life.",
		Activated: []game.ActivatedAbilityShape{{
			Label: "{2}, {T}, Sacrifice this token: You gain 6 life",
			Cost: game.AbilityCost{
				Tap:           true,
				SacrificeSelf: true,
				Mana:          "{2}",
			},
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return GainLife{Player: item.Controller, Amount: 6}.Apply(NewContext(g, item))
			},
		}},
	}
}

// PlayersTiedForLeastLife is the living players whose life total is the
// least or tied for the least, read now.
func PlayersTiedForLeastLife(g *game.Game) map[uuid.UUID]bool {
	seats := ApnapLivingSeats(g)
	least, out := 0, map[uuid.UUID]bool{}
	for i, id := range seats {
		if p := g.PlayerByIDForEffect(id); p != nil && (i == 0 || p.Life < least) {
			least = p.Life
		}
	}
	for _, id := range seats {
		if p := g.PlayerByIDForEffect(id); p != nil && p.Life == least {
			out[id] = true
		}
	}
	return out
}

// EachPlayerChoosesOneThenDestroy is "each player chooses a <match>
// permanent they control. Destroy those <permanents>.": every player, in
// APNAP order, chooses one of theirs (a player with exactly one has it
// chosen; one with none chooses nothing), and the chosen are destroyed at
// once once every answer is in (sAnS mERcY's planeswalk ability).
func EachPlayerChoosesOneThenDestroy(g *game.Game, item *game.StackItem, match CardPredicate, question string) error {
	var legs []game.ChooseCardsPrompt
	var only []uuid.UUID
	for _, seat := range ApnapPlayers(g) {
		ids := PermanentsControlledByMatching(g, seat, match)
		switch {
		case len(ids) == 1:
			only = append(only, ids[0])
		case len(ids) > 1:
			legs = append(legs, game.ChooseCardsPrompt{
				Chooser:    seat,
				FromPlayer: seat,
				Source:     item.SourceCardID,
				Question:   question,
				Cards:      ids,
				Min:        1,
				Max:        1,
				Zone:       game.ZoneBattlefield,
				ThenKey:    game.ChooseCardsRunLeg,
			})
		}
	}
	if len(legs) == 0 {
		return destroyChosen(NewContext(g, item), only)
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect(legs, eachPlayerChoseOneDestroyed, item.SourceCardID, game.RunData{Carry: only})
	return err
}

// eachPlayerChoseOneDestroyed destroys the chosen permanents and those
// chosen without a question (carried). An on-disk key: never renamed,
// never reused.
var eachPlayerChoseOneDestroyed = RunThen("prompt-run/s702-each-player-chose-one-destroyed", func(ctx *Context, r game.RunDone) error {
	return destroyChosen(ctx, append(append([]uuid.UUID(nil), r.Carry...), r.Picks().Cards()...))
})

func destroyChosen(ctx *Context, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	chosen := map[uuid.UUID]bool{}
	for _, id := range ids {
		chosen[id] = true
	}
	return DestroyAllMatching{
		Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return chosen[c.InstanceID] },
	}.Apply(ctx)
}

// S702LilGiriToken is Li'l Giri Saves the Day's "Li'l Giri, a legendary 1/1
// colorless Food Warrior artifact creature token". A token whose
// characteristics the effect lists is not a predefined Food (CR 111.10 is
// "create a Food token"): it has no ability, so it needs no catalog key.
// No such token card was printed; the template follows the card's text.
func S702LilGiriToken() game.Card {
	return game.Card{
		Name:      "Li'l Giri",
		TypeLine:  "Legendary Token Artifact Creature — Food Warrior",
		Power:     1,
		Toughness: 1,
	}
}

// ControllersLifeTotal is "your life total" read off a permanent as it
// enters (its controller's), 0 for a player gone or below 1: Eternity
// Vessel's charge counters, Personal Decoy's loyalty.
func ControllersLifeTotal(g *game.Game, src *game.Card) int {
	if p := g.PlayerByIDForEffect(src.Controller); p != nil && p.Life > 0 {
		return p.Life
	}
	return 0
}

// ArtifactsOfPlayer is a ChoosePermanents offer of every artifact `of`
// controls, any number of them (Nyssa of Traken's and Pizza Parlor's "you
// may sacrifice any number of artifacts").
func ArtifactsOfPlayer(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
	var out []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == of && c.IsArtifact() {
			out = append(out, c.InstanceID)
		}
	}
	return out, 0, 0
}
