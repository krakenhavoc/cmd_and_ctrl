package testst

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// team_pump_declared_test.go — #4320: an untargeted row whose whole
// effect is "creatures you control get +N/+M and/or gain [keywords] until
// end of turn" declares it as Purpose.TeamPump, so the bot prices it by
// the attack it adds this turn instead of the flat ActivateBase, which
// had Purphoros, God of the Forge pumping a team that never attacked.

func TestTeamPumpGuard(t *testing.T) {
	pump := &game.Pump{Power: 1}
	row := func(p game.Purpose) []effects.ActivatedAbility {
		return []effects.ActivatedAbility{{Label: "a", Cost: effects.ManaCost("{1}"), Purpose: p}}
	}
	cases := []struct {
		name string
		spec effects.Spec
		want string // "" = accepted
	}{
		{"on an activated row", effects.Spec{Activated: row(game.Purpose{TeamPump: pump})}, ""},
		{"a keyword grant", effects.Spec{Activated: row(game.Purpose{TeamPump: &game.Pump{Keywords: []string{"haste"}}})}, ""},
		// #6594: a spell's effect (Overrun) or an enters effect (Craterhoof).
		{"on the card", effects.Spec{Purpose: game.Purpose{TeamPump: pump}}, ""},
		{"per creature on the card", effects.Spec{Purpose: game.Purpose{TeamPump: pump, TeamPumpPerCreature: true}}, ""},
		{"per creature with no pump", effects.Spec{Purpose: game.Purpose{TeamPumpPerCreature: true}}, "without a TeamPump"},
		{"an X drain on the card", effects.Spec{Purpose: game.Purpose{LoseLifeEachOpponentX: true}}, ""},
		{"an X drain on a row", effects.Spec{Activated: row(game.Purpose{LoseLifeEachOpponentX: true})}, "off the card"},
		// #6699: Mortivore's size.
		{"a size that counts graveyards", effects.Spec{Purpose: game.Purpose{SizeCounts: game.SizeCountsAllGraveyardCreatures}}, ""},
		{"a size that counts nothing known", effects.Spec{Purpose: game.Purpose{SizeCounts: "instant"}}, "naming none of lands"},
		// #6724: Gray Merchant's drain by devotion.
		{"a devotion drain on the card", effects.Spec{Purpose: game.Purpose{DevotionDrain: "B"}}, ""},
		{"a devotion drain on a row", effects.Spec{Activated: row(game.Purpose{DevotionDrain: "B"})}, "off the card"},
		{"a devotion drain of no colour", effects.Spec{Purpose: game.Purpose{DevotionDrain: "C"}}, "outside WUBRG"},
		{"a devotion drain beside an X drain", effects.Spec{Purpose: game.Purpose{DevotionDrain: "B", LoseLifeEachOpponentX: true}}, "both"},
		// #6638: a damage amplifier's bonus (Torbran).
		{"a damage bonus on the card", effects.Spec{Purpose: game.Purpose{DamageBonus: &game.DamageBonus{Plus: 2, Colors: "R"}}}, ""},
		{"a damage multiplier on the card", effects.Spec{Purpose: game.Purpose{DamageBonus: &game.DamageBonus{Times: 3}}}, ""},
		{"a damage bonus on a row", effects.Spec{Activated: row(game.Purpose{DamageBonus: &game.DamageBonus{Plus: 2}})}, "off the card"},
		{"a damage bonus of nothing", effects.Spec{Purpose: game.Purpose{DamageBonus: &game.DamageBonus{Times: 1}}}, "adds nothing"},
		{"a damage bonus taking damage away", effects.Spec{Purpose: game.Purpose{DamageBonus: &game.DamageBonus{Plus: -1, Times: 2}}}, "adds nothing"},
		{"a damage bonus of no colour", effects.Spec{Purpose: game.Purpose{DamageBonus: &game.DamageBonus{Plus: 2, Colors: "C"}}}, "outside WUBRG"},
		// #6610: a spell that leaves the opponents no blockers (Taunt).
		{"a shrink on the card", effects.Spec{Purpose: game.Purpose{OpponentsCreaturesShrink: 2}, Static: []game.StaticAbility{effects.B16Anthem(effects.B27CreaturesOpponentsControl, -2, -2)}}, ""},
		{"a shrink on a card with no static", effects.Spec{Purpose: game.Purpose{OpponentsCreaturesShrink: 2}}, "has no Static"},
		{"a shrink on a row", effects.Spec{Activated: row(game.Purpose{OpponentsCreaturesShrink: 2})}, "off the card"},
		{"a negative shrink", effects.Spec{Purpose: game.Purpose{OpponentsCreaturesShrink: -2}}, "negative"},
		// #7588: an exile that lends the picked card's abilities (Hazel's Brewmaster).
		{"an exile that lends", effects.Spec{Activated: []effects.ActivatedAbility{{Label: "a", Cost: effects.ManaCost("{1}"), Targets: effects.TargetCardInGraveyard("target card"),
			Purpose: effects.ForTargets(effects.ExilesAndLends(0, "", game.ExileLends{Cards: "creature", To: game.ExileLendsToFoods, New: 1}))}}, Static: []game.StaticAbility{{Layer: game.Layer6Ability, Borrows: &game.AbilityBorrow{}}}}, ""},
		{"a lend with no borrow", effects.Spec{Activated: []effects.ActivatedAbility{{Label: "a", Cost: effects.ManaCost("{1}"), Targets: effects.TargetCardInGraveyard("target card"),
			Purpose: effects.ForTargets(effects.ExilesAndLends(0, "", game.ExileLends{To: game.ExileLendsToSource}))}}}, "has no Static that borrows"},
		{"a lend with no exile", effects.Spec{Activated: []effects.ActivatedAbility{{Label: "a", Cost: effects.ManaCost("{1}"), Targets: effects.TargetCardInGraveyard("target card"),
			Purpose: effects.ForTargets(game.TargetPurpose{ExileLends: &game.ExileLends{To: game.ExileLendsToSource}})}}, Static: []game.StaticAbility{{Layer: game.Layer6Ability, Borrows: &game.AbilityBorrow{}}}}, "without Exiles"},
		{"a lend to nothing", effects.Spec{Activated: []effects.ActivatedAbility{{Label: "a", Cost: effects.ManaCost("{1}"), Targets: effects.TargetCardInGraveyard("target card"),
			Purpose: effects.ForTargets(effects.ExilesAndLends(0, "", game.ExileLends{}))}}, Static: []game.StaticAbility{{Layer: game.Layer6Ability, Borrows: &game.AbilityBorrow{}}}}, "no reader knows"},
		{"a lend from no known card", effects.Spec{Activated: []effects.ActivatedAbility{{Label: "a", Cost: effects.ManaCost("{1}"), Targets: effects.TargetCardInGraveyard("target card"),
			Purpose: effects.ForTargets(effects.ExilesAndLends(0, "", game.ExileLends{Cards: "elf", To: game.ExileLendsToSource}))}}, Static: []game.StaticAbility{{Layer: game.Layer6Ability, Borrows: &game.AbilityBorrow{}}}}, "lends from"},
		{"no blockers on the card", effects.Spec{Purpose: game.Purpose{OpponentsCantBlock: true}}, ""},
		{"no blockers on a row", effects.Spec{Activated: row(game.Purpose{OpponentsCantBlock: true})}, "off the card"},
		// #7154: a spell that goads every opposing creature (Disrupt Decorum).
		{"a mass goad on the card", effects.Spec{Purpose: game.Purpose{GoadsOpponents: true}}, ""},
		{"a mass goad on a row", effects.Spec{Activated: row(game.Purpose{GoadsOpponents: true})}, "off the card"},
		{"a goaded return on the card", effects.Spec{Purpose: game.Purpose{ReturnsGoadedToOpponent: true}}, ""},
		{"a goaded return on a row", effects.Spec{Activated: row(game.Purpose{ReturnsGoadedToOpponent: true})}, "off the card"},
		{"on a triggered row", effects.Spec{Triggered: []game.TriggeredAbility{{Purpose: game.Purpose{TeamPump: pump}}}}, "off an activated row"},
		// #6608: an attack trigger's pump (Goreclaw).
		{"on an attack trigger", effects.Spec{Triggered: []game.TriggeredAbility{{Purpose: game.Purpose{Fires: game.FiresSelfAttacks, TeamPump: pump, TeamPumpMinPower: 4}}}}, ""},
		{"on another trigger", effects.Spec{Triggered: []game.TriggeredAbility{{Purpose: game.Purpose{Fires: game.FiresYourUpkeep, TeamPump: pump}}}}, "off an activated row"},
		// #8217: a "whenever you attack" pump of the other creatures (Salvation Colossus).
		{"on a you-attack trigger, others only", effects.Spec{Triggered: []game.TriggeredAbility{{Purpose: game.Purpose{Fires: game.FiresYouAttack, TeamPump: pump, TeamPumpOthers: true}}}}, ""},
		{"others with no pump", effects.Spec{Purpose: game.Purpose{TeamPumpOthers: true}}, "TeamPumpOthers without a TeamPump"},
		{"a power floor with no pump", effects.Spec{Purpose: game.Purpose{TeamPumpMinPower: 4}}, "without a TeamPump"},
		// #7155: Return of the Wildspeaker's non-Humans.
		{"all but a subtype", effects.Spec{Purpose: game.Purpose{TeamPump: pump, TeamPumpExceptSubtype: "Human"}}, ""},
		{"all but a subtype with no pump", effects.Spec{Purpose: game.Purpose{TeamPumpExceptSubtype: "Human"}}, "without a TeamPump"},
		{"all but a subtype beside a subtype", effects.Spec{Purpose: game.Purpose{TeamPump: pump, TeamPumpSubtype: "Elf", TeamPumpExceptSubtype: "Human"}}, "beside a TeamPumpSubtype"},
		{"on an any-player row", effects.Spec{Activated: []effects.ActivatedAbility{{Label: "a", Cost: effects.ManaCost("{1}"), AnyPlayer: true,
			Purpose: game.Purpose{TeamPump: pump}}}}, "off an activated row"},
		{"a shrink", effects.Spec{Activated: row(game.Purpose{TeamPump: &game.Pump{Power: -1}})}, "takes power or toughness away"},
		{"a pump that gives nothing", effects.Spec{Activated: row(game.Purpose{TeamPump: &game.Pump{}})}, "gives nothing"},
		// #6724: a permanent's static team grant (Echoing Assault).
		{"a standing grant on the card", effects.Spec{Purpose: game.Purpose{StandingGrant: &game.StandingGrant{Pump: game.Pump{Keywords: []string{"menace"}}, TokensOnly: true}}}, ""},
		{"a standing grant on a row", effects.Spec{Activated: row(game.Purpose{StandingGrant: &game.StandingGrant{Pump: game.Pump{Power: 1}}})}, "off the card"},
		{"a standing grant of nothing", effects.Spec{Purpose: game.Purpose{StandingGrant: &game.StandingGrant{TokensOnly: true}}}, "only adds"},
		{"a standing shrink", effects.Spec{Purpose: game.Purpose{StandingGrant: &game.StandingGrant{Pump: game.Pump{Power: -1, Toughness: 1}}}}, "only adds"},
		// #6693: Mirror Entity's team X/X.
		{"a team X/X on an activated row", effects.Spec{Activated: row(game.Purpose{TeamBaseX: true})}, ""},
		{"a team X/X on the card", effects.Spec{Purpose: game.Purpose{TeamBaseX: true}}, "off an activated row"},
		{"a team X/X beside a pump", effects.Spec{Activated: row(game.Purpose{TeamBaseX: true, TeamPump: pump})}, "beside a TeamPump"},
		{"a capitalised keyword", effects.Spec{Activated: row(game.Purpose{TeamPump: &game.Pump{Keywords: []string{"Haste"}}})}, "not lowercase"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.spec.Name = "Test Card"
			var msg string
			func() {
				defer func() {
					if r := recover(); r != nil {
						msg, _ = r.(string)
					}
				}()
				effects.CheckSpecPurposes(c.spec)
			}()
			switch {
			case c.want == "" && msg != "":
				t.Errorf("refused: %s", msg)
			case c.want != "" && !strings.Contains(msg, c.want):
				t.Errorf("got %q, want a refusal containing %q", msg, c.want)
			}
		})
	}
}

