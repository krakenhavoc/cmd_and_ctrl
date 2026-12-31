package teststo

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_10126_test.go — #10126 and #10131 (the
// trig161 and trig162 audits): Patron of the Vein's entry, Timothar, Baron
// of Bats' "pay {1} and exile it", Scrap Trawler's return and Imperial
// Hellkite's face-up tutor were closures with no footprint, so each batch
// beside one asked "The game can't yet compare X's trigger". Each is now a
// Do step that declares its footprint. A batch beside a trigger that
// touches none of what they touch goes on without a prompt, and gives the
// game either order gives; one that touches it still asks.

func TestThe10126RowsDeclareAFootprint(t *testing.T) {
	for _, c := range []struct {
		name string
		want []game.FootprintKind
	}{
		{"Patron of the Vein", []game.FootprintKind{game.FootprintDestroyTargets}},
		{"Timothar, Baron of Bats", []game.FootprintKind{game.FootprintMayPayMana, game.FootprintExileDeadCard, game.FootprintCreateToken}},
		{"Scrap Trawler", []game.FootprintKind{game.FootprintReturnToHandTargets}},
		{"Imperial Hellkite", []game.FootprintKind{game.FootprintMaySearchToHand}},
	} {
		if t10126Row(t, c.name, c.want...).Key == "" {
			for _, r := range game.CatalogTriggers(effectstest.OracleByName(c.name)) {
				t.Logf("%s row %q: %+v", c.name, r.Key, r.Footprint)
			}
		}
	}
}

// t10126Row is the catalog row of name whose footprint is exactly want.
func t10126Row(t *testing.T, name string, want ...game.FootprintKind) game.TriggeredAbility {
	t.Helper()
	for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
		got := make([]game.FootprintKind, len(r.Footprint))
		for i, s := range r.Footprint {
			got[i] = s.Kind
		}
		if slices.Equal(got, want) {
			return r
		}
	}
	t.Errorf("%s: no row declares %v", name, want)
	return game.TriggeredAbility{}
}

// t10126Board is one position: setup puts the permanents down, act makes
// the event that triggers the batch.
type t10126Board struct {
	setup func(t *testing.T, g *game.Game, me, opp *game.Player)
	act   func(t *testing.T, g *game.Game, me, opp *game.Player)
}

// t10126Play plays b. mode "" is the default "ask only when the order
// matters"; "offered" and "reversed" always ask and answer that way. It
// reports whether a trigger-order prompt opened, and the final game.
func t10126Play(t *testing.T, b t10126Board, mode string) (bool, string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	b.setup(t, g, me, opp)
	if mode != "" {
		for _, p := range []*game.Player{me, opp} {
			if err := g.SetTriggerOrderPreference(p.ID, game.TriggerOrderAlways); err != nil {
				t.Fatal(err)
			}
		}
	}
	b.act(t, g, me, opp)
	asked := t10126Settle(t, g, mode == "reversed")
	return asked, k8089Final(g)
}

