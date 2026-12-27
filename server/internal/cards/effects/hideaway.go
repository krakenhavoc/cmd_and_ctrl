package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hideaway.go — the catalog's words for hideaway (CR 702.75, ADR 0091).
//
// A hideaway card declares two things, and they are linked abilities
// (CR 607.2a):
//
//	Triggered: []game.TriggeredAbility{Hideaway("Windbrisk Heights", 4)},
//	…and, in its second ability, PlayHiddenCard{Source: …}
//
// The first is CR 702.75a whole: look at the top N, exile one face
// down (a FaceDownHidden exile its controller may look at), the rest on
// the bottom in a random order. The second is "you may play the exiled
// card without paying its mana cost": a free play of the card that
// permanent hid, offered while the ability resolves.
//
// The link is an OBJECT reference, {instance, epoch}, so the second
// ability needs the permanent AS IT WAS when the ability went on the
// stack — a Windbrisk Heights destroyed in response still lets its
// ability play the card it hid (the exile is what CR 607.2a reads, not
// the permanent). HiddenRefOfActivation reads it off an activated
// ability's item; a triggered ability captures game.ObjectRefOf(source)
// in its Build.

// Hideaway is "Hideaway N" (CR 702.75a) — the permanent's own ETB
// trigger. `name` labels the stack item and the prompt.
//
// Build stamps the permanent OBJECT the trigger belongs to onto
// Params (ADR 0041 P9, #1497, tier 4), so the card it hides is linked
// to this incarnation and no other, and a hideaway permanent that
// left the battlefield before the trigger resolved still hides a card
// (CR 603.10 — the ability exists independently of its source) that
// nothing can ever play. Effect reads the object and the printed N
// and name back off the item rather than a captured value, so a
// hideaway trigger waiting on the stack is a restore point.
func Hideaway(name string, n int) game.TriggeredAbility {
	label := name + " — hideaway"
	return game.TriggeredAbility{
		Watches:   []game.EventKind{game.EventETB},
		AppliesTo: Self,
		Key:       label,
		Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Object = game.ObjectRef(game.ObjectRefOf(*source))
			item.Params.Amount = n
			item.Params.Name = name
			return item
		},
		Effect: hideawayEffect,
	}
}

// hideawayEffect is Hideaway's resolution: the look-and-exile, over
// the permanent object and printed N and name Build stamped onto
// Params.
func hideawayEffect(g *game.Game, item *game.StackItem) error {
	ref := game.PermissionCardRef(item.Params.Object)
	return hideawayLookAndExile(g, item.Controller, ref, item.Params.Amount, item.Params.Name)
}

// hideawayLookAndExile is CR 702.75a's two sentences. "Look at", not
// reveal: only the controller becomes a knower of the N. "Exile one of
// them" is not optional, so the prompt's floor is one, and a library
// that shows exactly one card needs no prompt at all. "The rest" goes
// to the bottom in a RANDOM order through the game's keyed RNG — after
// the exile, in the continuation, so it is the cards that are still in
// the library that go, and a commander paused on CR 903.9 on its way
// to exile is not among them.
//
// The pick is keyed (#4253): the object reference and the looked-at cards
// ride it as data, so an undo or a restore replays it against the restored
// game.
func hideawayLookAndExile(g *game.Game, controller uuid.UUID, source game.PermissionCardRef, n int, name string) error {
	looked := g.LookAtTopOfLibraryForEffect(controller, n)
	if len(looked) == 0 {
		return nil
	}
	if len(looked) == 1 {
		return hideawayFinish(g, controller, source, looked, looked)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:   controller,
		Source:    source.ID,
		Question:  name + " — exile one of them face down",
		Cards:     looked,
		Min:       1,
		Max:       1,
		LiveZone:  game.ZoneLibrary,
		ThenKey:   hideawayPicked,
		Carry:     append([]uuid.UUID{source.ID}, looked...),
		CarryNums: []int{source.Epoch},
	})
	return nil
}

// hideawayPicked is the face-down exile answered: the carry is the
// hideaway object's ID, then the looked-at cards. An on-disk key: never
// renamed, never reused.
var hideawayPicked = game.RegisterChooseCardsThen("choose-cards/hideaway-exile-face-down", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Carry) == 0 || len(r.Nums) == 0 {
		return nil
	}
	source := game.PermissionCardRef{ID: r.Carry[0], Epoch: r.Nums[0]}
	return hideawayFinish(g, r.Chooser, source, r.Carry[1:], r.Picked)
})

