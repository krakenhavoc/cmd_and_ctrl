package cardsth

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Whiteboarder — Legendary Creature — Human Wizard (S82 GAP12,
// #6479):
//
//	"White-bordered creatures you control get +1/+1.
//	 Whenever you cast a creature spell, note its power, toughness, or one
//	 of its abilities. (Perhaps write on something you can reuse
//	 infinitely.)
//	 {6}, {T}: Create a white-bordered blue Elemental creature token. It
//	 has noted power and toughness and up to two noted abilities. Erase
//	 whatever text you use this way."
//
// White-bordered is the printing's border (PrintedFacts.BorderColor); the
// token is created with a white border.
//
// The notes are The Whiteboarder's own (Card.Notes, per object, CR 607:
// its abilities are linked), one line each, "whiteboard <n> <kind>
// <what>": n keeps two equal notes apart (a power of 3 noted twice is
// two notes, and erasing one leaves the other). The cast trigger offers
// the spell's power and toughness as they are on the stack (CR 208.2a:
// a characteristic-defining ability counts there) and each of its
// printed abilities (game.PrintedAbilitiesOfCard, ADR 0155 C1-C5): a
// keyword is noted as its token, any other ability as the printed-ability
// part that lends it. A creature spell the catalog does not file offers
// its paragraphs as their text alone, which is all the card itself does.
//
// The activated ability asks for one noted power, one noted toughness and
// up to two noted abilities, in turn, each from what is noted and not yet
// used; with no power or toughness noted the token has none, which is 0
// (CR 208.5). The token has the noted abilities as
// part of its own text (Card.GrantedAbilities and its keywords, CR
// 111.3), and the notes used are erased.

const whiteboarderOracleID = "ad0f1851-695e-44b0-ad91-9ed6489713f6"

// whiteboarderNotePrefix starts every note The Whiteboarder writes.
const whiteboarderNotePrefix = "whiteboard "

// whiteboarderNote is one parsed note.
type whiteboarderNote struct {
	raw  string
	n    int
	kind string // "power", "toughness", "keyword", "ability"
	what string // the value, the keyword token, or "<part> | <text>"
}

// label is what a player reads for the note.
func (w whiteboarderNote) label() string {
	switch w.kind {
	case "power":
		return "Power " + w.what
	case "toughness":
		return "Toughness " + w.what
	case "keyword":
		return "“" + w.what + "”"
	}
	_, text, _ := strings.Cut(w.what, " | ")
	return "“" + text + "”"
}

// parseWhiteboarderNotes reads The Whiteboarder's notes, in the order
// noted; anything else noted for it is skipped.
func parseWhiteboarderNotes(notes []string) []whiteboarderNote {
	var out []whiteboarderNote
	for _, raw := range notes {
		rest, ok := strings.CutPrefix(raw, whiteboarderNotePrefix)
		if !ok {
			continue
		}
		f := strings.SplitN(rest, " ", 3)
		if len(f) != 3 {
			continue
		}
		n, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		out = append(out, whiteboarderNote{raw: raw, n: n, kind: f[1], what: f[2]})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].n < out[j].n })
	return out
}

// whiteboarderNextNumber is one more than the greatest note number.
func whiteboarderNextNumber(notes []string) int {
	next := 1
	for _, w := range parseWhiteboarderNotes(notes) {
		if w.n >= next {
			next = w.n + 1
		}
	}
	return next
}

var (
	whiteboarderNoted   game.OptionPickThen
	whiteboarderPicked  game.OptionPickThen
	whiteboarderStages  = []string{"power", "toughness", "ability", "ability"}
	whiteboarderAskings = []string{
		"The Whiteboarder — choose a noted power for the token",
		"The Whiteboarder — choose a noted toughness for the token",
		"The Whiteboarder — choose a noted ability for the token",
		"The Whiteboarder — choose a second noted ability for the token",
	}
)

