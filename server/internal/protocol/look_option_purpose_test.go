package protocol

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// look_option_purpose_test.go — #7411: the cards a library look offers say
// what they do, as a hand card does. The library zone itself carries
// neither field, and an opponent is sent none of it.

func TestLookOptionsCarryPurposeAndRows(t *testing.T) {
	g := newTwoSeatGame(t)
	me, them := g.Seats[0], g.Seats[1]
	put := func(name, oracle, typeLine string) {
		c := game.NewCard(name, me.ID)
		c.TypeLine, c.OracleID, c.Controller = typeLine, oracle, me.ID
		me.Library.PushTop(c)
	}
	put("Rapid Hybridization", "06692cd9-ac2f-4a32-8fd1-043ba3c0fe71", "Instant")
	put("Oversimplify", "25e1d5fe-c2d8-4a11-ad54-bf1626f9ab45", "Sorcery")
	put("Scrawling Crawler", "1d60c80d-9a95-4051-bbf7-02ca51ee1be2", "Artifact Creature — Phyrexian Construct")
	theirs := game.NewCard("Runeclaw Bear", them.ID)
	theirs.TypeLine, theirs.Controller = "Creature — Bear", them.ID
	g.Battlefield.PushTop(theirs)
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser: me.ID, Question: "Look — put one of them into your hand",
			Cards: g.LookAtTopOfLibraryForEffect(me.ID, 3), Min: 1, Max: 1, Zone: game.ZoneLibrary,
		})
	})

	opts := map[string]CardView{}
	mine := FilterViewFor(ViewOfGame(g), me.ID.String())
	for _, o := range mine.PendingChoices[0].Options {
		opts[o.Name] = o
	}
	if p := opts["Rapid Hybridization"].Purpose; p == nil || p.Targets == nil || (*p.Targets)[0].Returns == nil || (*p.Targets)[0].Returns.CreatureTokens != 1 {
		t.Errorf("Rapid Hybridization purpose = %+v, want the returned 3/3", p)
	}
	// #7147: and what it could target now.
	if lt := opts["Rapid Hybridization"].LegalTargets; lt == nil || len(lt.Cards) != 1 || lt.Cards[0] != theirs.InstanceID.String() {
		t.Errorf("Rapid Hybridization legal targets = %+v, want the opponent's Bear", lt)
	}
	if lt := opts["Scrawling Crawler"].LegalTargets; lt != nil {
		t.Errorf("Scrawling Crawler carries legal targets %+v", lt)
	}
	if p := opts["Oversimplify"].Purpose; p == nil || p.Sweep == nil || p.Sweep.Matches != "creatures" {
		t.Errorf("Oversimplify purpose = %+v, want a creature sweep", p)
	}
	if n := len(opts["Scrawling Crawler"].AbilityRows); n != 2 {
		t.Errorf("Scrawling Crawler has %d ability rows, want 2", n)
	}
	if n := len(FilterViewFor(ViewOfGame(g), them.ID.String()).PendingChoices[0].Options); n != 0 {
		t.Errorf("the opponent sees %d looked-at cards", n)
	}
}