// teamPumpRow is a row whose first sentence pumps or grants keywords to
// every creature its controller controls until end of turn, printed
// amounts only: "{2}{R}: Creatures you control get +1/+0 until end of
// turn." The tail is what the label says after that sentence.
var teamPumpRow = regexp.MustCompile(`^[^:]+: Creatures you control (?:get \+(\d+)/\+(\d+)(?: and gain ([a-z ,]+))?|gain ([a-z ,]+)) until end of turn\.(.*)$`)

// teamPumpUndeclared are rows the pattern finds that declare no TeamPump,
// each for a reason a team pump cannot carry.
var teamPumpUndeclared = map[string]string{
	// "Each opponent loses 2 life." besides: priced by the pump alone,
	// the drain would be worth nothing outside combat.
	"Sauron, the Lidless Eye": "it does something else besides",
}

// teamPumpTails are the declared rows whose label goes on after the team
// pump, and why that does not change the declaration.
var teamPumpTails = map[string]string{
	// "This ability costs {2} less to activate if you control a
	// legendary creature.": the cost, not the effect.
	"Esquire of the King": "a cost reduction",
	// "Soldiers you control gain vigilance until end of turn.": a grant
	// to a subtype, left out, so the declaration is a floor.
	"The Howling Commandos": "a subtype's grant left out",
	// "Activate only as a sorcery.": a timing restriction, SorcerySpeed
	// on the row, not an effect.
	"Shefet Dunes": "a timing restriction",
	// "Activate only during your turn.": a timing restriction, the
	// row's Condition, not an effect.
	"Steadfast Unicorn": "a timing restriction",

	// "Activate only if creatures you control have total power 8 or greater.":
	// the formidable activation condition, the row's Condition, not an effect.
	"Atarka Pummeler": "an activation condition",
	// "If this is the third time this ability has resolved this turn,
	// creatures you control gain first strike until end of turn.": a
	// conditional grant left out, so the declaration is a floor.
	"Inner-Flame Igniter": "a conditional keyword grant left out",
}