func init() {
	// On-disk keys: never renamed, never reused.
	whiteboarderNoted = effects.OptionPickThen("option-pick/the-whiteboarder-note", whiteboarderWriteNote)
	whiteboarderPicked = effects.OptionPickThen("option-pick/the-whiteboarder-use", whiteboarderUseAnswered)
	effects.Register(effects.Spec{
		OracleID:     whiteboarderOracleID,
		Name:         "The Whiteboarder",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:    "White-bordered creatures you control get +1/+1.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				f := target.Facts()
				return target.IsCreature() && target.Controller == source.Controller && f != nil && f.BorderColor == "white"
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Power++
				c.Toughness++
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Creature(), "The Whiteboarder — note its power, toughness, or one of its abilities", whiteboarderAskNote),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{6}, {T}: Create a white-bordered blue Elemental creature token. It has noted power and toughness and up to two noted abilities. Erase whatever text you use this way.",
			Cost:    game.AbilityCost{Mana: "{6}", Tap: true},
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return whiteboarderAsk(effects.NewContext(g, item), 0, nil)
			},
		}},
	})
}

// whiteboarderAskNote is the cast trigger's resolution: the choice of
// what to note about the spell.
func whiteboarderAskNote(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	spell, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
	if !ok {
		return nil
	}
	power := strconv.Itoa(g.PowerAnywhereForEffect(spell))
	toughness := strconv.Itoa(g.ToughnessAnywhereForEffect(spell))
	opts := []game.ChoiceOption{{Label: "Note its power (" + power + ")"}, {Label: "Note its toughness (" + toughness + ")"}}
	words := []string{"power " + power, "toughness " + toughness}
	for _, w := range whiteboarderAbilityNotes(spell) {
		opts = append(opts, game.ChoiceOption{Label: "Note " + w.label()})
		words = append(words, w.kind+" "+w.what)
	}
	return effects.PickOption{
		Question: "The Whiteboarder — note " + spell.Name + "'s power, toughness, or one of its abilities",
		Options:  opts,
		ThenKey:  whiteboarderNoted,
		Words:    words,
	}.Apply(effects.NewContext(g, item))
}

// whiteboarderAbilityNotes are the notes a creature spell's printed
// abilities would make (kind and what; no number yet).
func whiteboarderAbilityNotes(spell game.Card) []whiteboarderNote {
	abilities, parts, ok := game.PrintedAbilitiesOfCard(spell)
	if !ok {
		// A card the catalog does not file: its paragraphs, as text
		// alone, and its keywords as tokens.
		abilities, _ = game.PrintedAbilitiesOf(&game.CardDef{}, "")
		parts = nil
		text := game.RulesTextOf(&spell)
		for _, kw := range game.PrintedAbilityKeywordTokens(text) {
			abilities = append(abilities, game.PrintedAbility{Text: kw, Keyword: kw})
		}
		for _, p := range game.PrintedAbilityParagraphs(text) {
			abilities = append(abilities, game.PrintedAbility{Text: p, Rows: game.PrintedAbilityRows{NoRows: true}})
		}
		for _, a := range abilities {
			part := ""
			if a.Keyword == "" {
				part = game.PrintedAbilityPart(spell.OracleID, a.Rows)
			}
			parts = append(parts, part)
		}
	}
	var out []whiteboarderNote
	for i, a := range abilities {
		if a.Keyword != "" {
			out = append(out, whiteboarderNote{kind: "keyword", what: a.Keyword})
			continue
		}
		if parts[i] == "" {
			continue
		}
		out = append(out, whiteboarderNote{kind: "ability", what: parts[i] + " | " + oneLine(a.Text)})
	}
	return out
}

// oneLine is printed text on one line (a modal ability's bullets).
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// whiteboarderWriteNote notes the chosen thing for The Whiteboarder.
func whiteboarderWriteNote(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || r.Index < 0 || r.Index >= len(r.Words) {
		return nil
	}
	g, id := ctx.Game, ctx.Source()
	note := fmt.Sprintf("%s%d %s", whiteboarderNotePrefix, whiteboarderNextNumber(g.NotesForEffect(id)), r.Words[r.Index])
	g.AddNoteForEffect(id, note)
	return nil
}

