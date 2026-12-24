package aiseat_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// punisher_harm_bot_test.go — #7593. "Lose N life unless you sacrifice a
// creature / discard a card" reached the bot with no harm on any branch,
// so the first option listed always won: the bot exiled its creature to
// Morgul-Knife Wound rather than pay 2 of 40 life, and took Remorseless
// Punishment's 5 at 3 life. Each card is resolved here through the real
// catalog, and the prices on its prompt and the bot's answers read off it.

// punisherTable is a table where the first seat's `name` is about to ask
// the second seat: a 2/2 Bear, an Island and four cards in hand.
type punisherTable struct {
	g        *game.Game
	me, them *game.Player
	source   uuid.UUID // the asking permanent or spell
	bear     uuid.UUID // the victim's creature
	dead     uuid.UUID // a card of the victim's in their graveyard
}

func newPunisherTable(t *testing.T, name, typeLine, oracle string, life int) punisherTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	p := punisherTable{g: g, me: g.Seats[0], them: g.Seats[1], dead: uuid.New()}
	p.source = effectstest.PushCatalogPermanent(g, p.me.ID, name, typeLine, oracle, false)
	p.bear = effectstest.PushVanillaCreature(g, p.them.ID, "Bear", 2, 2)
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island",
			Owner: p.them.ID, Controller: p.them.ID})
		p.them.Graveyard.PushTop(game.Card{InstanceID: p.dead, Name: "Dead Bear", TypeLine: "Creature — Bear",
			Owner: p.them.ID, Controller: p.them.ID})
		for i, typ := range []string{"Instant", "Sorcery", "Artifact", "Enchantment"} {
			p.me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: fmt.Sprintf("Spent %d", i), TypeLine: typ,
				Owner: p.me.ID, Controller: p.me.ID})
		}
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == p.source {
				g.Battlefield.Cards[i].AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: p.bear}
			}
		}
		p.them.Life = life
		// Two seats, so "an opponent chosen at random" is the second.
		g.Seats[2].Eliminated, g.Seats[3].Eliminated = true, true
	})
	g.BumpLayerVersionForTest()
	return p
}

// prices is a prompt's options as "label [life/harm]".
func prices(c *game.PendingChoice) []string {
	var out []string
	for _, o := range c.PickOptions {
		out = append(out, fmt.Sprintf("%s [%d/%d]", o.Label, o.LifeCost, o.Harm))
	}
	return out
}

type punisherCase struct {
	name, oracle string
	// run resolves the ability; the item carries every shape of victim
	// the cards read (a target, the event's player, the params).
	run func(s effects.Spec, g *game.Game, item *game.StackItem) error
	// mine: the asked player controls the ability (a granted trigger on
	// their own creature, "pay life or lose this" of their own card).
	mine   bool
	target string // "", "player" or "card"
	// before answers the controller's own questions on the way.
	before func(t *testing.T, p punisherTable)
	want   []string
	// at40 and dying are the answers the bot gives at 40 life, and at a
	// life total the life branch would take to nothing.
	at40, dying string
}

func triggerBody(i int) func(effects.Spec, *game.Game, *game.StackItem) error {
	return func(s effects.Spec, g *game.Game, item *game.StackItem) error { return s.Triggered[i].Effect(g, item) }
}

func grantedBody(s effects.Spec, g *game.Game, item *game.StackItem) error {
	return s.Grants[0].Triggered[0].Effect(g, item)
}

func activatedBody(s effects.Spec, g *game.Game, item *game.StackItem) error {
	return s.Activated[0].Effect(g, item)
}

func spellBody(s effects.Spec, g *game.Game, item *game.StackItem) error {
	return s.OnResolve(item, effects.NewContext(g, item))
}

