package testsru

import (
	"github.com/google/uuid"

	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f177_cards_test.go — S82 GAP7 batch f177 (#6479): Un rule-bending
// one-offs.

const f177DeathRay = "741bddca-4b1f-48dd-b7f4-56984c2360f7"

func TestF177DeathRayRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, f177DeathRay, "Super-Duper Death Ray")
}

// 4 damage to a 2/2: 2 is lethal, the other 2 trample over to its controller.
func TestF177DeathRayTramplesExcessToControllerAndNoMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	victim := effectstest.BlbB1Push(g, opp.ID, "Small Bear", "Creature — Bear", "", 2, 2)
	before := opp.Life
	effectstest.CastCatalogSpell(t, g, "Super-Duper Death Ray", "Instant", f177DeathRay, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the 2/2 survived")
	}
	if opp.Life != before-2 {
		t.Errorf("controller life %d -> %d, want -2 (the excess)", before, opp.Life)
	}
	_ = me
}

// A 5/5 takes all 4 and its controller none.
func TestF177DeathRayBigCreatureTakesAllOfIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	_, opp, _ := effectstest.BlbB1Seats(g)
	victim := effectstest.BlbB1Push(g, opp.ID, "Big Bear", "Creature — Bear", "", 5, 5)
	before := opp.Life
	effectstest.CastCatalogSpell(t, g, "Super-Duper Death Ray", "Instant", f177DeathRay, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(victim) {
		t.Error("a 5/5 died to 4 damage")
	}
	if opp.Life != before {
		t.Errorf("controller life %d -> %d, want unchanged", before, opp.Life)
	}
}

const f177Claire = "0705575a-1e25-40ec-af31-4795433c0cb1"

func TestF177ClaireRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, f177Claire, "Claire D'Loon, Joy Sculptor")
}

func f177Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	if z := g.FindCardZoneForEffect(id); z != nil {
		return z.Kind
	}
	return ""
}

func f177Die(t *testing.T, g *game.Game, owner, id uuid.UUID) {
	t.Helper()
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: owner}, id); err != nil {
		t.Fatalf("move: %v", err)
	}
	g.RunStateChecksForTest()
}

// Without Claire a dead token ceases to exist (CR 704.5d).
func TestF177ATokenCeasesToExistWithoutClaire(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _, _ := effectstest.BlbB1Seats(g)
	tok := effectstest.B32Token(g, me.ID, "Soldier", 1, 1)
	f177Die(t, g, me.ID, tok)
	if z := f177Zone(g, tok); z != "" {
		t.Errorf("the token is in %s, want gone", z)
	}
}

// Claire entering makes the controller's tokens cards that stay after they
// die, and her ability puts one back onto the battlefield as a token again.
func TestF177ClaireKeepsTokensAndReturnsOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	effectstest.CastCatalogSpell(t, g, "Claire D'Loon, Joy Sculptor", "Legendary Creature — Human Performer", f177Claire, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.TokensAreCards {
		t.Fatal("Claire entering did not set the flag")
	}
	// The cast Claire is summoning sick: swap her for a ready copy, which
	// runs the ability. Her flag on the player stays.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneExile}, effectstest.FindBattlefieldByName(g, "Claire D'Loon, Joy Sculptor")); err != nil {
		t.Fatalf("move: %v", err)
	}
	claire := effectstest.PushCatalogPermanent(g, me.ID, "Claire D'Loon, Joy Sculptor", "Legendary Creature — Human Performer", f177Claire, false)
	mine := effectstest.B32Token(g, me.ID, "Soldier", 1, 1)
	theirs := effectstest.B32Token(g, opp.ID, "Soldier", 1, 1)
	f177Die(t, g, me.ID, mine)
	f177Die(t, g, opp.ID, theirs)
	if z := f177Zone(g, mine); z != game.ZoneGraveyard {
		t.Fatalf("my token is in %q, want the graveyard", z)
	}
	if c, _ := g.LookupCardForEffect(mine); c.IsToken() || !c.TokenCard {
		t.Errorf("a token in the graveyard should read as a card (IsToken=%v TokenCard=%v)", c.IsToken(), c.TokenCard)
	}
	if z := f177Zone(g, theirs); z != "" {
		t.Errorf("an opponent's token is in %s, want gone: Claire only covers tokens you own", z)
	}

	effectstest.AdvanceToMain(t, g)
	effectstest.Acrb1AddMana(t, g, me.ID, "{C}{W}{U}")
	if err := g.ActivateCatalogAbility(me.ID, claire, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, mine)
	if !g.Battlefield.Contains(mine) {
		t.Fatal("the token did not come back onto the battlefield")
	}
	if c, _ := g.LookupCardForEffect(mine); !c.IsToken() {
		t.Error("a token card on the battlefield is a token again")
	}
}

const f177AWOL = "3bf1ddcd-efde-4888-92f6-718be495b799"

func TestF177AWOLRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, f177AWOL, "AWOL")
}

// AWOL exiles an attacking creature and then it is in no zone at all.
func TestF177AWOLTakesAnAttackerOutOfTheGameForever(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Giant", 5, 5)
	idle := effectstest.B12Creature(g, me.ID, "Idle", "Creature — Giant", 5, 5)
	effectstest.DeclareAttack(t, g, them.ID, attacker)
	spell := game.Card{InstanceID: uuid.New(), OracleID: f177AWOL, Name: "AWOL", TypeLine: "Instant", ManaCost: "{2}{W}", Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(spell)
	if err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(idle)}); err == nil {
		t.Error("a creature that is not attacking was accepted as AWOL's target")
	}
	effectstest.Acrb1AddMana(t, g, me.ID, "{C}{C}{W}")
	if err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(attacker)}); err != nil {
		t.Fatalf("cast AWOL: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, attacker) {
		t.Error("the attacker is still on the battlefield")
	}
	if z := f177Zone(g, attacker); z != "" {
		t.Errorf("the attacker is in %s, want no zone at all", z)
	}
}
