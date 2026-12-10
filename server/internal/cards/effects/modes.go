package effects

import (
	"fmt"
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// modes.go — S20 sub-PR 4: constructors for Spec.Modes so a modal
// card file reads like its oracle text:
//
//	Modes: ChooseOne(
//		Mode("Exile target player's graveyard.", TargetPlayer("target player")),
//		Mode("Destroy target artifact.", TargetPermanent("target artifact", Artifact())),
//		Mode("Each creature deals 1 damage to its controller."),
//	),
//
// and its OnResolve is a run of `if ctx.HasMode(i)` blocks in
// printed order. The engine validates the choice at announce and
// routes the chosen option's TargetSpec through the S20 legality
// gate; the client shows the picker between the X prompt and
// targeting.

// Mode declares one option. Pass a TargetSpec when the bullet
// targets; omit it otherwise. A bullet with two differently
// constrained targets passes one statement built with Clauses.
func Mode(label string, targets ...*game.TargetSpec) game.ModeOption {
	o := game.ModeOption{Label: label}
	if len(targets) > 0 {
		o.Targets = targets[0]
	}
	return o
}

// ModeDoing declares one option together with its BODY, for a modal
// trigger or activated ability — which has no OnResolve to branch
// in. `occurrence` is the index into the announced modes, so the
// bullet reads its own target group with ctx.ModeTargets(occ)
// (#764).
//
// A modal SPELL may use this too, and then its OnResolve is nil;
// the older `if ctx.HasMode(i)` shape still works and reads the same
// data.
func ModeDoing(label string, targets *game.TargetSpec, effect func(item *game.StackItem, ctx *Context, occurrence int) error) game.ModeOption {
	return game.ModeOption{
		Label:   label,
		Targets: targets,
		Effect: func(g *game.Game, item *game.StackItem, occurrence int) error {
			return effect(item, NewContext(g, item), occurrence)
		},
	}
}

// YouControlACommander is the Commander Legends Will cycle's
// conditional mode count — "If you control a commander as you cast
// this spell, you may choose both instead":
// ChooseOne(…).OrUpToIf(2, YouControlACommander) (#1590). It is the
// free-spell cycle's controlsACommander registered by name, so "control
// a commander" reads the same in both places: a commander PERMANENT
// the chooser controls, anybody's.
var YouControlACommander = game.ModeCondition("you-control-a-commander", ControlsACommander)

// YouControlAWizard is Flame of Anor's — "If you control a Wizard as
// you cast this spell, you may choose two instead". ControlsA reads
// effective subtypes, so a changeling counts.
var YouControlAWizard = game.ModeCondition("you-control-a-wizard", ControlsA("Wizard"))

// WasKicked is the kicker cards' count — "If this spell was kicked,
// choose any number instead" (the Inscription cycle), "If it was
// kicked, choose both instead" (Depth Defiler). It reads the kicker
// announced WITH the modes (CR 601.2b), not the board, which is why it
// is registered through ModeConditionOnAnnouncement (#1655). For a
// "when you cast this spell" trigger the engine hands it the spell's
// own record, so the same condition serves both.
var WasKicked = game.ModeConditionOnAnnouncement("was-kicked", func(_ *game.Game, q game.ModeCountQuery) bool {
	return q.Kicked()
})

// DeliriumForModes is "If there are four or more card types among
// cards in your graveyard, choose both instead" (Prophetic Titan) —
// delirium, read for the chooser as the modes are chosen (#1655).
var DeliriumForModes = game.ModeCondition("delirium", func(g *game.Game, chooser uuid.UUID) bool {
	return B16CardTypesInGraveyard(g, chooser) >= 4
})

// YouDiscardedACardThisTurn is "If you discarded a card this turn, you choose
// one instead" (Typhoid Mary, Fractured): the chooser's discard tally for the
// turn, read as the trigger is put on the stack.
var YouDiscardedACardThisTurn = game.ModeCondition("you-discarded-a-card-this-turn", func(g *game.Game, chooser uuid.UUID) bool {
	return g.TurnTallyFor(chooser).CardsDiscarded > 0
})

// ChooseOne — "Choose one —".
func ChooseOne(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{Prompt: "Choose one", Options: options, Min: 1, Max: 1}
}

// ResolvingEveryMode marks a spec whose OnResolve performs every chosen
// occurrence itself, in printed order, each from its own target group
// (ModeTarget), so a spell with text outside its bullets is never
// resolved once per mode (S10-10, game.ModeSpec.ResolvesEveryMode).
func ResolvingEveryMode(ms *game.ModeSpec) *game.ModeSpec {
	ms.ResolvesEveryMode = true
	return ms
}

// ChosenOccurrences is the item's chosen mode occurrences in printed order
// (CR 700.2, 608.2c): each occurrence index with its option, for an
// OnResolve that walks every chosen mode (ResolvingEveryMode).
func ChosenOccurrences(item *game.StackItem) [][2]int {
	var out [][2]int
	for _, occ := range game.PrintedModeOrder(item.Modes) {
		out = append(out, [2]int{occ, item.Modes[occ]})
	}
	return out
}

// ChooseN — "Choose two —" (n, n) or "choose one or both" (1, 2).
func ChooseN(prompt string, min, max int, options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{Prompt: prompt, Options: options, Min: min, Max: max}
}

// ChooseOneOrMore — "Choose one or more —" (Sublime Epiphany): at
// least one bullet, at most all of them, each at most once.
func ChooseOneOrMore(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{Prompt: "Choose one or more", Options: options, Min: 1, Max: len(options)}
}

// ChooseNRepeating — CR 700.2d, "you may choose the same mode more
// than once" (Mystic Confluence's "Choose three. You may choose the
// same mode more than once"). Each occurrence gets its own targets.
func ChooseNRepeating(prompt string, min, max int, options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{Prompt: prompt, Options: options, Min: min, Max: max, Repeatable: true}
}

// ChooseUpToPawprints — CR 700.2i, "Choose up to N {P} worth of modes"
// (Season of Loss, Hela's Arcanum): any number of modes whose printed
// pawprints add up to N or less, none at all included, as "up to" reads
// everywhere else (Min 0). Each option is built with Pawprint. Max is
// the budget, because every bullet spends at least one {P}; the weight
// is judged by game.ModeSpec.WithinPawprints. `repeatable` is CR
// 700.2d's "You may choose the same mode more than once", which every
// printed pawprint card says. For a spell only: effects.Register refuses
// it on a trigger or an activated ability (#4786).
func ChooseUpToPawprints(budget int, repeatable bool, options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{
		Prompt:     "Choose up to " + strconv.Itoa(budget) + " {P} worth of modes",
		Options:    options,
		Min:        0,
		Max:        budget,
		Repeatable: repeatable,
		Pawprints:  budget,
	}
}

// ChooseTotalExactly — "Choose any number of modes that total exactly N"
// (Pick Your Poison, S9-12). Each option is built with Pawprint, its
// weight being the number printed in brackets before it ("[2] ..."),
// and the selection's weights must add up to exactly `total`
// (game.ModeSpec.ExactTotal). Min is 1, since every weight is at least
// one and the total is not zero; Max is the total, as under a pawprint
// budget. `repeatable` is CR 700.2d's "You may choose the same mode more
// than once". For a spell only, as a pawprint budget.
func ChooseTotalExactly(total int, repeatable bool, options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{
		Prompt:     "Choose any number of modes that total exactly " + strconv.Itoa(total),
		Options:    options,
		Min:        1,
		Max:        total,
		Repeatable: repeatable,
		Pawprints:  total,
		ExactTotal: true,
	}
}

// Pawprint is a pawprint mode: `o` printed after n {P} (CR 107.18).
func Pawprint(n int, o game.ModeOption) game.ModeOption {
	o.Pawprints = n
	return o
}

// ChooseOneAtRandom — "Choose one at random —" (CR 700.2, Summon:
// Magus Sisters, #3399). The engine picks the bullet as the triggered
// ability goes on the stack, among those with a legal target, from the
// seeded random stream; the picked bullet's own target clause is then
// asked. For a triggered ability only: effects.Register refuses it on
// a spell or an activated ability.
func ChooseOneAtRandom(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{Prompt: "Choose one at random", Options: options, Min: 1, Max: 1, AtRandom: true}
}

// ChooseUpToX — "When this enters, choose up to X —" (The Ruinous
// Wrecking Crew, #4617), where X is the X paid for the spell that
// became this permanent (CR 107.3m). The engine reads that X as the
// trigger goes on the stack and asks for up to that many bullets, each
// at most once, so it never asks for more than the card prints (CR
// 700.2d). With X = 0, or a permanent that was not cast, no bullet can
// be chosen and the trigger is removed (CR 700.2b). For an enters
// trigger only: effects.Register refuses it anywhere else.
func ChooseUpToX(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{Prompt: "Choose up to X", Options: options, Min: 0, Max: len(options), UpToCastX: true}
}

// ChooseOneNotChosenThisTurn — "Choose one that hasn't been chosen
// this turn —" (ADR 0097: Gala Greeters, Monument to Endurance,
// Kargan Intimidator). For a TRIGGERED or ACTIVATED ability only:
// each bullet may be chosen once per turn by this object's ability,
// and an instance with none left is removed (CR 700.2b). The engine
// keeps the memory — per object, recorded when the mode is chosen,
// kept across a change of control — so the card file declares the
// restriction and nothing else.
func ChooseOneNotChosenThisTurn(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{
		Prompt: "Choose one that hasn't been chosen this turn", Options: options, Min: 1, Max: 1,
		NotChosen: game.ModeMemoryThisTurn,
	}
}

// ChooseOneNotChosen — "Choose one that hasn't been chosen —" with no
// duration (ADR 0097: Silent Hallcreeper, Demonic Pact): each bullet
// once, ever, for this object's ability. The memory ends when the
// object does (CR 400.7), so a permanent that leaves and returns may
// choose every bullet again.
func ChooseOneNotChosen(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{
		Prompt: "Choose one that hasn't been chosen", Options: options, Min: 1, Max: 1,
		NotChosen: game.ModeMemoryEver,
	}
}

// SpreeMode declares one Spree bullet (CR 702.172a): its own printed
// additional cost — mana, brace notation — paid only if this bullet
// is chosen, on top of the spell's own cost and every other chosen
// bullet's. Its OnResolve branches on ctx.HasMode(i), the older
// modal-spell shape; use SpreeModeDoing when the bullet reads better
// as its own closure.
func SpreeMode(label, cost string, targets ...*game.TargetSpec) game.ModeOption {
	o := Mode(label, targets...)
	o.Cost = cost
	return o
}

// SpreeModeDoing is SpreeMode plus ModeDoing's own body — Three Steps
// Ahead's three unrelated bullets are easier to read as three
// closures than as one long if-chain in OnResolve.
func SpreeModeDoing(label, cost string, targets *game.TargetSpec, effect func(item *game.StackItem, ctx *Context, occurrence int) error) game.ModeOption {
	o := ModeDoing(label, targets, effect)
	o.Cost = cost
	return o
}

// Spree — CR 702.172a: "Choose one or more modes. As an additional
// cost to cast this spell, pay the costs associated with those modes
// chosen this way." Not repeatable: no printed Spree card allows
// choosing the same bullet twice.
func Spree(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{Prompt: "Spree (choose one or more)", Options: options, Min: 1, Max: len(options)}
}

// TieredPrompt is the mode prompt every Tiered spell carries. The
// roadmap's tiered row matches on it, as the spree row matches on
// Spree's.
const TieredPrompt = "Tiered (choose one additional cost)"

// Tiered — CR 702.183a: "Tiered (Choose one additional cost.)" Spree's
// per-bullet cost with exactly one bullet chosen (#3777). Each bullet
// is a SpreeMode / SpreeModeDoing — the cost is paid if and only if
// that bullet is the one chosen, so a "{0}" bullet (Cross-Slash, Fire,
// Thunder) charges nothing beyond the printed cost. Exactly one: the
// cast gate refuses no bullet and refuses two.
func Tiered(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{Prompt: TieredPrompt, Options: options, Min: 1, Max: 1}
}

// ManaValueGE passes when the card's mana value is ≥ n (Austere
// Command's "mana value 4 or greater").
// Same reading as ManaValueLE: game.(*Game).ManaValueForEffect.
func ManaValueGE(n int) CardPredicate {
	return func(g *game.Game, _ uuid.UUID, c game.Card) bool {
		mv, ok := g.ManaValueForEffect(c)
		return ok && mv >= n
	}
}

// ModeTarget is the first still-legal target announced for this mode
// OCCURRENCE (CR 608.2b), or (zero, false) when the bullet had none
// or the one it had has gone. The read every targeted bullet wants:
// a mode's targets are its own group, and a bullet must never reach
// for the group of the bullet chosen beside it.
func ModeTarget(ctx *Context, occurrence int) (game.TargetRef, bool) {
	for _, t := range ctx.ModeTargets(occurrence) {
		if ctx.IsTargetLegal(t) {
			return t, true
		}
	}
	return game.TargetRef{}, false
}

// OptionTargets is every still-legal target (CR 608.2b) announced for
// the occurrence(s) that chose option `option`, for the older
// OnResolve shape — a run of `if ctx.HasMode(i)` blocks in PRINTED
// order (CR 608.2c) — once a card may take more than one bullet and
// each bullet has its own target group (#764). Reading item.Targets[0]
// instead is right only while exactly one bullet can be chosen: with
// both chosen it hands the second bullet the first one's target.
// Added for the conditional-mode-count Wills (#1590).
func OptionTargets(ctx *Context, option int) []game.TargetRef {
	var out []game.TargetRef
	for occ, m := range ctx.Modes() {
		if m != option {
			continue
		}
		for _, t := range ctx.ModeTargets(occ) {
			if ctx.IsTargetLegal(t) {
				out = append(out, t)
			}
		}
	}
	return out
}

// DestroyTheModesTarget is "destroy target <thing>" as a modal
// bullet's body — shared by Kolaghan's Command's artifact bullet and
// Glissa Sunslayer's enchantment bullet, which differ only in the
// clause on the option.
//
// ADR 0240: and every creature in a log with it that the bullet targets
// too.
func DestroyTheModesTarget(item *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return EachTargetAndLogMate(ctx, t, func(id uuid.UUID) error {
		return DestroyTarget{Target: id}.Apply(ctx)
	})
}

// ExileTheModesTarget is "exile target <thing>" as a modal bullet's body —
// shared by Dominion Assault Force's graveyard bullet and Archenemy's
// Charm's creature-or-planeswalker bullet, which differ only in the
// clause on the option. A pick that is not a card does nothing.
func ExileTheModesTarget(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	return ExileTarget{Target: t.ID}.Apply(ctx)
}

// TapTheModesTarget is "tap target <thing>" as a modal bullet's body —
// Three Bowls of Porridge's and Tiller Engine's tap bullets differ only
// in the clause on the option.
func TapTheModesTarget(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return TapTarget{Target: t.ID}.Apply(ctx)
}

// UntapTheModesTarget is "untap target <thing>" as a modal bullet's body —
// Elven Raft-Steerer's creature bullet and Lost Jitte's land bullet differ
// only in the clause on the option.
func UntapTheModesTarget(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return UntapTarget{Target: t.ID}.Apply(ctx)
}

// PlusOneCounterOnTheModesTarget is "put a +1/+1 counter on target
// <thing>" as a modal bullet's body — Inspired Inventor's and Bejeweled
// Warg's bullets differ only in the clause on the option.
func PlusOneCounterOnTheModesTarget(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
}

// TokenCopyTheModesTarget is "create a token that's a copy of target
// <thing> you control" as a modal bullet's body — Sublime Epiphany's
// creature bullet and Three Steps Ahead's artifact-or-creature bullet
// differ only in the clause on the option.
func TokenCopyTheModesTarget(item *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return CreateTokenCopy{Controller: item.Controller, Copy: t.ID, N: 1}.Apply(ctx)
}

// BounceTheModesTarget is "return target <thing> to its owner's
// hand" as a modal bullet's body — Mystic Confluence's and Sublime
// Epiphany's, likewise differing only in the clause.
func BounceTheModesTarget(item *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return BounceToHand{Target: t.ID}.Apply(ctx)
}

// CounterTheModesTarget is "counter target <thing on the stack>" as a
// modal bullet's body — Sublime Epiphany's first TWO bullets, which
// differ only in their clause ("target spell" and "target activated
// or triggered ability") and not at all in what they do, because
// CounterTarget takes a stack ITEM id and discriminates on
// StackItem.Kind (#1211). Three Steps Ahead's Spree bullet (S45)
// reuses it too, differing only in the mode's own Cost.
func CounterTheModesTarget(item *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return CounterTarget{StackID: t.ID}.Apply(ctx)
}

// DealFixedDamageToModesTarget is "<source> deals `amount` damage to
// <this mode's target>" as a modal bullet's body, for a printed fixed
// amount — Kolaghan's Command's and Prismari Command's "deals 2
// damage to any target" bullets share this shape (#1112).
func DealFixedDamageToModesTarget(amount int) func(item *game.StackItem, ctx *Context, occ int) error {
	return func(item *game.StackItem, ctx *Context, occ int) error {
		t, ok := ModeTarget(ctx, occ)
		if !ok {
			return nil
		}
		return DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: amount}.Apply(ctx)
	}
}

