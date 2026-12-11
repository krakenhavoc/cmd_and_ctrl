package testsp

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// printed_ability_part_test.go — S82 GAP12 (#6479): the printed-ability
// grouping (game.PrintedAbilitiesOf) read off real catalog cards, and one
// printed ability lent whole to a token as part of its text
// (game.PrintedAbilityPart), played through the engine.

const (
	paDiregrafOracle = "70de24d9-c585-4bf6-ac2c-c5b4b7aa298c"
	paDiregrafText   = "Deathtouch\nOther Zombie creatures you control get +1/+1.\nWhenever another Zombie you control dies, target opponent loses 1 life."
	paZombieType     = "Creature — Zombie"
)

// paTable is a main-phase game whose card database knows Diregraf
// Captain's text, with the Captain in the active seat's hand.
func paTable(t *testing.T) (*game.Game, *game.Player, *game.Player, game.Card) {
	t.Helper()
	effectstest.InstallRulesTexts(t, map[string]string{paDiregrafOracle: paDiregrafText})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	captain := game.Card{InstanceID: uuid.New(), Name: "Diregraf Captain", TypeLine: "Creature — Zombie Soldier", OracleID: paDiregrafOracle, Owner: me.ID, Controller: me.ID}
	return g, me, opp, captain
}

// paAbilities is the Captain's grouping, which must be known.
func paAbilities(t *testing.T, captain game.Card) ([]game.PrintedAbility, []string) {
	t.Helper()
	abilities, parts, ok := game.PrintedAbilitiesOfCard(captain)
	if !ok {
		t.Fatal("Diregraf Captain's printed abilities are not grouped")
	}
	return abilities, parts
}

// paToken creates a 1/1 Elemental under `owner` whose text is `parts`
// and `keywords`, and returns it.
func paToken(t *testing.T, g *game.Game, owner uuid.UUID, parts, keywords []string) uuid.UUID {
	t.Helper()
	before := map[uuid.UUID]bool{}
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			before[c.InstanceID] = true
		}
	})
	tmpl := game.Card{Name: "Elemental", TypeLine: "Token Creature — Elemental", Power: 1, Toughness: 1, Colors: []string{"U"},
		GrantedAbilities: parts, Keywords: keywords}
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(owner, tmpl, 1); err != nil {
			t.Fatalf("create the token: %v", err)
		}
	})
	var id uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if !before[c.InstanceID] && c.Name == "Elemental" {
				id = c.InstanceID
			}
		}
	})
	if id == uuid.Nil {
		t.Fatal("no token was created")
	}
	return id
}

func TestPrintedAbilitiesOfDiregrafCaptainAreItsThreeParagraphs(t *testing.T) {
	_, _, _, captain := paTable(t)
	abilities, parts := paAbilities(t, captain)
	if len(abilities) != 3 {
		t.Fatalf("got %d abilities %+v, want deathtouch, the anthem and the trigger", len(abilities), abilities)
	}
	if abilities[0].Keyword != "deathtouch" || parts[0] != "" {
		t.Errorf("ability 0 = %+v (part %q), want the keyword deathtouch lent as its token", abilities[0], parts[0])
	}
	if abilities[1].Text != "Other Zombie creatures you control get +1/+1." || len(abilities[1].Rows.Static) != 1 || len(abilities[1].Rows.Triggered) != 0 {
		t.Errorf("ability 1 = %+v, want the anthem's static row", abilities[1])
	}
	if !strings.HasPrefix(abilities[2].Text, "Whenever another Zombie") || !slices.Equal(abilities[2].Rows.Triggered, []int{0}) || len(abilities[2].Rows.Static) != 0 {
		t.Errorf("ability 2 = %+v, want the trigger's row", abilities[2])
	}
	for i := 1; i < 3; i++ {
		key, rows, ok := game.PrintedAbilityPartLender(parts[i])
		if !ok || key != paDiregrafOracle || !slices.Equal(rows.Static, abilities[i].Rows.Static) || !slices.Equal(rows.Triggered, abilities[i].Rows.Triggered) {
			t.Errorf("part %q reads back as %q %+v, want the Captain's rows %+v", parts[i], key, rows, abilities[i].Rows)
		}
	}
	// The catalog answers the part with the named rows only, and the
	// line a player reads is the printed ability.
	d := effects.LookupDef(parts[1])
	if d == nil || len(d.Static) != 1 || len(d.Triggered) != 0 {
		t.Fatalf("the anthem's part resolves to %+v, want one static row and nothing else", d)
	}
	if !strings.Contains(d.GrantText, "Other Zombie creatures you control get +1/+1.") {
		t.Errorf("the anthem's part reads %q, want its printed text", d.GrantText)
	}
}

func TestATokenLentTheAnthemPumpsYourOtherZombiesAndHasNothingElse(t *testing.T) {
	g, me, opp, captain := paTable(t)
	_, parts := paAbilities(t, captain)
	zombie := effectstest.B16Creature(g, me.ID, "Zombie", paZombieType, 2, 2, "B")
	theirs := effectstest.B16Creature(g, opp.ID, "Their Zombie", paZombieType, 2, 2, "B")
	token := paToken(t, g, me.ID, []string{parts[1]}, nil)

	if p, tough := effectstest.EffectivePTOf(t, g, zombie); p != 3 || tough != 3 {
		t.Errorf("your Zombie is %d/%d, want 3/3 under the lent anthem", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 2 || tough != 2 {
		t.Errorf("an opponent's Zombie is %d/%d, want 2/2: the anthem is yours only", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, token); p != 1 || tough != 1 {
		t.Errorf("the token is %d/%d, want 1/1: it is not a Zombie", p, tough)
	}
	if effectstest.HasKeywordOf(g, token, "deathtouch") {
		t.Error("the token has deathtouch: only the anthem was lent")
	}
	// The trigger was not lent: a Zombie dying drains nobody.
	life := opp.Life
	effectstest.Destroy(t, g, zombie)
	if n := len(g.StackMeta); n != 0 {
		t.Errorf("%d items on the stack after a Zombie died, want none: the trigger was not lent", n)
	}
	if opp.Life != life {
		t.Errorf("the opponent went from %d to %d life", life, opp.Life)
	}
}

func TestATokenLentTheTriggerDrainsWhenAnotherZombieDies(t *testing.T) {
	g, me, opp, captain := paTable(t)
	_, parts := paAbilities(t, captain)
	zombie := effectstest.B16Creature(g, me.ID, "Zombie", paZombieType, 2, 2, "B")
	token := paToken(t, g, me.ID, []string{parts[2]}, nil)
	if p, _ := effectstest.EffectivePTOf(t, g, zombie); p != 2 {
		t.Errorf("your Zombie has power %d, want 2: the anthem was not lent", p)
	}

	life := opp.Life
	effectstest.Destroy(t, g, zombie)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	var src uuid.UUID
	for _, it := range g.StackMeta {
		if it != nil {
			src = it.SourceCardID
		}
	}
	if src != token {
		t.Fatalf("the trigger's source is %s, want the token %s", src, token)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("the opponent has %d life, want %d: the lent trigger drains 1", opp.Life, life-1)
	}
}

func TestPrintedAbilitiesOfAFaceDownSpellAreNone(t *testing.T) {
	_, _, _, captain := paTable(t)
	captain.FaceDown = true
	abilities, parts, ok := game.PrintedAbilitiesOfCard(captain)
	if !ok || len(abilities) != 0 || len(parts) != 0 {
		t.Errorf("a face-down Captain has abilities %+v (ok %v), want none (CR 708.2a)", abilities, ok)
	}
}
