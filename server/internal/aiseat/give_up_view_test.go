package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// give_up_view_test.go is #7615, whole-engine: three judged windows whose
// frozen views predate a field, rebuilt from the real cards. The live view
// carries what the price reads, and the heuristic gives up the judge's
// card.

type giveUp struct {
	g       *game.Game
	me, opp *game.Player
}

func newGiveUp(t *testing.T, seed uint64) giveUp {
	t.Helper()
	g := newSettledTable(t, seed)
	advanceToStep(t, g, game.StepPrecombatMain)
	b := giveUp{g: g, me: g.Seats[g.Turn.ActiveSeat], opp: g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]}
	g.WithWriteLock(func() {
		for _, s := range g.Seats {
			s.Hand.Cards, s.Command.Cards, s.Graveyard.Cards = nil, nil, nil
		}
	})
	return b
}

// card puts a catalog creature in zone z: a hand, a graveyard or
// the battlefield.
func (b giveUp) card(z *game.Zone, owner *game.Player, name, oracle, typeLine, cost string, p, tough, counters int) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: typeLine, ManaCost: cost,
		Power: p, Toughness: tough, Owner: owner.ID, Controller: owner.ID}
	if counters > 0 {
		c.Counters = map[string]int{game.CounterPlusOne: counters}
	}
	c.AddKnowersAll(seatIDs(b.g))
	b.g.WithWriteLock(func() { z.PushTop(c) })
	return c.InstanceID
}

// enter puts a card from a hand onto the battlefield and passes priority
// until its trigger asks someone something.
func (b giveUp) enter(t *testing.T, id uuid.UUID, controller *game.Player) {
	t.Helper()
	var err error
	b.g.WithWriteLock(func() {
		_, err = b.g.PutFromHandOntoBattlefieldForEffect(id, game.HandEntryOptions{Controller: controller.ID})
	})
	if err != nil {
		t.Fatal(err)
	}
	b.g.BumpLayerVersionForTest()
	pol := heuristic.New()
	for range 6 {
		playHeliodUntil(t, b.g, b.me, pol, func() bool { return false })
		if owesChoice(b.g, b.me.ID) {
			return
		}
		driveChoices(t, b.g, pol, b.opp.ID, 5)
	}
	t.Fatalf("the bot was asked nothing: %s", openChoices(b.g, b.me.ID))
}

func (b giveUp) view(t *testing.T, id uuid.UUID) protocol.CardView {
	t.Helper()
	for _, c := range protocol.ViewOfGameFor(b.g, b.me.ID.String()).Battlefield.Cards {
		if c.InstanceID == id.String() {
			return c
		}
	}
	t.Fatalf("%s is not on the battlefield", id)
	return protocol.CardView{}
}

const (
	giveUpButler        = "426fa8e8-b0f9-4b6c-b22b-04ec2073187a"
	giveUpPlaguecrafter = "2e3ee458-fa3f-4452-ab95-5a7fb5a0483b"
	giveUpFleshbag      = "4b1bf05e-753e-4350-a913-894cf3cecc0c"
	giveUpBondKin       = "8a4028cd-6004-4fb0-a044-0bee662a78e1"
	giveUpBeastWalkers  = "68dfc626-66d5-4a40-9410-2b15676ebcec"
	giveUpTreebeard     = "83860749-1603-46e9-9065-e98001244193"
	giveUpBelcher       = "f086a82d-8dbe-4d02-a076-03789704e9d4"
	giveUpSeer          = "f82a4e85-526d-4456-b700-7760043a31be"
)

