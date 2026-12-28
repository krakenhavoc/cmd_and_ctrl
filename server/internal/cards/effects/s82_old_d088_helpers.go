package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d088_helpers.go — the shared parts of Future Sight gap batch d088
// (#5594): Llanowar Mentor's Llanowar Elves, Lymph Sliver's absorb, Linessa's
// grandeur, Imperial Mask's teammates, Judge Unworthy's reveal and Lost Hours'
// tuck.

// --- Llanowar Elves (Llanowar Mentor) ---

// OldD088LlanowarElvesToken is the 1/1 green Elf Druid Llanowar Mentor makes:
// "It has '{T}: Add {G}.'"
func OldD088LlanowarElvesToken() game.Card { return TokenFromCatalog(printedOldD088LlanowarElvesToken) }

// printedOldD088LlanowarElvesToken is that token as PRINTED. Its slug is an
// on-disk identity.
func printedOldD088LlanowarElvesToken() TokenTemplate {
	return TokenTemplate{
		Slug: "llanowar-elves",
		Card: game.Card{
			Name:      "Llanowar Elves",
			TypeLine:  "Token Creature — Elf Druid",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"G"},
		},
		Mana: []game.ManaAbilityShape{{
			TapCost:  true,
			Produced: "{G}",
			Label:    "{T}: Add {G}",
		}},
		Text: "{T}: Add {G}.",
	}
}

// --- Absorb (CR 702.64) ---

// OldD088AbsorbAllSlivers is "All Sliver creatures have absorb N" (Lymph
// Sliver): "if a source would deal damage to this creature, prevent N of that
// damage" (CR 702.64a), one replacement per Sliver, any controller's, applied
// to each source's damage separately (CR 702.64b). The affected Sliver's
// controller orders it among their replacements.
func OldD088AbsorbAllSlivers(name string, n int) game.ReplacementEffect {
	// The prevention itself ("prevent N of that damage", cancelled once it is
	// gone) is the leveler band's (OldB478PreventDamageToYouAndYourCreatures);
	// only what it applies to, who orders it and its label differ.
	r := OldB478PreventDamageToYouAndYourCreatures(name, n, 0, 0)
	r.AppliesTo = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 {
			return false
		}
		t, ok := g.LookupCardForEffect(ev.DamageTarget)
		return ok && t.IsCreature() && t.HasSubtype(src.TextSubtype("Sliver")) && g.Battlefield.Contains(t.InstanceID)
	}
	r.Controller = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) uuid.UUID {
		if t, ok := g.LookupCardForEffect(ev.DamageTarget); ok {
			return t.Controller
		}
		return src.Controller
	}
	r.Label = name + " — absorb " + roeB1Digits(n)
	return r
}

// --- Linessa, Zephyr Mage: grandeur ---

// oldD088LinessaKinds are the four things the target player returns, in
// printed order: "a creature they control, then repeats this process for an
// artifact, an enchantment, and a land".
var oldD088LinessaKinds = []struct {
	word  string
	match func(c game.Card) bool
}{
	{"creature", func(c game.Card) bool { return c.IsCreature() }},
	{"artifact", func(c game.Card) bool { return c.IsArtifact() }},
	{"enchantment", func(c game.Card) bool { return c.IsEnchantment() }},
	{"land", func(c game.Card) bool { return c.IsLand() }},
}

// OldD088LinessaGrandeur is "Target player returns a creature they control to
// its owner's hand, then repeats this process for an artifact, an enchantment,
// and a land": four picks by the target player, each over what they still
// control when it is asked (so an artifact creature returned first is gone
// from the artifact pick), each a return to the owner's hand. `pick` is the
// card's registered continuation (OldD088LinessaPicked), which the card file
// declares because it and the tail it hands on refer to each other.
func OldD088LinessaGrandeur(pick game.ChooseCardsThen) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, t := range ctx.LegalTargets() {
			if t.Kind == game.TargetPlayer {
				return OldD088LinessaStage(g, item.SourceCardID, t.ID, 0, pick)
			}
		}
		return nil
	}
}