// t10126Settle passes priority until the stack is empty. It answers each
// order prompt in the offered order or its reverse, aims each target at the
// first card offered, pays each "may pay", says yes to each "you may" and
// takes the first card a search finds.
func t10126Settle(t *testing.T, g *game.Game, reversed bool) (asked bool) {
	t.Helper()
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			var err error
			switch ch.Kind {
			case game.PendingChoiceTriggerOrder:
				if !asked {
					t.Logf("asked: %q", ch.TriggerOrderWhy)
					t10126LastWhy = ch.TriggerOrderWhy
				}
				asked = true
				order := slices.Clone(ch.TriggerOrderIDs)
				if reversed {
					slices.Reverse(order)
				}
				err = g.ResolveTriggerOrder(ch.ID, ch.Chooser, order)
			case game.PendingChoicePickTarget:
				ref := game.TargetRef{Kind: game.TargetCard}
				if len(ch.PickTargetCards) > 0 {
					ref.ID = ch.PickTargetCards[0]
				} else if len(ch.PickTargetPlayers) > 0 {
					ref = game.TargetRef{Kind: game.TargetPlayer, ID: ch.PickTargetPlayers[0]}
				}
				err = g.ResolvePickTarget(ch.ID, ch.Chooser, ref)
			case game.PendingChoicePayUnless:
				err = g.ResolvePayUnless(ch.ID, ch.Chooser, true)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(ch.ID, ch.Chooser, true)
			case game.PendingChoiceScry:
				// Every card stays on top (Spined Megalodon, #10346).
				err = g.ResolveScry(ch.ID, ch.Chooser, ch.ScryCards, nil)
			case game.PendingChoiceChooseCards:
				// A pick among cards (Six's land, #10346): the first.
				err = g.ResolveChooseCards(ch.ID, ch.Chooser, ch.ChooseCards[:1])
			case game.PendingChoiceSearchLibrary:
				// A search that isn't a "you may" is begun already
				// (Solemn Simulacrum's, whose "you may" was asked as it
				// went on the stack): Begin refuses it.
				if err = g.BeginSearchLibrary(ch.ID, ch.Chooser); err == nil || errors.Is(err, game.ErrInvalidParam) {
					picks := g.PendingChoices[0].SearchCards
					if len(picks) > 1 {
						picks = picks[:1]
					}
					err = g.ResolveSearchLibrary(ch.ID, ch.Chooser, picks)
				}
			default:
				t.Fatalf("a %q prompt opened", ch.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", ch.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return asked
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return false
}

// t10126Why plays b in the default mode and returns the first order
// prompt's reason ("" when none opened) and the final game.
func t10126Why(t *testing.T, b t10126Board) (string, string) {
	t.Helper()
	t10126LastWhy = ""
	_, final := t10126Play(t, b, "")
	return t10126LastWhy, final
}

// t10126LastWhy is the reason the last default-mode play first asked.
var t10126LastWhy string

// t10126Asks holds a position to asking, and to a reason.
func t10126Asks(t *testing.T, b t10126Board) {
	t.Helper()
	if asked, _ := t10126Play(t, b, ""); !asked {
		t.Error("no trigger-order prompt opened")
	}
}

func t10126Push(g *game.Game, p *game.Player, name, typeLine, manaCost string, power, toughness int) uuid.UUID {
	return effectstest.ApcB1Push(g, p.ID, name, typeLine, effectstest.OracleByName(name), manaCost, power, toughness)
}

func t10126Plains(g *game.Game, p *game.Player) {
	effectstest.PushCatalogPermanent(g, p.ID, "Plains", "Basic Land — Plains", "", false)
}

// t10126Cast casts a real card from my hand for free.
func t10126Cast(t *testing.T, g *game.Game, me *game.Player, card game.Card) {
	t.Helper()
	card.InstanceID, card.Owner, card.Controller = uuid.New(), me.ID, me.ID
	card.OracleID = effectstest.OracleByName(card.Name)
	me.Hand.PushTop(card)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", card.Name, err)
	}
}

func t10126Wrath(t *testing.T, g *game.Game, _, _ *game.Player) {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)
}

// --- Patron of the Vein ---------------------------------------------

var t10126Patron = game.Card{Name: "Patron of the Vein", TypeLine: "Creature — Vampire Shaman", Power: 4, Toughness: 4, Colors: []string{"B"}}

// FFA 161071 T6: the Patron enters under Marauding Raptor. The entry row
// now declares its destroy, so the batch is compared instead of asking "The
// game can't yet compare". It still asks, and rightly: the destroy kills a
// creature an opponent controls, and the Patron's own dies row ("exile it
// and put a +1/+1 counter on each Vampire you control") goes on the stack
// between the two items when the destroy resolves first, so its counter
// lands before or after the Raptor's damage. On a board where the Raptor's
// damage could kill a Vampire, that decides whether it lives.
func TestPatronOfTheVeinBesideMaraudingRaptorAsksOnlyForItsDiesRow(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, opp *game.Player) {
			t10126Push(g, me, "Marauding Raptor", "Creature — Dinosaur", "{1}{R}", 2, 3)
			effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 2)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t10126Cast(t, g, me, t10126Patron) },
	}
	why, final := t10126Why(t, b)
	if why == "" || strings.Contains(why, "can't yet compare") || !strings.Contains(why, "leaving the battlefield") {
		t.Errorf("asked %q, want the Patron's dies row as the reason", why)
	}
	if !strings.Contains(final, "exiled Theirs") {
		t.Errorf("the opponent's creature was not destroyed (and exiled by the Patron's other row):\n%s", final)
	}
}

// --- Timothar, Baron of Bats -----------------------------------------

func t10126Timothar(g *game.Game, me *game.Player) uuid.UUID {
	t10126Push(g, me, "Timothar, Baron of Bats", "Legendary Creature — Vampire Noble", "{4}{B}{B}", 4, 4)
	t10126Plains(g, me)
	return effectstest.ApcB1Push(g, me.ID, "Vampire Grunt", "Creature — Vampire", "", "{1}{B}", 2, 2)
}

// FFA 161472 T8: a Vampire of mine dies under Timothar and Cruel Celebrant.
// The Bat and the exile touch the dead card and my mana, the drain only
// life totals.
func TestTimotharBesideCruelCelebrantDoesNotAsk(t *testing.T) {
	var grunt uuid.UUID
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			grunt = t10126Timothar(g, me)
			t10126Push(g, me, "Cruel Celebrant", "Creature — Vampire", "{W}{B}", 1, 2)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { effectstest.KillCreature(t, g, me.ID, grunt) },
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
	_, final := t10126Play(t, b, "")
	if !slices.Contains(strings.Split(final, "\n"), "exiled Vampire Grunt") {
		t.Errorf("the Vampire was not exiled:\n%s", final)
	}
}

