package teststo

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_landfall_test.go — ADR 0018's amendment of
// 2026-12-11 (#3556): a landfall row declares its filter as data
// (game.EntryWatch), and the order check does not count it as a reactor
// for a batch whose footprints put no land onto the battlefield under its
// controller. Before it, Tireless Provisioner's own Food or Treasure kept
// every landfall batch it was in asking, because the check read "watches
// a permanent entering" for any permanent.

const (
	uroOracle          = "ee302659-59ed-4eef-babe-451b9ccf7f14"
	lifeAndLimbOracle  = "d0d7250b-70d2-43f9-ae15-837227061ccb"
	recklessFireweaver = "180e1a7e-890d-477c-80a5-da8a5f2857b3"
	// Quicksmith Genius: "Whenever an artifact you control enters, you may
	// discard a card. If you do, draw a card." A watcher of artifacts
	// entering whose loot keeps the order showing. Reckless Fireweaver's
	// ping for an artifact is read as an item of the batch and commutes
	// with it (#9791).
	quicksmithGenius = "bca0c136-3845-4cb9-8d80-f504a01ad50a"
)

func TestTirelessProvisionerDeclaresACreateOneOfTokensFootprint(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.TirelessProvisionerOracle)
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1", len(rows))
	}
	if !reflect.DeepEqual(rows[0].EntryWatch, game.EntryWatch{Land: true, YourControl: true}) {
		t.Errorf("entry watch %+v, want a land under your control", rows[0].EntryWatch)
	}
	fp := rows[0].Footprint
	if len(fp) != 1 || fp[0].Kind != game.FootprintCreateOneOfTokens || len(fp[0].Options) != 2 {
		t.Fatalf("footprint %+v, want one create-one-of-tokens step with two options", fp)
	}
	for i, o := range fp[0].Options {
		if o.Kind != game.FootprintCreateToken || o.N != 1 || o.TokenKey == "" || !o.TokenNonland {
			t.Errorf("option %d: %+v, want one known nonland catalog token", i, o)
		}
	}
}

// Tatyova is the issue's most common batch partner; it is a landfall row
// too, and declares the same filter.
func TestTatyovaDeclaresItsLandfallFilter(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.TatyovaOracle)
	if len(rows) != 1 || !reflect.DeepEqual(rows[0].EntryWatch, game.EntryWatch{Land: true, YourControl: true}) {
		t.Fatalf("rows %+v, want one landfall row with its filter declared", rows)
	}
}

