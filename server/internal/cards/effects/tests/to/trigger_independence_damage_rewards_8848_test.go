package teststo

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_damage_rewards_8848_test.go — #8848: six more
// combat-damage rows that asked beside every other trigger, and the cards
// written with the same helpers. Each now asks only where the order can show.
// It runs on #8742's table (trigger_independence_library_rows_8742_test.go).

const (
	t8848Scion   = "Scion of Calamity"
	t8848Orochi  = "Orochi Soul-Reaver"
	t8848Ramirez = "Ramirez DePietro, Pillager"
	t8848Crasher = "Quartzwood Crasher"
	t8848InkEyes = "Ink-Eyes, Servant of Oni"
	t8848Teller  = "Misfortune Teller"
)

// t8848Board gives the opponent an artifact and one card in the graveyard,
// makes Ramirez and Breeches Pirates and Edward's hitter a Vehicle, and then
// runs more.
func t8848Board(dead game.Card, more func(g *game.Game, me, opp *game.Player)) func(*game.Game, *game.Player, *game.Player) {
	return func(g *game.Game, me, opp *game.Player) {
		effectstest.PushCatalogPermanent(g, opp.ID, "Enemy Relic", "Artifact", "", false)
		dead.InstanceID, dead.Owner, dead.Controller = uuid.New(), opp.ID, opp.ID
		opp.Graveyard.PushTop(dead)
		for i := range g.Battlefield.Cards {
			switch c := &g.Battlefield.Cards[i]; c.Name {
			case t8848Ramirez, "Breeches, Brazen Plunderer":
				c.TypeLine = "Creature — Human Pirate"
			case "Joven and Chandler":
				c.OracleID = "86b47725-1764-4716-993d-e4dfcea2346c" // the playtest card, not its namesake
			case "Edward Kenway":
				c.TypeLine = "Artifact Creature — Vehicle"
			}
		}
		if more != nil {
			more(g, me, opp)
		}
	}
}

