package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// cast_as_test.go — S82 GAP8 seam S8-25 (#6479): a card cast or played as
// though it were another card is that card on the stack and as the
// permanent it becomes, and its own card everywhere else (CR 400.7).

const (
	castAsNamedSource  = "test-s825-named-source"
	castAsChosenSource = "test-s825-chosen-source"
	castAsOnceSource   = "test-s825-once-source"
	castAsBasicSource  = "test-s825-basic-source"
)

func withCastAs(t *testing.T) {
	t.Helper()
	prev := CatalogCastAs
	CatalogCastAs = func(key string) []CastAsPermission {
		switch key {
		case castAsNamedSource:
			return []CastAsPermission{{Label: "Cast as Mulldrifter", Who: CastAsYou, To: CastAsNamedCard, Card: "oracle-Mulldrifter", CardType: "creature", FromHand: true}}
		case castAsChosenSource:
			return []CastAsPermission{{Label: "Play as another card", Who: CastAsYou, To: CastAsSameManaCost, Lands: true, NotTwice: true}}
		case castAsOnceSource:
			return []CastAsPermission{{Label: "Cast as another card", Who: CastAsYou, To: CastAsSameManaCost, NonLand: true, OncePerTurn: true, NotTwice: true}}
		case castAsBasicSource:
			return []CastAsPermission{{Label: "Play as a basic land", Who: CastAsYou, To: CastAsRandomBasicLand, Colored: true, FromHand: true}}
		}
		if prev != nil {
			return prev(key)
		}
		return nil
	}
	t.Cleanup(func() { CatalogCastAs = prev })
}

func castAsPool(t *testing.T) {
	t.Helper()
	mull := poolCard("Mulldrifter", "Creature — Elemental", "{4}{U}")
	mull.Power, mull.Toughness, mull.PrintedPTKnown = 2, 2, true
	bears := poolCard("Grizzly Bears", "Creature — Bear", "{1}{G}")
	bears.Power, bears.Toughness, bears.PrintedPTKnown = 2, 2, true
	runeclaw := poolCard("Runeclaw Bear", "Creature — Bear", "{1}{G}")
	runeclaw.Power, runeclaw.Toughness, runeclaw.PrintedPTKnown = 2, 2, true
	cradle := poolCard("Gaea's Cradle", "Legendary Land", "")
	forest := poolCard("Forest", "Basic Land — Forest", "")
	forest.ProducedMana = []string{"G"}
	island := poolCard("Island", "Basic Land — Island", "")
	island.ProducedMana = []string{"U"}
	withCatalogPool(t, mull, bears, runeclaw, cradle, forest, island,
		poolCard("Giant Growth", "Instant", "{G}"))
}

func castAsSource(g *Game, owner uuid.UUID, oracle string) uuid.UUID {
	c := NewCard("Source", owner)
	c.OracleID = oracle
	c.TypeLine = "Enchantment"
	g.Battlefield.PushTop(c)
	return c.InstanceID
}

func castAsTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCastAs(t)
	castAsPool(t)
	g := newActiveGame(t)
	advanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat]
}

func castAsOffered(g *Game, p *Player, id uuid.UUID) []SpecialActionKind {
	var out []SpecialActionKind
	g.WithWriteLock(func() {
		for _, sa := range g.SpecialActionsOfferedLocked(p.ID, *handCard(p, id), ZoneHand) {
			out = append(out, sa.Kind)
		}
	})
	return out
}

func castAsFind(g *Game, id uuid.UUID) (Card, ZoneKind) {
	var out Card
	var zone ZoneKind
	g.WithWriteLock(func() {
		if z := g.FindCardZoneForEffect(id); z != nil {
			zone = z.Kind
			for _, c := range z.Cards {
				if c.InstanceID == id {
					out = c
				}
			}
		}
	})
	return out, zone
}

