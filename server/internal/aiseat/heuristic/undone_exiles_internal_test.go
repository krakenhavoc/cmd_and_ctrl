package heuristic

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// undone_exiles_internal_test.go is what Config.CreditUndoneExiles (#9449)
// credits; the boards it was written for are aiseat/undone_exile_bot_test.go.

// undoneBoard is a 6/6 of the bot's under a Banisher Priest's enters trigger,
// with one removal spell at the Priest.
type undoneBoard struct {
	view   protocol.GameView
	priest *protocol.CardView
	mine   *protocol.CardView
	spell  protocol.CardView
	extra  []targetRef // further picks of the spell
	spent  []string    // what it sacrifices
	mate   string
}

const (
	undonePriest = "11111111-1111-4111-8111-111111111111"
	undoneMine   = "22222222-2222-4222-8222-222222222222"
	undoneSpell  = "33333333-3333-4333-8333-333333333333"
)

func newUndoneBoard() (*undoneBoard, uuid.UUID) {
	me, foe, third := uuid.New(), uuid.New(), uuid.New()
	b := &undoneBoard{mate: third.String()}
	b.view.Seats = []protocol.PlayerView{{ID: me.String(), Life: 40}, {ID: foe.String(), Life: 40}, {ID: third.String(), Life: 40}}
	b.view.Battlefield.Cards = []protocol.CardView{
		{InstanceID: undonePriest, Name: "Banisher Priest", TypeLine: "Creature — Human Cleric", Power: 2, Toughness: 2,
			Owner: foe.String(), Controller: foe.String(),
			AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Enters: true, Label: "Exile target creature an opponent controls until this creature leaves the battlefield",
				Purpose: &protocol.PurposeView{ExilesUntilLeaves: true}}}},
		{InstanceID: undoneMine, Name: "Colossal Dreadmaw", TypeLine: "Creature — Dinosaur", ManaCost: "{4}{G}{G}", Power: 6, Toughness: 6,
			Owner: me.String(), Controller: me.String()},
	}
	b.priest, b.mine = &b.view.Battlefield.Cards[0], &b.view.Battlefield.Cards[1]
	b.view.StackItems = []protocol.StackItemView{{ID: "trigger", Kind: "triggered", Controller: foe.String(), SourceCardID: undonePriest,
		Label:   "Banisher Priest — exile target creature an opponent controls until this creature leaves the battlefield",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: undoneMine}}}}
	b.spell = protocol.CardView{InstanceID: undoneSpell, Name: "Murder", TypeLine: "Instant", Owner: me.String(), Controller: me.String(),
		Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}}}
	return b, me
}

// credit is what the spell at the Priest is credited, and what losing the
// 6/6 costs.
func (b *undoneBoard) credit(me uuid.UUID, off func(*Config)) (got, loss float64) {
	cfg := DefaultConfig()
	if off != nil {
		off(&cfg)
	}
	p := NewWithConfig(cfg)
	st := p.newState(aiseat.Input{View: b.view, Seat: me})
	targets := append([]targetRef{{Kind: "card", ID: undonePriest}}, b.extra...)
	return p.castUndoneExiles(st, &b.spell, castParams{InstanceID: undoneSpell, Targets: targets, SacrificeIDs: b.spent}, targets),
		p.ownLossValue(st, st.bf[undoneMine])
}

func entries(e protocol.TargetPurposeView) *[]protocol.TargetPurposeView {
	return &[]protocol.TargetPurposeView{e}
}

