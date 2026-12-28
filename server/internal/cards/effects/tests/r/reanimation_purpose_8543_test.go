package testsr

import (
	"fmt"
	"reflect"
	"strings"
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
// The five below it whose return has a condition or a charge declare it in
// ReturnTerms, so no reader takes it for a plain one: Victimize (a
// creature sacrificed as it resolves), Footsteps of the Goryo (sacrificed
// at the end step, with no haste), Sheoldred's Restoration (life lost, or
// gained if kicked), Dose of Dawnglow (blight outside the main phase) and
// Proclamation of Rebirth (mana value 1 or less, its forecast too).
//
// Left undeclared: Torrent of Souls. It returns the card only if {B} was
// spent, and its cost is {4}{B/R}: which colour pays is settled by the
// payment, after the bot has priced the cast, and nothing on the wire says
// what that payment will be. Its haste and +2/+0 hang on {R} the same way,
// so a declared return would promise what an all-red payment doesn't do.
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
		{"Victimize", "240e85d3-e495-4877-8609-4b4056c402f7", []game.TargetPurpose{effects.ReanimatesUnder(0, game.ReturnTerms{Cards: 2, SacrificesCreature: true, Tapped: true})}},
		{"Footsteps of the Goryo", "d0e8d9f0-86e9-46b7-ba6f-2976ff9148d6", []game.TargetPurpose{effects.ReanimatesUnder(0, game.ReturnTerms{SacrificedAtEndStep: true})}},
		{"Sheoldred's Restoration", "df587772-516f-4ae8-aefe-e6fc63f8b365", []game.TargetPurpose{effects.ReanimatesUnder(0, game.ReturnTerms{KickedGainsLife: true})}},
		{"Dose of Dawnglow", "f852bc33-e2f8-43be-9e6e-7badd1f894ef", []game.TargetPurpose{effects.ReanimatesUnder(0, game.ReturnTerms{OffMainBlight: 2})}},
		{"Proclamation of Rebirth", "e1e5592c-3605-4069-89d0-b462dec83516", []game.TargetPurpose{effects.ReanimatesUnder(0, game.ReturnTerms{MaxManaValue: 1})}},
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

// What the terms leave to the card: Sheoldred's Restoration still loses
// the life unkicked, Dose of Dawnglow still makes a blocker, the forecast
// row returns under the same limit, and Torrent of Souls returns only
// if {B} was spent (#8937).
func TestReturnTermsBesideTheRestOfTheCard(t *testing.T) {
	spec := func(oracle string) effects.Spec {
		s, ok := effects.Lookup(oracle)
		if !ok {
			t.Fatalf("%s is not registered", oracle)
		}
		return s
	}
	if !spec("df587772-516f-4ae8-aefe-e6fc63f8b365").Purpose.LosesLifeTargetManaValue {
		t.Error("Sheoldred's Restoration does not declare the life an unkicked cast loses")
	}
	if a := spec("f852bc33-e2f8-43be-9e6e-7badd1f894ef").Purpose.Answers; a != game.AnswerMakesBlocker {
		t.Errorf("Dose of Dawnglow answers %v, want makes_blocker kept", a)
	}
	want := []game.TargetPurpose{effects.ReanimatesUnder(0, game.ReturnTerms{MaxManaValue: 1})}
	if rows := spec("e1e5592c-3605-4069-89d0-b462dec83516").Activated; len(rows) != 1 || !reflect.DeepEqual(rows[0].Purpose.Targets.List(), want) {
		t.Errorf("Proclamation of Rebirth's forecast does not declare %+v", want)
	}
	if e := spec("e1e5592c-3605-4069-89d0-b462dec83516").Purpose.EmptyWhen; e != game.EmptyWithoutTargets {
		t.Errorf("Proclamation of Rebirth's EmptyWhen is %q, want without_targets", e)
	}
	// #8937: a reader learns that {B} must be spent from the terms'
	// SpentColor, so Torrent of Souls declares its return under it.
	torrent := []game.TargetPurpose{effects.ReanimatesUnder(0, game.ReturnTerms{SpentColor: "B"})}
	if ts := spec("3ec1b309-8c26-4dc4-b4c3-f97c2c3f8a68").Purpose.Targets; ts == nil || !reflect.DeepEqual(ts.List(), torrent) {
		t.Errorf("Torrent of Souls does not declare %+v", torrent)
	}
}

// The registry refuses terms no reader could use.
func TestReturnTermsAreRefused(t *testing.T) {
	one := effects.TargetCreatureInYourGraveyard()
	two := effects.TargetCardInGraveyard("two target creature cards", effects.Creature(), effects.YouOwn()).WithCount(2, 2)
	entry := func(rt game.ReturnTerms) game.Purpose {
		return effects.ForTargets(effects.ReanimatesUnder(0, rt))
	}
	noReturn := effects.ForTargets(game.TargetPurpose{Slot: 0, ToHand: true, ReturnTerms: &game.ReturnTerms{Tapped: true}})
	forTurn := effects.ReanimatesForTurn(0)
	forTurn.ReturnTerms = &game.ReturnTerms{Tapped: true}
	gains := entry(game.ReturnTerms{KickedGainsLife: true})
	gains.LosesLifeTargetManaValue = true
	for name, s := range map[string]effects.Spec{
		"empty":                       {Targets: one, Purpose: entry(game.ReturnTerms{})},
		"negative":                    {Targets: one, Purpose: entry(game.ReturnTerms{MaxManaValue: -1})},
		"without a return":            {Targets: one, Purpose: noReturn},
		"beside a one-turn return":    {Targets: one, Purpose: effects.ForTargets(forTurn)},
		"two cards of one":            {Targets: one, Purpose: entry(game.ReturnTerms{Cards: 2})},
		"a pair left unsaid":          {Targets: two, Purpose: entry(game.ReturnTerms{Tapped: true})},
		"a sacrifice beside a clause": {Targets: effects.TargetCreatureInYourGraveyard().Then(effects.TargetPlayer("target player")), Purpose: entry(game.ReturnTerms{SacrificesCreature: true})},
		"a kicked gain with no loss":  {Targets: one, OptionalCosts: []game.AdditionalCost{effects.Kicker("{W}")}, Purpose: entry(game.ReturnTerms{KickedGainsLife: true})},
		"a kicked gain unkickable":    {Targets: one, Purpose: gains},
	} {
		t.Run(name, func(t *testing.T) {
			s.OracleID, s.Name = "00000000-8543-4000-8000-000000000001", "Refused"
			s.OnResolve = func(*game.StackItem, *effects.Context) error { return nil }
			defer func() {
				if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), "#8543") {
					t.Errorf("registered, or refused for something else: %v", r)
				}
			}()
			effects.Register(s)
		})
	}
}