// The order check sets a row with an entry filter aside on the strength
// of the declaration alone, which is only sound if its AppliesTo matches
// nothing the filter excludes. Every catalog row that declares one is
// probed with a nonland permanent entering under its controller and, for
// "you control", a land entering under an opponent's.
func TestEntryWatchRowsMatchOnlyTheirFilter(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	artifact := effectstest.PushCatalogPermanent(g, me.ID, "Treasure", "Token Artifact — Treasure", "", false)
	creature := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	theirLand := effectstest.PushCatalogPermanent(g, opp.ID, "Forest", "Basic Land — Forest", "", false)
	myLand := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	theirCreature := effectstest.B21Push(g, opp.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	// #8494: a token creature, for a "nontoken" filter.
	myToken := effectstest.B21Push(g, me.ID, "Soldier", "Token Creature — Soldier", "", 6, 6)
	// #8538: tapped lands, for an "enters tapped" filter.
	myTapped := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	theirTapped := effectstest.PushCatalogPermanent(g, opp.ID, "Forest", "Basic Land — Forest", "", false)
	for i := range g.Battlefield.Cards {
		if id := g.Battlefield.Cards[i].InstanceID; id == myTapped || id == theirTapped {
			g.Battlefield.Cards[i].Tapped = true
		}
	}
	tappedRows, matchedTapped := 0, 0
	untappedRows, matchedUntapped := 0, 0
	weak := map[int]uuid.UUID{}
	strong := map[int]uuid.UUID{}
	// #8531: artifacts of a given mana value, an opponent's artifact.
	theirArtifact := effectstest.PushCatalogPermanent(g, opp.ID, "Treasure", "Token Artifact — Treasure", "", false)
	cheap := map[int]uuid.UUID{}
	costly := map[int]uuid.UUID{}
	artifactOfValue := func(name string, mv int) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: name, TypeLine: "Artifact", ManaCost: fmt.Sprintf("{%d}", mv),
			Owner: me.ID, Controller: me.ID,
		})
	}
	artifactRows, matchedArtifact, matchedValue := 0, 0, 0
	// #9961: enchantments, an opponent's, and an enchantment token.
	myEnchantment := effectstest.PushCatalogPermanent(g, me.ID, "Pacifism", "Enchantment — Aura", "", false)
	theirEnchantment := effectstest.PushCatalogPermanent(g, opp.ID, "Pacifism", "Enchantment — Aura", "", false)
	myEnchantmentToken := effectstest.PushCatalogPermanent(g, me.ID, "Shard", "Token Enchantment — Shard", "", false)
	enchantmentRows, matchedEnchantment := 0, 0
	// trig176: face-down creatures, mine and an opponent's.
	faceDown := func(owner uuid.UUID) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Face-down", TypeLine: "Creature", FaceDown: true,
			Owner: owner, Controller: owner,
		})
	}
	myFaceDown, theirFaceDown := faceDown(me.ID), faceDown(opp.ID)
	faceDownRows, matchedFaceDown := 0, 0
	seen, matchedOwn, creatureRows, matchedCreature, matchedPower := 0, 0, 0, 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.EntryWatch.Declared() {
				continue
			}
			if len(r.EntryWatch.Subtypes) > 0 {
				// #8203: a subtype filter is probed by TestEntryWatchSubtypeRowsMatchOnlyTheirFilter.
				if r.EntryWatch.Land {
					t.Errorf("%s row %d declares Land and Subtypes, which the probes do not read together", key, i)
				}
				continue
			}
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: an entry watch with no AppliesTo matches everything", key, i)
				continue
			}
			src := &game.Card{InstanceID: uuid.New(), Name: key, Owner: me.ID, Controller: me.ID}
			applies := func(id uuid.UUID) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventETB, CardID: id}, src, game.Characteristic{}, g)
				})
				return out
			}
			if r.EntryWatch.Untapped || r.EntryWatch.Opponent {
				// #10018: "enters untapped" sees nothing entering tapped,
				// and "an opponent controls" nothing of the row's
				// controller's. Charismatic Conqueror sees an opponent's
				// untapped creature.
				untappedRows++
				if r.EntryWatch.Untapped {
					for name, id := range map[string]uuid.UUID{"my tapped land": myTapped, "an opponent's tapped land": theirTapped} {
						if applies(id) {
							t.Errorf("%s row %d declares an enters-untapped watch but matches %s entering", key, i, name)
						}
					}
				}
				if r.EntryWatch.Opponent {
					for name, id := range map[string]uuid.UUID{"my artifact": artifact, "my creature": creature, "my land": myLand, "my token": myToken} {
						if applies(id) {
							t.Errorf("%s row %d declares \"an opponent controls\" but matches %s entering", key, i, name)
						}
					}
				}
				if applies(theirCreature) || applies(theirArtifact) {
					matchedUntapped++
				}
				continue
			}
			if r.EntryWatch.FaceDown {
				// trig176: "a face-down creature you control enters" sees
				// no face-up creature, token or land entering, and "you
				// control" no opponent's face-down creature.
				faceDownRows++
				if !r.EntryWatch.Creature || r.EntryWatch.Land {
					t.Errorf("%s row %d declares FaceDown without Creature, or with Land, which the probes do not read", key, i)
				}
				for name, id := range map[string]uuid.UUID{"a face-up creature": creature, "a token": myToken, "a land": myLand, "an artifact": artifact} {
					if applies(id) {
						t.Errorf("%s row %d declares a face-down watch but matches %s entering", key, i, name)
					}
				}
				if r.EntryWatch.YourControl && applies(theirFaceDown) {
					t.Errorf("%s row %d declares \"you control\" but matches an opponent's face-down creature entering", key, i)
				}
				if applies(myFaceDown) {
					matchedFaceDown++
				}
				continue
			}
			if r.EntryWatch.Creature {
				// #8340: "a creature enters" sees no artifact entering,
				// and "you control" no opponent's creature.
				creatureRows++
				if r.EntryWatch.Land {
					t.Errorf("%s row %d declares Land and Creature, which the probes do not read together", key, i)
				}
				if applies(artifact) || applies(myLand) {
					t.Errorf("%s row %d declares a creature watch but matches a noncreature entering", key, i)
				}
				if r.EntryWatch.YourControl && applies(theirCreature) {
					t.Errorf("%s row %d declares \"you control\" but matches an opponent's creature entering", key, i)
				}
				if r.EntryWatch.Nontoken && applies(myToken) {
					t.Errorf("%s row %d declares \"nontoken\" but matches a token creature entering", key, i)
				}
				if n := r.EntryWatch.MinPower; n > 0 {
					// #8494: "power n or greater" sees no creature of power n-1,
					// and does see one of power n.
					if _, ok := weak[n]; !ok {
						weak[n] = effectstest.B21Push(g, me.ID, "Weakling", "Creature — Human", "", n-1, n+2)
						strong[n] = effectstest.B21Push(g, me.ID, "Brute", "Creature — Giant", "", n, n)
					}
					if applies(weak[n]) {
						t.Errorf("%s row %d declares power %d or greater but matches a creature of power %d", key, i, n, n-1)
					}
					if applies(strong[n]) {
						matchedPower++
					}
				}
				if applies(creature) {
					matchedCreature++
				}
				continue
			}
			if r.EntryWatch.Tapped && !r.EntryWatch.Land {
				// #8538: "enters tapped" sees nothing entering untapped,
				// and "you control" no opponent's tapped permanent.
				tappedRows++
				for name, id := range map[string]uuid.UUID{"an artifact": artifact, "a creature": creature, "a land": myLand} {
					if applies(id) {
						t.Errorf("%s row %d declares an enters-tapped watch but matches %s entering untapped", key, i, name)
					}
				}
				if r.EntryWatch.YourControl && applies(theirTapped) {
					t.Errorf("%s row %d declares \"you control\" but matches an opponent's tapped land entering", key, i)
				}
				if applies(myTapped) {
					matchedTapped++
				}
				continue
			}
			if r.EntryWatch.Enchantment {
				// #9961: "an enchantment you control enters" sees no
				// creature, artifact or land that isn't one, "you control"
				// no opponent's enchantment, and "nontoken" no enchantment
				// token.
				enchantmentRows++
				if r.EntryWatch.Land || r.EntryWatch.Artifact || r.EntryWatch.Creature {
					t.Errorf("%s row %d declares Enchantment beside Land, Artifact or Creature, which the probes do not read together", key, i)
				}
				if applies(creature) || applies(artifact) || applies(myLand) {
					t.Errorf("%s row %d declares an enchantment watch but matches a nonenchantment entering", key, i)
				}
				if r.EntryWatch.YourControl && applies(theirEnchantment) {
					t.Errorf("%s row %d declares \"you control\" but matches an opponent's enchantment entering", key, i)
				}
				if r.EntryWatch.Nontoken && applies(myEnchantmentToken) {
					t.Errorf("%s row %d declares \"nontoken\" but matches an enchantment token entering", key, i)
				}
				if applies(myEnchantment) {
					matchedEnchantment++
				}
				continue
			}
			if r.EntryWatch.Artifact {
				// #8531: "an artifact enters" sees no creature or land that
				// isn't one, "you control" no opponent's artifact, and "mana
				// value n or greater" no artifact of mana value n-1.
				artifactRows++
				if r.EntryWatch.Land {
					t.Errorf("%s row %d declares Land and Artifact, which the probes do not read together", key, i)
				}
				if applies(creature) || applies(myLand) {
					t.Errorf("%s row %d declares an artifact watch but matches a nonartifact entering", key, i)
				}
				if r.EntryWatch.YourControl && applies(theirArtifact) {
					t.Errorf("%s row %d declares \"you control\" but matches an opponent's artifact entering", key, i)
				}
				if n := r.EntryWatch.MinManaValue; n > 0 {
					if _, ok := cheap[n]; !ok {
						cheap[n] = artifactOfValue("Cheap Trinket", n-1)
						costly[n] = artifactOfValue("Costly Relic", n)
					}
					if applies(cheap[n]) || applies(artifact) {
						t.Errorf("%s row %d declares mana value %d or greater but matches an artifact of mana value %d", key, i, n, n-1)
					}
					if applies(costly[n]) {
						matchedValue++
					}
				} else if applies(artifact) {
					matchedArtifact++
				}
				continue
			}
			if r.EntryWatch.MinManaValue > 0 {
				t.Errorf("%s row %d declares a mana value without Artifact, which the probes do not read", key, i)
			}
			seen++
			if !r.EntryWatch.Land {
				t.Errorf("%s row %d declares an entry watch without Land, Subtypes or Creature, which the check does not read", key, i)
			}
			for name, id := range map[string]uuid.UUID{"an artifact": artifact, "a creature": creature} {
				if applies(id) {
					t.Errorf("%s row %d declares a land watch but matches %s entering", key, i, name)
				}
			}
			if r.EntryWatch.YourControl && applies(theirLand) {
				t.Errorf("%s row %d declares \"you control\" but matches an opponent's land entering", key, i)
			}
			if applies(myLand) {
				matchedOwn++
			}
		}
	}
	if seen == 0 {
		t.Fatal("no entry watch in the catalog: the probe reads the wrong registry")
	}
	if tappedRows == 0 || matchedTapped == 0 {
		t.Fatalf("%d enters-tapped watches, %d matched a tapped land entering: Amulet of Vigor's declaration is lost (#8538)", tappedRows, matchedTapped)
	}
	if matchedOwn == 0 {
		t.Fatal("no entry-watch row matched its own controller's land: the probe's events are wrong")
	}
	if untappedRows == 0 || matchedUntapped == 0 {
		t.Fatalf("%d enters-untapped or opponent watches, %d matched an opponent's untapped permanent: Charismatic Conqueror's declaration is lost (#10018)", untappedRows, matchedUntapped)
	}
	if len(weak) > 0 && matchedPower == 0 {
		t.Fatal("no power-filtered entry watch matched a creature of its power: the probe's creatures are wrong (#8494)")
	}
	if artifactRows == 0 || matchedArtifact == 0 || matchedValue == 0 {
		t.Fatalf("%d artifact entry watches, %d matched an artifact entering, %d a costly one: the registry no longer classifies them (#8531)", artifactRows, matchedArtifact, matchedValue)
	}
	if enchantmentRows < 20 || matchedEnchantment == 0 {
		t.Fatalf("%d enchantment entry watches, %d matched an enchantment entering: the registry no longer classifies them (#9961)", enchantmentRows, matchedEnchantment)
	}
	if faceDownRows < 2 || matchedFaceDown != faceDownRows {
		t.Fatalf("%d face-down entry watches, %d matched a face-down creature of mine entering: Trail of Mystery and Kadena are no longer classified (trig176)", faceDownRows, matchedFaceDown)
	}
	if creatureRows < 100 || matchedCreature == 0 {
		t.Fatalf("%d creature entry watches, %d matched a creature entering: the registry no longer classifies them (#8340)", creatureRows, matchedCreature)
	}
}