// #7623: a removal spell's legal targets on a look's option follow its own
// filter, so a policy can tell what a narrow answer reaches: Doom Blade has
// no black creature, Naturalize no creature, Stroke of Midnight no land.
func TestLookOptionTargetsFollowTheSpellsFilter(t *testing.T) {
	g := newTwoSeatGame(t)
	me, them := g.Seats[0], g.Seats[1]
	names := map[string]string{}
	for _, c := range []struct{ name, typeLine, color string }{
		{"black creature", "Creature — Zombie", "B"},
		{"green creature", "Creature — Bear", "G"},
		{"artifact", "Artifact", ""},
		{"land", "Land", ""},
	} {
		card := game.NewCard(c.name, them.ID)
		card.TypeLine, card.Controller = c.typeLine, them.ID
		if c.color != "" {
			card.Colors = []string{c.color}
		}
		names[card.InstanceID.String()] = c.name
		g.Battlefield.PushTop(card)
	}
	for name, oracle := range map[string]string{
		"Doom Blade":         "59e7f2ae-4535-4191-98be-3e65b6b2befa",
		"Naturalize":         "bdb3ca68-ec1f-4e16-81cc-d23f8f52c728",
		"Stroke of Midnight": "9a107e48-3d50-4941-95b1-10f2b29a4245",
	} {
		c := game.NewCard(name, me.ID)
		c.TypeLine, c.OracleID, c.Controller = "Instant", oracle, me.ID
		me.Library.PushTop(c)
	}
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser: me.ID, Question: "Look — put one of them into your hand",
			Cards: g.LookAtTopOfLibraryForEffect(me.ID, 3), Min: 1, Max: 1, Zone: game.ZoneLibrary,
		})
	})
	want := map[string][]string{
		"Doom Blade":         {"green creature"},
		"Naturalize":         {"artifact"},
		"Stroke of Midnight": {"artifact", "black creature", "green creature"},
	}
	opts := FilterViewFor(ViewOfGame(g), me.ID.String()).PendingChoices[0].Options
	if len(opts) != len(want) {
		t.Fatalf("%d options, want %d", len(opts), len(want))
	}
	for _, o := range opts {
		var got []string
		if o.LegalTargets != nil {
			for _, id := range o.LegalTargets.Cards {
				got = append(got, names[id])
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want[o.Name]) {
			t.Errorf("%s: legal targets %v, want %v", o.Name, got, want[o.Name])
		}
	}
}

// A pick over a hand card is unchanged: the hand zone already says it.
func TestHandPickOptionsCarryNoPurpose(t *testing.T) {
	g := newTwoSeatGame(t)
	me := g.Seats[0]
	c := game.NewCard("Oversimplify", me.ID)
	c.TypeLine, c.OracleID, c.Controller = "Sorcery", "25e1d5fe-c2d8-4a11-ad54-bf1626f9ab45", me.ID
	me.Hand.PushTop(c)
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser: me.ID, Question: "Discard a card", Cards: []uuid.UUID{c.InstanceID}, Min: 1, Max: 1, Zone: game.ZoneHand,
		})
	})
	if o := FilterViewFor(ViewOfGame(g), me.ID.String()).PendingChoices[0].Options[0]; o.Purpose != nil || o.AbilityRows != nil {
		t.Errorf("a hand pick's option carries %+v / %+v", o.Purpose, o.AbilityRows)
	}
}

// #7643's audit: a look whose rest go to the graveyard (Forbidden Alchemy)
// also chooses what it bins, so each option says what it does there, as
// a search's does (#7566): Dread Return is cast from there, Bloodghast
// returns, and Worldspine Wurm shuffles itself away.
func TestLookOptionsSayWhatTheyDoInTheGraveyard(t *testing.T) {
	g := newTwoSeatGame(t)
	me := g.Seats[0]
	put := func(name, oracle, typeLine string) {
		c := game.NewCard(name, me.ID)
		c.TypeLine, c.OracleID, c.Controller = typeLine, oracle, me.ID
		me.Library.PushTop(c)
	}
	put("Dread Return", "352b64d2-2ae5-44ee-a64f-94932ef545d3", "Sorcery")
	put("Bloodghast", "e97f9c2b-b41e-4f36-9245-77c0ac125647", "Creature — Vampire Spirit")
	put("Worldspine Wurm", "254f87cc-e0c2-484d-b5e8-1ea8c366990c", "Creature — Wurm")
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser: me.ID, Question: "Forbidden Alchemy — put one of them into your hand and the rest into your graveyard",
			Cards: g.LookAtTopOfLibraryForEffect(me.ID, 3), Min: 1, Max: 1, Zone: game.ZoneLibrary,
		})
	})
	opts := map[string]CardView{}
	for _, o := range FilterViewFor(ViewOfGame(g), me.ID.String()).PendingChoices[0].Options {
		opts[o.Name] = o
	}
	if !opts["Dread Return"].CastsFromGraveyard {
		t.Error("Dread Return does not say it is cast from the graveyard")
	}
	if opts["Bloodghast"].GraveyardUses == 0 || opts["Bloodghast"].LeavesGraveyard {
		t.Errorf("Bloodghast: graveyard uses %d, leaves %v; want a use that stays", opts["Bloodghast"].GraveyardUses, opts["Bloodghast"].LeavesGraveyard)
	}
	if w := opts["Worldspine Wurm"]; !w.LeavesGraveyard || w.GraveyardUses != 0 {
		t.Errorf("Worldspine Wurm: leaves %v, graveyard uses %d; want it to leave with no use", w.LeavesGraveyard, w.GraveyardUses)
	}
}

