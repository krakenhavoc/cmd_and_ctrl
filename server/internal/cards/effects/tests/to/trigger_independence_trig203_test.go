package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_trig203_test.go — rows of trig201's audit (#10346)
// that trig202 left, where the order can't matter but the batch asked
// because the row was a closure the trigger-order check couldn't read.
// Each now declares a step, and each position below plays the default
// (unasked) game against both forced orders.

// t203Library puts cards on top of p's library, the last one on top.
func t203Library(p *game.Player, cards ...game.Card) {
	for _, c := range cards {
		c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
		p.Library.PushTop(c)
	}
}

// t203Attack is an act that attacks the opponent with the named
// permanents of mine.
func t203Attack(names ...string) func(t *testing.T, g *game.Game, me, opp *game.Player) {
	return func(t *testing.T, g *game.Game, me, opp *game.Player) {
		t.Helper()
		var ids []uuid.UUID
		for _, n := range names {
			id, ok := effectstest.B43BattlefieldByName(g, n)
			if !ok {
				t.Fatalf("%s is not on the battlefield", n)
			}
			ids = append(ids, id)
		}
		effectstest.DeclareAttack(t, g, opp.ID, ids...)
	}
}

// --- Six (row 9) ------------------------------------------------------

func TestSixRowDeclaresItsMill(t *testing.T) {
	r := t10126Row(t, "Six", game.FootprintMillMayTakeToHand)
	if len(r.Footprint) == 1 && r.Footprint[0].N != 3 {
		t.Errorf("Six mills %d, want 3", r.Footprint[0].N)
	}
}

// t203SixBoard is Six and partner on my battlefield, with a land among the
// three cards Six mills.
func t203SixBoard(partner, partnerType string, power, toughness int) t10126Board {
	return t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Six", "Legendary Creature — Treefolk", "{2}{G}", 2, 4)
			t10126Push(g, me, partner, partnerType, "", power, toughness)
			t203Library(me, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2},
				game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
				game.Card{Name: "Island", TypeLine: "Basic Land — Island"},
				game.Card{Name: "Llanowar Elves", TypeLine: "Creature — Elf Druid", ManaCost: "{G}", Power: 1, Toughness: 1})
		},
		act: t203Attack("Six", partner),
	}
}

// 201301 T7 and T10 put Six's attack beside Meren of Clan Nel Toth's
// experience counter. A trigger that touches neither my library, my hand
// nor my graveyard gives the same game in both orders: Herald of Faith's
// "you gain 2 life" is the attack-step shape of that batch.
func TestSixsMillBesideALifeGainDoesNotAsk(t *testing.T) {
	b := t203SixBoard("Herald of Faith", "Creature — Angel", 3, 2)
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
	_, final := t10126Play(t, b, "")
	if !strings.Contains(final, "Forest") && !strings.Contains(final, "Island") {
		t.Errorf("Six took no land:\n%s", final)
	}
}

// A scry of the library Six mills shows: which three cards are milled
// depends on whether the scry went first. The batch still asks.
func TestSixsMillBesideAScryOfItsLibraryStillAsks(t *testing.T) {
	t10126Asks(t, t203SixBoard("Spined Megalodon", "Creature — Shark", 5, 7))
}

// --- Meren of Clan Nel Toth beside Whip of Erebos (row 10) ------------

func TestMerensExperienceRowSeesOnlyDeaths(t *testing.T) {
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Meren of Clan Nel Toth")) {
		if r.LeaveWatch.Creature && !r.LeaveWatch.DiesOnly {
			t.Errorf("Meren's row %q watches every creature leaving, want only deaths", r.Key)
		}
	}
}

// t203MerenEndStep is Meren with a creature card in my graveyard, and a
// creature returned at sorcery speed whose end-step leave end does: Whip
// of Erebos' exile (whip) or a sacrifice (Sneak Attack's body).
func t203MerenEndStep(whip bool) t10126Board {
	return t10126Board{
		setup: func(t *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Meren of Clan Nel Toth", "Legendary Creature — Human Shaman", "{2}{B}{G}", 3, 4)
			effectstest.SeedGraveyardCreature(me, "Grizzly Bears", "{1}{G}")
			if !whip {
				scheduleObjectAtEndStep(g, me.ID, "Sneak Attack — sacrifice the creature", effects.StdB66MeekAttackSacrifice, effectstest.PushBattlefieldCreature(g, me.ID), game.EffectParams{})
				return
			}
			w := t10126Push(g, me, "Whip of Erebos", "Legendary Enchantment Artifact", "{2}{B}{B}", 0, 0)
			dead := effectstest.SeedGraveyardCreature(me, "Giant", "{4}{B}")
			effectstest.B06AddMana(me, "B", "B", "C", "C")
			if err := g.ActivateCatalogAbility(me.ID, w, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: dead}}}); err != nil {
				t.Fatalf("activate Whip: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
		},
		act: func(t *testing.T, g *game.Game, _, _ *game.Player) { effectstest.AdvanceTo(t, g, game.StepEnd) },
	}
}