// whiteboarderCandidates are the notes stage `stage` may use: of its
// kind (a keyword or an ability for the two ability stages), not yet
// chosen.
func whiteboarderCandidates(notes []string, stage int, chosen []string) []whiteboarderNote {
	used := map[string]bool{}
	for _, c := range chosen {
		used[c] = true
	}
	var out []whiteboarderNote
	for _, w := range parseWhiteboarderNotes(notes) {
		if used[w.raw] {
			continue
		}
		kind := whiteboarderStages[stage]
		if w.kind == kind || (kind == "ability" && w.kind == "keyword") {
			out = append(out, w)
		}
	}
	return out
}

// whiteboarderAsk asks stage `stage` of the activated ability (a power,
// a toughness, a first and a second ability), with `chosen` the notes
// chosen so far, and creates the token after the last.
func whiteboarderAsk(ctx *effects.Context, stage int, chosen []string) error {
	for ; stage < len(whiteboarderStages); stage++ {
		cands := whiteboarderCandidates(ctx.Game.NotesForEffect(ctx.Source()), stage, chosen)
		if len(cands) == 0 {
			if whiteboarderStages[stage] == "ability" {
				break
			}
			continue
		}
		var opts []game.ChoiceOption
		if whiteboarderStages[stage] == "ability" {
			// "Up to two": choosing none is always an answer.
			opts = append(opts, game.ChoiceOption{Label: "No more abilities"})
		} else if len(cands) == 1 {
			chosen = append(chosen, cands[0].raw)
			continue
		}
		for _, w := range cands {
			opts = append(opts, game.ChoiceOption{Label: w.label()})
		}
		return effects.PickOption{
			Question: whiteboarderAskings[stage],
			Options:  opts,
			ThenKey:  whiteboarderPicked,
			Words:    chosen,
			Nums:     []int{stage},
		}.Apply(ctx)
	}
	return whiteboarderCreate(ctx, chosen)
}

// whiteboarderUseAnswered takes one stage's answer and asks the next.
func whiteboarderUseAnswered(ctx *effects.Context, r game.OptionPicked) error {
	if len(r.Nums) != 1 || r.Nums[0] < 0 || r.Nums[0] >= len(whiteboarderStages) {
		return nil
	}
	stage, chosen := r.Nums[0], append([]string(nil), r.Words...)
	cands := whiteboarderCandidates(ctx.Game.NotesForEffect(ctx.Source()), stage, chosen)
	idx := r.Index
	if whiteboarderStages[stage] == "ability" {
		if idx <= 0 {
			return whiteboarderCreate(ctx, chosen)
		}
		idx--
	}
	if idx >= 0 && idx < len(cands) {
		chosen = append(chosen, cands[idx].raw)
	}
	return whiteboarderAsk(ctx, stage+1, chosen)
}

// whiteboarderCreate creates the token with the chosen notes and erases
// them.
func whiteboarderCreate(ctx *effects.Context, chosen []string) error {
	tmpl := game.Card{
		Name:     "Elemental",
		TypeLine: "Token Creature — Elemental",
		Colors:   []string{"U"},
		Printed:  &game.PrintedFacts{BorderColor: "white"},
	}
	for _, w := range parseWhiteboarderNotes(chosen) {
		switch w.kind {
		case "power":
			tmpl.Power, _ = strconv.Atoi(w.what)
		case "toughness":
			tmpl.Toughness, _ = strconv.Atoi(w.what)
		case "keyword":
			tmpl.Keywords = append(tmpl.Keywords, w.what)
		case "ability":
			part, _, _ := strings.Cut(w.what, " | ")
			tmpl.GrantedAbilities = append(tmpl.GrantedAbilities, part)
		}
	}
	if err := ctx.Game.CreateTokenForEffect(ctx.Controller(), ctx.TextToken(tmpl), 1); err != nil {
		return err
	}
	for _, raw := range chosen {
		ctx.Game.EraseNoteForEffect(ctx.Source(), raw)
	}
	return nil
}