func TestCastAsNamedCardIsThatCardOnTheStackAndBattlefieldOnly(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsNamedSource)
	giant := seedHandCard(me, "Hill Giant", "oracle-Hill Giant", "Creature — Giant", "{3}{R}")
	shock := seedHandCard(me, "Shock", "oracle-Shock", "Instant", "{R}")
	if got := castAsOffered(g, me, shock.InstanceID); len(got) != 0 {
		t.Errorf("a noncreature card is offered %v", got)
	}
	arbor := seedHandCard(me, "Dryad Arbor", "oracle-Dryad Arbor", "Land Creature — Forest Dryad", "")
	if got := castAsOffered(g, me, arbor.InstanceID); !slices.Equal(got, []SpecialActionKind{SpecialActionCastAs}) {
		t.Errorf("a land creature card is offered %v, want cast_as (it is a creature card)", got)
	}
	if got := castAsOffered(g, me, giant.InstanceID); !slices.Equal(got, []SpecialActionKind{SpecialActionCastAs}) {
		t.Fatalf("offers %v, want cast_as", got)
	}
	if err := g.PerformSpecialAction(me.ID, giant.InstanceID, SpecialActionCastAs, SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	c, _ := castAsFind(g, giant.InstanceID)
	if c.Name != "Mulldrifter" || c.OracleID != "oracle-Mulldrifter" || c.ManaCost != "{4}{U}" || c.CastAs == nil || !c.CastAs.Declared {
		t.Fatalf("declared card %q %q %q record %+v", c.Name, c.OracleID, c.ManaCost, c.CastAs)
	}
	if err := g.CastSpell(me.ID, giant.InstanceID, CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	c, zone := castAsFind(g, giant.InstanceID)
	if zone != ZoneStack || c.Name != "Mulldrifter" || c.CastAs == nil || c.CastAs.Declared {
		t.Fatalf("on the stack: %q in %s, record %+v", c.Name, zone, c.CastAs)
	}
	resolveTop(t, g)
	c, zone = castAsFind(g, giant.InstanceID)
	if zone != ZoneBattlefield || c.Name != "Mulldrifter" || c.Power != 2 {
		t.Fatalf("resolved: %q (%d) in %s", c.Name, c.Power, zone)
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneBattlefield}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, giant.InstanceID); err != nil {
		t.Fatal(err)
	}
	c, zone = castAsFind(g, giant.InstanceID)
	if zone != ZoneGraveyard || c.Name != "Hill Giant" || c.ManaCost != "{3}{R}" || c.CastAs != nil {
		t.Fatalf("in the graveyard: %q %q record %+v; want its own Hill Giant", c.Name, c.ManaCost, c.CastAs)
	}
}

func TestCastAsSpellThatLeavesTheStackOtherwiseIsItsOwnCard(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsNamedSource)
	giant := seedHandCard(me, "Hill Giant", "oracle-Hill Giant", "Creature — Giant", "{3}{R}")
	if err := g.PerformSpecialAction(me.ID, giant.InstanceID, SpecialActionCastAs, SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, giant.InstanceID, CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneStack}, ZoneRef{Kind: ZoneHand, Owner: me.ID}, giant.InstanceID); err != nil {
		t.Fatal(err)
	}
	if c, zone := castAsFind(g, giant.InstanceID); zone != ZoneHand || c.Name != "Hill Giant" || c.CastAs != nil {
		t.Fatalf("returned to hand as %q (record %+v)", c.Name, c.CastAs)
	}
}

func TestCastAsDeclarationIsUndoneByPassingPriority(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsNamedSource)
	giant := seedHandCard(me, "Hill Giant", "oracle-Hill Giant", "Creature — Giant", "{3}{R}")
	if err := g.PerformSpecialAction(me.ID, giant.InstanceID, SpecialActionCastAs, SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	if got := castAsOffered(g, me, giant.InstanceID); len(got) != 0 {
		t.Errorf("a declared card is offered %v again", got)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if c, _ := castAsFind(g, giant.InstanceID); c.Name != "Hill Giant" || c.CastAs != nil {
		t.Fatalf("after the pass the card is %q (record %+v)", c.Name, c.CastAs)
	}
}

func castAsChoose(t *testing.T, g *Game, p *Player, cardID uuid.UUID, kind SpecialActionKind, name string) []string {
	t.Helper()
	if err := g.PerformSpecialAction(p.ID, cardID, kind, SpecialActionParams{}); err != nil {
		t.Fatalf("declare: %v", err)
	}
	var open *PendingChoice
	g.WithWriteLock(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == PendingChoiceCardName && c.Chooser == p.ID {
				open = c
			}
		}
	})
	if open == nil {
		t.Fatal("no card-name prompt")
	}
	vocab := slices.Clone(open.NameVocabulary)
	if err := g.ResolveCardNameChoice(open.ID, p.ID, name); err != nil {
		t.Fatalf("choose %q: %v (offered %v)", name, err, vocab)
	}
	return vocab
}