var punisherCases = []punisherCase{
	{name: "Morgul-Knife Wound", oracle: "f48b2349-797e-4e79-aea7-2413e78129e1", run: grantedBody, mine: true,
		want: []string{"Exile this creature [0/2]", "Pay 2 life [2/0]"}, at40: "Pay 2 life", dying: "Exile this creature"},
	{name: "Withercrown", oracle: "bc700a38-7467-41fd-861f-940e0e5982bd", run: grantedBody, mine: true,
		want: []string{"Sacrifice this creature [0/2]", "Lose 1 life [1/0]"}, at40: "Lose 1 life", dying: "Sacrifice this creature"},
	{name: "Town-Razer Tyrant", oracle: "9696bb23-06f5-47d6-bc67-bff5f483379b", run: grantedBody, mine: true,
		want: []string{"Sacrifice this permanent [0/2]", "Take 2 damage [2/0]"}, at40: "Take 2 damage", dying: "Sacrifice this permanent"},
	{name: "Carnophage", oracle: "9ac77cfd-7d78-4c8a-bffc-17649a852114", run: triggerBody(0), mine: true,
		want: []string{"Tap this creature [0/1]", "Pay 1 life [1/0]"}, at40: "Pay 1 life", dying: "Tap this creature"},
	{name: "Vectis Dominator", oracle: "1ed63322-f877-4f1c-90bd-e1adb3668d6d", run: activatedBody, target: "card",
		want: []string{"Let it be tapped [0/1]", "Pay life [2/0]"}, at40: "Pay life", dying: "Let it be tapped"},
	{name: "Moonlight Bargain", oracle: "444dea65-9be7-4b64-afd1-eebe44b285be", run: spellBody, mine: true,
		want: []string{"Put it into your graveyard [0/1]", "Pay 2 life [2/0]"}, at40: "Pay 2 life", dying: "Put it into your graveyard"},
	{name: "Blood Clock", oracle: "ef987ddb-25f6-4895-8f83-045254745ea4", run: triggerBody(0),
		want: []string{"Return a permanent you control to its owner's hand [0/1]", "Pay 2 life [2/0]"}, at40: "Pay 2 life", dying: "Return a permanent"},
	{name: "Nazgûl Battle-Mace", oracle: "1ea3ba2d-e88f-4879-92f2-681637094b45", run: grantedBody,
		want: []string{"Pay 3 life [3/0]", "Don't pay [0/1]"}, at40: "Pay 3 life", dying: "Don't pay"},
	{name: "Prince of Thralls", oracle: "e7f3b4bb-ebf5-4e59-8f0b-aa26f78e9edc", run: triggerBody(0),
		want: []string{"Let them take it [0/1]", "Pay 3 life [3/0]"}, at40: "Pay 3 life", dying: "Let them take it"},
	// Declining costs the asked player nothing of their own: no harm, and
	// the free answer is taken.
	{name: "Athreos, God of Passage", oracle: "af206aed-1f58-4f5a-ba42-0e0d1f282940", run: triggerBody(0), target: "player",
		want: []string{"Let it return to hand [0/0]", "Pay 3 life [3/0]"}, at40: "Let it return to hand", dying: "Let it return to hand"},
	{name: "Indulgent Tormentor", oracle: "8b202c63-c961-4590-958f-d17e76610ab5", run: triggerBody(0), target: "player",
		want: []string{"Let them draw a card [0/0]", "Sacrifice a creature [0/2]", "Pay 3 life [3/0]"},
		at40: "Let them draw a card", dying: "Let them draw a card"},
	{name: "Fandaniel, Telophoroi Ascian", oracle: "3909ff79-2103-407c-a812-a5a5a996fce2", run: triggerBody(1),
		want: []string{"Don't sacrifice — lose life [4/0]", "Sacrifice a nontoken creature [0/2]"}, at40: "Don't sacrifice", dying: "Sacrifice a nontoken creature"},
	{name: "Court of Ambition", oracle: "652e71a9-e46f-41b3-8695-76b3606b1955", run: triggerBody(1),
		want: []string{"Lose 3 life [3/0]", "Discard a card [0/1]"}, at40: "Lose 3 life", dying: "Discard a card"},
	{name: "Ob Nixilis, the Adversary", oracle: "a6abb6af-7ea2-43f3-8718-2a077ad0c947", run: activatedBody,
		want: []string{"Lose 2 life [2/0]", "Discard a card [0/1]"}, at40: "Lose 2 life", dying: "Discard a card"},
	{name: "Remorseless Punishment", oracle: "42e07167-b490-46ad-9b5c-b483a4bb64e3", run: spellBody, target: "player",
		want: []string{"Lose 5 life [5/0]", "Sacrifice a creature or planeswalker [0/2]", "Discard two cards [0/2]"},
		at40: "Lose 5 life", dying: "Sacrifice a creature or planeswalker"},
	{name: "Thornplate Intimidator", oracle: "33b6555e-035d-4241-a341-a9b9139ca6f0", run: triggerBody(1), target: "player",
		want: []string{"Lose 3 life [3/0]", "Sacrifice a nonland permanent [0/2]", "Discard a card [0/1]"},
		at40: "Lose 3 life", dying: "Discard a card"},
	{name: "Torment of Venom", oracle: "9e9a7f0b-ffba-43d6-892a-95fd0b8b39f8", run: spellBody, target: "card",
		want: []string{"Lose 3 life [3/0]", "Discard a card [0/1]"}, at40: "Lose 3 life", dying: "Discard a card"},
	{name: "Torment of Scarabs", oracle: "4ba5bcee-fc95-4d05-965e-b1762529ec5f", run: triggerBody(0),
		want: []string{"Lose 3 life [3/0]", "Sacrifice a nonland permanent [0/2]", "Discard a card [0/1]"},
		at40: "Lose 3 life", dying: "Discard a card"},
	{name: "Tergrid's Lantern", oracle: "8485cfaa-1dbf-432b-b5d0-92a6aa6a329b#1", run: activatedBody, target: "player",
		want: []string{"Lose 3 life [3/0]", "Sacrifice a nonland permanent [0/2]", "Discard a card [0/1]"},
		at40: "Lose 3 life", dying: "Discard a card"},
	{name: "Tomb Blade", oracle: "c857de66-f4e0-4e97-ad01-fac623af8225", run: triggerBody(0),
		want: []string{"Lose life equal to the number of creatures you control [1/0]", "Sacrifice a creature [0/2]"},
		at40: "Lose life equal", dying: "Sacrifice a creature"},
	{name: "Bellowing Mauler", oracle: "fa0a4765-5799-4464-88b6-6d1b15889eb5", run: triggerBody(0),
		want: []string{"Lose 4 life [4/0]", "Sacrifice a nontoken creature [0/2]"}, at40: "Lose 4 life", dying: "Sacrifice a nontoken creature"},
	{name: "Mogis, God of Slaughter", oracle: "e5912d21-e188-4b9e-8e92-a6e8196353c6", run: triggerBody(0),
		want: []string{"Take 2 damage [2/0]", "Sacrifice a creature [0/2]"}, at40: "Take 2 damage", dying: "Sacrifice a creature"},
	{name: "Demanding Dragon", oracle: "c8f1e3bd-bbf0-4750-b054-03553fc61850", run: triggerBody(0), target: "player",
		want: []string{"Take 5 damage [5/0]", "Sacrifice a creature [0/2]"}, at40: "Take 5 damage", dying: "Sacrifice a creature"},
	{name: "Enchanter's Bane", oracle: "1f0548f8-5dec-44b5-b5a9-e55fa4366e08", run: triggerBody(0), target: "enchantment",
		want: []string{"Take damage equal to its mana value [3/0]", "Sacrifice the enchantment [0/2]"},
		at40: "Take damage", dying: "Sacrifice the enchantment"},
	{name: "Curse Artifact", oracle: "f08ae501-8b96-40ee-aa7b-c25293ddfa88", run: triggerBody(0),
		want: []string{"Take 2 damage [2/0]", "Sacrifice the artifact [0/2]"}, at40: "Take 2 damage", dying: "Sacrifice the artifact"},
	{name: "Indoraptor, the Perfect Hybrid", oracle: "0dd4bc7b-2ddf-4ca4-912c-59685c41c3b5", run: triggerBody(0),
		want: []string{"Take the damage [1/0]", "Sacrifice a nontoken creature [0/2]"},
		at40: "Take the damage", dying: "Sacrifice a nontoken creature"},
	{name: "Braids, Arisen Nightmare", oracle: "e0445c80-fa53-4c3e-881e-940e9fce7f57", run: triggerBody(0),
		before: func(t *testing.T, p punisherTable) {
			effectstest.AnswerMayChoice(t, p.g, p.me.ID, true)
			effectstest.AnswerChooseCards(t, p.g, p.me.ID, p.source)
		},
		want: []string{"Don't sacrifice — lose 2 life; Braids's controller draws a card [2/0]", "Sacrifice a permanent that shares a card type with it [0/2]"},
		at40: "Don't sacrifice", dying: "Sacrifice a permanent"},
	{name: "Archfiend of Spite", oracle: "6beec974-891f-4354-8621-ac403c07509a", run: triggerBody(0),
		want: []string{"Lose 2 life [2/0]", "Sacrifice 2 permanents [0/4]"}, at40: "Lose 2 life", dying: "Sacrifice 2 permanents"},
	{name: "Osseous Sticktwister", oracle: "33c3a81a-6cea-48c9-b966-67084d96e74f", run: triggerBody(0),
		want: []string{"Neither (take the damage) [1/0]", "Sacrifice a nonland permanent [0/2]", "Discard a card [0/1]"},
		at40: "Neither", dying: "Discard a card"},
}

