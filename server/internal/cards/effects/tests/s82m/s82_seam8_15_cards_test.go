package testss82m

import (
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 GAP8 seam S8-15 (#6479): command-zone follow-ups, and the cards of
// batches g029–g030 built on it.

const (
	seam815TripleThreat = "bdcdbbf2-f8a0-42ec-841c-0dcc84c95bc4"
	seam815Phyrexian    = "2e2b4009-30f5-48d9-8fa3-534c10f7ab7a"
	seam815Groaaaaag    = "4000f50b-6155-40ed-a167-c9eab5c7be4c"
)

func TestSeam815CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		seam815TripleThreat: "Triple Threat",
		seam815Phyrexian:    "The Multifaceted Phyrexian",
		seam815Groaaaaag:    "Groaaaaag, Hungry Monster",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- Triple Threat ----------------------------------------------------------

func seam815Commander(g *game.Game, owner uuid.UUID, power int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bear Commander", TypeLine: "Legendary Creature — Bear",
		Power: power, Toughness: power, Owner: owner, Controller: owner, IsCommander: true,
	})
}

func TestSeam815TripleThreatTriplesTheCommanderDamageAnOpponentReceives(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Triple Threat", "Enchantment", seam815TripleThreat, false)
	cmd := seam815Commander(g, me.ID, 3)
	life := opp.Life
	effectstest.AttackWith(t, g, opp.ID, cmd)
	g.ReadSnapshot(func() {
		if got := opp.CommanderDamage[cmd]; got != 9 {
			t.Errorf("commander damage = %d, want 9 (3 dealt, tripled)", got)
		}
		if got := life - opp.Life; got != 3 {
			t.Errorf("life lost = %d, want 3: the damage itself is not tripled", got)
		}
	})
}

func TestSeam815TwoTripleThreatsMultiplyInTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Triple Threat", "Enchantment", seam815TripleThreat, false)
	effectstest.PushCatalogPermanent(g, g.Seats[2].ID, "Triple Threat", "Enchantment", seam815TripleThreat, false)
	cmd := seam815Commander(g, me.ID, 2)
	effectstest.AttackWith(t, g, opp.ID, cmd)
	g.ReadSnapshot(func() {
		if got := opp.CommanderDamage[cmd]; got != 18 {
			t.Errorf("commander damage = %d, want 18 (2 dealt, times 3 times 3)", got)
		}
	})
}

// Only an OPPONENT of Triple Threat's controller receives triple.
func TestSeam815TripleThreatLeavesItsControllersOwnTallyAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Triple Threat", "Enchantment", seam815TripleThreat, false)
	cmd := seam815Commander(g, me.ID, 3)
	effectstest.AttackWith(t, g, opp.ID, cmd)
	g.ReadSnapshot(func() {
		if got := opp.CommanderDamage[cmd]; got != 3 {
			t.Errorf("commander damage = %d, want 3: Triple Threat's controller is not its own opponent", got)
		}
	})
}

// A creature that is not a commander deals no commander damage, tripled
// or not.
func TestSeam815TripleThreatMakesNoCommanderDamageOutOfOrdinaryDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Triple Threat", "Enchantment", seam815TripleThreat, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 3, 3)
	effectstest.AttackWith(t, g, opp.ID, bear)
	g.ReadSnapshot(func() {
		if len(opp.CommanderDamage) != 0 {
			t.Errorf("commander damage %v, want none", opp.CommanderDamage)
		}
	})
}

// --- The Multifaceted Phyrexian ------------------------------------------

func seam815PhyrexianCard(owner uuid.UUID) game.Card {
	return game.Card{
		InstanceID: uuid.New(), Name: "The Multifaceted Phyrexian",
		TypeLine: "Legendary Creature — Phyrexian Ninja", OracleID: seam815Phyrexian,
		ManaCost: "{2}{B}{B}", Power: 2, Toughness: 4,
		Owner: owner, Controller: owner, IsCommander: true,
	}
}