// landfallBoard puts Tatyova and Tireless Provisioner under me, with a
// basic in my hand for Uro to put down.
func landfallBoard(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	effectstest.PushCatalogPermanent(g, me.ID, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid", effectstest.TatyovaOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Tireless Provisioner", "Creature — Elf Scout", effectstest.TirelessProvisionerOracle, false)
}

// settleLandfall runs the stack out, answering each prompt: a trigger
// order in the offered order (counted), Uro's land drop with land, and
// Food or Treasure with Treasure. It reports the order prompts asked
// while land was off the battlefield and after it entered.
func settleLandfall(t *testing.T, g *game.Game, me *game.Player, land uuid.UUID) (before, after int) {
	t.Helper()
	for i := 0; i < 64; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if land != uuid.Nil && g.Battlefield.Contains(land) {
					after++
				} else {
					before++
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			case game.PendingChoiceOptionPick:
				err = g.ResolveOptionPick(c.ID, c.Chooser, 0)
			case game.PendingChoiceChooseCards:
				var picks []uuid.UUID
				if land != uuid.Nil && slices.Contains(c.ChooseCards, land) {
					picks = []uuid.UUID{land}
				}
				err = g.ResolveChooseCards(c.ID, c.Chooser, picks)
			default:
				t.Fatalf("a %q prompt this test does not answer: %+v", c.Kind, c)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return before, after
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return before, after
}

func treasuresOf(g *game.Game, p uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.IsToken() && c.Name == "Treasure" {
			n++
		}
	}
	return n
}

