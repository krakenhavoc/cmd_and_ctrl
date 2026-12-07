package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g006_cards_test.go — S82 GAP8 batches g006 to g008 (#6479): the
// cards of seam S8-02 (perpetual grants that work off the battlefield).

const (
	g006PainfulBondOracle = "99bf33b5-a980-4c26-a97c-93e920450e15"
	g006RotboarOracle     = "055e3ea0-266b-4ec6-b8fa-70a96d5e8581"
	g006OniOracle         = "af29d23a-4322-469b-bbf9-df97f0b57b67"
	g006WreckerOracle     = "eeaa9ed6-c3a4-44f9-aa1d-74f213e853f8"
	g006GnatOracle        = "673b732e-eddd-4086-b851-bca0a4e16eb3"
	g006ThiefOracle       = "c70b2c10-f567-4493-9ce6-768f7362ec96"
	g006MeltOracle        = "10f2ecec-1b81-4e8d-a2f9-2ef69934b786"
	g006TrapfinderOracle  = "33f2ee84-67b6-4b34-8306-93ee3ea55f76"
	g006PurgeOracle       = "4d84c88d-684b-4fe9-96fb-d5398516b667"
	g006TollkeeperOracle  = "c9f09081-220a-4ee7-a515-6c1422d006a1"
	g006ScrutinyOracle    = "522ece61-0cdd-47d8-ba74-2e5e31888f62"
	g006EaselOracle       = "7121d90d-e15d-4576-a1f9-58e0e3c01957"
	g006IndrisOracle      = "d14f7256-dfe3-47ce-bd1f-1e126dd00808"
)

// g006Built is every S8-02 card this branch registers, by name.
var g006Built = map[string]string{
	g006PainfulBondOracle: "Painful Bond", g006RotboarOracle: "Putrefying Rotboar",
	g006OniOracle: "Consuming Oni", g006WreckerOracle: "Wagon Wrecker",
	g006GnatOracle: "Skullpiercer Gnat", g006ThiefOracle: "Wingbright Thief",
	g006MeltOracle: "Melt Through", g006TrapfinderOracle: "Goblin Trapfinder",
	g006PurgeOracle: "Divine Purge", g006TollkeeperOracle: "Boareskyr Tollkeeper",
	g006ScrutinyOracle: "Scrutiny of the Guildpact", g006EaselOracle: "Inspiring Easel",
	g006IndrisOracle: "Indris, the Hydrostatic Surge",
}

func TestG006EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range g006Built {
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

// --- helpers ----------------------------------------------------------------------

func g006Hand(p *game.Player, name, typeLine, cost string) uuid.UUID {
	return f129Card(p, name, typeLine, cost, 2, 2)
}

func g006Grants(g *game.Game, id uuid.UUID) int {
	n := 0
	for _, p := range f129Find(g, id).Perpetual {
		if p.Mod.Kind == game.ModGrantAbilities {
			n++
		}
	}
	return n
}

func g006FillLibrary(p *game.Player, n int) {
	for i := 0; i < n; i++ {
		p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", ManaCost: "{5}", Owner: p.ID, Controller: p.ID})
	}
}

// g006CastAndResolve casts a card from its owner's hand and passes until the
// stack is empty.
func g006CastAndResolve(t *testing.T, g *game.Game, caster, id uuid.UUID) {
	t.Helper()
	if err := g.CastSpell(caster, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// --- the cast-trigger family --------------------------------------------------------

func TestG006PainfulBondDrawsThenTaxesCheapNonlandCards(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	g006FillLibrary(me, 2)
	cheap := g006Hand(me, "Cheap", "Instant", "{0}")
	dear := g006Hand(me, "Dear", "Instant", "{2}{U}{U}")
	land := g006Hand(me, "Land", "Land", "")
	effectstest.CastCatalogSpell(t, g, "Painful Bond", "Instant", g006PainfulBondOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 5 {
		t.Errorf("hand %d, want 5 (three plus two drawn)", me.Hand.Size())
	}
	if g006Grants(g, cheap) != 1 || g006Grants(g, dear) != 0 || g006Grants(g, land) != 0 {
		t.Fatalf("grants: cheap %d, dear %d, land %d; want 1, 0, 0", g006Grants(g, cheap), g006Grants(g, dear), g006Grants(g, land))
	}
	for _, c := range me.Hand.Cards {
		if c.Name == "Filler" && g006Grants(g, c.InstanceID) != 0 {
			t.Error("a drawn card with mana value 5 gained the trigger")
		}
	}
	life := me.Life
	g006CastAndResolve(t, g, me.ID, cheap)
	if me.Life != life-1 {
		t.Errorf("casting the card cost %d life, want 1", life-me.Life)
	}
}

func TestG006RotboarTaxesTheDefendingPlayersHandWhenABoarAttacks(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	boar := effectstest.PushCatalogPermanent(g, me.ID, "Putrefying Rotboar", "Creature — Elemental Boar", g006RotboarOracle, false)
	spell := g006Hand(opp, "Their Spell", "Instant", "{0}")
	land := g006Hand(opp, "Their Land", "Land", "")
	mine := g006Hand(me, "My Spell", "Instant", "{0}")
	effectstest.DeclareAttack(t, g, opp.ID, boar)
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, spell) != 1 || g006Grants(g, land) != 0 || g006Grants(g, mine) != 0 {
		t.Fatalf("grants: their spell %d, their land %d, mine %d; want 1, 0, 0", g006Grants(g, spell), g006Grants(g, land), g006Grants(g, mine))
	}
	life := opp.Life
	if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("opponent casts: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("the opponent lost %d life casting it, want 1", life-opp.Life)
	}
}

func TestG006RotboarIgnoresANonBoarAttacker(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Putrefying Rotboar", "Creature — Elemental Boar", g006RotboarOracle, true)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	spell := g006Hand(opp, "Their Spell", "Instant", "{0}")
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, spell) != 0 {
		t.Error("a Bear's attack taxed the defending hand")
	}
}

func TestG006OniTaxesOneRandomNonlandCardAtYourEndStep(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Consuming Oni", "Creature — Ogre Demon", g006OniOracle, false)
	a := g006Hand(me, "A", "Instant", "{0}")
	b := g006Hand(me, "B", "Instant", "{0}")
	land := g006Hand(me, "Land", "Land", "")
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, land) != 0 || g006Grants(g, a)+g006Grants(g, b) != 1 {
		t.Fatalf("grants: a %d, b %d, land %d; want one nonland card", g006Grants(g, a), g006Grants(g, b), g006Grants(g, land))
	}
}

func TestG006WreckerAndGnatTaxTheDamagedPlayersHand(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	wrecker := effectstest.PushCatalogPermanent(g, me.ID, "Wagon Wrecker", "Creature — Ogre Mercenary", g006WreckerOracle, false)
	gnat := effectstest.PushCatalogPermanent(g, me.ID, "Skullpiercer Gnat", "Creature — Phyrexian Insect", g006GnatOracle, false)
	spell := g006Hand(opp, "Their Spell", "Instant", "{0}")
	g006Hand(opp, "Their Land", "Land", "")
	effectstest.DealCombatDamageToPlayer(g, wrecker, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DealCombatDamageToPlayer(g, gnat, opp.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, spell) != 2 {
		t.Fatalf("the only nonland card has %d grants, want 2", g006Grants(g, spell))
	}
	life, poison := opp.Life, opp.Counters[game.CounterPoison]
	if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("opponent casts: %v", err)
	}
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("the opponent lost %d life, want 2", life-opp.Life)
	}
	if opp.Counters[game.CounterPoison] != poison+1 {
		t.Errorf("the opponent has %d poison counters, want %d", opp.Counters[game.CounterPoison], poison+1)
	}
}

func TestG006ThiefRevealsAndGivesTheOpponentsCardAGiftForItsCaster(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	g006FillLibrary(me, 2)
	g006FillLibrary(opp, 2)
	spell := g006Hand(opp, "Their Spell", "Instant", "{0}")
	land := g006Hand(opp, "Their Land", "Land", "")
	id := effectstest.CastCatalogSpell(t, g, "Wingbright Thief", "Enchantment Creature — Bird Glimmer", g006ThiefOracle, nil)
	_ = id
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if pick := effectstest.ChooseCardsChoiceFor(g, me.ID); pick == nil {
		t.Fatal("no pick")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, spell) != 1 || g006Grants(g, land) != 0 {
		t.Fatalf("grants: spell %d, land %d", g006Grants(g, spell), g006Grants(g, land))
	}
	myLife, myHand := me.Life, me.Hand.Size()
	if err := g.CastSpell(opp.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("opponent casts: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife+3 || me.Hand.Size() != myHand+1 {
		t.Errorf("I have %d life and %d cards, want %d and %d (the caster's opponent)", me.Life, me.Hand.Size(), myLife+3, myHand+1)
	}
}

// --- Melt Through, Goblin Trapfinder, Divine Purge, Boareskyr Tollkeeper ------------

func TestG006MeltThroughKeepsDamageOnTheCreature(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	ogre := effectstest.PushVanillaCreature(g, opp.ID, "Ogre", 4, 4)
	effectstest.CastCatalogSpell(t, g, "Melt Through", "Instant", g006MeltOracle, []game.TargetRef{{Kind: game.TargetCard, ID: ogre}})
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, ogre) != 1 {
		t.Fatal("the creature did not gain the ability")
	}
	effectstest.EndTheTurn(t, g)
	if c, _ := effectstest.BattlefieldCard(g, ogre); c.DamageMarked != 2 {
		t.Errorf("after cleanup the creature has %d damage, want 2", c.DamageMarked)
	}
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Melt Through", "Instant", g006MeltOracle, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("a player took %d, want 2", life-opp.Life)
	}
	_ = me
}

