package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// concede_other_clocks_test.go covers Config.ConcedeOtherClocks (#9306): a
// bot at 40 life whose next hit loses to poison or to commander damage.

// clockGame is one table, played a turn at a time: odd turns are the
// bot's, at its main phase, and even ones the opponent's.
type clockGame struct {
	bot   []seatOpt
	board []protocol.CardView
	edit  func(*protocol.GameView)
	moves []legal.Move
	turns func(turn int) (active int, step string)
}

func (g clockGame) at(turn int) aiseat.Input {
	active, step := (turn+1)%2, "precombat_main"
	if g.turns != nil {
		active, step = g.turns(turn)
	}
	me := append([]seatOpt{withHandCount(0)}, g.bot...)
	v := newView([]protocol.PlayerView{newSeat(0, me...), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{land(cardID(90), 0), land(cardID(91), 0)}, g.board...)...),
		withTurn(turn, active, step))
	v.Settings = &protocol.TableSettingsView{StartingLife: 40, CommanderDamage: 21}
	if g.edit != nil {
		g.edit(&v)
	}
	return input(0, v, append([]legal.Move{passMove(0)}, g.moves...)...)
}

// concedesOn is the turn the bot concedes on within ten, or 0.
func (g clockGame) concedesOn(p *heuristic.Policy) int {
	for turn := 1; turn <= 10; turn++ {
		if p.ShouldConcede(g.at(turn)) {
			return turn
		}
	}
	return 0
}

func poisonCounters(n int) seatOpt { return func(p *protocol.PlayerView) { p.Poison = n } }

func withCommanderDamage(id string, n int) seatOpt {
	return func(p *protocol.PlayerView) { p.CommanderDamage = map[string]int{id: n} }
}

const clockThreat = 20

// poisoned: 9 poison, and an opponent's 1/1 with infect.
func poisoned(opts ...cardOpt) clockGame {
	return clockGame{
		bot:   []seatOpt{poisonCounters(9)},
		board: []protocol.CardView{creature(cardID(clockThreat), 1, "Glistener Elf", 1, 1, append([]cardOpt{keywords("infect")}, opts...)...)},
	}
}

// commanded: 17 damage from an opponent's 4/4 commander.
func commanded(opts ...cardOpt) clockGame {
	return clockGame{
		bot:   []seatOpt{withCommanderDamage(cardID(clockThreat), 17)},
		board: []protocol.CardView{creature(cardID(clockThreat), 1, "General", 4, 4, append([]cardOpt{commander()}, opts...)...)},
	}
}

func (g clockGame) with(edit func(*clockGame)) clockGame {
	edit(&g)
	return g
}

func (g clockGame) seat(opts ...seatOpt) clockGame {
	g.bot = append(append([]seatOpt(nil), g.bot...), opts...)
	return g
}

func (g clockGame) cards(cards ...protocol.CardView) clockGame {
	g.board = append(append([]protocol.CardView(nil), g.board...), cards...)
	return g
}

func (g clockGame) view(edit func(*protocol.GameView)) clockGame {
	g.edit = edit
	return g
}

func TestConcedeOtherClocksSwitch(t *testing.T) {
	if !heuristic.DefaultConfig().ConcedeOtherClocks || heuristic.BaselineConfig().ConcedeOtherClocks {
		t.Error("want ConcedeOtherClocks on in DefaultConfig and off in BaselineConfig")
	}
}

// The positions that are lost: the bot concedes on the third turn with the
// switch on, and never with it off.
func TestConcedesOneHitFromPoisonOrCommanderDamage(t *testing.T) {
	stolen := commanded(func(c *protocol.CardView) { c.Owner = seatID(2).String() })
	for name, g := range map[string]clockGame{
		"infect":                           poisoned(),
		"toxic":                            {bot: []seatOpt{poisonCounters(8)}, board: []protocol.CardView{creature(cardID(clockThreat), 1, "Toxic", 1, 1, keywords("toxic 2"))}},
		"infect, only tapped":              poisoned(tapped()),
		"infect, only summoning sick":      poisoned(sick()),
		"commander damage":                 commanded(),
		"a commander its thief controls":   stolen,
		"the bot's own commander, stolen":  commanded(func(c *protocol.CardView) { c.Owner = seatID(0).String() }),
		"commander damage, the table's 15": commanded().seat(withCommanderDamage(cardID(clockThreat), 11)).view(func(v *protocol.GameView) { v.Settings.CommanderDamage = 15 }),
		"beside a mana rock":               poisoned().cards(clockRock()),
		"a commander far out of reach":     poisoned().seat(withCommand(creature(cardID(50), 0, "Mine", 6, 6, commander(), withCost("{4}{R}{R}")))),
		"poison, at a life lock":           poisoned().seat(withCantLose("life")),
	} {
		t.Run(name, func(t *testing.T) {
			if got := g.concedesOn(heuristic.New()); got != 3 {
				t.Errorf("conceded on turn %d, want 3", got)
			}
			if got := g.concedesOn(withConfig(func(c *heuristic.Config) { c.ConcedeOtherClocks = false })); got != 0 {
				t.Errorf("switch off: conceded on turn %d, want never", got)
			}
		})
	}
}