func TestUndoneExileCredit(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(b *undoneBoard)
		want bool
	}{
		{"destroyed", func(*undoneBoard) {}, true},
		{"an indestructible source is not destroyed", func(b *undoneBoard) { b.priest.Abilities = []string{"indestructible"} }, false},
		{"but it is exiled", func(b *undoneBoard) {
			b.priest.Abilities = []string{"indestructible"}
			b.spell.Purpose.RemovesByExile = true
		}, true},
		{"and returned to hand", func(b *undoneBoard) {
			b.priest.Abilities = []string{"indestructible"}
			b.spell.Purpose.RemovesByBounce = true
		}, true},
		{"a shield counter goes instead", func(b *undoneBoard) { b.priest.Counters = map[string]int{"shield": 1} }, false},
		{"a regeneration shield too", func(b *undoneBoard) { b.priest.RegenerationShields = 1 }, false},
		{"2 damage kills it", func(b *undoneBoard) { b.spell.Purpose.Targets = entries(protocol.TargetPurposeView{Damage: 2}) }, true},
		{"1 damage does not", func(b *undoneBoard) { b.spell.Purpose.Targets = entries(protocol.TargetPurposeView{Damage: 1}) }, false},
		{"nor does damage it is protected from", func(b *undoneBoard) {
			b.spell.Colors = []string{"R"}
			b.spell.Purpose.Targets = entries(protocol.TargetPurposeView{Damage: 2})
			b.priest.Protection = []protocol.ProtectionView{{Kind: "color", Value: "R"}}
		}, false},
		{"-2/-2 kills it", func(b *undoneBoard) {
			b.spell.Purpose.Targets = entries(protocol.TargetPurposeView{Pump: &protocol.PumpView{Power: -2, Toughness: -2}})
		}, true},
		{"-1/-1 does not", func(b *undoneBoard) {
			b.spell.Purpose.Targets = entries(protocol.TargetPurposeView{Pump: &protocol.PumpView{Power: -1, Toughness: -1}})
		}, false},
		{"a steal leaves it there", func(b *undoneBoard) { b.spell.Purpose.Steals = true }, false},
		{"a tap leaves it there", func(b *undoneBoard) { b.spell.Purpose.Targets = entries(protocol.TargetPurposeView{Taps: "tap"}) }, false},
		{"the older two-trigger wording", func(b *undoneBoard) {
			b.priest.AbilityRows[0].Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
		}, false},
		{"another trigger of the same source", func(b *undoneBoard) {
			b.priest.AbilityRows = append(b.priest.AbilityRows, protocol.AbilityRowView{Kind: "triggered", Label: "Tap target creature"})
			b.view.StackItems[0].Label = "Banisher Priest — tap target creature"
		}, false},
		{"the trigger is being countered", func(b *undoneBoard) {
			b.view.StackItems = append(b.view.StackItems, protocol.StackItemView{ID: "stifle", Kind: "spell", Controller: b.mate, CountersItem: "trigger"})
		}, false},
		{"another seat's removal takes the source already", func(b *undoneBoard) {
			doom := b.spell
			doom.InstanceID, doom.Controller = "doom", b.mate
			b.view.Stack.Cards = append(b.view.Stack.Cards, doom)
			b.view.StackItems = append(b.view.StackItems, protocol.StackItemView{ID: "doom", Kind: "spell", Controller: b.mate, SourceCardID: "doom",
				Targets: []protocol.TargetRefView{{Kind: "card", ID: undonePriest}}})
		}, false},
		{"another spell takes the 6/6 anyway", func(b *undoneBoard) {
			doom := b.spell
			doom.InstanceID, doom.Controller = "doom", b.mate
			b.view.Stack.Cards = append(b.view.Stack.Cards, doom)
			b.view.StackItems = append(b.view.StackItems, protocol.StackItemView{ID: "doom", Kind: "spell", Controller: b.mate, SourceCardID: "doom",
				Targets: []protocol.TargetRefView{{Kind: "card", ID: undoneMine}}})
		}, false},
		{"so does a second Priest", func(b *undoneBoard) {
			second := *b.priest
			second.InstanceID = "second"
			b.view.Battlefield.Cards = append(b.view.Battlefield.Cards, second)
			it := b.view.StackItems[0]
			it.ID, it.SourceCardID = "trigger 2", "second"
			b.view.StackItems = append(b.view.StackItems, it)
		}, false},
		{"the same spell takes the 6/6", func(b *undoneBoard) { b.extra = []targetRef{{Kind: "card", ID: undoneMine}} }, false},
		{"the 6/6 is sacrificed to cast it", func(b *undoneBoard) { b.spent = []string{undoneMine} }, false},
		{"the pick is another opponent's", func(b *undoneBoard) { b.mine.Owner, b.mine.Controller = b.mate, b.mate }, false},
		{"the pick is a teammate's", func(b *undoneBoard) {
			b.mine.Owner, b.mine.Controller = b.mate, b.mate
			b.view.Seats[0].Team, b.view.Seats[1].Team, b.view.Seats[2].Team = 1, 2, 1
		}, true},
		{"the trigger is a teammate's", func(b *undoneBoard) {
			b.view.Seats[0].Team, b.view.Seats[1].Team, b.view.Seats[2].Team = 1, 1, 2
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, me := newUndoneBoard()
			tc.edit(b)
			got, loss := b.credit(me, nil)
			if want := loss; tc.want && (want <= 0 || math.Abs(got-want) > 1e-9) || !tc.want && got != 0 {
				t.Errorf("credited %.2f, want credit %v (the 6/6 is worth %.2f)", got, tc.want, loss)
			}
			if off, _ := b.credit(me, func(c *Config) { c.CreditUndoneExiles = false }); off != 0 {
				t.Errorf("credited %.2f with the switch off", off)
			}
		})
	}
}

// Two items of one source that pick the same permanent are credited once.
func TestUndoneExileCreditsAPermanentOnce(t *testing.T) {
	b, me := newUndoneBoard()
	it := b.view.StackItems[0]
	it.ID = "copy"
	b.view.StackItems = append(b.view.StackItems, it)
	if got, loss := b.credit(me, nil); math.Abs(got-loss) > 1e-9 {
		t.Errorf("credited %.2f, want one loss of %.2f", got, loss)
	}
}

// An activated ability is credited when its row says how it removes.
func TestUndoneExileCreditForAnActivation(t *testing.T) {
	for name, tc := range map[string]struct {
		pv   protocol.PurposeView
		want bool
	}{
		"destroys":     {protocol.PurposeView{DestroysTarget: true}, true},
		"exiles":       {protocol.PurposeView{RemovesByExile: true}, true},
		"bounces":      {protocol.PurposeView{RemovesByBounce: true}, true},
		"only removes": {protocol.PurposeView{}, false},
	} {
		b, me := newUndoneBoard()
		tc.pv.Answers = &[]string{"remove"}
		seal := protocol.CardView{InstanceID: "seal", TypeLine: "Enchantment", Owner: me.String(), Controller: me.String(),
			ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, Label: "Sacrifice this enchantment", SacrificeSelf: true, Purpose: &tc.pv}}}
		b.view.Battlefield.Cards = append(b.view.Battlefield.Cards, seal)
		p := New()
		st := p.newState(aiseat.Input{View: b.view, Seat: me})
		got := p.rowUndoneExiles(st, st.bf["seal"], activateParams{SourceCardID: "seal", Targets: []targetRef{{Kind: "card", ID: undonePriest}}})
		if got > 0 != tc.want {
			t.Errorf("%s: credited %.2f, want credit %v", name, got, tc.want)
		}
	}
}
