package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f114_cards_test.go — S82 GAP7 batch f114 (#6479): the cards
// built on seam S7-04, perpetual changes beyond a keyword.

const (
	f114HypnoticOracle   = "81754776-63ac-47a7-be94-6cfafcdbc3f4"
	f114ProvokeOracle    = "af069271-2806-489d-818c-565d57b10a26"
	f114KoboldOracle     = "0692f571-4031-4b4e-b812-01aa1e047645"
	f114MaceOracle       = "80b5d11d-1400-4ff9-a5df-ec2a74bb427a"
	f114MephitOracle     = "9dfd90a0-ae14-4424-96e1-8f6d317140b9"
	f114PatriarOracle    = "4246dd1b-3d02-4142-8496-61ae3da9ce68"
	f114SewerOracle      = "cae126bf-2664-46be-a636-eadb7376503b"
	f114UndersimpOracle  = "82ed1bd6-b56d-48e9-932e-78b29c030d63"
	f114FarewellOracle   = "7a09b886-bdfe-4951-9a9a-ec03be409eea"
	f114VladimirOracle   = "55fb7c1c-84da-4a64-8410-1d30ab3cc9cd"
	f114VladimirTypeLine = "Legendary Creature — Zombie Knight"
)

func TestF114EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f114HypnoticOracle: "Hypnotic Pattern", f114ProvokeOracle: "Incessant Provocation",
		f114KoboldOracle: "Kobold Warcaller", f114MaceOracle: "Mace of Disruption",
		f114MephitOracle: "Mephit's Enthusiasm", f114PatriarOracle: "Patriar's Humiliation",
		f114SewerOracle: "Sewer Plague", f114UndersimpOracle: "Undersimplify",
		f114FarewellOracle: "Valiant Farewell", f114VladimirOracle: "Vladimir and Godfrey",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- helpers -------------------------------------------------------------

func f114Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

func f114PT(t *testing.T, g *game.Game, id uuid.UUID) (int, int) {
	t.Helper()
	c, ok := f114Card(g, id)
	if !ok {
		t.Fatalf("card %s is gone", id)
	}
	return c.CurrentPower(), c.CurrentToughness()
}

func f114Move(t *testing.T, g *game.Game, from, to game.ZoneRef, id uuid.UUID) {
	t.Helper()
	if err := g.MoveCardByID(from, to, id); err != nil {
		t.Fatalf("move: %v", err)
	}
}

// f114CastCreature casts a plain 2/2 creature card from the active
// player's hand and returns its ID; it stays on the stack.
func f114CastCreature(t *testing.T, g *game.Game, name string) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func f114Boons(g *game.Game, p *game.Player) []game.Card {
	if p.Emblems == nil {
		return nil
	}
	return append([]game.Card(nil), p.Emblems.Cards...)
}

func f114Card2(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetCard, ID: id} }

// --- Hypnotic Pattern ----------------------------------------------------