// 201301 T9 and T11: Meren's end-step return goes on the stack beside
// Whip of Erebos' exile of the creature it returned. Meren's target is in
// my graveyard and Whip's on the battlefield, and an exile is no death,
// so Meren's experience row sees nothing: both orders give the same game.
func TestMerenBesideWhipsExileDoesNotAsk(t *testing.T) {
	b := t203MerenEndStep(true)
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}

// A sacrifice is a death: Meren's experience counter comes partway through
// the batch, and whether her return reads it depends on the order. The
// batch still asks.
func TestMerenBesideAnEndStepSacrificeStillAsks(t *testing.T) {
	why, _ := t10126Why(t, t203MerenEndStep(false))
	if why == "" {
		t.Error("no trigger-order prompt opened beside a sacrifice")
	}
}

// --- Dragonborn Champion beside Aurelia, the Law Above (row 12) --------

// TestDamageAtLeastRowsMatchOnlyTheirAmount holds every catalog row that
// declares DamageWatch.AtLeast to it: one damage event of one less, from a
// permanent of its controller's to an opponent or a creature, combat or
// not, never matches. At least one row matches the amount itself.
func TestDamageAtLeastRowsMatchOnlyTheirAmount(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	dealer := effectstest.PushCatalogPermanent(g, me.ID, "Dealer", "Creature — Giant", "", false)
	victim := effectstest.PushCatalogPermanent(g, opp.ID, "Bystander", "Creature — Human", "", false)
	seen, matched := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			n := r.DamageWatch.AtLeast
			if n <= 0 {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: a damage watch with no AppliesTo matches everything", key, i)
				continue
			}
			self := effectstest.PushCatalogPermanent(g, me.ID, key, "Creature — Dragon", key, false)
			card, _ := g.LookupCardForEffect(self)
			applies := func(source, target uuid.UUID, amount int, combat bool) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventDealDamage, Source: source, Target: target,
						Actor: me.ID, Amount: amount, Combat: combat}, &card, game.Characteristic{}, g)
				})
				return out
			}
			for _, source := range []uuid.UUID{dealer, self} {
				for _, target := range []uuid.UUID{opp.ID, victim, me.ID} {
					for _, combat := range []bool{false, true} {
						if applies(source, target, n-1, combat) {
							t.Errorf("%s row %d declares AtLeast %d but matches %d damage (combat %v)", key, i, n, n-1, combat)
						}
						if applies(source, target, n, combat) {
							matched++
						}
					}
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("no catalog row declares DamageWatch.AtLeast, want Dragonborn Champion's")
	}
	if matched == 0 {
		t.Fatal("no AtLeast row matched its own amount: the probe's events are wrong")
	}
}

// t203AureliaSwing is Aurelia, the Law Above attacking with four Bears,
// with Dragonborn Champion at home and extra on the board too.
func t203AureliaSwing(extra func(g *game.Game, me *game.Player)) t10126Board {
	return t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Aurelia, the Law Above", "Legendary Creature — Angel", "{3}{R}{W}", 4, 4)
			t10126Push(g, me, "Dragonborn Champion", "Creature — Dragon Warrior", "{2}{R}{G}", 5, 3)
			for _, n := range []string{"Bear A", "Bear B", "Bear C", "Bear D"} {
				effectstest.ApcB1Push(g, me.ID, n, "Creature — Bear", "", "", 2, 2)
			}
			t203Library(me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"}, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
			if extra != nil {
				extra(g, me)
			}
		},
		act: t203Attack("Aurelia, the Law Above", "Bear A", "Bear B", "Bear C", "Bear D"),
	}
}

func TestDragonbornChampionDeclaresItsAmount(t *testing.T) {
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Dragonborn Champion")) {
		if r.DamageWatch.AtLeast != 5 {
			t.Errorf("Dragonborn Champion's row %q sees damage of at least %d, want 5", r.Key, r.DamageWatch.AtLeast)
		}
	}
}

// 201107 T10: Aurelia's draw and her 3 damage to each opponent, with my
// Dragonborn Champion watching for 5 or more. 3 damage can't trigger it,
// so both orders give the same game.
func TestAureliasDamageBesideDragonbornChampionDoesNotAsk(t *testing.T) {
	b := t203AureliaSwing(nil)
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}