// TestTeamPumpRowsDeclareTheirPump holds every catalog activated row of
// its controller's own whose text is a team pump until end of turn to
// declaring it, with the printed amounts and keywords (#4320), and every
// declared TeamPump to such a text. Loyalty abilities are left out: a
// planeswalker's +1 is worth its loyalty too, which a pump priced at
// nothing outside combat would lose. So are rows that declare survive or
// protect, which are answers (#4318 holds them for something to answer).
func TestTeamPumpRowsDeclareTheirPump(t *testing.T) {
	found := 0
	check := func(spec effects.Spec, where string, row effects.ActivatedAbility) {
		m := teamPumpRow.FindStringSubmatch(row.Label)
		declared := row.Purpose.TeamPump
		if m == nil {
			if declared != nil {
				t.Errorf("%s %q declares TeamPump, and its text is not a team pump until end of turn", where, row.Label)
			}
			return
		}
		if row.AnyPlayer || row.Cost.Loyalty != nil || row.Purpose.Answers.HasAny(game.AnswerSurvive|game.AnswerProtect) {
			return
		}
		if _, ok := teamPumpUndeclared[spec.Name]; ok {
			if declared != nil {
				t.Errorf("%s %q declares TeamPump and is listed as undeclared", where, row.Label)
			}
			return
		}
		found++
		if declared == nil {
			t.Errorf("%s %q declares no TeamPump (#4320)", where, row.Label)
			return
		}
		if tail := strings.TrimSpace(m[5]); tail != "" {
			if _, ok := teamPumpTails[spec.Name]; !ok {
				t.Errorf("%s %q goes on after its team pump (%q): list it in teamPumpTails or teamPumpUndeclared", where, row.Label, tail)
			}
		}
		power, _ := strconv.Atoi(m[1])
		toughness, _ := strconv.Atoi(m[2])
		keywords := teamPumpKeywords(m[3] + m[4])
		if declared.Power != power || declared.Toughness != toughness || !slices.Equal(declared.Keywords, keywords) || declared.CantBeBlocked {
			t.Errorf("%s %q declares TeamPump %+v, want +%d/+%d %v", where, row.Label, *declared, power, toughness, keywords)
		}
	}
	for _, spec := range effects.All() {
		for i, row := range spec.Activated {
			check(spec, fmt.Sprintf("%s ability %d", spec.Name, i), row)
		}
		for _, g := range spec.Grants {
			for i, row := range g.Activated {
				check(spec, fmt.Sprintf("%s grant %q ability %d", spec.Name, g.Key, i), row)
			}
		}
	}
	if found < 21 {
		t.Errorf("found %d team-pump rows, want at least the 21 #4320 declared", found)
	}
}

