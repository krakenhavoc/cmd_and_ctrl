package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// Captain America, Liberator — Legendary Creature — Human Soldier Hero
// {3}{W}{W}, 5/5 (Marvel Super Heroes Commander, #4455):
//
//	"When Captain America enters, you may search your library for an
//	 Equipment card with mana value 3 or less, put it onto the battlefield,
//	 then shuffle.
//	 Whenever Captain America attacks, for each Equipment attached to him,
//	 create a 1/1 white Soldier creature token."
//
// The search is Garruk, Unleashed's optional find to the battlefield with
// Cloud, Midgar Mercenary's Equipment test and a mana-value cap (off the
// library, so X is 0). The Equipment arrives unattached. The attack trigger
// counts the Equipment attached to him as it resolves, so one attached or
// removed in response changes the count; once he has left the battlefield it
// counts the Equipment that was attached to him as he last existed
// (CR 608.2h, PermanentInfo.Attachments).
//
// No simplification.
func init() {
	Register(Spec{
		OracleID:     "26e92eb8-7a23-4e7e-be83-244bb6078606",
		Name:         "Captain America, Liberator",
		Completeness: CompletenessFull,
		Triggered: []game.TriggeredAbility{
			WhenThisEnters("Captain America, Liberator — you may search for an Equipment card with mana value 3 or less and put it onto the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					return SearchLibrary{
						Player:    item.Controller,
						Predicate: func(c game.Card) bool { return B09IsEquipmentCard(c) && c.ManaValue() <= 3 },
						Dest:      game.ZoneBattlefield,
						Limit:     1,
						Optional:  true,
						Shuffle:   true,
						Reason:    "Captain America, Liberator — an Equipment card with mana value 3 or less, onto the battlefield",
					}.Apply(NewContext(g, item))
				}),
			On(game.EventAttack, Msc6ThisAttacks,
				"Captain America, Liberator — for each Equipment attached to him, a 1/1 white Soldier",
				Do(CreateTokensForEach{
					Template: TokenCard("1/1 white Soldier"),
					Name:     "Equipment attached to Captain America",
					Count:    Msc16EquipmentAttachedToTheSource,
				})),
		},
	})
}

// WasAttachedAs reports whether `ref`, one of PermanentInfo.Attachments,
// was a permanent with `subtype`: the object while it is on the
// battlefield or as it last existed there this turn, phased out included,
// and else the card where it is now.
func WasAttachedAs(g *game.Game, ref game.ObjectRef, subtype string) bool {
	if info, ok := g.PermanentForEffect(ref); ok {
		return KeywordSliceContains(info.Characteristic.Subtypes, subtype)
	}
	c, ok := g.LookupCardForEffect(ref.ID)
	return ok && c.HasSubtype(subtype)
}

// msc16EquipmentAttachedToTheSource is "the number of Equipment attached to
// him": live while the source is on the battlefield, else the Equipment that
// was attached to it as it last existed (CR 608.2h). An Equipment that has
// since left the battlefield still counts, read from the card where it is now.
func Msc16EquipmentAttachedToTheSource(ctx *Context) int {
	n := 0
	if info, ok := ctx.SourcePermanent(); ok && info.Left {
		for _, ref := range info.Attachments {
			if WasAttachedAs(ctx.Game, ref, "Equipment") {
				n++
			}
		}
		return n
	}
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if !ctx.Game.SeesForEffect(ctx.Controller(), &c) {
			continue
		}
		if c.HasSubtype("Equipment") && c.IsAttachedTo(ctx.Source()) {
			n++
		}
	}
	return n
}
