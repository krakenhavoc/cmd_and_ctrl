package testsg

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	cardsn "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/n"
	cardsu "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/u"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9064: "you may cast it" is a permission, not an alternative cost, so
// the card may be cast for an alternative cost it prints (CR 118.9), and
// "exile it instead" follows the spell whichever cost was paid. Every case
// opens Cyclonic Rift ({1}{U}, overload {6}{U}) through a real card.

// grantedRift is one board with a Cyclonic Rift its caster may cast.
type grantedRift struct {
	g       *game.Game
	me, opp *game.Player
	rift    uuid.UUID
	zone    game.ZoneKind
	extra   string // mana the granting card charges on top
}

func riftIn(p *game.Player) uuid.UUID {
	return effectstest.GyCard(p, "Cyclonic Rift", "Instant", "{1}{U}", effectstest.CyclonicRiftOracle)
}

func riftBoard(t *testing.T) grantedRift {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	b := grantedRift{g: g, me: g.Seats[seat], opp: g.Seats[(seat+1)%len(g.Seats)], zone: game.ZoneGraveyard}
	return b
}

func missionBriefingRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	ids := effectstest.SeedLibrary(b.me, "Keep A", "Keep B", "Third")
	b.rift = riftIn(b.me)
	effectstest.CastCatalogSpell(t, b.g, "Mission Briefing", "Instant", "c3a68018-9eff-47e6-a612-182886d28fe3", nil)
	effectstest.PassPriorityAroundTable(t, b.g)
	c := effectstest.SurveilChoiceFor(b.g, b.me.ID)
	if c == nil {
		t.Fatal("no surveil prompt")
	}
	if err := b.g.ResolveSurveil(c.ID, b.me.ID, nil, []uuid.UUID{ids[0], ids[1]}); err != nil {
		t.Fatal(err)
	}
	effectstest.AnswerChooseCards(t, b.g, b.me.ID, b.rift)
	effectstest.PassPriorityAroundTable(t, b.g)
	return b
}

func daredevilRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	b.zone = game.ZoneExile
	b.rift = riftIn(b.opp)
	effectstest.CastHoldCreature(t, b.g, "Dire Fleet Daredevil", "Creature — Human Pirate", "7a3e50a5-c163-4c41-b62d-d52c233c55b7", 2, 1)
	effectstest.PickCard(t, b.g, b.me.ID, b.rift)
	effectstest.PassPriorityAroundTable(t, b.g)
	return b
}

func nitaRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	b.zone = game.ZoneExile
	nita := effectstest.PushCatalogPermanent(b.g, b.me.ID, "Nita, Forum Conciliator", "Legendary Creature — Human Advisor", "f589e5ee-399c-4613-b7a2-9ab2866cc830", false)
	fodder := effectstest.PushVanillaCreature(b.g, b.me.ID, "Fodder", 1, 1)
	b.rift = riftIn(b.opp)
	effectstest.AdvanceToMain(t, b.g)
	effectstest.FloatForTest(b.g, b.me, "CC")
	effectstest.B16Activate(t, b.g, b.me.ID, nita, 0, game.ActivateAbilityParams{
		Strict: true, Targets: effectstest.CardRefs(b.rift), SacrificeIDs: []uuid.UUID{fodder},
	})
	effectstest.PassPriorityAroundTable(t, b.g)
	return b
}

func scrollwielderRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	b.zone = game.ZoneExile
	effectstest.PushCatalogPermanent(b.g, b.me.ID, "Radiant Scrollwielder", "Creature — Dwarf Cleric", "8f5ef838-839a-4eb0-8d65-c8c8def0a233", false)
	b.rift = riftIn(b.me)
	effectstest.SeedLibrary(b.me, "A", "B", "C", "D")
	effectstest.AdvanceToUpkeepOfSeat(t, b.g, b.g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, b.g)
	effectstest.AdvanceToMain(t, b.g)
	return b
}

func mavindaRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	// An overloaded Rift has no target, so the {8} is owed.
	b.extra = "CCCCCCCC"
	mavinda := effectstest.PushCatalogPermanent(b.g, b.me.ID, "Mavinda, Students' Advocate", "Legendary Creature — Bird Advisor", "1c248187-0be3-4a03-a817-14f68f638ae7", false)
	effectstest.AdvanceToMain(t, b.g)
	b.rift = riftIn(b.me)
	effectstest.B16Activate(t, b.g, b.me.ID, mavinda, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(b.rift)})
	effectstest.PassPriorityAroundTable(t, b.g)
	return b
}

func bosiumStripRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	strip := effectstest.PushCatalogPermanent(b.g, b.me.ID, "Bösium Strip", "Artifact", "2fa6f1b1-00af-433f-b8e1-36db99cd9bba", false)
	effectstest.AdvanceToMain(t, b.g)
	b.rift = riftIn(b.me)
	effectstest.FloatForTest(b.g, b.me, "CCC")
	effectstest.B16Activate(t, b.g, b.me.ID, strip, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, b.g)
	return b
}

func bilboRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	g, me, opp, bilbo := effectstest.BilboTable(t)
	b.g, b.me, b.opp = g, me, opp
	b.rift = riftIn(me)
	effectstest.BilboOffer(t, g, me, opp, bilbo, b.rift)
	return b
}

func emetSelchRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	g, me, opp, emet := effectstest.EmetSetup(t)
	b.g, b.me, b.opp = g, me, opp
	b.rift = riftIn(me)
	effectstest.EmetOffer(t, g, me, opp, emet, b.rift)
	return b
}

func greatWorkRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	seat := b.g.Turn.ActiveSeat
	b.rift = riftIn(b.opp)
	saga := effectstest.PraetorCard(b.me.ID, cardsu.UrabraskOracleID, "Urabrask", "Legendary Creature — Phyrexian Praetor", 4, 4, "The Great Work", "Enchantment — Saga", true)
	b.g.WithWriteLock(func() { b.g.Battlefield.PushTop(saga) })
	effectstest.B22SetLore(b.g, effectstest.PraetorOnBattlefield(b.g, cardsu.UrabraskOracleID), 2)
	effectstest.AdvanceToPrecombatMainOf(t, b.g, seat)
	effectstest.PassPriorityAroundTable(t, b.g)
	return b
}

func kessRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	effectstest.PushCatalogPermanent(b.g, b.me.ID, "Kess, Dissident Mage", "Legendary Creature — Human Wizard", "f5092c14-eec4-472c-999c-ba96c36b2fbb", false)
	b.rift = riftIn(b.me)
	effectstest.AdvanceToMain(t, b.g)
	return b
}

func jayaRift(t *testing.T) grantedRift {
	b := riftBoard(t)
	jaya := effectstest.S82Walker(b.g, b.me.ID, "Jaya Ballard", "a56c5ca5-70eb-4d5f-8116-2acbe5f5a3cb", 8)
	b.rift = riftIn(b.me)
	effectstest.AdvanceToMain(t, b.g)
	effectstest.S82Activate(t, b.g, b.me.ID, jaya, 2, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, b.g)
	return b
}

func neonGraveyardRift(t *testing.T) grantedRift {
	g, _ := effectstest.NewPlaneGame(t, effectstest.PlaneFixture{Oracle: cardsn.NeonGraveyardOracle, Name: "Neon Graveyard", TypeLine: "Plane — Las Vegas"})
	effectstest.AdvanceToMain(t, g)
	seat := g.Turn.ActiveSeat
	b := grantedRift{g: g, me: g.Seats[seat], opp: g.Seats[(seat+1)%len(g.Seats)], zone: game.ZoneGraveyard}
	b.rift = riftIn(b.me)
	return b
}

// botOffers reports whether the bot's move list casts card for alt.
func botOffers(g *game.Game, seat, card uuid.UUID, alt string) bool {
	for _, m := range legal.EnumerateFor(g, seat) {
		if strings.Contains(string(m.Params), card.String()) && strings.Contains(string(m.Params), `"`+alt+`"`) {
			return true
		}
	}
	return false
}