// teamPumpKeywords splits "menace, trample, and lifelink" into its
// keywords, in printed order.
func teamPumpKeywords(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), "and "))
		for _, k := range strings.Split(part, " and ") {
			if k = strings.TrimSpace(k); k != "" {
				out = append(out, k)
			}
		}
	}
	return out
}

// TestPurphorosDeclaresItsTeamPump: the card that started it.
func TestPurphorosDeclaresItsTeamPump(t *testing.T) {
	s, ok := effects.Lookup("4fdbbec2-e921-4b63-958d-f9ba1e417197")
	if !ok || len(s.Activated) != 1 {
		t.Fatalf("Purphoros, God of the Forge is not registered with its one activated ability")
	}
	if got := s.Activated[0].Purpose.TeamPump; got == nil || got.Power != 1 || got.Toughness != 0 || len(got.Keywords) != 0 {
		t.Errorf("Purphoros's row declares TeamPump %+v, want +1/+0", got)
	}
}

// TestFinishersDeclareWhatTheyDo (#6594): Overrun's team pump, Craterhoof
// Behemoth's per-creature one, and Exsanguinate's X drain, so the bot
// prices the kill each makes.
func TestFinishersDeclareWhatTheyDo(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         game.Purpose
	}{
		{"Overrun", "204f9afe-c20b-4933-b5cd-aa572784762a",
			game.Purpose{TeamPump: &game.Pump{Power: 3, Toughness: 3, Keywords: []string{"trample"}}}},
		{"Craterhoof Behemoth", "8c52bd39-0586-48ca-b263-17210cf9feb6",
			game.Purpose{TeamPump: &game.Pump{Power: 1, Toughness: 1, Keywords: []string{"trample"}}, TeamPumpPerCreature: true}},
		{"Exsanguinate", "8164b1e8-3350-465e-8a17-75f57d326344", game.Purpose{LoseLifeEachOpponentX: true}},
		{"Gray Merchant of Asphodel", "38f3b157-0df4-409b-89cc-086e1531cd5b", game.Purpose{DevotionDrain: "B"}},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not registered", c.name)
			continue
		}
		got := s.Purpose
		if got.LoseLifeEachOpponentX != c.want.LoseLifeEachOpponentX || got.DevotionDrain != c.want.DevotionDrain || got.TeamPumpPerCreature != c.want.TeamPumpPerCreature ||
			(got.TeamPump == nil) != (c.want.TeamPump == nil) ||
			(got.TeamPump != nil && (got.TeamPump.Power != c.want.TeamPump.Power || got.TeamPump.Toughness != c.want.TeamPump.Toughness ||
				!slices.Equal(got.TeamPump.Keywords, c.want.TeamPump.Keywords))) {
			t.Errorf("%s declares %+v, want %+v", c.name, got, c.want)
		}
	}
}

