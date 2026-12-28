package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_lifegain_self_8726_test.go — #8726: five lifegain
// payoffs whose whole effect is on their own source ("gains flying until
// end of turn", "untap it") were closures, so beside Ajani's Pridemate a
// gain asked "The game can't yet compare X's trigger with the others"
// (trig100's audit). They are Do steps now: ThisKeywordsUntilEOT
// (FootprintKeywordOnSource) and UntapThis (FootprintUntapSource).

var t8726SelfPayoffs = []struct {
	card    [3]string
	keyword string // "" for an untap
}{
	{[3]string{"Kalastria Nightwatch", "Creature — Vampire Warrior Ally", "f610748a-8b2c-4c7d-b495-b4677ff4c423"}, "flying"},
	{[3]string{"Nirkana Assassin", "Creature — Vampire Assassin Ally", "efb64da9-1ca7-4686-a427-e0d67101030c"}, "deathtouch"},
	{[3]string{"Rodolf Duskbringer", "Legendary Creature — Vampire Angel", "26a716b2-a2e2-405b-accd-df572416d8bf"}, "indestructible"},
	{[3]string{"Lurking Roper", "Creature — Horror", "61f3e964-6bea-4543-992e-3e36404bf628"}, ""},
	{[3]string{"Famished Paladin", "Creature — Vampire Knight", "f80df9c4-f682-4a70-81fe-03c7c5c256e1"}, ""},
}

func TestALifegainSelfPayoffBesidePridemateDoesNotAsk(t *testing.T) {
	for _, c := range t8726SelfPayoffs {
		t.Run(c.card[0], func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.PushCatalogPermanent(g, me.ID, c.card[0], c.card[1], c.card[2], false)
			pushPridemate(g, me.ID)
			effectstest.ToMain(t, g)
			if c.keyword == "" {
				effectstest.TapCard(g, src)
			}
			g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3) })
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if c.keyword != "" && !effectstest.HasKeywordOf(g, src, c.keyword) {
				t.Errorf("no %s after the gain", c.keyword)
			}
			if c.keyword == "" {
				for _, card := range g.Battlefield.Cards {
					if card.InstanceID == src && card.Tapped {
						t.Error("still tapped after the gain")
					}
				}
			}
		})
	}
}