// DealXDamageToModesTarget is "this spell deals X damage to <this
// mode's target>" as a modal bullet's body — Mishra's Command's
// creature and planeswalker bullets differ only in the target
// clause, not the body (#1112).
func DealXDamageToModesTarget(item *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: ctx.X()}.Apply(ctx)
}

// FightTheModesTargets is "target creature you control fights target
// creature you don't control" as a modal bullet's body, the bullet's
// target statement being two clauses: this occurrence's slot-0 pick
// fights its slot-1 pick, and only while both are still legal targets
// (CR 608.2b, 701.14b). Inscription of Abundance's third bullet and
// Dromoka's Command's fourth (ADR 0108 PR 7b).
func FightTheModesTargets(_ *game.StackItem, ctx *Context, occ int) error {
	var mine, theirs game.TargetRef
	var haveMine, haveTheirs bool
	for _, t := range ctx.ModeTargets(occ) {
		if !ctx.IsTargetLegal(t) || t.Kind != game.TargetCard {
			continue
		}
		switch t.Slot {
		case 0:
			mine, haveMine = t, true
		case 1:
			theirs, haveTheirs = t, true
		}
	}
	if !haveMine || !haveTheirs {
		return nil
	}
	return B10Fight(ctx, mine.ID, theirs.ID)
}