var (
	t8848Bear    = game.Card{Name: "Dead Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}
	t8848Land    = game.Card{Name: "Dead Land", TypeLine: "Basic Land — Forest"}
	t8848Instant = game.Card{Name: "Dead Instant", TypeLine: "Instant", ManaCost: "{U}"}
	// t8848Knight has an ability other combat could feel.
	t8848Knight = game.Card{Name: "Dead Knight", TypeLine: "Creature — Human Knight", ManaCost: "{1}{W}", Power: 2, Toughness: 2, Keywords: []string{"exalted"}}
)

// Each row beside a counter on the partner and beside a token: no prompt, the
// row does its part, and both orders give that state.
func TestDamageRewardRowsBesideWhatTheyCantTouchDoNotAsk8848(t *testing.T) {
	parallelUnlessRace(t)
	for _, r := range []struct {
		name string
		dead game.Card
		did  []string
	}{
		{t8848Scion, t8848Bear, []string{"graveyard: Dead Bearmap[]false, Enemy Relicmap[]false\n"}},
		{"Sunder Shaman", t8848Bear, []string{"graveyard: Dead Bearmap[]false, Enemy Relicmap[]false\n"}},
		{"Joven and Chandler", t8848Bear, []string{"graveyard: Dead Bearmap[]false, Enemy Relicmap[]false\n"}},
		{"Rustmouth Ogre", t8848Bear, []string{"graveyard: Dead Bearmap[]false, Enemy Relicmap[]false\n"}},
		{t8848Orochi, t8848Bear, []string{"Treasuremap[]false", "Library 1-0map[]false, "}},
		{t8848Ramirez, t8848Bear, []string{"exile: Library 1-0map[]false\n", "may play: [Library 1-0]\n"}},
		{"Edward Kenway", t8848Bear, []string{"exile: Library 1-0map[]false\n"}},
		{"Rev, Tithe Extractor", t8848Bear, []string{"exile: Library 1-0map[]false\n", "Treasuremap[]false"}},
		{t8848Crasher, t8848Bear, []string{"Dinosaur Beastmap[]false"}},
		{t8848InkEyes, t8848Bear, []string{"Dead Bearmap[]false, "}},
		{t8848Teller, t8848Bear, []string{"exile: Dead Bearmap[]false\n", "Roguemap[]false"}},
		{t8848Teller, t8848Land, []string{"exile: Dead Landmap[]false\n", "Treasuremap[]false"}},
		{t8848Teller, t8848Instant, []string{"exile: Dead Instantmap[]false\n", "life 43\n"}},
	} {
		for _, partner := range []string{"Slith Strider", "Precinct Captain"} {
			t.Run(fmt.Sprintf("%s, %s, beside %s", r.name, r.dead.Name, partner), func(t *testing.T) {
				tb := t8742Table{attackers: []string{r.name, partner}, setup: t8848Board(r.dead, nil)}
				g, _ := tb.start(t, game.TriggerOrderWhenItMatters)
				if ch := t8742Settle(t, g, false); ch != nil {
					t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
				}
				got := t8742State(g, false)
				for _, want := range r.did {
					if !strings.Contains(got, want) {
						t.Errorf("the row did not do its part, want %q in\n%s", want, got)
					}
				}
				for _, reverse := range []bool{false, true} {
					h, _ := tb.start(t, game.TriggerOrderAlways)
					if t8742Settle(t, h, reverse) == nil {
						t.Fatal("a player who always orders wasn't asked: the comparison proves nothing")
					}
					if other := t8742State(h, false); other != got {
						t.Errorf("reversed %v gives another state:\n%s\nwant\n%s", reverse, other, got)
					}
				}
			})
		}
	}
}

// The rows still ask where another trigger can change what they do or see, or
// where something in play watches what they do.
func TestDamageRewardRowsStillAskWhereTheOrderShows8848(t *testing.T) {
	parallelUnlessRace(t)
	// A creature a static keeps alive by counting what a row removes.
	counts := func(name, line string) func(*game.Game, *game.Player, *game.Player) {
		return func(g *game.Game, _, opp *game.Player) {
			effectstest.PushCatalogPermanent(g, opp.ID, name, line, effectstest.OracleByName(name), false)
		}
	}
	etherium := counts("Master of Etherium", "Artifact Creature — Vedalken Wizard")
	mortivore := counts("Mortivore", "Creature — Lhurgoyf")
	theirCommander := func(_ *game.Game, _, opp *game.Player) {
		opp.Graveyard.Cards[len(opp.Graveyard.Cards)-1].IsCommander = true
	}
	legend := game.Card{Name: "Dead Legend", TypeLine: "Legendary Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}
	warden := game.Card{Name: "Soul Warden", TypeLine: "Creature — Human Cleric", ManaCost: "{W}", Power: 1, Toughness: 1, OracleID: effectstest.OracleByName("Soul Warden")}
	for _, c := range []struct {
		name string
		with string // the other attacker
		row  string
		dead game.Card
		more func(*game.Game, *game.Player, *game.Player)
		mine []string
		// theirs are the opponent's permanents.
		theirs []string
	}{
		{name: "Scion beside another on the one artifact", row: t8848Scion, with: "Sunder Shaman"},
		{name: "Scion with a watcher of the artifact", row: t8848Scion, with: "Slith Strider", mine: []string{"Disciple of the Vault"}},
		{name: "Scion with a creature sized by artifacts", row: t8848Scion, with: "Precinct Captain", more: etherium},
		{name: "Orochi beside a mill of that library", row: t8848Orochi, with: t8742Shinobi},
		{name: "Orochi beside a may draw", row: t8848Orochi, with: "Ninja of the Deep Hours"},
		{name: "Orochi with an entry watcher", row: t8848Orochi, with: "Slith Strider", mine: []string{"Soul Warden"}},
		{name: "Orochi with a static that kills the 2/2", row: t8848Orochi, with: "Slith Strider", theirs: []string{"Night of Souls' Betrayal"}},
		{name: "Ramirez beside another exile of that library", row: t8848Ramirez, with: t8742Shinobi},
		{name: "Ramirez beside a may draw", row: t8848Ramirez, with: "Ninja of the Deep Hours"},
		{name: "Ramirez with an exile watcher", row: t8848Ramirez, with: "Slith Strider", theirs: []string{"Laelia, the Blade Reforged"}},
		// One trigger for every opponent hit (#9065), which no step says yet.
		{name: "Breeches is not described", row: "Breeches, Brazen Plunderer", with: "Slith Strider"},
		// Soul's Attendant's "you may": Soul Warden's fixed gain commutes (#9791).
		{name: "Crasher with an entry watcher", row: t8848Crasher, with: "Slith Strider", mine: []string{"Soul's Attendant"}},
		{name: "Crasher's token can die on entry beside a death watcher", row: t8848Crasher, with: "Slith Strider", theirs: []string{"Night of Souls' Betrayal", "Blood Artist"}, more: func(g *game.Game, _, _ *game.Player) {
			// Big enough to live under the enchantment (CR 704.5f).
			for i := range g.Battlefield.Cards {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 3, 3
			}
		}},
		{name: "Teller's Rogue can die on entry beside a death watcher", row: t8848Teller, with: "Slith Strider", theirs: []string{"Night of Souls' Betrayal", "Blood Artist"}},
		{name: "Ink-Eyes beside a draw", row: t8848InkEyes, with: "Soulknife Spy"},
		{name: "Ink-Eyes with an entry watcher", row: t8848InkEyes, with: "Slith Strider", mine: []string{"Soul Warden"}},
		{name: "Ink-Eyes on a card with an ability", row: t8848InkEyes, with: "Precinct Captain", dead: warden},
		{name: "Ink-Eyes on a keyword the table reads", row: t8848InkEyes, with: "Slith Strider", dead: t8848Knight},
		{name: "Ink-Eyes on a legend", row: t8848InkEyes, with: "Slith Strider", dead: legend},
		{name: "Ink-Eyes on a commander", row: t8848InkEyes, with: "Slith Strider", more: theirCommander},
		{name: "Ink-Eyes with a static that sizes creatures", row: t8848InkEyes, with: "Slith Strider", theirs: []string{"Night of Souls' Betrayal"}},
		{name: "Teller beside Ink-Eyes on the same card", row: t8848Teller, with: t8848InkEyes},
		{name: "Teller with an entry watcher", row: t8848Teller, with: "Slith Strider", mine: []string{"Soul Warden"}},
		{name: "Teller on a commander", row: t8848Teller, with: "Slith Strider", more: theirCommander},
		{name: "Teller with a creature sized by graveyards", row: t8848Teller, with: "Slith Strider", more: mortivore},
		{name: "Teller gaining life beside a life watcher", row: t8848Teller, with: "Slith Strider", dead: t8848Instant, mine: []string{"Dawn of Hope"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dead := c.dead
			if dead.Name == "" {
				dead = t8848Bear
			}
			tb := t8742Table{attackers: []string{c.row, c.with}, mine: c.mine, theirs: c.theirs, setup: t8848Board(dead, c.more)}
			g, _ := tb.start(t, game.TriggerOrderWhenItMatters)
			ch := t8742Settle(t, g, false)
			if ch == nil {
				t.Fatal("the order can show, and nothing was asked")
			}
			t.Log(ch.TriggerOrderWhy)
		})
	}
}

// The Teller gains life only from a card that is neither a creature nor a
// land, so a life watcher stays quiet beside its other two rewards.
func TestDamageRewardRowsReadWhatTheyKnow8848(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name string
		row  string
		mine string
		dead game.Card
	}{
		{"the Teller gains no life from a land", t8848Teller, "Dawn of Hope", t8848Land},
		{"nor from a creature", t8848Teller, "Dawn of Hope", t8848Bear},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, _ := t8742Table{attackers: []string{c.row, "Slith Strider"}, mine: []string{c.mine}, setup: t8848Board(c.dead, nil)}.start(t, game.TriggerOrderWhenItMatters)
			if ch := t8742Settle(t, g, false); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
		})
	}
}

