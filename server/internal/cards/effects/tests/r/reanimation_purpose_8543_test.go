package testsr

import (
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8543's catalog sweep: every targeted "return target creature card
// from your graveyard to the battlefield" spell whose return is
// unconditional declares Reanimates on its graveyard slot, as Dread
// Return and Unburial Rites do, so the bot's reanimation plans (an
// Entomb pick, a discard's gains, a tutor's pick, fuel) count it. A
// return that is exiled at the next end step declares ReanimatesForTurn.
// Left undeclared: Victimize (its return needs a creature sacrificed as
// it resolves), Footsteps of the Goryo (sacrificed at end of turn, with
// no haste), Sheoldred's Restoration (life lost unless kicked), Dose of
// Dawnglow (blight outside the main phase), Torrent of Souls (only if
// {B} was spent) and Proclamation of Rebirth (up to three in one slot).
func TestTargetedReanimationDeclaresItReanimates(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         []game.TargetPurpose
	}{
		{"Badlands Revival", "a61267d2-2cc7-4208-a365-581d56b92e1c", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Can't Stay Away", "69ae219e-bf97-4626-9b16-7901f51f0343", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Coiling Rebirth", "27a91ebd-39f4-432d-b6cc-cd86b4a3979a", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Defossilize", "d620de15-8141-4877-9330-8328a3fa85e1", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Defy Death", "dbf9c3e8-35dd-4b80-bd23-f43e21cfd991", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Edgar's Awakening", "2c04371a-af69-4e42-8cda-096cf8312b5e", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Feed the Bog", "a7a50b0a-94d5-4e51-bbc7-d8b5a22a65fc", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Generous Revival", "f8601f5f-0f7c-4689-9d15-137f1e82c49c", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Geth's Summons", "c345be5e-243d-44c8-a7c7-280bdb235223", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Goryo's Vengeance", "3ea3c681-f0ad-45a2-bc25-2813efd8d560", []game.TargetPurpose{effects.ReanimatesForTurn(0)}},
		{"Helping Hand", "170a5dbc-6a43-4715-9501-178b1eb7b08c", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Heroic Return", "4b7a8c05-15cd-452e-b9fc-83800e81793d", []game.TargetPurpose{effects.Reanimates(0)}},
		{"It Doesn't Add Up", "dcfc8c59-d032-414d-9da6-125ebcb1366c", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Makeshift Mannequin", "d9dfdbbb-75b3-43d3-8ed6-371cb98a0124", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Postmortem Lunge", "aacd1aae-1bf0-43e4-99f4-c6d738af812c", []game.TargetPurpose{effects.ReanimatesForTurn(0)}},
		{"Prison Break", "9c6a6332-37f0-4d7d-a86f-478cf0eeec91", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Restart Sequence", "c415bfdd-3d42-4f94-9f93-7e310becbc8b", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Return Triumphant", "a4814615-ffa2-4692-86bc-3a1b7fc2acc8", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Return Upon the Tide", "b0bd6135-4257-4f71-bdfe-71fb3f7a36a5", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Stir the Grave", "296dcc57-5651-4cb1-b89c-fcdd3f5311bd", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Thwart the Grave", "b545e26f-2034-409c-80cc-51b72e75e6e4", []game.TargetPurpose{effects.Reanimates(0), effects.Reanimates(1)}},
		{"Unearth", "4e0b647a-6e1a-421b-bca9-8d5e346bda80", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Unfinished Business", "800cfd70-6a97-40eb-8dc0-40b762e4db76", []game.TargetPurpose{effects.Reanimates(0)}},
		{"Writ of Return", "47735ef2-fc4c-4634-83ab-715b1e86da0c", []game.TargetPurpose{effects.Reanimates(0)}},
	} {
		spec, ok := effects.Lookup(c.oracle)
		if !ok {
			t.Fatalf("%s is not registered", c.name)
		}
		if spec.Name != c.name {
			t.Errorf("oracle %s is %q, want %q", c.oracle, spec.Name, c.name)
		}
		ts := spec.Purpose.Targets
		if ts == nil || !reflect.DeepEqual(ts.List(), c.want) {
			t.Errorf("%s declares %+v, want %+v", c.name, ts, c.want)
		}
	}
}