// The first target perpetually gets -2/-0, the second only until end of
// turn; one creature may be both, and the perpetual half follows the
// card to its owner's hand.
func TestF114HypnoticPatternPerpetualAndUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Creature(g, opp.ID, "Hill Giant", "Creature — Giant", 3, 3)
	b := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	effectstest.CastCatalogSpell(t, g, "Hypnotic Pattern", "Instant", f114HypnoticOracle, []game.TargetRef{f114Card2(a), f114Card2(b)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := f114PT(t, g, a); p != 1 {
		t.Errorf("the perpetual target has power %d, want 1", p)
	}
	if p, _ := f114PT(t, g, b); p != 2 {
		t.Errorf("the until-end-of-turn target has power %d, want 2", p)
	}
	f114Move(t, g, game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, a)
	f114Move(t, g, game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, b)
	if p, _ := f114PT(t, g, a); p != 1 {
		t.Errorf("in a hand the perpetual target has power %d, want 1", p)
	}
	if p, _ := f114PT(t, g, b); p != 4 {
		t.Errorf("in a hand the until-end-of-turn target has power %d, want 4", p)
	}

	// One creature as both targets: -4/-0 now, -2/-0 for good.
	c := effectstest.B12Creature(g, opp.ID, "Hill Giant", "Creature — Giant", 5, 5)
	effectstest.CastCatalogSpell(t, g, "Hypnotic Pattern", "Instant", f114HypnoticOracle, []game.TargetRef{f114Card2(c), f114Card2(c)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := f114PT(t, g, c); p != 1 {
		t.Errorf("as both targets: power %d, want 1", p)
	}
	_ = me
	// Strict: a land is not a creature.
	land := effectstest.B12Permanent(g, opp.ID, "Plains", "Basic Land — Plains")
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Hypnotic Pattern", "Instant", f114HypnoticOracle, []game.TargetRef{f114Card2(land), f114Card2(c)}); err == nil {
		t.Error("Hypnotic Pattern targeted a land")
	}
}

// --- Incessant Provocation -----------------------------------------------

// Threaten, then the card perpetually has "attacks each combat if able":
// after control returns, and after it changes zones and comes back, it
// still has the requirement.
func TestF114IncessantProvocationPerpetualAttackRequirement(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	giant := effectstest.B12Creature(g, opp.ID, "Hill Giant", "Creature — Giant", 3, 3)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(giant) })
	effectstest.CastCatalogSpell(t, g, "Incessant Provocation", "Sorcery", f114ProvokeOracle, []game.TargetRef{f114Card2(giant)})
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := f114Card(g, giant)
	if c.Controller != me.ID || c.Tapped || !game.HasKeyword(&c, "haste") {
		t.Fatalf("threaten: controller %v (me %v), tapped %v, haste %v", c.Controller, me.ID, c.Tapped, game.HasKeyword(&c, "haste"))
	}
	if len(c.Effective().AttackRequirements) == 0 {
		t.Fatal("the creature has no attack requirement")
	}
	// CR 508.1d: it must attack this combat, so it is declared.
	effectstest.DeclareAttack(t, g, opp.ID, giant)
	effectstest.PassPriorityAroundTable(t, g)
	// Control ends with the turn; the requirement stays.
	effectstest.AdvanceToStepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats), game.StepUpkeep)
	c, _ = f114Card(g, giant)
	if c.Controller != opp.ID {
		t.Fatalf("after the turn: controller %v, want its owner", c.Controller)
	}
	if len(c.Effective().AttackRequirements) == 0 {
		t.Fatal("the requirement ended with the control change")
	}
	f114Move(t, g, game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, giant)
	f114Move(t, g, game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, giant)
	c, _ = f114Card(g, giant)
	if len(c.Effective().AttackRequirements) == 0 {
		t.Error("the perpetual attack requirement did not come back with the card")
	}
}

// --- Kobold Warcaller ----------------------------------------------------