// judged-bac0c0dc-495-s3: the bot's own Plaguecrafter, with no creature
// card in its graveyard.
func TestTheBotKeepsTheButlerFromItsOwnPlaguecrafter(t *testing.T) {
	b := newGiveUp(t, 7615)
	butler := b.card(b.g.Battlefield, b.me, "Undead Butler", giveUpButler, "Creature — Zombie", "{1}{B}", 1, 2, 1)
	crafter := b.card(b.me.Hand, b.me, "Plaguecrafter", giveUpPlaguecrafter, "Creature — Human Shaman", "{2}{B}", 3, 2, 0)
	b.enter(t, crafter, b.me)
	found := false
	for _, r := range b.view(t, butler).AbilityRows {
		if r.Dies && r.Purpose != nil && r.Purpose.Fires == "self_dies" && r.Purpose.GraveyardReturn != nil {
			found = r.Purpose.GraveyardReturn.Kind == "creature" && r.Purpose.GraveyardReturn.ToHand
		}
	}
	if !found {
		t.Errorf("the Butler's dies row does not say what it returns: %+v", b.view(t, butler).AbilityRows)
	}
	if rows := b.view(t, crafter).AbilityRows; len(rows) != 1 || !rows[0].Enters {
		t.Errorf("Plaguecrafter's rows %+v, want one marked enters", rows)
	}
	took := driveChoices(t, b.g, heuristic.New(), b.me.ID, 3)
	if !onBattlefield(b.g, butler) || onBattlefield(b.g, crafter) {
		t.Errorf("the bot took %v, want the spent Plaguecrafter", took)
	}
}

// judged-539f16f6-1304-s3: an opponent's edict over Ainok Bond-Kin, which
// gives the Treebeard with counters first strike.
func TestTheBotKeepsTheBondKinFromAnEdict(t *testing.T) {
	b := newGiveUp(t, 7616)
	tree := b.card(b.g.Battlefield, b.me, "Treebeard, Gracious Host", giveUpTreebeard, "Legendary Creature — Treefolk", "{2}{G}{W}", 0, 5, 6)
	kin := b.card(b.g.Battlefield, b.me, "Ainok Bond-Kin", giveUpBondKin, "Creature — Dog Soldier", "{1}{W}", 2, 1, 0)
	walkers := b.card(b.g.Battlefield, b.me, "Beast Walkers", giveUpBeastWalkers, "Creature — Human Beast Soldier", "{1}{W}{W}", 2, 2, 0)
	b.enter(t, b.card(b.opp.Hand, b.opp, "Fleshbag Marauder", giveUpFleshbag, "Creature — Zombie Warrior", "{2}{B}", 3, 1, 0), b.opp)
	grants := b.view(t, kin).KeywordGrants
	if len(grants) != 1 || grants[0].Keyword != "first strike" || len(grants[0].Creatures) != 1 || grants[0].Creatures[0] != tree.String() {
		t.Errorf("Bond-Kin's keyword_grants %+v, want first strike for Treebeard", grants)
	}
	took := driveChoices(t, b.g, heuristic.New(), b.me.ID, 3)
	if !onBattlefield(b.g, kin) || !onBattlefield(b.g, tree) || onBattlefield(b.g, walkers) {
		t.Errorf("the bot took %v, want Beast Walkers", took)
	}
}

// judged-d9191e48-369-s0: Plague Belcher's two -1/-1 counters, with a
// creature card in the graveyard for the Butler to return.
func TestTheBotKillsTheButlerWithItsBelcher(t *testing.T) {
	b := newGiveUp(t, 7617)
	seer := b.card(b.g.Battlefield, b.me, "Viscera Seer", giveUpSeer, "Creature — Vampire Wizard", "{B}", 1, 1, 0)
	butler := b.card(b.g.Battlefield, b.me, "Undead Butler", giveUpButler, "Creature — Zombie", "{1}{B}", 1, 2, 0)
	b.card(b.me.Graveyard, b.me, "Test Zombie", "", "Creature — Zombie", "{2}{B}", 2, 2, 0)
	b.enter(t, b.card(b.me.Hand, b.me, "Plague Belcher", giveUpBelcher, "Creature — Zombie Beast", "{2}{B}", 5, 4, 0), b.me)
	dies := false
	for _, r := range b.view(t, butler).AbilityRows {
		dies = dies || r.Dies
	}
	if !dies {
		t.Error("the Butler has no row marked dies")
	}
	took := driveChoices(t, b.g, heuristic.New(), b.me.ID, 3)
	playHeliodUntil(t, b.g, b.me, heuristic.New(), func() bool { return !onBattlefield(b.g, butler) })
	if onBattlefield(b.g, butler) || !onBattlefield(b.g, seer) {
		t.Errorf("the bot took %v, want the counters on the Butler", took)
	}
}