// #7331: a surveilled Ugin's Mastery says that a colorless creature spell
// manifests a card.
func TestSurveilledCastEngineSaysWhatFiresIt(t *testing.T) {
	g := newTwoSeatGame(t)
	me := g.Seats[0]
	c := game.NewCard("Ugin's Mastery", me.ID)
	c.TypeLine, c.OracleID, c.Controller = "Enchantment", "d6158860-ada8-4e39-8156-23dee2f68f79", me.ID
	me.Library.PushTop(c)
	g.WithWriteLock(func() { g.SurveilKeyedForEffect(me.ID, uuid.Nil, 1, game.KeyedTail{}) })
	rows := FilterViewFor(ViewOfGame(g), me.ID.String()).PendingChoices[0].Options[0].AbilityRows
	if len(rows) != 2 || rows[0].Purpose == nil {
		t.Fatalf("the option carries rows %+v, want the cast trigger's purpose and the attack trigger", rows)
	}
	if p := rows[0].Purpose; p.Fires != "you_cast" || p.CastSpells != "colorless_creature" || p.Manifests != 1 {
		t.Errorf("the cast trigger says %+v, want a manifest for each colorless creature spell", p)
	}
}

// #7331: a surveil chooses what goes to the graveyard, so its options carry
// their ability rows and a return declared there (Reassembling Skeleton). A
// scry's bottom is the library, so its options stay as they were, and an
// opponent is sent none of either.
func TestSurveilOptionsCarryTheirRows(t *testing.T) {
	for _, surveil := range []bool{true, false} {
		g := newTwoSeatGame(t)
		me, them := g.Seats[0], g.Seats[1]
		c := game.NewCard("Reassembling Skeleton", me.ID)
		c.TypeLine, c.OracleID, c.Controller = "Creature — Skeleton Warrior", "9dbc3530-b278-4c8d-b2cc-a09dfac9d5e5", me.ID
		me.Library.PushTop(c)
		g.WithWriteLock(func() {
			if surveil {
				g.SurveilKeyedForEffect(me.ID, uuid.Nil, 1, game.KeyedTail{})
			} else {
				g.ScryKeyedForEffect(me.ID, uuid.Nil, 1, game.KeyedTail{})
			}
		})
		o := FilterViewFor(ViewOfGame(g), me.ID.String()).PendingChoices[0].Options[0]
		if !surveil {
			if o.AbilityRows != nil {
				t.Errorf("a scry's option carries rows %+v", o.AbilityRows)
			}
			continue
		}
		if len(o.AbilityRows) != 1 || o.AbilityRows[0].Purpose == nil || o.AbilityRows[0].Purpose.SelfReturn == nil {
			t.Fatalf("a surveil's option carries rows %+v, want the Skeleton's return", o.AbilityRows)
		}
		if r := *o.AbilityRows[0].Purpose.SelfReturn; r != (SelfReturnView{To: "battlefield", Mana: "{1}{B}"}) {
			t.Errorf("the return is %+v, want the battlefield for {1}{B}", r)
		}
		for _, pc := range FilterViewFor(ViewOfGame(g), them.ID.String()).PendingChoices {
			if len(pc.Options) != 0 {
				t.Errorf("the opponent sees %d surveilled cards", len(pc.Options))
			}
		}
	}
}