func clockRock() protocol.CardView {
	c := creature(cardID(60), 0, "Sol Ring", 0, 0)
	c.TypeLine = "Artifact"
	c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}{C}"}}
	return c
}

func ownPermanent(typeLine string, edit ...func(*protocol.CardView)) protocol.CardView {
	c := creature(cardID(61), 0, "Permanent", 0, 0)
	c.TypeLine = typeLine
	for _, e := range edit {
		e(&c)
	}
	return c
}

// Everything that leaves the position in doubt: the bot plays on.
func TestPlaysOnWhenAnotherClockIsInDoubt(t *testing.T) {
	restricted := func(c *protocol.CardView) { c.Restrictions = []string{"cant_attack"} }
	wontUntap := func(c *protocol.CardView) { c.Tapped, c.NoUntap = true, &protocol.NoUntapView{Static: true} }
	activated := func(c *protocol.CardView) { c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Label: "animate"}} }
	cases := map[string]clockGame{
		"40 life and no clock at all":    {board: []protocol.CardView{creature(cardID(clockThreat), 1, "Bear", 4, 4)}},
		"poison, but no infect or toxic": {bot: []seatOpt{poisonCounters(9)}, board: []protocol.CardView{creature(cardID(clockThreat), 1, "Bear", 4, 4)}},
		"poison, one short":              poisoned().seat(poisonCounters(8)),
		"toxic on a creature with no power": {bot: []seatOpt{poisonCounters(9)},
			board: []protocol.CardView{creature(cardID(clockThreat), 1, "Toxic", 0, 1, keywords("toxic 2"))}},
		"two infect creatures that need each other": poisoned().seat(poisonCounters(8)).cards(creature(cardID(21), 1, "Elf", 1, 1, keywords("infect"))),
		"double strike is one hit":                  poisoned(keywords("double strike")).seat(poisonCounters(8)),
		"commander damage, one short":               commanded().seat(withCommanderDamage(cardID(clockThreat), 16)),
		"commander damage from another commander":   commanded().seat(withCommanderDamage(cardID(22), 20)),
		"a commander that never hit the bot": commanded(func(c *protocol.CardView) { c.Power = 21 }).
			seat(withCommanderDamage(cardID(22), 5)),
		"the commander is in the command zone": commanded().with(func(g *clockGame) {
			g.board = []protocol.CardView{creature(cardID(23), 1, "Bear", 4, 4)}
		}),
		"a higher commander damage setting": commanded().view(func(v *protocol.GameView) { v.Settings.CommanderDamage = 30 }),
		"no settings on the wire":           commanded().view(func(v *protocol.GameView) { v.Settings = nil }),
		"last seat standing":                poisoned().view(func(v *protocol.GameView) { v.Seats[1].Eliminated, v.Seats[2].Eliminated = true, true }),
		"infect, can't lose to poison":      poisoned().seat(withCantLose("poison")),
		"can't lose to commander damage":    commanded().seat(withCantLose("commander_damage")),
		"a Two-Headed Giant team":           poisoned().seat(poisonCounters(14)).view(teamsOfTwo),
		"a goaded creature": poisoned(func(c *protocol.CardView) {
			c.GoadedBy, c.Goaders = seatID(0).String(), []string{seatID(0).String()}
		}),
	}
	for name, base := range map[string]func(...cardOpt) clockGame{"poison": poisoned, "commander damage": commanded} {
		for what, g := range map[string]clockGame{
			"a card in hand":           base().seat(withHandCount(1)),
			"a creature":               base().cards(creature(cardID(10), 0, "Mine", 1, 1)),
			"every cause gated":        base().seat(withCantLose("life", "empty_draw", "poison", "commander_damage", "effect")),
			"the threat is a defender": base(keywords("defender")),
			"the threat can't attack":  base(restricted),
			"the threat won't untap":   base(wontUntap),
			"stunned":                  base(tapped(), withCounters("stun", 1)),
			"deals no combat damage":   base(func(c *protocol.CardView) { c.AssignsNoCombatDamage = true }),
			"not a creature":           base(func(c *protocol.CardView) { c.TypeLine = "Legendary Artifact — Vehicle" }),
			"barred from the bot": base(func(c *protocol.CardView) {
				c.AttackTargetRestrictions = []protocol.AttackTargetRestrictionView{{Player: seatID(0).String()}}
			}),
			"an attack cost": base(func(c *protocol.CardView) {
				c.AttackCost = []protocol.CombatCostDemandView{{Kind: "sacrifice", Count: 1}}
			}),
			"protection from a colour": base().seat(func(p *protocol.PlayerView) { p.Keywords = []string{"protection from green"} }),
			"a planeswalker":           base().cards(ownPermanent("Legendary Planeswalker — Jace")),
			"a Vehicle":                base().cards(ownPermanent("Artifact — Vehicle")),
			"a creature land":          base().cards(ownPermanent("Land", activated)),
			"an enchantment":           base().cards(ownPermanent("Enchantment")),
			"an emblem":                base().seat(func(p *protocol.PlayerView) { p.Emblems = []protocol.EmblemView{{}} }),
			"a castable commander":     base().seat(withCommand(creature(cardID(50), 0, "Mine", 3, 3, commander(), withCost("{2}{R}")))),
			"a spell on offer":         base().with(func(g *clockGame) { g.moves = []legal.Move{castMove(t, 0, cardID(70), "Flashback")} }),
			"no turn of the bot's own": base().with(func(g *clockGame) { g.turns = func(int) (int, string) { return 1, "precombat_main" } }),
			"only its own upkeeps":     base().with(func(g *clockGame) { g.turns = func(int) (int, string) { return 0, "upkeep" } }),
			"a phased-out creature": base().view(func(v *protocol.GameView) {
				v.PhasedOut.Cards = []protocol.CardView{creature(cardID(11), 0, "Mine", 3, 3)}
			}),
			"something coming back": base().view(func(v *protocol.GameView) {
				v.DelayedTriggers = []protocol.DelayedTriggerView{{Controller: seatID(0).String()}}
			}),
			"a tax on attacking the bot": base().view(func(v *protocol.GameView) {
				v.Turn.AttackTargets = []protocol.AttackTargetView{{Kind: "player", ID: seatID(0).String(), Tax: "{2}"}}
			}),
			"a life tax on attacking the bot": base().view(func(v *protocol.GameView) {
				v.Turn.AttackTargets = []protocol.AttackTargetView{{Kind: "player", ID: seatID(0).String(), TaxLife: 2}}
			}),
			"a rule that points it elsewhere": base().view(func(v *protocol.GameView) {
				v.AttackDirections = []protocol.AttackDirectionView{{Direction: "left", Nearest: map[string]string{seatID(1).String(): seatID(2).String()}}}
			}),
			"its controller is out of the game": base().view(func(v *protocol.GameView) { v.Seats[1].Eliminated = true }),
			"a combat shield":                   base().view(func(v *protocol.GameView) { v.PlayerShields = []protocol.PlayerShieldView{{CombatOnly: true}} }),
		} {
			cases[name+": "+what] = g
		}
	}
	for name, g := range cases {
		t.Run(name, func(t *testing.T) {
			if got := g.concedesOn(heuristic.New()); got != 0 {
				t.Errorf("conceded on turn %d, want never", got)
			}
		})
	}
}