// ThisFightsTheModesTarget is "this creature fights target <creature>" as
// a modal bullet's body: the ability's source fights this occurrence's
// still-legal pick (CR 608.2b), and b10Fight deals nothing if either has
// left (CR 701.14b). Ravager Wurm's and Hivespine Wolverine's fight
// bullets differ only in the clause on the option.
func ThisFightsTheModesTarget(item *game.StackItem, ctx *Context, occ int) error {
	target, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return B10Fight(ctx, item.SourceCardID, target.ID)
}

// BoostTheModesTarget is "target creature gets +P/+T until end of
// turn" as a modal bullet's body, for a printed fixed amount —
// Auntie's Sentence's "-2/-2" bullet (ADR 0116 pool B, #2078). The
// pump lands on this occurrence's own target and only while it is
// still legal (CR 608.2b).
func BoostTheModesTarget(power, toughness int, label string) func(item *game.StackItem, ctx *Context, occ int) error {
	return func(_ *game.StackItem, ctx *Context, occ int) error {
		t, ok := ModeTarget(ctx, occ)
		if !ok {
			return nil
		}
		return BoostUntilEOT{Target: t.ID, Power: power, Toughness: toughness, Label: label}.Apply(ctx)
	}
}

// SwitchTheModesTarget is "switch target creature's power and
// toughness until end of turn" as a modal bullet's body (Twisted
// Reflection's second bullet, #3996), on this occurrence's own target
// while it is still legal (CR 608.2b).
func SwitchTheModesTarget(label string) func(item *game.StackItem, ctx *Context, occ int) error {
	return func(_ *game.StackItem, ctx *Context, occ int) error {
		t, ok := ModeTarget(ctx, occ)
		if !ok {
			return nil
		}
		return SwitchPTUntilEOT{Target: t.ID, Label: label}.Apply(ctx)
	}
}