// OldD088LinessaStage asks the first stage from `stage` on that the player has
// a permanent for, skipping the kinds they control none of.
func OldD088LinessaStage(g *game.Game, source, player uuid.UUID, stage int, pick game.ChooseCardsThen) error {
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Eliminated {
		return nil
	}
	for ; stage < len(oldD088LinessaKinds); stage++ {
		k := oldD088LinessaKinds[stage]
		var ids []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == player && k.match(c) {
				ids = append(ids, c.InstanceID)
			}
		}
		if len(ids) == 0 {
			continue
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:   player,
			Source:    source,
			Question:  "Linessa, Zephyr Mage — return a " + k.word + " you control to its owner's hand",
			Cards:     ids,
			Min:       1,
			Max:       1,
			LiveZone:  game.ZoneBattlefield,
			ThenKey:   pick,
			Carry:     []uuid.UUID{source},
			CarryNums: []int{stage},
		})
		return nil
	}
	return nil
}

// OldD088LinessaPicked returns the chosen permanent and hands on to `next`
// (the tail that asks the following stage) once it has gone. The pick may be
// Linessa herself, back as a new object (AsGroupMember).
func OldD088LinessaPicked(g *game.Game, r game.CardsChosen, next game.TailRef) error {
	stage := 0
	if len(r.Nums) > 0 {
		stage = r.Nums[0]
	}
	source := r.Source
	if len(r.Carry) > 0 {
		source = r.Carry[0]
	}
	tail := game.KeyedTail{Ref: next, Player: r.Chooser, Source: source, N: stage + 1}
	if len(r.Picked) == 0 || !OnBattlefield(g, r.Picked[0]) {
		return tail.Run(g, nil)
	}
	return BounceToHand{Target: r.Picked[0], ThenTail: tail}.Apply(KeyedContext(g, r.Chooser, source).AsGroupMember())
}

// --- Imperial Mask ---

// OldD088TeammatesOf lists a player's teammates. This table has no team play
// (PLAN.md: a four-player free-for-all), so every player is alone on their
// team and nobody has a teammate; the clause that names them is real text
// that finds no one.
func OldD088TeammatesOf(_ *game.Game, _ uuid.UUID) []uuid.UUID { return nil }

// --- Judge Unworthy ---

// OldD088JudgeUnworthyDamage is the second half of Judge Unworthy, run once
// the scry has settled: reveal the top card of your library and deal damage
// equal to its mana value to the chosen attacking or blocking creature.
var OldD088JudgeUnworthyDamage = CardTail("old-d088/judge-unworthy-damage", func(ctx *Context, o game.TailOutcome) error {
	player := ctx.Controller()
	revealed := ctx.Game.RevealTopOfLibraryForEffect(player, ctx.Source(), 1, "Judge Unworthy — reveal the top card of your library")
	if len(revealed) == 0 {
		return nil
	}
	top, ok := ctx.Game.LookupCardForEffect(revealed[0])
	if !ok {
		return nil
	}
	t, ok := ctx.ClauseTarget(0)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	return DealDamage{Source: ctx.Source(), Target: t.ID, Amount: top.ManaValue()}.Apply(ctx)
})

// --- Lost Hours ---

// OldD088LostHoursTuck puts the chosen card into its owner's library third
// from the top (CR 903.9 prompt for a commander included).
var OldD088LostHoursTuck = RevealedPickThen("revealed-pick/old-d088-lost-hours-tuck",
	func(ctx *Context, pick game.RevealedPick) error {
		for _, c := range pick.Chosen {
			if err := ctx.Game.TuckToLibraryAtDepthForEffect(c.InstanceID, 3); err != nil {
				return err
			}
		}
		return nil
	})