// seam815NinjaBoard: the Phyrexian in my command zone, cast `casts` times
// before, one unblocked attacker of mine at the opponent, a card in hand
// to discard, the cursor in declare blockers and `mana` floating.
func seam815NinjaBoard(t *testing.T, casts int, mana string) (g *game.Game, phyrexian, attacker, discard uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker = effectstest.B12Creature(g, me.ID, "Sneaky Rat", "Creature — Rat", 1, 1)
	c := seam815PhyrexianCard(me.ID)
	me.Command.PushTop(c)
	phyrexian = c.InstanceID
	if casts > 0 {
		me.CommanderCasts[phyrexian] = casts
	}
	discard = uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: discard, Name: "Spare Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, mana); err != nil {
		t.Fatalf("AddManaForEffect: %v", err)
	}
	return g, phyrexian, attacker, discard
}

const seam815NinjutsuIndex = 1

func TestSeam815FixedCommanderNinjutsuPaysTheTaxFromTheCommandZoneAndCountsIt(t *testing.T) {
	g, phyrexian, attacker, discard := seam815NinjaBoard(t, 1, "{C}{C}{B}{B}")
	me, opp := g.Seats[0], g.Seats[1]
	if err := g.ActivateCatalogAbility(me.ID, phyrexian, seam815NinjutsuIndex, game.ActivateAbilityParams{
		ReturnIDs:  []uuid.UUID{attacker},
		DiscardIDs: []uuid.UUID{discard},
		Strict:     true,
	}); err != nil {
		t.Fatalf("activate fixed commander ninjutsu with {2}{B}{B}: %v", err)
	}
	if got := me.CommanderCasts[phyrexian]; got != 2 {
		t.Errorf("CommanderCasts = %d, want 2: the taxed activation counts toward the next tax", got)
	}
	if !me.Graveyard.Contains(discard) {
		t.Error("the discard cost was not paid")
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(phyrexian)
	if !ok || !g.Battlefield.Contains(phyrexian) {
		t.Fatal("The Multifaceted Phyrexian is not on the battlefield")
	}
	if !c.Tapped || c.AttackingTarget != opp.ID {
		t.Errorf("tapped %v attacking %s, want tapped and attacking %s", c.Tapped, c.AttackingTarget, opp.ID)
	}
}

// With one previous cast the tax is {2}: {B}{B} alone cannot pay it.
func TestSeam815FixedCommanderNinjutsuIsRefusedWithoutTheTax(t *testing.T) {
	g, phyrexian, attacker, discard := seam815NinjaBoard(t, 1, "{B}{B}")
	me := g.Seats[0]
	err := g.ActivateCatalogAbility(me.ID, phyrexian, seam815NinjutsuIndex, game.ActivateAbilityParams{
		ReturnIDs:  []uuid.UUID{attacker},
		DiscardIDs: []uuid.UUID{discard},
		Strict:     true,
	})
	if err == nil {
		t.Fatal("activated with {B}{B} although the commander tax is {2}")
	}
	if !g.Battlefield.Contains(attacker) || !me.Command.Contains(phyrexian) || !me.Hand.Contains(discard) {
		t.Error("the refused activation moved something")
	}
	if got := me.CommanderCasts[phyrexian]; got != 1 {
		t.Errorf("CommanderCasts = %d, want 1 after a refusal", got)
	}
	g.ReadSnapshot(func() {
		ab := game.ActivatedAbilitiesForCard(game.Card{OracleID: seam815Phyrexian})[seam815NinjutsuIndex]
		c, _ := g.LookupCardForEffect(phyrexian)
		cost, err := g.AbilityManaCostForEffect(me.ID, c, game.ZoneCommand, ab)
		if err != nil {
			t.Fatalf("AbilityManaCostForEffect: %v", err)
		}
		if got := cost.String(); got != "{2}{B}{B}" {
			t.Errorf("priced from the command zone at %s, want {2}{B}{B}", got)
		}
		cost, err = g.AbilityManaCostForEffect(me.ID, c, game.ZoneHand, ab)
		if err != nil {
			t.Fatalf("AbilityManaCostForEffect: %v", err)
		}
		if got := cost.String(); got != "{B}{B}" {
			t.Errorf("priced from the hand at %s, want {B}{B}: the tax is a command-zone cost", got)
		}
	})
}

// A first activation from the command zone owes no tax, and is still
// counted.
func TestSeam815FixedCommanderNinjutsuFirstTimeIsUntaxed(t *testing.T) {
	g, phyrexian, attacker, discard := seam815NinjaBoard(t, 0, "{B}{B}")
	me := g.Seats[0]
	if err := g.ActivateCatalogAbility(me.ID, phyrexian, seam815NinjutsuIndex, game.ActivateAbilityParams{
		ReturnIDs:  []uuid.UUID{attacker},
		DiscardIDs: []uuid.UUID{discard},
		Strict:     true,
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if got := me.CommanderCasts[phyrexian]; got != 1 {
		t.Errorf("CommanderCasts = %d, want 1", got)
	}
}

// Fixed commander ninjutsu is a ninjutsu ability (Silver-Fur Master's
// discount reads the bit) and works from the hand and the command zone.
func TestSeam815FixedCommanderNinjutsuShape(t *testing.T) {
	ab := game.ActivatedAbilitiesForCard(game.Card{OracleID: seam815Phyrexian})[seam815NinjutsuIndex]
	if !ab.Ninjutsu || !ab.CommanderTax {
		t.Errorf("Ninjutsu %v CommanderTax %v, want both", ab.Ninjutsu, ab.CommanderTax)
	}
	if !game.AbilityFunctionsFromZone(ab, game.ZoneHand) || !game.AbilityFunctionsFromZone(ab, game.ZoneCommand) ||
		game.AbilityFunctionsFromZone(ab, game.ZoneBattlefield) {
		t.Error("fixed commander ninjutsu functions from the hand and the command zone only")
	}
	if !effects.ANinjutsuAbility(game.Event{Label: ab.Label}, nil, game.Characteristic{}, nil) {
		t.Errorf("label %q does not read as a ninjutsu ability", ab.Label)
	}
}

func TestSeam815PhyrexianMakesAnOpposingCreatureAGreenElk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	phyrexian := effectstest.PushCatalogPermanent(g, me.ID, "The Multifaceted Phyrexian", "Legendary Creature — Phyrexian Ninja", seam815Phyrexian, false)
	fodder := effectstest.PushVanillaCreature(g, me.ID, "Fodder", 1, 1)
	theirs := effectstest.PushDiesCreatureForTest(g, opp.ID, "Big Wurm", "", "Artifact Creature — Wurm", 7, 7)
	effectstest.AdvanceToMain(t, g)
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, phyrexian, 0, game.ActivateAbilityParams{
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: theirs}},
		SacrificeIDs: []uuid.UUID{fodder},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if me.Life != life-1 {
		t.Errorf("life %d, want %d", me.Life, life-1)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		c, ok := g.LookupCardForEffect(theirs)
		if !ok {
			t.Fatal("target is gone")
		}
		eff := c.Effective()
		if eff.Power != 3 || eff.Toughness != 3 {
			t.Errorf("P/T %d/%d, want 3/3", eff.Power, eff.Toughness)
		}
		if !c.HasSubtype("Elk") || c.HasSubtype("Wurm") || c.IsArtifact() || !c.IsCreature() {
			t.Errorf("types %v %v, want a Creature — Elk only", eff.Types, eff.Subtypes)
		}
		if len(eff.Colors) != 1 || eff.Colors[0] != "G" {
			t.Errorf("colours %v, want green", eff.Colors)
		}
	})
}