// The chosen creature card in hand perpetually gains haste; a hand with no
// creature card asks nothing.
func TestF114KoboldWarcallerGivesAHandCreatureHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
	kobold := effectstest.PushCatalogPermanent(g, me.ID, "Kobold Warcaller", "Creature — Kobold", f114KoboldOracle, false)
	if err := g.ActivateCatalogAbility(me.ID, kobold, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate with no creature in hand: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Fatal("a prompt with no creature card in hand")
	}
	g.WithWriteLock(func() { _ = g.UntapTargetForEffect(kobold) })
	bear := effectstest.HandCard(me, "Grizzly Bears", "Creature — Bear")
	effectstest.HandCard(me, "Shock", "Instant")
	if err := g.ActivateCatalogAbility(me.ID, kobold, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no choose-cards prompt")
	}
	if len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != bear {
		t.Fatalf("offered %v, want only the creature card", pick.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := f114Card(g, bear)
	if !slices.Contains(c.Effective().Abilities, "haste") {
		t.Errorf("the card in hand has %v, want haste", c.Effective().Abilities)
	}
	// Tapped: it can't activate again.
	if err := g.ActivateCatalogAbility(me.ID, kobold, 0, game.ActivateAbilityParams{}); err == nil {
		t.Error("activated while tapped")
	}
}

// --- Mace of Disruption --------------------------------------------------

// +0/+2 and protection from Demons and Devils; an attack makes the
// equipped creature perpetually +1/+0 only when another creature you
// control or a creature card in your graveyard shares its name.
func TestF114MaceOfDisruption(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
		want  int
	}{
		{"no namesake", func(*game.Game, *game.Player) {}, 2},
		{"another creature you control", func(g *game.Game, me *game.Player) {
			effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
		}, 3},
		{"a creature card in your graveyard", func(g *game.Game, me *game.Player) {
			effectstest.PushGraveyardCardTyped(me, "Grizzly Bears", "Creature — Bear")
		}, 3},
		{"an opponent's creature", func(g *game.Game, me *game.Player) {
			effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Grizzly Bears", "Creature — Bear", 2, 2)
		}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
			mace := effectstest.PushCatalogPermanent(g, me.ID, "Mace of Disruption", "Artifact — Equipment", f114MaceOracle, false)
			effectstest.AttachForTest(t, g, mace, bear)
			tc.setup(g, me)
			c, _ := f114Card(g, bear)
			if c.Effective().Toughness != 4 {
				t.Fatalf("equipped toughness %d, want 4", c.Effective().Toughness)
			}
			if !slices.Contains(c.Effective().Abilities, "protection from Demons") || !slices.Contains(c.Effective().Abilities, "protection from Devils") {
				t.Fatalf("abilities %v", c.Effective().Abilities)
			}
			effectstest.DeclareAttack(t, g, opp.ID, bear)
			effectstest.PassPriorityAroundTable(t, g)
			if p, _ := f114PT(t, g, bear); p != tc.want {
				t.Errorf("power after the attack = %d, want %d", p, tc.want)
			}
			bc, _ := f114Card(g, bear)
			if dp, _ := bc.PerpetualPTDelta(); dp != tc.want-2 {
				t.Errorf("perpetual delta %d, want %d", dp, tc.want-2)
			}
		})
	}
}

// --- Mephit's Enthusiasm -------------------------------------------------

// Excess damage is noted on a one-time boon; the next creature spell
// perpetually gets +X/+0 and the boon is gone. No excess, no boon.
func TestF114MephitsEnthusiasmExcessBoon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	effectstest.CastCatalogSpell(t, g, "Mephit's Enthusiasm", "Sorcery", f114MephitOracle, []game.TargetRef{f114Card2(big)})
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f114Boons(g, me)); n != 0 {
		t.Fatalf("%d boons with no excess damage, want 0", n)
	}
	small := effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf", 1, 1)
	effectstest.CastCatalogSpell(t, g, "Mephit's Enthusiasm", "Sorcery", f114MephitOracle, []game.TargetRef{f114Card2(small)})
	effectstest.PassPriorityAroundTable(t, g)
	boons := f114Boons(g, me)
	if len(boons) != 1 || boons[0].ChosenNumber != 3 {
		t.Fatalf("boons %v, want one with the noted 3", boons)
	}
	if _, alive := effectstest.BattlefieldCard(g, small); alive {
		t.Error("the 1/1 survived 4 damage")
	}
	spell := f114CastCreature(t, g, "Grizzly Bears")
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f114PT(t, g, spell); p != 5 || tt != 2 {
		t.Errorf("the creature is %d/%d, want 5/2", p, tt)
	}
	if n := len(f114Boons(g, me)); n != 0 {
		t.Errorf("%d boons after the cast, want 0 (one-time)", n)
	}
	second := f114CastCreature(t, g, "Grizzly Bears")
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := f114PT(t, g, second); p != 2 {
		t.Errorf("the second creature has power %d, want 2", p)
	}
}

