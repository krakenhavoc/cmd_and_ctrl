package effects

import (
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// color_choice.go — the card-side vocabulary for "choose a color"
// (CR 105.4, #742). The engine half is game/color_choice.go.
//
//	ChooseColorAsEnters(purpose, label)    "As this enters, choose a color."
//	ChooseColorOtherThanAsEnters(p, l, c)  "…choose a color other than blue."
//	ProducedChosenColor()                  "{T}: Add one mana of the chosen color."
//	ProducedColorOrChosen(c)               "{T}: Add {U} or one mana of the chosen color."
//	ChosenColorAnthem(p, t)                "Creatures you control of the chosen color get +p/+t."
//	ProducedOneColor(n)                    "Add N mana of any one color."
//	DifferentColors(n)                     "Add N mana of different colors."
//	ChooseColorTail(…)                     "Choose a color. <rest of the effect>"
//	ChooseColorOrColorlessTail(…)          "…colorless or the color of your choice"
//
// Every reader of a stored colour treats "not chosen yet" as the
// weaker outcome — no mana, no anthem — never as "every colour".
//
// EVERY PROMPT DECLARES A PURPOSE (#780). CR 105.4 makes all five
// colours legal, so nothing about the prompt itself says which one the
// card wants — a chooser with no other information names its own main
// colour, which is right for Coldsteel Heart and bounces its own board
// for Wash Out. `game.ColorPurpose` is the card's one-word answer to
// "what happens to the colour I name", it is the first argument of
// every builder here, and `color_purpose_guard_test.go` fails the
// build for a prompt that does not pass one of the declared
// constants.

// ChooseColorAsEnters builds the `Spec.AsEnters` for "As this
// permanent enters, choose a color." `purpose` is what the permanent
// will do with the answer (#780) and `label` is the prompt header,
// normally the card's name. The answer lands on the permanent's
// Card.ChosenColor; see game/color_choice.go for why this is an ETB
// hook rather than a paused CR 614 replacement (S26's creature-type
// choice made the same call).
func ChooseColorAsEnters(purpose game.ColorPurpose, label string) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueColorChoiceForEffect(card.Controller, card.InstanceID, label+" — choose a color", nil, purpose)
		return nil
	}
}

// ChooseColorOtherThanAsEnters is ChooseColorAsEnters for "choose a
// color other than <color>" — the Thriving lands and the Gates. The
// excluded colour is simply not offered.
func ChooseColorOtherThanAsEnters(purpose game.ColorPurpose, label, color string) func(*game.Card, *Context) error {
	options := game.ColorsOtherThan(color)
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueColorChoiceForEffect(card.Controller, card.InstanceID,
			label+" — choose a color other than "+game.ColorName(color), options, purpose)
		return nil
	}
}

// ChooseOneOfColorsAsEnters is ChooseColorAsEnters for "As this enters, choose
// black or red" (Mangara's Equity): only `colors` (one-letter wire colours) are
// offered, and `words` is how the prompt names them ("black or red").
func ChooseOneOfColorsAsEnters(purpose game.ColorPurpose, label, words string, colors ...string) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueColorChoiceForEffect(card.Controller, card.InstanceID, label+" — choose "+words, colors, purpose)
		return nil
	}
}

// ChosenColorOf is the colour stored on the permanent `source`, or ""
// while none has been chosen. Read-only; safe under either lock.
func ChosenColorOf(g *game.Game, source uuid.UUID) string {
	return g.ChosenColorOf(source)
}

// ProducedChosenColor is the ProducedFunc for "{T}: Add one mana of
// the chosen color." Before a colour is chosen it produces nothing —
// the source still taps, and the player simply gets no mana, which is
// the weaker direction.
func ProducedChosenColor() func(*game.Game, uuid.UUID, uuid.UUID) string {
	return func(g *game.Game, _, source uuid.UUID) string {
		if c := g.ChosenColorOf(source); c != "" {
			return "{" + c + "}"
		}
		return ""
	}
}