func TestCastAsChosenCardHasTheSameManaCostAndIsNeverChosenTwice(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsChosenSource)
	elf := seedHandCard(me, "Llanowar Visionary", "oracle-Llanowar Visionary", "Creature — Elf", "{G}{1}")
	vocab := castAsChoose(t, g, me, elf.InstanceID, SpecialActionCastAsChosen, "Runeclaw Bear")
	if !slices.Equal(vocab, []string{"Grizzly Bears", "Runeclaw Bear"}) {
		t.Errorf("vocabulary %v, want the two cards costing {1}{G}", vocab)
	}
	if c, _ := castAsFind(g, elf.InstanceID); c.Name != "Runeclaw Bear" {
		t.Fatalf("declared as %q", c.Name)
	}
	if err := g.CastSpell(me.ID, elf.InstanceID, CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	resolveTop(t, g)
	elf2 := seedHandCard(me, "Other Elf", "oracle-Other Elf", "Creature — Elf", "{1}{G}")
	vocab = castAsChoose(t, g, me, elf2.InstanceID, SpecialActionCastAsChosen, "Grizzly Bears")
	if !slices.Equal(vocab, []string{"Grizzly Bears"}) {
		t.Errorf("second vocabulary %v; Runeclaw Bear was chosen before", vocab)
	}
}

func TestCastAsChosenLandIsPlayedAsAnotherLand(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsChosenSource)
	swamp := seedHandCard(me, "Swamp", "oracle-Swamp", "Basic Land — Swamp", "")
	vocab := castAsChoose(t, g, me, swamp.InstanceID, SpecialActionCastAsChosen, "Gaea's Cradle")
	if slices.Contains(vocab, "Giant Growth") || !slices.Contains(vocab, "Gaea's Cradle") || !slices.Contains(vocab, "Forest") {
		t.Errorf("a land's vocabulary %v, want the cards with no mana cost", vocab)
	}
	if err := g.CastSpell(me.ID, swamp.InstanceID, CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	if c, zone := castAsFind(g, swamp.InstanceID); zone != ZoneBattlefield || c.Name != "Gaea's Cradle" {
		t.Fatalf("played as %q in %s", c.Name, zone)
	}
}

func TestCastAsOncePerTurnIsSpentByTheCast(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsOnceSource)
	elf := seedHandCard(me, "Elf A", "oracle-Elf A", "Creature — Elf", "{1}{G}")
	elf2 := seedHandCard(me, "Elf B", "oracle-Elf B", "Creature — Elf", "{1}{G}")
	castAsChoose(t, g, me, elf.InstanceID, SpecialActionCastAsChosen, "Grizzly Bears")
	// A second declaration before the first cast is checked again as it
	// is cast.
	castAsChoose(t, g, me, elf2.InstanceID, SpecialActionCastAsChosen, "Runeclaw Bear")
	if err := g.CastSpell(me.ID, elf.InstanceID, CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, elf2.InstanceID, CastSpellParams{}); !errors.Is(err, ErrCastAsLapsed) {
		t.Fatalf("a second cast this turn: %v, want ErrCastAsLapsed", err)
	}
	if c, _ := castAsFind(g, elf2.InstanceID); c.Name != "Elf B" || c.CastAs != nil {
		t.Errorf("the refused declaration left %q (record %+v)", c.Name, c.CastAs)
	}
	if got := castAsOffered(g, me, elf2.InstanceID); len(got) != 0 {
		t.Errorf("offered %v again this turn", got)
	}
}

func TestCastAsRandomBasicLandIsPlayedAtOnce(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsBasicSource)
	bolt := seedHandCard(me, "Grizzly Cub", "oracle-Grizzly Cub", "Creature — Bear", "{1}{G}")
	g.WithWriteLock(func() { handCard(me, bolt.InstanceID).Colors = []string{"G"} })
	colorless := seedHandCard(me, "Ornithopter", "oracle-Ornithopter", "Artifact Creature — Thopter", "{0}")
	if got := castAsOffered(g, me, colorless.InstanceID); len(got) != 0 {
		t.Errorf("a colorless card is offered %v", got)
	}
	drops := 0
	g.WithWriteLock(func() { drops = g.LandDropsRemainingLocked(me.ID) })
	if err := g.PerformSpecialAction(me.ID, bolt.InstanceID, SpecialActionPlayAsBasicLand, SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	c, zone := castAsFind(g, bolt.InstanceID)
	if zone != ZoneBattlefield || c.Name != "Forest" {
		t.Fatalf("played as %q in %s; want a Forest (the only basic that makes green)", c.Name, zone)
	}
	g.WithWriteLock(func() {
		if g.LandDropsRemainingLocked(me.ID) != drops-1 {
			t.Error("the land drop was not spent")
		}
	})
}