// teamsOfTwo seats the bot and seat 2 against seat 1 and a fourth.
func teamsOfTwo(v *protocol.GameView) {
	v.Seats = append(v.Seats, newSeat(3))
	v.Seats[0].Team, v.Seats[2].Team = 1, 1
	v.Seats[1].Team, v.Seats[3].Team = 2, 2
}

// At an Emperor table only a neighbour's creature is a threat, and an
// emperor never concedes for its generals.
func TestOtherClocksAtAnEmperorTable(t *testing.T) {
	concedes := func(me, killer int) bool {
		p := heuristic.New()
		for turn := 1; turn <= 6; turn++ {
			seats := emperorSeats()
			seats[me].Life, seats[me].Hand.Count, seats[me].Poison = 40, 0, 9
			active := me
			if turn%2 == 0 {
				active = killer
			}
			v := newView(seats, withBattlefield(creature(cardID(clockThreat), killer, "Elf", 1, 1, keywords("infect"))), withTurn(turn, active, "precombat_main"))
			if p.ShouldConcede(input(me, v, passMove(me))) {
				return true
			}
		}
		return false
	}
	if !concedes(0, 5) {
		t.Error("a general played on against its neighbour's lethal infect")
	}
	if concedes(0, 4) {
		t.Error("a general conceded to a creature that can't attack it")
	}
	if concedes(1, 3) {
		t.Error("the emperor conceded with both generals in the game")
	}
}

// The count starts over when the threat goes away, here for one turn.
func TestOtherClockCountResets(t *testing.T) {
	for name, g := range map[string]clockGame{"poison": poisoned(), "commander damage": commanded()} {
		p, gone := heuristic.New(), g
		gone.board = nil
		for turn := 1; turn <= 5; turn++ {
			in := g.at(turn)
			if turn == 3 {
				in = gone.at(turn)
			}
			if p.ShouldConcede(in) {
				t.Fatalf("%s: conceded on turn %d, two turns after the threat left", name, turn)
			}
			if turn == 3 && p.HopelessTurns() != 0 {
				t.Fatalf("%s: %d hopeless turns with the threat gone, want 0", name, p.HopelessTurns())
			}
		}
		if !p.ShouldConcede(g.at(6)) {
			t.Errorf("%s: want a concession after three fresh turns", name)
		}
	}
}
