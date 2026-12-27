package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// With a token doubler, "that token" is each token the ability made, so
// what it gains goes to both (Doubling Season's ruling).
func TestADoubledTokenGainsWhatThatTokenGains(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle, token string
		keywords                      []string
		mustAttack                    bool
	}{
		{name: "Loyal Apprentice", typeLine: "Creature — Human Artificer", oracle: "7f268b15-ac92-4e98-821b-78d15d9285d9", token: "Thopter", keywords: []string{"haste"}},
		{name: "Legion Warboss", typeLine: "Creature — Goblin Soldier", oracle: effectstest.LegionWarbossOracle, token: "Goblin", keywords: []string{"haste"}, mustAttack: true},
		{name: "Howlsquad Heavy", typeLine: "Creature — Goblin Mercenary", oracle: effectstest.HowlsquadHeavyOracle, token: "Goblin", mustAttack: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			seat := g.Turn.ActiveSeat
			me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
			effectstest.SeedReplacementPermanent(g, effectstest.DoublingSeasonOracle, "Doubling Season", me.ID)
			effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 2, 2)
			effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
				InstanceID: uuid.New(), Name: "My Commander", TypeLine: "Legendary Creature — Bear",
				Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, IsCommander: true,
			})
			effectstest.AdvanceTo(t, g, game.StepBeginCombat)
			effectstest.PassPriorityAroundTable(t, g)

			tokens := effectstest.Gl1bNamed(g, me.ID, tc.token)
			if len(tokens) != 2 {
				t.Fatalf("made %d %ss, want 2", len(tokens), tc.token)
			}
			for i, tok := range tokens {
				for _, kw := range tc.keywords {
					if !effectstest.HasEffectiveKeyword(t, g, tok.InstanceID, kw) {
						t.Errorf("token %d lacks %s", i+1, kw)
					}
				}
			}
			if !tc.mustAttack {
				return
			}
			effectstest.AdvanceToDeclareAttackersOf(t, g, seat)
			if err := g.DeclareAttacker(tokens[0].InstanceID, opp.ID); err != nil {
				t.Fatal(err)
			}
			if err := g.PassPriority(); err == nil {
				t.Error("only the first token has to attack")
			}
		})
	}
}

// Windcrag Siege's Jeskai Goblin is the same shape, in your upkeep.
func TestWindcragSiegeGivesBothDoubledGoblinsLifelinkAndHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.CastSiege(t, g, "Windcrag Siege", "64df560a-905f-45d1-bc70-14d99e3112d3", "Jeskai")
	effectstest.SeedReplacementPermanent(g, effectstest.DoublingSeasonOracle, "Doubling Season", me.ID)
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	goblins := effectstest.Gl1bNamed(g, me.ID, "Goblin")
	if len(goblins) != 2 {
		t.Fatalf("made %d Goblins, want 2", len(goblins))
	}
	for i, c := range goblins {
		for _, kw := range []string{"lifelink", "haste"} {
			if !effectstest.HasEffectiveKeyword(t, g, c.InstanceID, kw) {
				t.Errorf("Goblin %d lacks %s", i+1, kw)
			}
		}
	}
}