// ProducedColorOrChosen is the ProducedFunc for "{T}: Add {U} or one
// mana of the chosen color." — the printed colour always, and the
// chosen one as a second option once it exists. A single-option result
// goes straight into the pool; a two-option one queues the ordinary
// mana pick.
func ProducedColorOrChosen(color string) func(*game.Game, uuid.UUID, uuid.UUID) string {
	color = strings.ToUpper(color)
	return func(g *game.Game, _, source uuid.UUID) string {
		chosen := g.ChosenColorOf(source)
		if chosen == "" || chosen == color {
			return "{" + color + "}"
		}
		return "{" + color + "|" + chosen + "}"
	}
}

// ChosenColorAnthem is "Creatures you control of the chosen color get
// +power/+toughness" (Heraldic Banner): layer 7c, applied to creatures
// the source's controller controls that have the colour stored on the
// source. An unchosen colour matches nothing.
func ChosenColorAnthem(power, toughness int) game.StaticAbility {
	return game.StaticAbility{
		Label:     "Creatures you control of the chosen color get " + SignedPT(power, toughness) + ".",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7C_Modify,
		AppliesTo: CreatureYouControlOfChosenColor,
		Anthem:    AnthemOf(power, toughness),
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += power
			c.Toughness += toughness
		},
	}
}

// CreatureYouControlOfChosenColor is the `StaticAbility.AppliesTo`
// body for "creatures you control of the chosen color".
func CreatureYouControlOfChosenColor(target *game.Card, _ *game.Game, source *game.Card) bool {
	if source.ChosenColor == "" || !target.IsCreature() {
		return false
	}
	return target.Controller == source.Controller && target.HasColor(source.ChosenColor)
}

// ProducedOneColor is the ProducedAmount for "Add N mana of any one
// color", where N is computed at activation (Mona Lisa's power, White
// Lotus Tile's largest tribe) — one pick, N tokens of the picked
// colour. N of zero or less produces nothing.
//
// It narrows to nothing: every printed card in this family says "any
// one color", with no commander-identity clause, so the ability that
// uses it leaves NarrowToCommanderIdentity off.
func ProducedOneColor(n func(g *game.Game, controller, source uuid.UUID) int) func(*game.Game, uuid.UUID, uuid.UUID) game.ManaAmount {
	return func(g *game.Game, controller, source uuid.UUID) game.ManaAmount {
		return game.ManaAmount{Options: game.AllColors, N: n(g, controller, source), OneColor: true}
	}
}

// OneColorOfAmount is the produced-mana string for "N mana of any one
// color": "{W3|U3|B3|R3|G3}" for three, "" for none. Also usable with
// AddManaForEffect from a spell or a trigger (Sanctum of Fruitful
// Harvest).
func OneColorOfAmount(n int) string {
	if n <= 0 {
		return ""
	}
	count := strconv.Itoa(n)
	parts := make([]string, 0, len(game.AllColors))
	for _, c := range game.AllColors {
		parts = append(parts, c+count)
	}
	return "{" + strings.Join(parts, "|") + "}"
}

// ChooseColorTail queues a resolution-time "Choose a color." for
// `chooser` and hands the answer to `then`, a registered tail (CardTail,
// built with ctx.Tail or ctx.ItemTail) told the colour as its Word.
// Nothing is stored. The rest of the effect is data (#4253: the closure
// form, ChooseColorThen, is gone), so a table waiting on the answer is a
// restore point; put what the body reads on the tail (Carry, N, Words,
// the asking item). Nothing runs when the chooser has left the game.
//
// `purpose` is #780's declaration: what the continuation is going to do
// to the colour it is handed. It leads the argument list because it is
// a property of the QUESTION, and a reviewer should see it before the
// wording.
func ChooseColorTail(purpose game.ColorPurpose, g *game.Game, chooser, source uuid.UUID, question string, then game.KeyedTail) {
	g.QueueColorChoiceThenForEffect(game.ColorPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: question,
		Purpose:  purpose,
		ThenTail: then,
	})
}