// The Crasher's token is as big as the damage: Garruk's Uprising, a watcher
// of power 4 or greater, is set aside for 3. For 4 it triggers, and its
// draw is read as one more item of the batch (#10321): it commutes with
// Slith Strider's counter, so neither asks.
func TestTheCrashersTokenIsSizedByTheDamage8848(t *testing.T) {
	parallelUnlessRace(t)
	for damage, asks := range map[int]bool{3: false, 4: false} {
		t.Run(fmt.Sprint(damage), func(t *testing.T) {
			g, me := t8742Table{attackers: []string{t8848Crasher, "Slith Strider"}, damage: damage, mine: []string{"Garruk's Uprising"}}.start(t, game.TriggerOrderWhenItMatters)
			if got := t8742Settle(t, g, false) != nil; got != asks {
				t.Errorf("asked %v, want %v", got, asks)
			}
			n := 0
			for _, c := range g.Battlefield.Cards {
				if c.Name == "Dinosaur Beast" {
					n++
					if c.Power != damage || c.Toughness != damage || c.Controller != me.ID {
						t.Errorf("the token is %d/%d", c.Power, c.Toughness)
					}
				}
			}
			if n != 1 {
				t.Errorf("%d tokens, want 1", n)
			}
		})
	}
}

// Throat Slitter destroys the damaged player's creature, and asks beside a
// watcher of creatures dying.
func TestThroatSlitterAsksOnlyBesideADeathWatcher8848(t *testing.T) {
	parallelUnlessRace(t)
	victim := func(g *game.Game, _, opp *game.Player) {
		effectstest.PushCatalogPermanent(g, opp.ID, "Enemy Bear", "Creature — Bear", "", false)
	}
	for _, watched := range []bool{false, true} {
		tb := t8742Table{attackers: []string{"Throat Slitter", "Slith Strider"}, setup: victim}
		if watched {
			tb.theirs = []string{"Blood Artist"}
		}
		g, _ := tb.start(t, game.TriggerOrderWhenItMatters)
		if got := t8742Settle(t, g, false) != nil; got != watched {
			t.Errorf("with a death watcher %v: asked %v", watched, got)
		}
	}
}

// Thieving Amalgam's upkeep row takes the same step as Orochi's.
func TestThievingAmalgamsUpkeepRowIsDescribed8848(t *testing.T) {
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Thieving Amalgam")) {
		if len(r.Watches) == 1 && r.Watches[0] == game.EventBeginUpkeep {
			if len(r.Footprint) != 1 || r.Footprint[0].Kind != game.FootprintManifestThatPlayersTop {
				t.Errorf("%q declares %v", r.Key, r.Footprint)
			}
			return
		}
	}
	t.Fatal("no upkeep row")
}