// #6638: the damage amplifiers declare the bonus their replacement
// adds, so the bot prices the sources it adds to.
func TestAmplifiersDeclareTheirBonus(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         game.DamageBonus
	}{
		{"Torbran, Thane of Red Fell", "8c3495bf-02e7-4ad9-949d-92eb3d2b662a", game.DamageBonus{Plus: 2, Colors: "R"}},
		{"Fiery Emancipation", "52159875-354c-47f9-bb1c-cd65395fcc68", game.DamageBonus{Times: 3}},
		{"City on Fire", "41eec4e8-92d3-4f98-9346-3a3e3cc602ce", game.DamageBonus{Times: 3}},
		{"Twinflame Tyrant", "321b5cc6-8df6-4292-97a0-a6a3a22f3b55", game.DamageBonus{Times: 2}},
		{"Angrath's Marauders", "2d4976d4-649c-4d42-ac5a-ada4b46a480c", game.DamageBonus{Times: 2}},
		{"Gisela, Blade of Goldnight", "66f9f325-5e8e-4ebf-b5b3-c6410d80f2c5", game.DamageBonus{Times: 2, HalvesTaken: true, AnySource: true}},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", c.name)
			continue
		}
		if got := s.Purpose.DamageBonus; got == nil || *got != c.want {
			t.Errorf("%s declares %+v, want %+v", c.name, got, c.want)
		}
	}
}

// #6610: Taunt from the Rampart declares that it leaves the opponents
// no blockers, so the bot counts the attack it opens.
func TestTauntDeclaresNoBlockers(t *testing.T) {
	s, ok := effects.Lookup("9138a768-d01d-4603-9bae-d3bff6cd2f61")
	if !ok {
		t.Fatal("Taunt from the Rampart is not in the catalog")
	}
	if !s.Purpose.OpponentsCantBlock {
		t.Errorf("Taunt from the Rampart declares %+v, want OpponentsCantBlock", s.Purpose)
	}
}