// --- Patriar's Humiliation -----------------------------------------------

// The creature loses all abilities for good, then takes damage equal to
// the number of creatures you control.
func TestF114PatriarsHumiliation(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	dragon := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Dragon", TypeLine: "Creature — Dragon",
		Power: 4, Toughness: 4, Keywords: []string{"flying", "indestructible"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.CastCatalogSpell(t, g, "Patriar's Humiliation", "Instant", f114PatriarOracle, []game.TargetRef{f114Card2(dragon)})
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, dragon)
	if !ok {
		t.Fatal("the 4/4 died to 2 damage")
	}
	if c.DamageMarked != 2 {
		t.Errorf("damage %d, want 2", c.DamageMarked)
	}
	if game.HasKeyword(&c, "flying") || !c.HasLostAllAbilities() {
		t.Errorf("abilities %v after the loss", c.Effective().Abilities)
	}
	f114Move(t, g, game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, dragon)
	f114Move(t, g, game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, dragon)
	c, _ = effectstest.BattlefieldCard(g, dragon)
	if game.HasKeyword(&c, "flying") {
		t.Error("the creature got flying back after a zone change")
	}

	// It loses indestructible first, so lethal damage kills it.
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wall := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Wall", TypeLine: "Creature — Wall",
		Power: 0, Toughness: 4, Keywords: []string{"indestructible"}, Owner: opp.ID, Controller: opp.ID})
	effectstest.CastCatalogSpell(t, g, "Patriar's Humiliation", "Instant", f114PatriarOracle, []game.TargetRef{f114Card2(wall)})
	effectstest.PassPriorityAroundTable(t, g)
	if _, alive := effectstest.BattlefieldCard(g, wall); alive {
		t.Error("an indestructible 0/4 survived 4 damage after losing all abilities")
	}
}

// --- Sewer Plague --------------------------------------------------------

// -2/-2 for good, and the granted upkeep trigger shrinks it a further
// -1/-1 each upkeep; only a creature an opponent controls.
func TestF114SewerPlague(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 5, 5)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Sewer Plague", "Instant", f114SewerOracle, []game.TargetRef{f114Card2(mine)}); err == nil {
		t.Error("Sewer Plague targeted a creature its caster controls")
	}
	theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	effectstest.CastCatalogSpell(t, g, "Sewer Plague", "Instant", f114SewerOracle, []game.TargetRef{f114Card2(theirs)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f114PT(t, g, theirs); p != 3 || tt != 3 {
		t.Fatalf("after the spell: %d/%d, want 3/3", p, tt)
	}
	effectstest.AdvanceToStepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats), game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f114PT(t, g, theirs); p != 2 || tt != 2 {
		t.Fatalf("after an upkeep: %d/%d, want 2/2", p, tt)
	}
	c, _ := f114Card(g, theirs)
	if dp, dt := c.PerpetualPTDelta(); dp != -3 || dt != -3 {
		t.Errorf("perpetual delta %d/%d, want -3/-3", dp, dt)
	}
	// A later "loses all abilities" takes the trigger but keeps the shrink.
	g.WithWriteLock(func() {
		_ = g.PerpetuallyModifyForEffect(theirs, "test", game.LoseAllAbilitiesMod())
	})
	effectstest.AdvanceToStepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats), game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f114PT(t, g, theirs); p != 2 || tt != 2 {
		t.Errorf("after the loss and another upkeep: %d/%d, want 2/2", p, tt)
	}
}

// --- Undersimplify -------------------------------------------------------