// Tatyova and Tireless Provisioner on one land: a draw and a gain beside
// a Treasure. Nothing at the table sees a Treasure enter, and the
// landfall rows see only lands, so there is no prompt. Before #3556 the
// Provisioner's own token made both landfall rows reactors.
func TestTatyovaAndProvisionerOnOneLandDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	landfallBoard(t, g, me)
	effectstest.ToMain(t, g)
	hand, life, treasures := me.Hand.Size(), me.Life, treasuresOf(g, me.ID)

	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Tatyova and Provisioner asked for an order on one land: %+v", ch)
	}
	if before, _ := settleLandfall(t, g, me, uuid.Nil); before != 0 {
		t.Fatalf("%d order prompts, want none", before)
	}
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d, want 1", got)
	}
	if got := me.Life - life; got != 1 {
		t.Errorf("gained %d life, want 1", got)
	}
	if got := treasuresOf(g, me.ID) - treasures; got != 1 {
		t.Errorf("made %d Treasures, want 1", got)
	}
}

// Uro enters (not escaped) beside Tatyova and Provisioner. Uro's own two
// rows still ask: the land drop is described (#8572), and these two
// trigger on the land it may put onto the battlefield, so their triggers
// would sit above or below what is still waiting. The landfall batch the
// land drop causes does not ask.
func TestUrosLandDropIntoLandfallDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	landfallBoard(t, g, me)
	effectstest.ToMain(t, g)
	land := effectstest.HandCardForTest(me, "Forest", "Basic Land — Forest", "")
	treasures := treasuresOf(g, me.ID)

	uro := effectstest.SeedGraveyardCard(t, g, "Uro, Titan of Nature's Wrath", "Legendary Creature — Elder Giant", uroOracle)
	g.WithWriteLock(func() {
		if err := g.ReturnFromGraveyardForEffect(uro, game.ZoneBattlefield); err != nil {
			t.Fatalf("ReturnFromGraveyardForEffect: %v", err)
		}
	})
	before, after := settleLandfall(t, g, me, land)
	if !g.Battlefield.Contains(land) {
		t.Fatal("Uro's land drop did not put the land onto the battlefield")
	}
	if after != 0 {
		t.Errorf("the landfall batch from Uro's land drop asked %d times, want none", after)
	}
	if before != 1 {
		t.Errorf("Uro's own pair asked %d times, want 1 (its land drop sets off landfall)", before)
	}
	if got := treasuresOf(g, me.ID) - treasures; got != 1 {
		t.Errorf("made %d Treasures, want 1", got)
	}
}

