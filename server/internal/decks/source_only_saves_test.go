package decks

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// source_only_saves_test.go — #8243: which activated rows save their own
// source and nothing else is read off what each row's body DOES, not off
// its label. The body is resolved on a table where the seat also controls
// a permanent of nearly every kind (a legendary, all-colours token with
// counters that the source is attached to) and an Equipment attached to
// the source, and the permanents are compared before and after.

// saveReading is what resolving one row's body did.
type saveReading struct {
	savesSource   bool
	touchesOthers bool
	why           string // for a failure message
}

// savingTokens are the keywords that keep a permanent on the battlefield
// or bring it back.
var savingTokens = []string{"indestructible", "hexproof", "shroud", "protection", "undying", "persist"}

// asJSON is a value's exported state as text, to compare. No board of this
// test has a mana ability on a card itself, whose funcs JSON can't hold.
func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %T: %v", v, err)
	}
	return string(b)
}

func hasSavingToken(abilities, before []string) bool {
	for _, a := range abilities {
		if slices.Contains(before, a) {
			continue
		}
		for _, tok := range savingTokens {
			if strings.HasPrefix(a, tok) {
				return true
			}
		}
	}
	return false
}

// readSave resolves the body of `ab`, a row of `spec`, for a permanent the
// seat controls. `own` is false for a row the spec grants to another
// object, whose source is then a plain creature.
func readSave(t *testing.T, spec effects.Spec, ab effects.ActivatedAbility, own, attached bool) saveReading {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	oracle := ""
	if own {
		oracle = spec.OracleID
	}
	const everything = "Legendary Snow Artifact Enchantment Creature Land — Elf Goblin Human Merfolk Sliver Spirit Treefolk Vampire Werewolf Zombie Scion Spawn Forest Island Mountain Plains Swamp"
	host := effectstest.PushCatalogPermanent(g, me.ID, "Bystander", everything, "", false)
	source := effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Legendary Artifact Creature — Human", oracle, false)
	worn := effectstest.PushCatalogPermanent(g, me.ID, "Bystander's Blade", "Artifact — Equipment", "", false)
	others := []uuid.UUID{host, worn}

	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		switch c.InstanceID {
		case host:
			c.ManaCost = "{W}{U}{B}{R}{G}"
			c.Counters = map[string]int{"+1/+1": 3}
		case source:
			c.ManaCost = "{W}{U}{B}{R}{G}"
			c.Power, c.Toughness = 9, 9
			c.Counters = map[string]int{"+1/+1": 3}
			if attached {
				c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
			}
		case worn:
			c.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: source}
		}
	}

	// look is one permanent as it is now.
	look := func(id uuid.UUID) (string, game.Characteristic, game.Card, bool) {
		var out string
		var ch game.Characteristic
		var card game.Card
		on := false
		g.WithWriteLock(func() {
			g.BumpLayerVersionForTest()
			g.RecomputeLayersIfStaleLocked()
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == id {
					card, on = g.Battlefield.Cards[i], true
				}
			}
			if !on {
				return
			}
			card.Counters = maps.Clone(card.Counters)
			ch = card.Effective()
			out = fmt.Sprintf("%s %v %v %v %d/%d", asJSON(t, card), ch.Abilities, ch.Colors, ch.Types, ch.Power, ch.Toughness)
		})
		return out, ch, card, on
	}
	beforeOthers := map[uuid.UUID]string{}
	for _, id := range others {
		beforeOthers[id], _, _, _ = look(id)
	}
	_, srcBefore, srcCard, _ := look(source)
	permanents := len(g.Battlefield.Cards)

	item := &game.StackItem{ID: uuid.New(), Kind: game.StackItemActivated, Controller: me.ID, SourceCardID: source, Label: ab.Label}
	var err error
	g.WithWriteLock(func() { err = ab.Effect(g, item) })
	if err != nil {
		return saveReading{touchesOthers: true, why: "the body returned " + err.Error()}
	}
	for n := 0; len(g.PendingChoices) > 0; n++ {
		c := g.PendingChoices[0]
		if c == nil || c.Chooser != me.ID || n > 4 {
			return saveReading{touchesOthers: true, why: "it asks something else"}
		}
		switch c.Kind {
		case game.PendingChoiceColor:
			err = g.ResolveColorChoice(c.ID, me.ID, c.ColorOptions[0])
		case game.PendingChoiceOptionPick:
			err = g.ResolveOptionPick(c.ID, me.ID, 0)
		case game.PendingChoiceWord:
			err = g.ResolveWordChoice(c.ID, me.ID, "Rebecca Guay")
		default:
			return saveReading{touchesOthers: true, why: "it asks a " + string(c.Kind)}
		}
		if err != nil {
			return saveReading{touchesOthers: true, why: string(c.Kind) + ": " + err.Error()}
		}
	}

	var r saveReading
	_, srcAfter, srcCardAfter, on := look(source)
	for _, id := range others {
		if after, _, _, _ := look(id); after != beforeOthers[id] {
			// An Aura or Equipment that leaves stops changing what it was
			// attached to. The window reads that host itself
			// (legal's savesItsSource), so it isn't a save of another
			// permanent here; the reading without the attachment is what
			// tells an anthem (Crovax, Ascendant Hero) apart.
			if attached && id == host && !on {
				continue
			}
			r.touchesOthers, r.why = true, "it changed another permanent"
		}
	}
	r.savesSource = !on ||
		srcCardAfter.RegenerationShields > srcCard.RegenerationShields ||
		srcCardAfter.Counters["indestructible"] > srcCard.Counters["indestructible"] ||
		hasSavingToken(srcAfter.Abilities, srcBefore.Abilities) ||
		!slices.Equal(srcAfter.Colors, srcBefore.Colors)
	want := permanents
	if !on {
		want--
		// A flicker brings the source back as a new object.
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.Name == spec.Name && c.InstanceID != source {
				want++
			}
		}
	}
	if len(g.Battlefield.Cards) != want {
		r.touchesOthers, r.why = true, "it made or removed another permanent"
	}
	return r
}