// The Elk target must be an opponent's creature.
func TestSeam815PhyrexianElkRefusesYourOwnCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	phyrexian := effectstest.PushCatalogPermanent(g, me.ID, "The Multifaceted Phyrexian", "Legendary Creature — Phyrexian Ninja", seam815Phyrexian, false)
	fodder := effectstest.PushVanillaCreature(g, me.ID, "Fodder", 1, 1)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	effectstest.AdvanceToMain(t, g)
	err := g.ActivateCatalogAbility(me.ID, phyrexian, 0, game.ActivateAbilityParams{
		Targets:      []game.TargetRef{{Kind: game.TargetCard, ID: mine}},
		SacrificeIDs: []uuid.UUID{fodder},
		Strict:       true,
	})
	if !errors.Is(err, game.ErrIllegalTarget) {
		t.Fatalf("targeting my own creature: %v, want ErrIllegalTarget", err)
	}
}

// --- Groaaaaag, Hungry Monster -----------------------------------------------

func seam815GroaaaaagCard(owner uuid.UUID) game.Card {
	return game.Card{
		InstanceID: uuid.New(), Name: "Groaaaaag, Hungry Monster",
		TypeLine: "Legendary Creature — Ooze", OracleID: seam815Groaaaaag,
		ManaCost: "{4}{B}{G}", Power: 4, Toughness: 4,
		Owner: owner, Controller: owner, IsCommander: true,
	}
}