func TestCastAsRecordSurvivesTheSnapshot(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsNamedSource)
	giant := seedHandCard(me, "Hill Giant", "oracle-Hill Giant", "Creature — Giant", "{3}{R}")
	if err := g.PerformSpecialAction(me.ID, giant.InstanceID, SpecialActionCastAs, SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, giant.InstanceID, CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	_, restored := roundTrip(t, g)
	c, zone := castAsFind(restored, giant.InstanceID)
	if zone != ZoneStack || c.Name != "Mulldrifter" || c.CastAs == nil || c.CastAs.Own.Name != "Hill Giant" {
		t.Fatalf("restored %q in %s with record %+v", c.Name, zone, c.CastAs)
	}
}

func TestCastAsReachesACommanderAndAPermittedExileCardButNotABareGraveyardCard(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsChosenSource)
	cmdr := NewCard("Elf Commander", me.ID)
	cmdr.OracleID, cmdr.TypeLine, cmdr.ManaCost, cmdr.IsCommander = "oracle-Elf Commander", "Legendary Creature — Elf", "{1}{G}", true
	exiled := NewCard("Exiled Elf", me.ID)
	exiled.OracleID, exiled.TypeLine, exiled.ManaCost = "oracle-Exiled Elf", "Creature — Elf", "{1}{G}"
	buried := NewCard("Buried Elf", me.ID)
	buried.OracleID, buried.TypeLine, buried.ManaCost = "oracle-Buried Elf", "Creature — Elf", "{1}{G}"
	g.WithWriteLock(func() {
		me.Command.PushTop(cmdr)
		g.Exile.PushTop(exiled)
		me.Graveyard.PushTop(buried)
		g.GrantCastPermissionToCardsForEffect(CastPermission{Player: me.ID, Zone: ZoneExile, Duration: g.UntilEndOfTurnDuration(), CastOnly: true, Label: "test"}, []Card{exiled})
	})
	offered := func(c Card, zone ZoneKind) bool {
		var out bool
		g.WithWriteLock(func() {
			for _, sa := range g.SpecialActionsOfferedLocked(me.ID, c, zone) {
				out = out || sa.Kind == SpecialActionCastAsChosen
			}
		})
		return out
	}
	if !offered(cmdr, ZoneCommand) {
		t.Error("the commander in the command zone is not offered")
	}
	if !offered(exiled, ZoneExile) {
		t.Error("an exiled card a permission opens is not offered")
	}
	if offered(buried, ZoneGraveyard) {
		t.Error("a graveyard card no permission opens is offered")
	}
	castAsChoose(t, g, me, cmdr.InstanceID, SpecialActionCastAsChosen, "Grizzly Bears")
	if err := g.CastSpell(me.ID, cmdr.InstanceID, CastSpellParams{FromZone: "command"}); err != nil {
		t.Fatal(err)
	}
	if c, zone := castAsFind(g, cmdr.InstanceID); zone != ZoneStack || c.Name != "Grizzly Bears" || !c.IsCommander {
		t.Fatalf("the commander was cast as %q in %s (commander %v)", c.Name, zone, c.IsCommander)
	}
}

func TestCastAsFromHandOnlyReachesTheHand(t *testing.T) {
	g, me := castAsTable(t)
	castAsSource(g, me.ID, castAsBasicSource)
	exiled := NewCard("Exiled Green", me.ID)
	exiled.OracleID, exiled.TypeLine, exiled.ManaCost, exiled.Colors = "oracle-Exiled Green", "Creature — Elf", "{1}{G}", []string{"G"}
	g.WithWriteLock(func() {
		g.Exile.PushTop(exiled)
		g.GrantCastPermissionToCardsForEffect(CastPermission{Player: me.ID, Zone: ZoneExile, Duration: g.UntilEndOfTurnDuration(), Label: "test"}, []Card{exiled})
	})
	if err := g.PerformSpecialAction(me.ID, exiled.InstanceID, SpecialActionPlayAsBasicLand, SpecialActionParams{}); err == nil {
		t.Error("a \"from your hand\" permission reached an exiled card")
	}
}