// ChooseColorsTail is ChooseColorTail for "the color or colors of your
// choice" (#6146): the chooser names a non-empty set of colours and `then`
// is told its letters in WUBRG order ("WU") as its Word. Split them with
// game.ColorSetLetters and name them with game.ColorSetName.
func ChooseColorsTail(purpose game.ColorPurpose, g *game.Game, chooser, source uuid.UUID, question string, then game.KeyedTail) {
	g.QueueColorChoiceThenForEffect(game.ColorPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: question,
		Purpose:  purpose,
		Multi:    true,
		ThenTail: then,
	})
}

// ChooseColorOtherThanTail is ChooseColorTail for "choose a color other than
// <color>": the colour already named is not offered. Seal of the Guildpact's
// second colour ("choose two colors" asks twice, and the two differ).
func ChooseColorOtherThanTail(purpose game.ColorPurpose, g *game.Game, chooser, source uuid.UUID, question, color string, then game.KeyedTail) {
	g.QueueColorChoiceThenForEffect(game.ColorPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: question,
		Options:  game.ColorsOtherThan(color),
		Purpose:  purpose,
		ThenTail: then,
	})
}

// ChooseOneOfColorsTail is ChooseColorTail for "choose one of <these>
// colors": only `options` (one-letter colours) are offered. A specialize
// ability's multicolored discard (S7-07, specialize.go).
func ChooseOneOfColorsTail(purpose game.ColorPurpose, g *game.Game, chooser, source uuid.UUID, question string, options []string, then game.KeyedTail) {
	g.QueueColorChoiceThenForEffect(game.ColorPrompt{
		Chooser:  chooser,
		Source:   source,
		Question: question,
		Options:  options,
		Purpose:  purpose,
		ThenTail: then,
	})
}

// ChooseColorOrColorlessTail is ChooseColorTail for "colorless or the
// color of your choice" (Angelic Intervention, #5650): the five colours
// and one more answer, game.ColorlessChoice, which the tail is told as
// its Word like a colour. Not "choose a color" (CR 105.4 says colorless
// is not one), so no other prompt offers it.
func ChooseColorOrColorlessTail(purpose game.ColorPurpose, g *game.Game, chooser, source uuid.UUID, question string, then game.KeyedTail) {
	g.QueueColorChoiceThenForEffect(game.ColorPrompt{
		Chooser:     chooser,
		Source:      source,
		Question:    question,
		Purpose:     purpose,
		OrColorless: true,
		ThenTail:    then,
	})
}

// protectionFromChosenColor is "<the creature> gains protection from the
// chosen color until end of turn" once the colour is known (Mother of
// Runes, Sejiri Shelter, Wishmonger, Center Soul and its siblings): the
// creature is the tail's one carried ID, the label's card name its first
// Word, and the colour its Word. Run against the asking item. An on-disk key.
var protectionFromChosenColor = CardTail("then/protection-from-chosen-color-until-eot", func(ctx *Context, o game.TailOutcome) error {
	token := game.ProtectionFromColor(o.Tail.Word)
	if token == "" || len(o.Tail.Carry) == 0 || len(o.Tail.Words) == 0 {
		return nil
	}
	return GrantKeywordUntilEOT{
		Target:   o.Tail.Carry[0],
		Keywords: []string{token},
		Label:    o.Tail.Words[0] + " — " + token,
	}.Apply(ctx)
})

// chooseProtectionColorFor asks `chooser` for the colour `target` gains
// protection from until end of turn, keyed (protectionFromChosenColor).
func ChooseProtectionColorFor(ctx *Context, chooser, target uuid.UUID, name, question string) {
	then := ctx.ItemTail(protectionFromChosenColor)
	then.Carry = []uuid.UUID{target}
	then.Words = []string{name}
	ChooseColorTail(game.ColorForProtection, ctx.Game, chooser, ctx.Source(), question, then)
}