// unmarkedSourceSaves are the rows whose body reads as a save of the
// source alone on this test's table and that stay unmarked on purpose, by
// card name and label, with the reason.
var unmarkedSourceSaves = map[string]string{
	"Icebreaker Kraken: Return three snow lands you control to their owner's hand: Return this creature to its owner's hand.":                             "a payment of several permanents is offered once, so the window can't see one that gives up the targeted land",
	"Consecrated by Blood: Sacrifice two other creatures: Regenerate this creature.":                                                                      "as Icebreaker Kraken, and it declares no sac_outlet",
	"Vortex Elemental: {U}: Put this creature and each creature blocking or blocked by it on top of their owners' libraries, then those players shuffle.": "also moves the creatures it fights, which this table doesn't have",
	"Deadeye Navigator: {1}{U}: Exile this creature, then return it to the battlefield under your control.":                                               "the paired creature has it too, and its enters ability can save something else",
}

// TestSourceOnlySavesDeclareSurvivesSourceOnly pins which rows declare
// SurvivesSourceOnly (#8243): each such row's save is of its own source
// alone, so smart auto-pass doesn't stop for it under removal aimed at
// another permanent of yours. The rule is read off what the row's body
// does (readSave), so a new card can't get it wrong silently. A row that
// covers a class, its host, a chosen permanent or what is attached to it
// must not declare the flag, and every untargeted survive or protect row
// that covers only its source must, or be in unmarkedSourceSaves.
func TestSourceOnlySavesDeclareSurvivesSourceOnly(t *testing.T) {
	declared := 0
	excused := map[string]bool{}
	check := func(spec effects.Spec, ab effects.ActivatedAbility, own bool) {
		p := ab.Purpose
		if p.SurvivesSourceOnly {
			declared++
		} else if !p.Answers.HasAny(game.AnswerSurvive | game.AnswerProtect) {
			return
		}
		gone := ab.Cost.SacrificeSelf || ab.Cost.ExileSelf || ab.Cost.ReturnSelf || ab.Cost.BottomSelf || ab.Cost.GraveyardSelf
		onBattlefield := len(ab.Zones) == 0 || slices.Contains(ab.Zones, game.ZoneBattlefield)
		if ab.Effect == nil || ab.Targets != nil || ab.Modes != nil || gone || !onBattlefield {
			if p.SurvivesSourceOnly {
				t.Errorf("%s: %q declares SurvivesSourceOnly, but it targets, is modal, gives up its source or has no body", spec.Name, ab.Label)
			}
			return
		}
		r := readSave(t, spec, ab, own, false)
		if !r.touchesOthers {
			// Again with the source attached to the bystander.
			attached := readSave(t, spec, ab, own, true)
			r.touchesOthers, r.why = attached.touchesOthers, attached.why
		}
		sourceOnly := r.savesSource && !r.touchesOthers
		key := spec.Name + ": " + ab.Label
		if _, ok := unmarkedSourceSaves[key]; ok {
			excused[key] = true
			if p.SurvivesSourceOnly || !sourceOnly {
				t.Errorf("%s: no longer needs its line in unmarkedSourceSaves", key)
			}
			return
		}
		switch {
		case p.SurvivesSourceOnly && !r.savesSource:
			t.Errorf("%s declares SurvivesSourceOnly, but its body doesn't save its source", key)
		case p.SurvivesSourceOnly && r.touchesOthers:
			t.Errorf("%s declares SurvivesSourceOnly, but its body does more: %s", key, r.why)
		case !p.SurvivesSourceOnly && sourceOnly:
			t.Errorf("%s saves only its source: declare SurvivesSourceOnly, or say why not in unmarkedSourceSaves", key)
		}
	}
	for _, spec := range effects.All() {
		for _, ab := range spec.Activated {
			check(spec, ab, true)
		}
		for _, grant := range spec.Grants {
			for _, ab := range grant.Activated {
				check(spec, ab, false)
			}
		}
	}
	for key := range unmarkedSourceSaves {
		if !excused[key] {
			t.Errorf("unmarkedSourceSaves names a row the catalog doesn't have: %s", key)
		}
	}
	// The census only climbs as rows learn the flag (#8243).
	if declared < 344 {
		t.Errorf("only %d rows declare SurvivesSourceOnly, want at least 344", declared)
	}
	t.Logf("%d rows declare SurvivesSourceOnly", declared)
}
