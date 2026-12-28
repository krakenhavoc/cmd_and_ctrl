package effectstest

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// copy_fault_helpers.go: what the tests of the copying faults share (#9423 to
// #9431).

const (
	CopyPrimalClayOracle       = "dccf2ca8-8c87-41c9-8373-351859396d05"
	CopyInallaOracle           = "21bdba6e-3f9d-4ead-8212-0cbb0ce7f8cc"
	CopyMysticReflectionOracle = "491dc110-b459-412e-8a0b-45e5744ee8d1"
)

var (
	HuntmasterCard = IwCard{Oracle: "582328cd-660d-47a4-bb23-e91e80b9a907", Front: "Huntmaster of the Fells", FrontType: "Creature — Human Werewolf", Cost: "{2}{R}{G}",
		FrontText: "Whenever this creature enters or transforms into Huntmaster of the Fells, create a 2/2 green Wolf creature token and you gain 2 life.\n" + IwFrontText, Fp: "2", Ft: "2",
		Back: "Ravager of the Fells", BackText: "Trample\nWhenever this creature transforms into Ravager of the Fells, it deals 2 damage to target opponent or planeswalker and 2 damage to up to one target creature that player or that planeswalker's controller controls.\n" + IwBackText, Bp: "4", Bt: "4",
		Colors: []string{"R", "G"}, Keywords: []string{"Trample"}}
)

// WantCopyCannotTransform tells `id`, a single-faced card wearing a copy
// of a double-faced one, to transform and wants nothing to happen.
func WantCopyCannotTransform(t *testing.T, g *game.Game, id uuid.UUID, who string) {
	t.Helper()
	before := DcCard(t, g, id)
	if game.CanTransform(before) {
		t.Errorf("%s: a single-faced card that is a copy of %q can transform (CR 712.9)", who, before.Name)
	}
	seen := len(g.Events)
	IwTransform(t, g, id)
	for _, ev := range g.Events[seen:] {
		if ev.Kind == game.EventTransform && ev.CardID == id {
			t.Errorf("%s: it transformed, so \"when this transforms into\" abilities trigger", who)
		}
	}
	if after := DcCard(t, g, id); after.Name != before.Name {
		t.Errorf("%s: it turned over from %q to %q", who, before.Name, after.Name)
	}
}

func MirageMirrorCopies(t *testing.T, g *game.Game, me *game.Player, mirror, target uuid.UUID) {
	t.Helper()
	DcMana(t, g, me.ID, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, mirror, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}},
	}); err != nil {
		t.Fatalf("activate Mirage Mirror: %v", err)
	}
	PassPriorityAroundTable(t, g)
}

// AnswerRiotsWithTheCounter answers every open riot question with the counter and
// returns how many there were.
func AnswerRiotsWithTheCounter(t *testing.T, g *game.Game) int {
	t.Helper()
	n := 0
	for PendingOfKind(g, game.PendingChoiceEntryRiot) != nil {
		if n++; n > 20 {
			t.Fatal("riot never stops asking")
		}
		AnswerRiotFor(t, g, true)
	}
	PassPriorityAroundTable(t, g)
	return n
}

// InallaCopiesWizard has Inalla, in the command zone, copy a creature card cast
// from hand.
func InallaCopiesWizard(t *testing.T, g *game.Game, me *game.Player, wizard game.Card) {
	t.Helper()
	me.Command.PushTop(game.Card{
		InstanceID: uuid.New(), Name: "Inalla, Archmage Ritualist", TypeLine: "Legendary Creature — Human Wizard",
		OracleID: CopyInallaOracle, IsCommander: true, Power: 4, Toughness: 5, Owner: me.ID, Controller: me.ID,
	})
	wizard.InstanceID, wizard.Owner, wizard.Controller = uuid.New(), me.ID, me.ID
	g.WithWriteLock(func() {
		me.Hand.PushTop(wizard)
		if _, err := g.PutFromHandOntoBattlefieldForEffect(wizard.InstanceID, game.HandEntryOptions{}); err != nil {
			t.Errorf("put the Wizard onto the battlefield: %v", err)
		}
	})
	if PendingOfKind(g, game.PendingChoiceEntryRiot) != nil {
		AnswerRiotsWithTheCounter(t, g)
	}
	PassPriorityUntilChoice(t, g)
	FloatForTest(g, me, "C")
	AnswerPayUnless(t, g, me.ID, true)
	PassPriorityAroundTable(t, g)
}

func RiotGoblin(g *game.Game, owner uuid.UUID) uuid.UUID {
	return PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Zhur-Taa Goblin", TypeLine: "Creature — Goblin Berserker",
		Power: 2, Toughness: 2, Keywords: []string{game.KeywordRiot}, Owner: owner, Controller: owner,
	})
}

func PlainGolem(g *game.Game, owner uuid.UUID) uuid.UUID {
	return B12Creature(g, owner, "Test Golem", "Artifact Creature — Golem", 3, 3)
}