// ask resolves the case's ability and returns the asked seat's prompt.
func (tc punisherCase) ask(t *testing.T, life int) (punisherTable, *game.PendingChoice) {
	t.Helper()
	p := newPunisherTable(t, tc.name, "Artifact Creature — Test", tc.oracle, life)
	spec, ok := effects.Lookup(tc.oracle)
	if !ok {
		t.Fatalf("%s is not in the catalog", tc.name)
	}
	item := &game.StackItem{
		ID: uuid.New(), Kind: game.StackItemTriggered, Controller: p.me.ID, Owner: p.me.ID, SourceCardID: p.source,
		Trigger: &game.TriggerContext{Event: game.Event{Actor: p.them.ID, Target: p.them.ID, CardID: p.dead, Amount: 2}},
	}
	item.Params.Player, item.Params.Amount = p.them.ID, 2
	if tc.mine {
		item.Controller, item.Owner, item.SourceCardID = p.them.ID, p.them.ID, p.bear
	}
	switch tc.target {
	case "player":
		item.Targets = []game.TargetRef{{Kind: game.TargetPlayer, ID: p.them.ID}}
	case "card":
		item.Targets = []game.TargetRef{{Kind: game.TargetCard, ID: p.bear}}
	case "enchantment":
		id := uuid.New()
		p.g.WithWriteLock(func() {
			p.g.Battlefield.PushTop(game.Card{InstanceID: id, Name: "Shrine", TypeLine: "Enchantment", ManaCost: "{2}{W}",
				Owner: p.them.ID, Controller: p.them.ID})
		})
		item.Targets = []game.TargetRef{{Kind: game.TargetCard, ID: id}}
	}
	p.g.WithWriteLock(func() {
		if err := tc.run(spec, p.g, item); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
	})
	if tc.before != nil {
		tc.before(t, p)
	}
	c := effectstest.LatestOptionPickFor(p.g, p.them.ID)
	if c == nil {
		// A punisher that asks the seats in turn order asks its own
		// controller first ("each player loses 4 life unless …").
		if own := effectstest.LatestOptionPickFor(p.g, p.me.ID); own != nil {
			effectstest.AnswerOptionPick(t, p.g, p.me.ID, 0)
			c = effectstest.LatestOptionPickFor(p.g, p.them.ID)
		}
	}
	if c == nil {
		t.Fatalf("%s asked the second seat nothing: %+v", tc.name, p.g.PendingChoices)
	}
	return p, c
}