func seam815SuspendFromCommand(t *testing.T, casts int, mana string) (*game.Game, uuid.UUID, error) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	c := seam815GroaaaaagCard(me.ID)
	me.Command.PushTop(c)
	if casts > 0 {
		me.CommanderCasts[c.InstanceID] = casts
	}
	effectstest.AdvanceToMain(t, g)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, mana); err != nil {
		t.Fatalf("AddManaForEffect: %v", err)
	}
	err := g.PerformSpecialAction(me.ID, c.InstanceID, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true})
	return g, c.InstanceID, err
}

func TestSeam815CommanderSuspendFromTheCommandZonePaysAndCountsTheTax(t *testing.T) {
	g, id, err := seam815SuspendFromCommand(t, 1, "{C}{C}{B}{G}")
	if err != nil {
		t.Fatalf("suspend from the command zone: %v", err)
	}
	me := g.Seats[0]
	if got := me.CommanderCasts[id]; got != 2 {
		t.Errorf("CommanderCasts = %d, want 2", got)
	}
	// CR 903.9a still offers the command zone; the owner keeps it
	// suspended.
	if effectstest.CommanderReturnPromptFor(g, me.ID) != nil {
		effectstest.AnswerCommanderReturn(t, g, me.ID, false)
	}
	g.ReadSnapshot(func() {
		c, ok := g.LookupCardForEffect(id)
		if !ok || !g.Exile.Contains(id) {
			t.Fatal("Groaaaaag is not in exile")
		}
		if got := c.Counters[game.CounterTime]; got != 4 {
			t.Errorf("%d time counters, want 4", got)
		}
		if !c.IsCommander {
			t.Error("Groaaaaag lost the commander designation")
		}
	})
}

func TestSeam815CommanderSuspendIsRefusedWithoutTheTax(t *testing.T) {
	g, id, err := seam815SuspendFromCommand(t, 1, "{B}{G}")
	if err == nil {
		t.Fatal("suspended from the command zone without paying the {2} tax")
	}
	me := g.Seats[0]
	if !me.Command.Contains(id) {
		t.Error("the refused suspend moved Groaaaaag")
	}
	if got := me.CommanderCasts[id]; got != 1 {
		t.Errorf("CommanderCasts = %d, want 1", got)
	}
}

// From the hand it is plain suspend: no tax, nothing counted.
func TestSeam815CommanderSuspendFromTheHandIsUntaxed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	c := seam815GroaaaaagCard(me.ID)
	me.Hand.PushTop(c)
	me.CommanderCasts[c.InstanceID] = 2
	effectstest.AdvanceToMain(t, g)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{B}{G}"); err != nil {
		t.Fatalf("AddManaForEffect: %v", err)
	}
	if err := g.PerformSpecialAction(me.ID, c.InstanceID, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("suspend from the hand: %v", err)
	}
	if got := me.CommanderCasts[c.InstanceID]; got != 2 {
		t.Errorf("CommanderCasts = %d, want 2 unchanged", got)
	}
}