// Quicksmith Genius watches artifacts entering under its controller's
// control, and its "you may" loot is no step the check reads. The Treasure
// lands between the landfall items, so the batch still asks: this is the
// order that shows. (Reckless Fireweaver's fixed ping for it commutes
// with the batch, #9791.)
func TestProvisionerStillAsksBesideAnArtifactWatcher(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	landfallBoard(t, g, me)
	effectstest.PushCatalogPermanent(g, me.ID, "Quicksmith Genius", "Creature — Human Artificer", quicksmithGenius, false)
	effectstest.ToMain(t, g)

	before := promptsByReason(t, game.TriggerOrderReasonReactor)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("an artifact-entry watcher on the board must keep the prompt")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
		t.Errorf("counted %v under reactor, want 1", got)
	}
}

// Life and Limb makes every Saproling a Forest land as it enters: with a
// type-changing static on the board the check cannot say an entering
// token is not a land, so the landfall rows react again.
func TestALandfallBatchStillAsksBesideATypeChangingStatic(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	landfallBoard(t, g, me)
	effectstest.PushCatalogPermanent(g, me.ID, "Life and Limb", "Enchantment", lifeAndLimbOracle, false)
	effectstest.ToMain(t, g)

	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a type-changing static on the board must keep the prompt")
	}
}

// A creature-entry watcher doesn't see the Food or Treasure either
// (#8340): Impact Tremors watches creatures entering under its
// controller, and nothing in the batch puts one there, so the batch
// doesn't ask. Reckless Fireweaver, above, sees the Treasure and keeps it.
func TestProvisionerDoesNotAskBesideACreatureEntryWatcher(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	landfallBoard(t, g, me)
	effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", effectstest.ImpactTremorsOracle, false)
	effectstest.ToMain(t, g)

	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Impact Tremors sees no Food or Treasure entering, yet the batch asked: %q", ch.TriggerOrderWhy)
	}
}