// FFA 161472 T14's shape: Mimic Vat wants the same card. Whichever exiles
// it first keeps it, so the order shows.
func TestTimotharBesideMimicVatStillAsks(t *testing.T) {
	var grunt uuid.UUID
	t10126Asks(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			grunt = t10126Timothar(g, me)
			effectstest.PushCatalogPermanent(g, me.ID, "Mimic Vat", "Artifact", t8298MimicVatOracle, false)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { effectstest.KillCreature(t, g, me.ID, grunt) },
	})
}

// #10131's control: a Treasure made first is mana Timothar's {1} can be
// paid with.
func TestTimotharBesideATreasureMakerStillAsks(t *testing.T) {
	var grunt uuid.UUID
	t10126Asks(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			grunt = t10126Timothar(g, me)
			t10126Push(g, me, "Pitiless Plunderer", "Creature — Human Pirate", "{3}{B}", 1, 4)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { effectstest.KillCreature(t, g, me.ID, grunt) },
	})
}

// --- Scrap Trawler ----------------------------------------------------

func t10126Trawler(g *game.Game, me *game.Player) {
	t10126Push(g, me, "Scrap Trawler", "Artifact Creature — Construct", "{3}", 2, 2)
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old Trinket", TypeLine: "Artifact", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
}

// 2HG 161400 T6: Scrap Trawler and Common Crook die together. The Trawler
// returns a card from my graveyard, the Crook makes a Treasure: the same
// game in either order.
func TestScrapTrawlerBesideCommonCrookDoesNotAsk(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Trawler(g, me)
			t10126Push(g, me, "Common Crook", "Creature — Human Rogue Villain", "{1}{B}", 2, 2)
		},
		act: t10126Wrath,
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
	_, final := t10126Play(t, b, "")
	if !strings.Contains(final, "Treasure (token true)") {
		t.Errorf("no Treasure:\n%s", final)
	}
}

// FFA 161470 T5: Myr Retriever dies beside it, and both can take the one
// artifact card in my graveyard: whichever resolves first gets it.
func TestScrapTrawlerBesideMyrRetrieverStillAsks(t *testing.T) {
	t10126Asks(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Trawler(g, me)
			t10126Push(g, me, "Myr Retriever", "Artifact Creature — Myr", "{2}", 1, 1)
		},
		act: t10126Wrath,
	})
}

// --- Imperial Hellkite -------------------------------------------------

var (
	t10126MillProbe = k8089("Hellkite Mill Probe", k8089Cast("Hellkite Mill Probe — mill a card", effects.MillCards{N: 1}))
	t10126LifeProbe = k8089("Hellkite Life Probe", k8089Cast("Hellkite Life Probe — gain 2 life", effects.GainLife{Amount: 2}))
)

// t10126HellkiteProbe is Imperial Hellkite's real row, made to trigger on
// a cast so it sits in one batch with a probe (t9070OnCast's shape).
// Registered once, so the tests that seat it can run with -count above 1.
var t10126HellkiteProbe = sync.OnceValue(func() string {
	probe := k8089Cast("Imperial Hellkite row probe")
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Imperial Hellkite")) {
		if len(r.Footprint) == 1 && r.Footprint[0].Kind == game.FootprintMaySearchToHand {
			probe.Effect, probe.Footprint = r.Effect, r.Footprint
		}
	}
	return k8089("Imperial Hellkite Row Probe", probe)
})

func t10126DragonLibrary(g *game.Game, me *game.Player) {
	for _, n := range []string{"Shivan Dragon", "Island", "Island"} {
		typeLine := "Basic Land — Island"
		if n == "Shivan Dragon" {
			typeLine = "Creature — Dragon"
		}
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: n, TypeLine: typeLine, Owner: me.ID, Controller: me.ID})
	}
}

// Emperor 162550 T10: the Hellkite's tutor beside a life gain (Mastery of
// the Unseen's): the search touches my library and hand, the gain my life.
func TestImperialHellkiteBesideALifeGainDoesNotAsk(t *testing.T) {
	probe := t10126HellkiteProbe()
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126DragonLibrary(g, me)
			for _, o := range []string{probe, t10126LifeProbe} {
				spec, _ := effects.Lookup(o)
				effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Enchantment", o, false)
			}
		},
		act: func(t *testing.T, g *game.Game, _, _ *game.Player) { effectstest.CastNoncreature(t, g) },
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}

// #10131's control: a mill first can put the Dragon in the graveyard.
func TestImperialHellkiteBesideAMillStillAsks(t *testing.T) {
	probe := t10126HellkiteProbe()
	t10126Asks(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126DragonLibrary(g, me)
			for _, o := range []string{probe, t10126MillProbe} {
				spec, _ := effects.Lookup(o)
				effectstest.PushCatalogPermanent(g, me.ID, spec.Name, "Enchantment", o, false)
			}
		},
		act: func(t *testing.T, g *game.Game, _, _ *game.Player) { effectstest.CastNoncreature(t, g) },
	})
}