// hideawayFinish exiles the picked card face down and puts the rest of the
// looked-at cards still in the library on the bottom in a random order.
func hideawayFinish(g *game.Game, controller uuid.UUID, source game.PermissionCardRef, looked, picked []uuid.UUID) error {
	var hidErr error
	if len(picked) > 0 {
		_, hidErr = g.ExileHiddenForEffect(source, controller, picked[0])
	}
	rest := make([]uuid.UUID, 0, len(looked))
	for _, id := range CardsStillInALibrary(g, looked) {
		if len(picked) == 0 || id != picked[0] {
			rest = append(rest, id)
		}
	}
	if err := g.PutOnBottomInRandomOrderForEffect(controller, game.ZoneLibrary, rest); err != nil && hidErr == nil {
		hidErr = err
	}
	return hidErr
}

// HiddenRefOfActivation is the hideaway permanent an ACTIVATED linked
// ability belongs to, as the object it was when the ability was
// activated: the item's source and the CR 400.7 epoch the activation
// stamped (StackItem.SourceEpoch).
func HiddenRefOfActivation(item *game.StackItem) game.PermissionCardRef {
	return game.PermissionCardRef{ID: item.SourceCardID, Epoch: item.SourceEpoch}
}

// PlayHiddenCard is hideaway's payoff: "you may play the exiled card
// without paying its mana cost" (CR 607.2a — "the exiled card" is the
// one Source's hideaway exiled). Two shapes, by what was hidden:
//
// A SPELL is offered as the ability resolves (CR 608.2g, ADR 0091's
// 2026-12-27 amendment, #9082): the resolution_cast prompt, "Cast it
// free" or "Leave it hidden", over a {0} permission that ignores the
// card's own timing. The permission lasts only as long as the prompt, so
// declining leaves the card hidden, face down and linked, for a later
// activation, and nothing to cast later in the turn. A cast the engine
// refuses (no legal target) leaves the prompt open for another try.
//
// A LAND is played the same way (CR 608.2g, the 2026-09-23 amendment): a
// "you may" prompt, then PlayLandDuringResolutionForEffect, a land play
// that spends a land drop (CR 305.2a) and needs no main phase and no
// empty stack. With no land drop left, or on another player's turn, the
// instruction is ignored (CR 305.2b / 305.3): nobody is asked and the
// land stays hidden.
//
// A card that is BOTH (a modal double-faced card with a land face, a land
// with an Adventure) is offered as a spell first and, if it isn't cast,
// as a land: "play" covers either (CR 701.18b).
//
// Nothing hidden (already played, or this is a hideaway permanent that
// was bounced and replayed), no offer. The card stays face down while
// the player decides: CR 406.3a turns it face up only as it is played.
type PlayHiddenCard struct {
	Source game.PermissionCardRef
	// Player may play it. Zero means the resolving item's controller.
	Player uuid.UUID
	Label  string
}

func (p PlayHiddenCard) Apply(ctx *Context) error {
	player := p.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	GrantHiddenPlay(ctx.Game, player, p.Source, p.Label)
	return nil
}

// GrantHiddenPlay is PlayHiddenCard's body with nothing but scalars in
// reach, for a continuation that must not hold a stack item across a
// pause (an undo replays it against the restored game). `label` starts
// with the card's name, then " — ".
func GrantHiddenPlay(g *game.Game, player uuid.UUID, source game.PermissionCardRef, label string) {
	hidden := g.HiddenCardsForEffect(source)
	if len(hidden) == 0 {
		return
	}
	// "The exiled card" — one. A second hideaway on the same permanent
	// (Evercoat Ursine) prints "one of them" and is its own clause.
	offerHiddenCard(g, player, source.ID, hidden[0], label)
}

// offerHiddenCard offers one hidden card for a free play during the
// resolution: as a spell when one of its faces is one, else as a land.
func offerHiddenCard(g *game.Game, player, source, id uuid.UUID, label string) {
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return
	}
	name, _, _ := strings.Cut(label, " — ")
	perm := game.CastPermission{
		Player:      player,
		Zone:        game.ZoneExile,
		Duration:    g.UntilEndOfTurnDuration(),
		Cost:        "{0}",
		Timing:      game.TimingFlash,
		CastOnly:    true,
		LapseOnPass: game.LapseStaysInExile,
		Source:      source,
		SourceName:  name,
		Label:       label,
	}
	if !perm.OffersASpell(c) {
		offerHiddenLand(g, player, source, id, name)
		return
	}
	if g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      player,
		Source:       source,
		Reason:       name,
		Cards:        []uuid.UUID{id},
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Leave it hidden",
		Then:         hideawayAfterCast,
		Carry:        []uuid.UUID{id},
	}) {
		return
	}
	// No resolution is open, which no hideaway card reaches: the
	// permission alone is the window, closing as the player next passes.
	g.GrantCastPermissionOverCardForEffect(id, perm)
}

