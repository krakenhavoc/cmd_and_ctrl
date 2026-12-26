package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8375: an enters trigger that mills its controller a fixed count
// declares it as SelfMills, so the bot's cast keeps the library's floor
// (heuristic/enters_self_mill.go).
func TestEntersSelfMillsAreDeclared(t *testing.T) {
	cases := []struct {
		name, oracle string
		mills        int
	}{
		{"Deadbridge Chant", "506667b1-7922-4959-a5b3-0f8abe8c3615", 10},
		{"Necromancer's Assistant", "2f72f111-450a-4da2-81fd-cbc4f9c1ef9d", 3},
		{"Wailing Ghoul", "6ce24851-70d2-416c-8733-78928b4eee74", 2},
		{"Excavation Mole", "68e0b691-f332-4b0a-8173-bb8a48b463a1", 3},
		{"Venomous Hierophant", "e235d1ca-3099-46c1-8f33-798286292d71", 3},
		{"Billowing Shriekmass", "ce45d6bd-74e3-401b-983d-028d3fb942da", 3},
		{"Snooping Newsie", "347a5faa-5656-4a36-af44-ab5a3ed267f4", 2},
		{"Platypus-Bear", "933e4e8a-01ea-4f58-8f5e-4f6c43f4e105", 2},
		{"Eerie Soultender", "a3e4d14b-818a-4a4b-8462-1de9ad844941", 3},
		{"Laboratory Brute", "dc92bbee-a445-4927-932b-15985bb93f19", 4},
		{"Moldgraf Millipede", "48edac92-0dd8-4274-bf1b-122243770540", 3},
		{"Glowspore Shaman", "ac7a9d73-dbdf-4e97-b382-67cd30ef5649", 3},
		{"Pothole Mole", "8a8bc537-b69f-441d-a10e-d7f17f2f75bb", 3},
		{"Mire Triton", "4fe6f784-0290-4d4a-85ae-0b66522d31e9", 2},
		{"Ooze Patrol", "a9e3e8b0-4276-419d-9326-be56af3c41be", 2},
	}
	for _, c := range cases {
		got := -1
		for _, r := range game.AbilityRowsOf(game.Card{OracleID: c.oracle}) {
			if r.Kind == game.AbilityRowTriggered && r.Enters {
				got = r.Purpose.SelfMills
			}
		}
		if got != c.mills {
			t.Errorf("%s: enters row SelfMills = %d, want %d", c.name, got, c.mills)
		}
	}
}