// TheModesTargetDiscards is "target player discards N cards" as a
// modal bullet's body: that player chooses which (CR 701.9b), through
// the ordinary discard prompt — Cerebral Confiscation's and Splitting
// Headache's first bullets (ADR 0116 pool B, #2078).
func TheModesTargetDiscards(n int) func(item *game.StackItem, ctx *Context, occ int) error {
	return func(item *game.StackItem, ctx *Context, occ int) error {
		t, ok := ModeTarget(ctx, occ)
		if !ok || t.Kind != game.TargetPlayer {
			return nil
		}
		ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{
			Player: t.ID,
			Source: item.SourceCardID,
			N:      n,
		})
		return nil
	}
}

// ReturnTheModesGraveyardTargetToHand is "return target <card> from
// your graveyard to your hand" as a modal bullet's body — Kolaghan's
// Command's first bullet and Entomber Exarch's. A card that left the
// graveyard in response is no longer a legal target (CR 608.2b) and
// nothing moves.
func ReturnTheModesGraveyardTargetToHand(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok {
		return nil
	}
	return ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}.Apply(ctx)
}

// ChooseXRepeating is "Choose X. You may choose the same mode more than
// once." (#6125, Doomsday Confluence {X}{X}{B}): the number of modes is the
// spell's announced X (CR 601.2b), with no printed ceiling, and a mode may
// repeat (CR 700.2d). X = 0 chooses none. A spell's Modes only.
func ChooseXRepeating(options ...game.ModeOption) *game.ModeSpec {
	return &game.ModeSpec{Prompt: "Choose X", Options: options, Repeatable: true, CountIsX: true}
}

// checkChooseX is the boot-time rule for "Choose X" (#6125): a spell's
// modes only (an ability's or trigger's X is not the count), repeatable,
// with no printed bounds or other count rule beside it.
func checkChooseX(name string, ms *game.ModeSpec, spell bool) {
	if ms == nil || !ms.CountIsX {
		return
	}
	switch {
	case !spell:
		panic(fmt.Sprintf("effects.Register: %q declares \"Choose X\" on an ability — only a spell's X counts its modes", name))
	case !ms.Repeatable || ms.Min != 0 || ms.Max != 0 || ms.RaisedMax != 0 || ms.UpToCastX || !ms.UpToCount.IsZero() ||
		ms.AtRandom || ms.Escalate != nil || ms.Pawprints != 0 || ms.NotChosen != game.ModeMemoryNone:
		panic(fmt.Sprintf("effects.Register: %q declares \"Choose X\" that is not a plain repeatable X count — build it with ChooseXRepeating", name))
	}
}