// The command-zone offer is Groaaaaag's own: a plain suspend card in the
// command zone offers nothing there, and the hand offers one row.
func TestSeam815CommanderSuspendOffersOneRowPerZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	c := seam815GroaaaaagCard(me.ID)
	g.ReadSnapshot(func() {
		hand := g.SpecialActionsOfferedLocked(me.ID, c, game.ZoneHand)
		command := g.SpecialActionsOfferedLocked(me.ID, c, game.ZoneCommand)
		if len(hand) != 1 || hand[0].CommanderTax {
			t.Errorf("hand offers %+v, want one untaxed suspend", hand)
		}
		if len(command) != 1 || !command[0].CommanderTax || command[0].Counters != 4 {
			t.Errorf("command zone offers %+v, want one taxed suspend 4", command)
		}
		rift := game.Card{InstanceID: uuid.New(), Name: "Rift Bolt", TypeLine: "Sorcery", OracleID: "2b8afa9f-4236-4c02-a8d5-3c145caecfd6", Owner: me.ID, Controller: me.ID}
		if got := g.SpecialActionsOfferedLocked(me.ID, rift, game.ZoneCommand); len(got) != 0 {
			t.Errorf("plain suspend offered in the command zone: %+v", got)
		}
	})
}

func TestSeam815GroaaaaagSacrificesAndGrowsThatMuch(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	groaaaaag := effectstest.PushCatalogPermanent(g, me.ID, "Groaaaaag, Hungry Monster", "Legendary Creature — Ooze", seam815Groaaaaag, false)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 1, 1)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 1, 1)
	keep := effectstest.PushVanillaCreature(g, me.ID, "Keep", 1, 1)
	life, hand := me.Life, len(me.Hand.Cards)
	effectstest.DeclareAttack(t, g, opp.ID, groaaaaag)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if prompt == nil {
		t.Fatalf("no sacrifice prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveOwnPermanents(prompt.ID, me.ID, []uuid.UUID{a, b}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !g.Battlefield.Contains(keep) {
		t.Error("the wrong creatures were sacrificed")
	}
	if got := len(me.Hand.Cards) - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
	if got := me.Life - life; got != 2 {
		t.Errorf("gained %d life, want 2", got)
	}
	if got := effectstest.CounterOnBattlefieldCard(g, groaaaaag, game.CounterPlusOne); got != 2 {
		t.Errorf("%d +1/+1 counters, want 2", got)
	}
}

// Choosing none sacrifices nothing and does nothing else.
func TestSeam815GroaaaaagMaySacrificeNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	groaaaaag := effectstest.PushCatalogPermanent(g, me.ID, "Groaaaaag, Hungry Monster", "Legendary Creature — Ooze", seam815Groaaaaag, false)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 1, 1)
	life, hand := me.Life, len(me.Hand.Cards)
	effectstest.DeclareAttack(t, g, opp.ID, groaaaaag)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if prompt == nil {
		t.Fatalf("no sacrifice prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveOwnPermanents(prompt.ID, me.ID, nil); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(a) || me.Life != life || len(me.Hand.Cards) != hand ||
		effectstest.CounterOnBattlefieldCard(g, groaaaaag, game.CounterPlusOne) != 0 {
		t.Error("choosing no creature changed something")
	}
}

// --- Spice Rack --------------------------------------------------------------

const (
	seam815SpiceRack      = "ee86a65f-047d-44cc-b78e-3aa932f6cb7d"
	seam815HighlandRunner = "718ee3f1-13d0-4079-9941-8a703dafbc6b"
)

func seam815CommandZoneCommander(g *game.Game, p *game.Player, name string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Command.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: "Legendary Creature — Bear", ManaCost: "{1}{G}",
			Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID, IsCommander: true,
		})
	})
	return id
}

// seam815SpiceRackOn puts Spice Rack onto `controller`'s battlefield with
// `chosen` as the chosen player.
func seam815SpiceRackOn(g *game.Game, controller, chosen uuid.UUID) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, controller, "Spice Rack", "Artifact", seam815SpiceRack, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].ChosenPlayer = chosen
			}
		}
	})
	return id
}