// A creature spell perpetually gets -2/-0 whether or not it is countered;
// a noncreature spell is only taxed.
func TestF114Undersimplify(t *testing.T) {
	for _, pay := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		effectstest.ToMainForCost(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		spell := f114CastCreature(t, g, "Grizzly Bears")
		effectstest.CastCatalogSpell(t, g, "Undersimplify", "Instant", f114UndersimpOracle, []game.TargetRef{f114Card2(spell)})
		if pay {
			effectstest.B06AddMana(me, "C", "C")
		}
		effectstest.PassUntilTaxed(t, g, me.ID)
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		c, _ := f114Card(g, spell)
		if dp, _ := c.PerpetualPTDelta(); dp != -2 {
			t.Errorf("pay=%v: perpetual delta %d, want -2", pay, dp)
		}
		_, resolved := effectstest.BattlefieldCard(g, spell)
		if resolved != pay {
			t.Errorf("pay=%v: resolved %v", pay, resolved)
		}
		if p, _ := f114PT(t, g, spell); p != 0 {
			t.Errorf("pay=%v: power %d, want 0", pay, p)
		}
	}
}

// --- Valiant Farewell ----------------------------------------------------

// +2/+0 now and a card; when the creature leaves this turn, a boon whose
// one trigger gives the next creature spell +2/+0 for good.
func TestF114ValiantFarewell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Valiant Farewell", "Instant", f114FarewellOracle, []game.TargetRef{f114Card2(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := f114PT(t, g, bear); p != 4 {
		t.Errorf("power %d, want 4", p)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d (drew one)", me.Hand.Size(), hand+1)
	}
	if n := len(f114Boons(g, me)); n != 0 {
		t.Fatalf("%d boons before the creature left", n)
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f114Boons(g, me)); n != 1 {
		t.Fatalf("%d boons after the creature left, want 1", n)
	}
	if g.Turn.Step != game.StepPrecombatMain && g.Turn.Step != game.StepPostcombatMain {
		effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	}
	spell := f114CastCreature(t, g, "Grizzly Bears")
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f114PT(t, g, spell); p != 4 || tt != 2 {
		t.Errorf("the next creature is %d/%d, want 4/2", p, tt)
	}
	if n := len(f114Boons(g, me)); n != 0 {
		t.Errorf("%d boons after the cast, want 0", n)
	}
}

// A creature that stays on the battlefield gives no boon.
func TestF114ValiantFarewellNoBoonIfItStays(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Valiant Farewell", "Instant", f114FarewellOracle, []game.TargetRef{f114Card2(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToStepOf(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats), game.StepUpkeep)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f114Boons(g, me)); n != 0 {
		t.Errorf("%d boons for a creature that left on a later turn, want 0", n)
	}
}

// --- Vladimir and Godfrey ------------------------------------------------

// Only with a 1/1 creature; it returns tapped and is a little bigger each
// time.
func TestF114VladimirAndGodfreyRejuvenation(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	vlad := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: vlad, Name: "Vladimir and Godfrey", TypeLine: f114VladimirTypeLine,
		ManaCost: "{2}{W}", Power: 3, Toughness: 2, OracleID: f114VladimirOracle, Owner: me.ID, Controller: me.ID})
	effectstest.B06AddMana(me, "W", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, vlad, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated without a 1/1 creature")
	}
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, vlad, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with only a 2/2")
	}
	effectstest.B12Creature(g, me.ID, "Squirrel", "Creature — Squirrel", 1, 1)
	if err := g.ActivateCatalogAbility(me.ID, vlad, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, vlad)
	if !ok || !c.Tapped {
		t.Fatalf("on the battlefield %v, tapped %v", ok, c.Tapped)
	}
	if p, tt := f114PT(t, g, vlad); p != 4 || tt != 3 {
		t.Errorf("returned as %d/%d, want 4/3", p, tt)
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(vlad) })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "W", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, vlad, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("second activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f114PT(t, g, vlad); p != 5 || tt != 4 {
		t.Errorf("returned again as %d/%d, want 5/4", p, tt)
	}
}