// preventDamageFromChosenColor is "prevent all damage that sources of the
// chosen color would deal [to <target>] this turn" once the colour is known
// (Prismatic Strands, Avacyn, Guardian Angel): the protected object is the
// tail's one carried ID, or anything when it carries none. Run against the
// asking item. An on-disk key.
var PreventDamageFromChosenColor = CardTail("then/prevent-damage-from-chosen-color", func(ctx *Context, o game.TailOutcome) error {
	color := o.Tail.Word
	if color == "" {
		return nil
	}
	protect := ShieldAnything
	if len(o.Tail.Carry) > 0 {
		if o.Tail.Carry[0] == uuid.Nil {
			return nil
		}
		protect = ShieldObject(o.Tail.Carry[0])
	}
	return PreventDamageFromSource{Protect: protect, Queries: []game.PermanentQuery{QueryColors(color)}, ChosenQueries: true}.Apply(ctx)
})

// AnyCombinationOfColors is the produced-mana string for "N mana in
// any combination of colors" (Selvala, Heart of the Wilds; Chromatic
// Orrery): N INDEPENDENT any-colour slots, so the controller answers
// N picks and may answer them differently. Zero or fewer produces
// nothing.
//
// The counterpart to OneColorOfAmount, and the difference between
// them is the whole reason the produced-mana grammar carries a
// per-colour amount. "Add three mana in any combination of colors"
// is "{W|U|B|R|G}{W|U|B|R|G}{W|U|B|R|G}" and can pay {W}{U}{B};
// "add three mana of any one color" is "{W3|U3|B3|R3|G3}", one pick
// minting three of the same. Reaching for the wrong one ships a card
// that looks right and fixes or splits the colours wrongly.
func AnyCombinationOfColors(n int) string {
	if n <= 0 {
		return ""
	}
	slot := "{" + strings.Join(game.AllColors, "|") + "}"
	return strings.Repeat(slot, min(n, game.MaxProducedMana+1))
}

// ProducedAnyCombinationOfColors is the ProducedAmount for "Add X mana
// in any combination of colors", where X is computed at activation
// (Selvala's greatest power among creatures you control).
//
// No commander-identity narrowing, for OneColorOfAmount's reason:
// every printed card in this family says "any combination of colors"
// with no identity clause, so the ability leaves
// NarrowToCommanderIdentity off.
func ProducedAnyCombinationOfColors(n func(g *game.Game, controller, source uuid.UUID) int) func(*game.Game, uuid.UUID, uuid.UUID) game.ManaAmount {
	return func(g *game.Game, controller, source uuid.UUID) game.ManaAmount {
		return game.ManaAmount{Options: game.AllColors, N: n(g, controller, source)}
	}
}

// DifferentColors is the produced-mana string for "Add N mana of
// different colors" (#2558, Firemind Vessel, Guild Globe):
// "{W|U|B|R|G:2}" for two. ONE slot, so the controller names N
// DIFFERENT colours and gets one mana of each — not N independent
// any-colour slots (AnyCombinationOfColors), which would allow {U}{U}
// and be stronger than printed (#259). Fewer than two, or more than
// five, produces nothing.
//
// "Different colors" is a constraint on the colours, not on the
// commander: every printed card in the family says it flatly, so the
// ability leaves NarrowToCommanderIdentity off.
func DifferentColors(n int) string {
	if n < 2 || n > len(game.AllColors) {
		return ""
	}
	return "{" + strings.Join(game.AllColors, "|") + ":" + strconv.Itoa(n) + "}"
}

// ProtectionFromChosenColorSparingThisAura is the Aura static
// "Enchanted creature has protection from the chosen color. This effect
// doesn't remove this Aura." (Flickering Ward, Ward of Lights; CR
// 702.16n, #4843).
//
// The instance is minted with the Aura's own id
// (game.ProtectionSparingAura), so the CR 704.5m check passes over it
// for this Aura alone: a white Ward that chose white stays attached,
// and still falls off when the creature gets protection from white
// from anything else, a second Ward included. Before a colour is chosen
// the creature has no protection, the weaker direction.
func ProtectionFromChosenColorSparingThisAura() game.StaticAbility {
	return game.StaticAbility{
		Layer:     game.Layer6Ability,
		Label:     "Enchanted creature has protection from the chosen color. This effect doesn't remove this Aura.",
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			tok := game.ProtectionSparingAura(game.ProtectionFromColor(source.ChosenColor), source.InstanceID)
			c.Abilities = game.AppendKeywordAbility(c.Abilities, tok)
		},
	}
}