func TestSeam815SpiceRackMakesTheChosenPlayerKeepOneCommander(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := seam815CommandZoneCommander(g, opp, "Partner A")
	b := seam815CommandZoneCommander(g, opp, "Partner B")
	seam815SpiceRackOn(g, me.ID, opp.ID)
	g.RunStateChecksForTest()
	pick := effectstest.ChooseCardsChoiceFor(g, opp.ID)
	if pick == nil {
		t.Fatalf("no keep prompt for the chosen player: %+v", g.PendingChoices)
	}
	if pick.ChooseMin != 1 || pick.ChooseMax != 1 || len(pick.ChooseCards) != 2 {
		t.Errorf("prompt asks %d–%d of %d, want exactly one of the two commanders", pick.ChooseMin, pick.ChooseMax, len(pick.ChooseCards))
	}
	effectstest.AnswerChooseCards(t, g, opp.ID, a)
	g.RunStateChecksForTest()
	if !opp.Command.Contains(a) {
		t.Error("the kept commander left the command zone")
	}
	if !opp.Graveyard.Contains(b) {
		t.Error("the excess commander is not in the graveyard")
	}
	if effectstest.CommanderReturnPromptFor(g, opp.ID) != nil {
		t.Error("CR 903.9a offered the full command zone back to the excess commander")
	}
	if effectstest.ChooseCardsChoiceFor(g, opp.ID) != nil {
		t.Error("asked again after the excess was gone")
	}
}

// The limit is the CHOSEN player's alone: Spice Rack's controller and the
// other opponents keep both commanders.
func TestSeam815SpiceRackLeavesEveryoneElseAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	seam815CommandZoneCommander(g, me, "Mine A")
	seam815CommandZoneCommander(g, me, "Mine B")
	seam815CommandZoneCommander(g, other, "Other A")
	seam815CommandZoneCommander(g, other, "Other B")
	seam815SpiceRackOn(g, me.ID, opp.ID)
	g.RunStateChecksForTest()
	for _, p := range []*game.Player{me, other} {
		if effectstest.ChooseCardsChoiceFor(g, p.ID) != nil {
			t.Errorf("%s was asked to give up a commander", p.Name)
		}
	}
}

// With one commander in the command zone, a second one that dies is not
// offered the command zone (CR 903.9a); without Spice Rack it is.
func TestSeam815SpiceRackShutsTheFullCommandZone(t *testing.T) {
	for _, rack := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		seam815CommandZoneCommander(g, opp, "Waiting")
		dying := seam815Commander(g, opp.ID, 2)
		if rack {
			seam815SpiceRackOn(g, me.ID, opp.ID)
		}
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(dying); err != nil {
				t.Fatalf("destroy: %v", err)
			}
		})
		g.RunStateChecksForTest()
		offered := effectstest.CommanderReturnPromptFor(g, opp.ID) != nil
		if offered == rack {
			t.Errorf("Spice Rack %v: command zone offered %v, want %v", rack, offered, !rack)
		}
		if !opp.Graveyard.Contains(dying) {
			t.Errorf("Spice Rack %v: the dead commander is not in the graveyard", rack)
		}
	}
}

// CR 903.9b's "command zone instead" for a library is not offered either.
func TestSeam815SpiceRackShutsTheReplacementToo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	seam815CommandZoneCommander(g, opp, "Waiting")
	tucked := seam815Commander(g, opp.ID, 2)
	seam815SpiceRackOn(g, me.ID, opp.ID)
	g.WithWriteLock(func() {
		if err := g.TuckToLibraryForEffect(tucked, false); err != nil {
			t.Fatalf("tuck: %v", err)
		}
	})
	if effectstest.OptionalOffer(g, opp) != nil {
		t.Error("CR 903.9b offered the full command zone")
	}
	if !opp.Library.Contains(tucked) {
		t.Error("the commander is not in its owner's library")
	}
}

func TestSeam815SpiceRackStopsWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	seam815CommandZoneCommander(g, opp, "Waiting")
	rack := seam815SpiceRackOn(g, me.ID, opp.ID)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(rack); err != nil {
			t.Fatalf("destroy Spice Rack: %v", err)
		}
	})
	dying := seam815Commander(g, opp.ID, 2)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(dying); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	g.RunStateChecksForTest()
	if effectstest.CommanderReturnPromptFor(g, opp.ID) == nil {
		t.Error("no CR 903.9a offer once Spice Rack is gone")
	}
}

// --- The Highland Runner ------------------------------------------------