// #7154: every spell that goads all the creatures its caster's opponents
// control declares it, so the bot prices the attacks it turns away.
func TestMassGoadsDeclareIt(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Disrupt Decorum", "9b084cd4-cc21-4f3a-9ac5-1e1160a31aa6"},
		{"Fast Forward", "c92f78c4-c8ec-4bdb-85f4-3a206b709f0f"},
		{"Taunt from the Rampart", "9138a768-d01d-4603-9bae-d3bff6cd2f61"},
		// #8291: a creature whose enter trigger does the same.
		{"Kardur, Doomscourge", "bc14356c-3a1a-47af-9a6e-2b449de0331f"},
	} {
		s, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", c.name)
			continue
		}
		if !s.Purpose.GoadsOpponents {
			t.Errorf("%s declares %+v, want GoadsOpponents", c.name, s.Purpose)
		}
	}
	// #7939: Immortal Obligation's goaded return to its owner.
	if s, ok := effects.Lookup("b34080fe-69d1-4cc9-9feb-c37762f26a23"); !ok || !s.Purpose.ReturnsGoadedToOpponent {
		t.Errorf("Immortal Obligation declares %+v, want ReturnsGoadedToOpponent", s.Purpose)
	}
}

// TestWildspeakerPumpModeDeclaresItsTeamPump (#7155): Return of the
// Wildspeaker's second mode is +3/+3 to the non-Humans its caster
// controls, and the draw mode declares no pump.
func TestWildspeakerPumpModeDeclaresItsTeamPump(t *testing.T) {
	s, ok := effects.Lookup("2b76f9e9-cd28-4eaf-8674-215c34263f96")
	if !ok {
		t.Fatal("Return of the Wildspeaker is not in the catalog")
	}
	if s.Modes == nil || len(s.Modes.Options) != 2 {
		t.Fatalf("Return of the Wildspeaker has modes %+v, want two", s.Modes)
	}
	pump := s.Modes.Options[1].Purpose
	if got := pump.TeamPump; got == nil || got.Power != 3 || got.Toughness != 3 || len(got.Keywords) != 0 || pump.TeamPumpExceptSubtype != "Human" || pump.TeamPumpSubtype != "" {
		t.Errorf("the pump mode declares %+v, want TeamPump +3/+3 except Humans", pump)
	}
	if s.Modes.Options[0].Purpose.TeamPump != nil || s.Purpose.TeamPump != nil {
		t.Error("the draw mode or the card declares a team pump")
	}
}

// TestGoblinSurprisePumpModeDeclaresItsTeamPump (#7188): Goblin Surprise's
// first mode is +2/+0 to every creature its caster controls, and the
// tokens mode declares no pump.
func TestGoblinSurprisePumpModeDeclaresItsTeamPump(t *testing.T) {
	s, ok := effects.Lookup("79cd09e8-d738-47c0-9473-b6281bec6935")
	if !ok {
		t.Fatal("Goblin Surprise is not in the catalog")
	}
	if s.Modes == nil || len(s.Modes.Options) != 2 {
		t.Fatalf("Goblin Surprise has modes %+v, want two", s.Modes)
	}
	pump := s.Modes.Options[0].Purpose
	if got := pump.TeamPump; got == nil || got.Power != 2 || got.Toughness != 0 || len(got.Keywords) != 0 || pump.TeamPumpSubtype != "" || pump.TeamPumpExceptSubtype != "" {
		t.Errorf("the pump mode declares %+v, want TeamPump +2/+0 to every creature", pump)
	}
	if s.Modes.Options[1].Purpose.TeamPump != nil || s.Purpose.TeamPump != nil {
		t.Error("the tokens mode or the card declares a team pump")
	}
}

// #7141: Elenda's "whenever another creature dies" row declares the
// counter it puts on her, so a block prices the growth its deaths feed.
func TestElendaDeclaresHerGrowth(t *testing.T) {
	s, ok := effects.Lookup("ce35f262-b93f-4409-8b33-26a7ed7abac8")
	if !ok {
		t.Fatal("Elenda, the Dusk Rose is not in the catalog")
	}
	found := false
	for _, tr := range s.Triggered {
		p := tr.Purpose
		if p.SourceCounters == 0 {
			continue
		}
		found = true
		if p.SourceCounters != 1 || !p.DeathPayoff || !p.DeathPayoffAnyCreature || !p.DeathPayoffOthersOnly {
			t.Errorf("Elenda's growth row declares %+v, want a death payoff on any other creature with SourceCounters 1", p)
		}
	}
	if !found {
		t.Error("Elenda declares no SourceCounters row")
	}
}