func TestPunisherBranchesDeclareWhatTheyCost(t *testing.T) {
	for _, tc := range punisherCases {
		t.Run(tc.name, func(t *testing.T) {
			_, c := tc.ask(t, 40)
			if got := prices(c); strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("options as [life/harm]:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

func TestTheBotWeighsAPunisherByItsLifeTotal(t *testing.T) {
	for _, tc := range punisherCases {
		dying := 0
		for _, o := range tc.want {
			var life, harm int
			if _, err := fmt.Sscanf(o[strings.LastIndex(o, "["):], "[%d/%d]", &life, &harm); err != nil {
				t.Fatal(err)
			}
			dying = max(dying, life)
		}
		for life, want := range map[int]string{40: tc.at40, dying: tc.dying} {
			t.Run(fmt.Sprintf("%s at %d", tc.name, life), func(t *testing.T) {
				p, _ := tc.ask(t, life)
				if got := decideChoice(t, p.g, heuristic.New(), p.them.ID); !strings.Contains(got, ": "+want) {
					t.Errorf("the bot chose %q, want %q", got, want)
				}
			})
		}
	}
}

// Tomb of Annihilation's two punisher rooms ask every player.
func TestTheTombsRoomsDeclareWhatTheyCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { g.Seats[1].Hand.Cards, g.Seats[2].Hand.Cards, g.Seats[3].Hand.Cards = nil, nil, nil })
	effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.FrVenture(t, g, me.ID, effects.TombOfAnnihilationKey)
	for _, room := range []struct {
		settle []any
		want   []string
	}{
		{[]any{"veils-of-fear"}, []string{"Lose 2 life [2/0]", "Discard a card [0/1]"}},
		{nil, []string{"Lose 2 life [2/0]", "Sacrifice a creature, artifact, or land [0/2]"}},
	} {
		g.WithWriteLock(func() {
			if err := (effects.VentureIntoTheDungeon{Player: me.ID}).Apply(&effects.Context{Game: g}); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.FrSettle(t, g, room.settle...)
		c := effectstest.LatestOptionPickFor(g, me.ID)
		if c == nil {
			t.Fatalf("no question for %v", room.want)
		}
		if got := prices(c); strings.Join(got, "\n") != strings.Join(room.want, "\n") {
			t.Errorf("options %v, want %v", got, room.want)
		}
		life := me.Life
		driveChoices(t, g, heuristic.New(), me.ID, 4)
		if me.Life != life-2 {
			t.Errorf("at %d life the bot lost %d, want to pay the 2", life, life-me.Life)
		}
	}
}

// Short of dying, the life branch still loses once it costs more than the
// creature: 4 of 9 life.
func TestTheBotGivesFandanielACreatureWhenTheLifeCostsMore(t *testing.T) {
	for _, tc := range punisherCases {
		if tc.name != "Fandaniel, Telophoroi Ascian" {
			continue
		}
		p, _ := tc.ask(t, 9)
		if got := decideChoice(t, p.g, heuristic.New(), p.them.ID); !strings.Contains(got, ": Sacrifice") {
			t.Errorf("the bot chose %q at 9 life", got)
		}
		driveChoices(t, p.g, heuristic.New(), p.them.ID, 4)
		if p.g.Battlefield.Contains(p.bear) || p.them.Life != 9 {
			t.Errorf("life %d, bear kept %v; want the bear sacrificed for the life", p.them.Life, p.g.Battlefield.Contains(p.bear))
		}
	}
}

// A sacrifice is priced by the cheapest thing its player could give up, so
// a spare token makes it a smaller loss than a creature card.
func TestASpareTokenIsTheCheapestSacrifice(t *testing.T) {
	p := newPunisherTable(t, "Torment of Scarabs", "Enchantment", "4ba5bcee-fc95-4d05-965e-b1762529ec5f", 40)
	token := func(name, typeLine string, power int) uuid.UUID {
		return effectstest.PushToken(p.g, p.them.ID, game.Card{Name: name, TypeLine: typeLine, Power: power, Toughness: power})
	}
	clue := token("Clue", "Token Artifact — Clue", 0)
	big := token("Beast", "Token Creature — Beast", 5)
	p.g.BumpLayerVersionForTest()
	for _, tc := range []struct {
		name string
		ids  []uuid.UUID
		n    int
		want int
	}{
		{"a creature card", []uuid.UUID{p.bear}, 1, 2},
		{"a big token", []uuid.UUID{big}, 1, 2},
		{"a Clue beside them", []uuid.UUID{p.bear, big, clue}, 1, 1},
		{"two of them", []uuid.UUID{p.bear, big, clue}, 2, 3},
		{"nothing", nil, 1, 0},
	} {
		if got := effects.SacrificeHarm(p.g, tc.ids, tc.n); got != tc.want {
			t.Errorf("%s: harm %d, want %d", tc.name, got, tc.want)
		}
	}
}

// Tapping a creature that is tapped already does nothing to its
// controller, so it declares no harm and no life is paid to stop it.
func TestTappingATappedCreatureDeclaresNoHarm(t *testing.T) {
	p := newPunisherTable(t, "Vectis Dominator", "Artifact Creature — Test", "1ed63322-f877-4f1c-90bd-e1adb3668d6d", 40)
	if got := effects.TapHarm(p.g, p.bear); got != effects.HarmCard {
		t.Errorf("an untapped creature: harm %d, want %d", got, effects.HarmCard)
	}
	p.g.WithWriteLock(func() {
		for i := range p.g.Battlefield.Cards {
			if p.g.Battlefield.Cards[i].InstanceID == p.bear {
				p.g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	if got := effects.TapHarm(p.g, p.bear); got != 0 {
		t.Errorf("a tapped creature: harm %d, want 0", got)
	}
}

// decideChoice is the label of the policy's answer to the choice `seat`
// owes, without giving it.
func decideChoice(t *testing.T, g *game.Game, pol aiseat.Policy, seat uuid.UUID) string {
	t.Helper()
	moves := legal.EnumerateFor(g, seat)
	d, err := pol.Decide(context.Background(), aiseat.Input{
		View: protocol.ViewOfGameFor(g, seat.String()), Seat: seat, Moves: moves,
	})
	if err != nil || d.Index < 0 || d.Index >= len(moves) {
		t.Fatalf("Decide: index %d of %d, %v", d.Index, len(moves), err)
	}
	return moves[d.Index].Label
}