// Torbran, Thane of Red Fell makes each of Aurelia's 3 damage 5, which
// Dragonborn Champion sees: it then draws partway through the batch, and
// the batch still asks.
func TestAureliasDamageUnderTorbranBesideDragonbornChampionStillAsks(t *testing.T) {
	why, _ := t10126Why(t, t203AureliaSwing(func(g *game.Game, me *game.Player) {
		t10126Push(g, me, "Torbran, Thane of Red Fell", "Legendary Creature — Dwarf Noble", "{1}{R}{R}{R}", 2, 4)
	}))
	if !strings.Contains(why, "Dragonborn Champion") {
		t.Errorf("asked %q, want Dragonborn Champion named", why)
	}
}

// --- Tribute to the World Tree (row 2) ----------------------------------

func TestTributeToTheWorldTreeRowDeclaresItsBranches(t *testing.T) {
	r := t10126Row(t, "Tribute to the World Tree", game.FootprintCondition, game.FootprintDraw, game.FootprintCounterOnSubject)
	if len(r.Footprint) == 3 && (r.Footprint[0].Cond != game.FootprintCondEnteredPower || r.Footprint[0].N != 3) {
		t.Errorf("Tribute's condition is %q at %d, want the entered power at 3", r.Footprint[0].Cond, r.Footprint[0].N)
	}
}

// t203Tribute is Tribute to the World Tree and partner on my battlefield,
// a library to draw from, and act casting entering.
func t203Tribute(partner, partnerType string, entering game.Card) t10126Board {
	return t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Tribute to the World Tree", "Enchantment", "{1}{G}", 0, 0)
			t10126Push(g, me, partner, partnerType, "", 2, 2)
			t203Library(me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"}, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
				game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t10126Cast(t, g, me, entering) },
	}
}

// 201203 T8: a 4/4 enters under Tribute to the World Tree and Elemental
// Bond. Both draw a card from my library, and nothing in the batch changes
// the creature's power, so both orders give the same game.
func TestTributeBesideElementalBondDoesNotAsk(t *testing.T) {
	b := t203Tribute("Elemental Bond", "Enchantment",
		game.Card{Name: "Spined Wurm", TypeLine: "Creature — Wurm", ManaCost: "{4}{G}", Power: 5, Toughness: 4, Colors: []string{"G"}})
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}

// Beside a +1/+1 counter on the creature that entered, the order shows: a
// 2/2 that Tribute reads after Cathars' Crusade's counter is a 3/3 and
// draws. The batch still asks.
func TestTributeBesideACounterOnTheEnteredStillAsks(t *testing.T) {
	t10126Asks(t, t203Tribute("Cathars' Crusade", "Enchantment",
		game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Colors: []string{"G"}}))
}

// --- Liesa, Forgotten Archangel (row 7) --------------------------------

func TestLiesasReplacementSeesOnlyDeaths(t *testing.T) {
	d := effects.Defs[effectstest.OracleByName("Liesa, Forgotten Archangel")]
	if d == nil || len(d.Replacements) != 1 || !d.Replacements[0].DiesOnly {
		t.Fatal("Liesa's replacement doesn't declare DiesOnly")
	}
}

// 201200 T9 and 201205 T8: draws and token makers under Liesa, Forgotten
// Archangel. Her replacement exiles an opponent's creature that would die,
// and nothing in the batch can kill one, so both orders give the same
// game: here Avenger of Zendikar's Plants beside Elemental Bond's draw.
func TestTokensAndADrawBesideLiesaDoNotAsk(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Liesa, Forgotten Archangel", "Legendary Creature — Angel", "{2}{W}{W}{B}", 4, 5)
			t10126Push(g, me, "Elemental Bond", "Enchantment", "{2}{G}", 0, 0)
			effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
			effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
			t203Library(me, game.Card{Name: "Island", TypeLine: "Basic Land — Island"}, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Cast(t, g, me, game.Card{Name: "Avenger of Zendikar", TypeLine: "Creature — Elemental", ManaCost: "{5}{G}{G}", Power: 5, Toughness: 5, Colors: []string{"G"}})
		},
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}

// A sacrifice is a death: beside my end-step sacrifice of a creature of
// mine, under Liesa, the batch still asks.
func TestASacrificeBesideLiesaStillAsks(t *testing.T) {
	b := t203MerenEndStep(false)
	setup := b.setup
	b.setup = func(t *testing.T, g *game.Game, me, opp *game.Player) {
		setup(t, g, me, opp)
		t10126Push(g, me, "Liesa, Forgotten Archangel", "Legendary Creature — Angel", "{2}{W}{W}{B}", 4, 5)
	}
	if why, _ := t10126Why(t, b); why == "" {
		t.Error("no trigger-order prompt opened beside a sacrifice under Liesa")
	}
}