// hideawayAfterCast runs once the spell offer is answered: a card that was
// not cast and is also a land to play is offered as one. Carry is the
// hidden card. An on-disk key: never renamed, never reused.
var hideawayAfterCast = game.RegisterChooseCardsThen("resolution-cast/hideaway-after-cast", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) > 0 || len(r.Carry) == 0 {
		return nil
	}
	name := "Hideaway"
	if src, ok := g.LookupCardForEffect(r.Source); ok {
		name = src.Name
	}
	offerHiddenLand(g, r.Chooser, r.Source, r.Carry[0], name)
	return nil
})

// hiddenLandFaces are the faces a hidden card can be played as when it is
// played as a land: each land face of a modal double-faced card (CR
// 712.12, #9151), or the card's one land face.
func hiddenLandFaces(c game.Card) []int {
	var out []int
	for _, f := range c.CastableFaces() {
		up := c
		if c.FaceCount() > 1 {
			up.SetFace(f)
		}
		if up.IsLand() {
			out = append(out, f)
		}
	}
	return out
}

// offerHiddenLand offers a hidden land for a play during the resolution,
// one face at a time: declining the front of a land with a land on its
// back offers the back. A player with no land drop left, or on someone
// else's turn, is not asked (CR 305.2b, 305.3), and the land stays hidden
// for a later activation.
func offerHiddenLand(g *game.Game, player, source, id uuid.UUID, name string) {
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return
	}
	faces := hiddenLandFaces(c)
	if len(faces) == 0 {
		return
	}
	decline := "Leave it hidden"
	if len(faces) > 1 {
		decline = "Not this side"
	}
	offerHiddenLandFace(g, player, source, c, faces[0], name, decline, hideawayPlayLand)
}

// offerHiddenLandFace asks about one face. The question names it, so its
// words are private to the player it asks.
func offerHiddenLandFace(g *game.Game, player, source uuid.UUID, c game.Card, face int, name, decline string, then game.MayCastThen) {
	if !g.CanPlayLandFaceDuringResolutionForEffect(player, c.InstanceID, face) {
		return
	}
	if c.FaceCount() > 1 {
		c.SetFace(face)
	}
	_ = g.QueueMayCastKeyedForEffect(game.MayCastPrompt{
		Chooser:      player,
		Source:       source,
		Card:         c.InstanceID,
		Question:     name + " — play " + c.Name + "?",
		AcceptLabel:  "Play it",
		DeclineLabel: decline,
		Private:      true,
	}, then, nil)
}

// hideawayPlayLand is the hidden land's offer (#4361): accepting plays its
// first land face as part of the resolution. Declining offers the other
// land face, if it has one, and otherwise leaves the card hidden. The
// player and the land are the prompt's chooser and card. An on-disk key:
// never renamed, never reused.
var hideawayPlayLand = game.RegisterMayCastThen("may-cast/hideaway-play-land", func(g *game.Game, r game.MayCastAnswer) error {
	c, ok := g.LookupCardForEffect(r.Card)
	if !ok {
		return nil
	}
	faces := hiddenLandFaces(c)
	if len(faces) == 0 {
		return nil
	}
	if r.Accepted {
		_, err := g.PlayLandFaceDuringResolutionForEffect(r.Chooser, r.Card, faces[0])
		return err
	}
	if len(faces) > 1 {
		name := "Hideaway"
		if src, ok := g.LookupCardForEffect(r.Source); ok {
			name = src.Name
		}
		offerHiddenLandFace(g, r.Chooser, r.Source, c, faces[1], name, "Leave it hidden", hideawayPlayOtherLand)
	}
	return nil
})

// hideawayPlayOtherLand is the same for the second land face. An on-disk
// key: never renamed, never reused.
var hideawayPlayOtherLand = game.RegisterMayCastThen("may-cast/hideaway-play-other-land", func(g *game.Game, r game.MayCastAnswer) error {
	c, ok := g.LookupCardForEffect(r.Card)
	if !ok || !r.Accepted {
		return nil
	}
	faces := hiddenLandFaces(c)
	if len(faces) < 2 {
		return nil
	}
	_, err := g.PlayLandFaceDuringResolutionForEffect(r.Chooser, r.Card, faces[1])
	return err
})