func TestACardYouMayCastCanBeOverloadedAndIsStillExiled(t *testing.T) {
	for name, open := range map[string]func(*testing.T) grantedRift{
		"Mission Briefing": missionBriefingRift, "Dire Fleet Daredevil": daredevilRift,
		"Nita": nitaRift, "Radiant Scrollwielder": scrollwielderRift, "Mavinda": mavindaRift,
		"Bosium Strip": bosiumStripRift, "Bilbo": bilboRift, "Emet-Selch": emetSelchRift,
		"The Great Work": greatWorkRift, "Kess": kessRift, "Jaya Ballard": jayaRift,
		"Neon Graveyard": neonGraveyardRift,
	} {
		t.Run(name, func(t *testing.T) {
			b := open(t)
			theirs := effectstest.SeedPermanentFor(b.g, b.opp.ID, "Grizzly Bears", "Creature — Bear")
			if keys := effectstest.GrantedKeysFor(b.g, b.me.ID, b.rift, b.zone); !effectstest.HasKey(keys, "overload") {
				t.Errorf("offers from %s: %v, want overload among them", b.zone, keys)
			}
			if b.extra != "" {
				effectstest.FloatForTest(b.g, b.me, "UCCCCCC")
				if err := b.g.CastSpell(b.me.ID, b.rift, game.CastSpellParams{Strict: true, FromZone: string(b.zone), AlternativeCost: "overload"}); err == nil {
					t.Fatal("overloaded without the extra mana the granting card charges")
				}
				effectstest.FloatForTest(b.g, b.me, b.extra)
			} else {
				effectstest.FloatForTest(b.g, b.me, "UCCCCCC")
			}
			if !botOffers(b.g, b.me.ID, b.rift, "overload") {
				t.Error("the bot is not offered the overload")
			}
			if err := b.g.CastSpell(b.me.ID, b.rift, game.CastSpellParams{Strict: true, FromZone: string(b.zone), AlternativeCost: "overload"}); err != nil {
				t.Fatalf("overload the card you may cast: %v", err)
			}
			if effectstest.LatestPickTarget(b.g, b.me.ID) != nil { // Urabrask's own cast trigger
				effectstest.AnswerTriggerTargets2(t, b.g, b.me.ID, b.opp.ID)
			}
			effectstest.PassPriorityAroundTable(t, b.g)
			if b.g.Battlefield.Contains(theirs) {
				t.Error("the opponent's creature was not returned")
			}
			if !b.g.Exile.Contains(b.rift) {
				t.Errorf("the spell is not in exile")
			}
			if effectstest.HasKey(effectstest.GrantedKeysFor(b.g, b.me.ID, b.rift, game.ZoneExile), "overload") {
				t.Error("the exiled spell may be cast again")
			}
		})
	}
}

// The exile follows the spell when it is countered too, and the player's own
// view lists both prices.
func TestAnOverloadedMissionBriefingSpellIsExiledWhenCountered(t *testing.T) {
	b := missionBriefingRift(t)
	for i := range b.me.Graveyard.Cards {
		b.me.Graveyard.Cards[i].AddKnower(b.me.ID) // a graveyard is public
	}
	found := map[string]bool{}
	v := protocol.ViewOfGameFor(b.g, b.me.ID.String())
	for _, s := range v.Seats {
		for _, c := range s.Graveyard.Cards {
			if c.InstanceID == b.rift.String() {
				for _, ac := range c.AlternativeCosts {
					found[ac.Key] = true
				}
			}
		}
	}
	if !found["overload"] || !found[game.AltCostKeyGrantedCost] {
		t.Errorf("the view offers %v, want overload and the mana cost", found)
	}
	effectstest.FloatForTest(b.g, b.me, "UCCCCCC")
	if err := b.g.CastSpell(b.me.ID, b.rift, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "overload"}); err != nil {
		t.Fatal(err)
	}
	b.g.WithWriteLock(func() {
		if err := b.g.CounterTargetForEffect(b.rift); err != nil {
			t.Fatal(err)
		}
	})
	if !b.g.Exile.Contains(b.rift) {
		t.Error("the countered spell went to the graveyard")
	}
}

// Controls: "without paying its mana cost" and a granted flashback are
// alternative costs, and only one applies to a spell (CR 118.9a).
func TestAnAlternativeCostGrantStillRefusesOverload(t *testing.T) {
	for name, perm := range map[string]game.CastPermission{
		"without paying": {Cost: "{0}", AltCostKey: game.AltCostKeyGrantedCost, ExileInsteadOfGraveyard: true},
		"flashback":      {AltCostKey: "flashback", ExileOnResolution: true},
		"one life more":  {AltCostKey: game.AltCostKeyGrantedCost, LifeInAddition: 1},
	} {
		t.Run(name, func(t *testing.T) {
			b := riftBoard(t)
			effectstest.AdvanceToMain(t, b.g)
			b.rift = riftIn(b.me)
			b.g.WithWriteLock(func() {
				c, _ := b.g.LookupCardForEffect(b.rift)
				perm.Player, perm.Zone, perm.CastOnly = b.me.ID, game.ZoneGraveyard, true
				b.g.GrantCastPermissionToCardsForEffect(perm, []game.Card{c})
			})
			if keys := effectstest.GrantedKeysFor(b.g, b.me.ID, b.rift, b.zone); effectstest.HasKey(keys, "overload") {
				t.Errorf("offers %v: overload stacked on another alternative cost", keys)
			}
			effectstest.FloatForTest(b.g, b.me, "UCCCCCC")
			if err := b.g.CastSpell(b.me.ID, b.rift, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "overload"}); err == nil {
				t.Error("overloaded a spell cast for another alternative cost")
			}
		})
	}
}