func seam815HighlandRunnerCard(owner uuid.UUID, commander bool) game.Card {
	return game.Card{
		InstanceID: uuid.New(), Name: "The Highland Runner", TypeLine: "Legendary Creature — Elk Gamer",
		OracleID: seam815HighlandRunner, ManaCost: "{4}{W}{W}", Power: 6, Toughness: 6,
		Owner: owner, Controller: owner, IsCommander: commander,
	}
}

func seam815AnswerRunner(t *testing.T, g *game.Game, p uuid.UUID, yes bool) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestTriggerPromptFor(g, p)
	if prompt == nil {
		t.Fatalf("no trigger prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveTriggerPrompt(prompt.ID, p, yes); err != nil {
		t.Fatalf("ResolveTriggerPrompt: %v", err)
	}
}

func TestSeam815HighlandRunnerEntersAndResetsTheGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cmd := seam815CommandZoneCommander(g, me, "My Commander")
	g.WithWriteLock(func() {
		opp.Life = 7
		me.Life = 33
	})
	runner := seam815HighlandRunnerCard(me.ID, false)
	me.Hand.PushTop(runner)
	g.WithWriteLock(func() {
		if _, err := g.PutFromHandOntoBattlefieldForEffect(runner.InstanceID, game.HandEntryOptions{}); err != nil {
			t.Fatalf("put: %v", err)
		}
	})
	seam815AnswerRunner(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.Life != 20 {
			t.Errorf("%s life %d, want 20", p.Name, p.Life)
		}
	}
	if !me.Library.Contains(cmd) {
		t.Error("my commander was not shuffled into my library")
	}
	g.ReadSnapshot(func() {
		if c, ok := g.LookupCardForEffect(cmd); !ok || c.IsCommander {
			t.Error("my commander is still a commander")
		}
	})
	if effectstest.OptionalOffer(g, me) != nil {
		t.Error("CR 903.9b offered the command zone to a card that is no longer a commander")
	}
	if !g.Battlefield.Contains(runner.InstanceID) {
		t.Error("The Highland Runner, not a commander, left the battlefield")
	}
}

func TestSeam815HighlandRunnerMayDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cmd := seam815CommandZoneCommander(g, me, "My Commander")
	life := me.Life
	runner := seam815HighlandRunnerCard(me.ID, false)
	me.Hand.PushTop(runner)
	g.WithWriteLock(func() {
		if _, err := g.PutFromHandOntoBattlefieldForEffect(runner.InstanceID, game.HandEntryOptions{}); err != nil {
			t.Fatalf("put: %v", err)
		}
	})
	seam815AnswerRunner(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life || !me.Command.Contains(cmd) {
		t.Error("declining changed something")
	}
}

// The second condition: the game's first upkeep, with The Highland Runner
// as its owner's commander in the command zone. It is itself shuffled in.
func TestSeam815HighlandRunnerTriggersAtTheFirstUpkeepAsYourCommander(t *testing.T) {
	g := game.NewGame()
	var runnerID uuid.UUID
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if i == 0 {
			c := seam815HighlandRunnerCard(uuid.Nil, true)
			deck = append(deck, c)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	var owner *game.Player
	for _, p := range g.Seats {
		for _, c := range p.Command.Cards {
			if c.OracleID == seam815HighlandRunner {
				runnerID, owner = c.InstanceID, p
			}
		}
	}
	if owner == nil {
		t.Fatal("The Highland Runner is not in a command zone")
	}
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	seam815AnswerRunner(t, g, owner.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.Life != 20 {
			t.Errorf("%s life %d, want 20", p.Name, p.Life)
		}
	}
	if !owner.Library.Contains(runnerID) {
		t.Error("The Highland Runner was not shuffled into its owner's library")
	}
}

// Not at a later upkeep.
func TestSeam815HighlandRunnerIgnoresLaterUpkeeps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	c := seam815HighlandRunnerCard(me.ID, true)
	g.WithWriteLock(func() { me.Command.PushTop(c) })
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	if effectstest.LatestTriggerPromptFor(g, me.ID) != nil || len(g.Stack.Cards) != 0 {
		t.Error("The Highland Runner triggered at a later upkeep")
	}
}