func TestG006TrapfinderSeeksACheapCreatureWithItsThreeGifts(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	cheap := game.Card{InstanceID: uuid.New(), Name: "Cheap", TypeLine: "Creature — Bear", ManaCost: "{2}{R}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID}
	me.Library.PushTop(cheap)
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Dear", TypeLine: "Creature — Bear", ManaCost: "{4}", Owner: me.ID, Controller: me.ID})
	trap := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Trapfinder", "Creature — Goblin", g006TrapfinderOracle, false)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(trap); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(cheap.InstanceID) {
		t.Fatal("the cheap creature was not sought")
	}
	if got := g005Price(t, g, me, cheap.InstanceID); got != 2 {
		t.Errorf("it costs %d, want 2", got)
	}
	effectstest.AdvanceToMainOf(t, g, indexOfSeat(g, me.ID))
	effectstest.B06AddMana(me, "R", "C")
	g006CastAndResolve(t, g, me.ID, cheap.InstanceID)
	if !effectstest.HasKeywordOnBattlefield(t, g, cheap.InstanceID, "haste") {
		t.Error("it has no haste")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if _, on := effectstest.BattlefieldCard(g, cheap.InstanceID); on {
		t.Error("it was not sacrificed at the end step")
	}
}

func TestG006DivinePurgeExilesCheapArtifactsAndCreaturesWithAPlayableTax(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	small := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Small", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	big := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Big", TypeLine: "Creature — Giant", ManaCost: "{4}{G}", Power: 5, Toughness: 5})
	rock := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{2}"})
	effectstest.CastCatalogSpell(t, g, "Divine Purge", "Sorcery", g006PurgeOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(small) || !g.Exile.Contains(rock) || g.Exile.Contains(big) {
		t.Fatalf("exile: small %v, rock %v, big %v", g.Exile.Contains(small), g.Exile.Contains(rock), g.Exile.Contains(big))
	}
	// I may play my own card; it costs {2} more and enters tapped.
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	if err := g.CastSpell(me.ID, rock, game.CastSpellParams{FromZone: "exile"}); err != nil {
		t.Fatalf("cast from exile: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, on := effectstest.BattlefieldCard(g, rock)
	if !on || !c.Tapped {
		t.Errorf("the artifact is on the battlefield %v, tapped %v; want both", on, c.Tapped)
	}
	// The opponent's card is theirs to play, not mine.
	if err := g.CastSpell(me.ID, small, game.CastSpellParams{FromZone: "exile", Strict: true}); err == nil {
		t.Error("I cast the opponent's exiled card")
	}
}

func TestG006TollkeeperMakesTheChosenCardEnterTapped(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	land := g006Hand(opp, "Their Land", "Land — Forest", "")
	spell := g006Hand(opp, "Their Spell", "Instant", "{0}")
	effectstest.CastCatalogSpell(t, g, "Boareskyr Tollkeeper", "Creature — Orc Knight", g006TollkeeperOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no pick")
	}
	for _, id := range pick.ChooseCards {
		if id == spell {
			t.Error("an instant was offered")
		}
	}
	effectstest.AnswerChooseCards(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if g006Grants(g, land) != 1 {
		t.Fatal("the land did not gain the ability")
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, land); err != nil {
		t.Fatal(err)
	}
	if c, _ := effectstest.BattlefieldCard(g, land); !c.Tapped {
		t.Error("the land entered untapped")
	}
}

// --- Scrutiny of the Guildpact, Inspiring Easel, Indris ----------------------------

func TestG006ScrutinyIncorporatesWhiteAndMakesADetectiveOnCast(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := g006Hand(me, "Bear", "Creature — Bear", "{G}")
	effectstest.CastAndResolveCreature(t, g, "Scrutiny of the Guildpact", "Enchantment", g006ScrutinyOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f129Find(g, bear).CurrentManaCost(); got != "{W}{G}" && got != "{G}{W}" {
		t.Errorf("mana cost %q, want {G} and {W}", got)
	}
	effectstest.B06AddMana(me, "G", "W")
	g006CastAndResolve(t, g, me.ID, bear)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Detective"); n != 1 {
		t.Errorf("%d Detectives, want 1", n)
	}
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Effective().Power != 3 {
		t.Errorf("the now multicolored Bear has power %d, want 3", c.Effective().Power)
	}
}

func TestG006EaselGivesAnInstantACopyOnCast(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	easel := effectstest.PushCatalogPermanent(g, me.ID, "Inspiring Easel", "Artifact", g006EaselOracle, false)
	shock := g006Hand(me, "Ping", "Instant", "{0}")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == shock {
				me.Hand.Cards[i].OracleID = "4457ed35-7c10-48c8-9776-456485fdf070" // Lightning Bolt
				me.Hand.Cards[i].Name = "Lightning Bolt"
			}
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, easel, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, shock)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f129Find(g, shock).CurrentManaCost(); got != "{U}{R}" && got != "{R}{U}" {
		t.Errorf("mana cost %q, want {U}{R}", got)
	}
	effectstest.B06AddMana(me, "U", "R")
	life := opp.Life
	if err := g.CastSpell(me.ID, shock, game.CastSpellParams{Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	for i := 0; i < 16 && g.Stack.Size() > 0; i++ {
		effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
		_ = g.PassPriority()
	}
	if opp.Life != life-6 {
		t.Errorf("the Bolt and its copy dealt %d, want 6", life-opp.Life)
	}
}

func TestG006IndrisConjuresFourBoltsWithStorm(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	before := me.Library.Size()
	effectstest.CastAndResolveCreature(t, g, "Indris, the Hydrostatic Surge", "Legendary Creature — Otter Incarnation", g006IndrisOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Library.Size() != before+4 {
		t.Fatalf("library %d, want %d", me.Library.Size(), before+4)
	}
	n := 0
	for _, c := range me.Library.Cards {
		if c.Name == "Lightning Bolt" && g006Grants(g, c.InstanceID) == 1 {
			n++
		}
	}
	if n != 4 {
		t.Errorf("%d Bolts gained storm, want 4", n)
	}
}
