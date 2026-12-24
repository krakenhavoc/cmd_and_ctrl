package legal

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7540: which texts can stop an item aimed at the player.
func TestSavesPlayerClause(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"Until your next turn, your life total can't change and you gain protection from everything.", true},
		{"You gain hexproof until your next turn. You gain 3 life.", true},
		{"You and permanents you control gain hexproof until end of turn.", true},
		{"All creatures gain hexproof and indestructible until end of turn. Players gain hexproof until end of turn.", true},
		{"Target player gains shroud until end of turn.", true},
		{"You have hexproof.", true},
		{"You and target permanent you control each gain protection from the chosen player until end of turn.", true},
		{"instead you and each permanent you control gain protection from the color of your choice until end of turn.", true},
		{"Until that player's next turn, they gain protection from everything and their life total can't change.", true},
		{"Until end of turn, your life total can't change, and permanents you control gain hexproof and indestructible.", true},
		{"If you have 5 or less life, you can't lose life this turn, you can't lose the game this turn, and your opponents can't win the game this turn.", true},
		{"Prevent the next 3 damage that would be dealt to any target this turn.", true},
		{"Prevent all damage that would be dealt to you and creatures you control this turn.", true},
		{"Change the target of target spell or ability with a single target.", true},
		{"When this creature enters, you may change a target of target spell or ability to this creature.", true},
		{"You may choose new targets for target spell or ability.", true},
		{"Exile all cards from your hand face down.", true},
		{"Permanents you control gain hexproof until end of turn.", false},
		{"Permanents you control gain hexproof and indestructible until end of turn.", false},
		{"Target creature you control gains hexproof and indestructible until end of turn.", false},
		{"Creatures you control gain protection from the color of your choice until end of turn.", false},
		{"Target creature you control gains hexproof until end of turn. You gain 2 life.", false},
		{"Target creature gains protection from the color of your choice until end of turn. If you have 5 or less life, draw a card.", false},
		{"Prevent all damage that would be dealt to creatures this turn.", false},
		{"Change the text of target spell or permanent by replacing all instances of one color word with another.", false},
		{"Enchanted creature phases out.", false},
		{"If the gift was promised, permanents you control also gain indestructible until end of turn.", false},
	}
	for _, tc := range cases {
		if got := savesPlayer.MatchString(tc.text); got != tc.want {
			t.Errorf("%q: %v, want %v", tc.text, got, tc.want)
		}
	}
}

// A row another object gave the source is not printed on it, so its text is
// unreadable and it keeps the match.
func TestRowPrinterOfAGrantedRow(t *testing.T) {
	c := &game.Card{Name: "Bear"}
	for _, tc := range []struct {
		origin game.AbilityOrigin
		want   *game.Card
	}{
		{game.AbilityOrigin{}, c},
		{game.AbilityOrigin{Grant: "grant:x"}, nil},
		{game.AbilityOrigin{Borrowed: true}, nil},
	} {
		if got := (&enumerator{rowOrigin: tc.origin}).rowPrinter(c); got != tc.want {
			t.Errorf("%+v: %v, want %v", tc.origin, got, tc.want)
		}
	}
}

// #7702: which texts can stop an unblocked attacker's combat damage, at the
// player and at a planeswalker or battle.
func TestStopsUnblockedDamage(t *testing.T) {
	for _, tc := range []struct {
		text              string
		player, permanent bool
	}{
		{"Until your next turn, your life total can't change and you gain protection from everything. All permanents you control phase out.", true, true},
		{"{2}, {T}, Exile The Stasis Coffin: You gain protection from everything until your next turn.", true, false},
		{"You and target permanent you control each gain protection from the chosen player until end of turn.", true, true},
		{"Until end of turn, your life total can't change, and permanents you control gain hexproof and indestructible.", true, false},
		{"Fateful hour — If you have 5 or less life, you can't lose life this turn.", true, false},
		{"Prevent the next 3 damage that would be dealt to any target this turn.", true, false},
		{"You gain hexproof and protection from red until end of turn.", true, false},
		{"Target creature or planeswalker you control gains protection from colorless until end of turn.", false, true},
		{"Exile target permanent you own or control.", false, true},
		{"You gain hexproof until your next turn. You gain 3 life.", false, false},
		{"You gain shroud until end of turn.", false, false},
		{"You and permanents you control gain hexproof until end of turn.", false, false},
		{"Permanents you control gain hexproof and indestructible until end of turn.", false, false},
		{"Target creature you control gains protection from the color of your choice until end of turn.", false, false},
		{"Change the target of target spell or ability with a single target.", false, false},
		{"Exile all cards from your hand face down.", false, false},
	} {
		if got := (&answerWindow{unblockedAtPlayer: true}).stopsUnblockedDamage(tc.text); got != tc.player {
			t.Errorf("at the player, %q: %v, want %v", tc.text, got, tc.player)
		}
		if got := (&answerWindow{unblockedAtPermanent: true}).stopsUnblockedDamage(tc.text); got != tc.permanent {
			t.Errorf("at a planeswalker, %q: %v, want %v", tc.text, got, tc.permanent)
		}
	}
}
