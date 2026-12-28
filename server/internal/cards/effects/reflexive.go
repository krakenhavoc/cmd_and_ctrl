package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// reflexive.go — the card-side vocabulary for CR 603.12 reflexive
// triggered abilities (#636). The engine half is
// server/internal/game/reflexive.go, which explains the rule and the
// design; this file is how a card says it.
//
// A reflexive trigger is the second sentence of "<do something>. When
// you do, <do something else>": a triggered ability created by the
// first sentence while it resolves. It is applied from INSIDE the
// parent's Effect, once the condition has actually been met, and it
// composes with Do(...) like any other primitive:
//
//	func riveteersOverlookSacrifice(g *game.Game, item *game.StackItem) error {
//	    ctx := NewContext(g, item)
//	    if err := (SacrificePermanent{Target: item.SourceCardID}).Apply(ctx); err != nil {
//	        return err
//	    }
//	    // "When you do" — it was sacrificed, so the trigger happens.
//	    return WhenYouDo("Riveteers Overlook — fetch a basic tapped, gain 1 life",
//	        riveteersOverlookFetchBody).Apply(ctx)
//	}
//
// The four rules for using it:
//
//   - **Apply it only once the condition held.** "When you do" is
//     conditional on the doing: a land that was bounced in response
//     and could not be sacrificed never creates the trigger. Nothing
//     in the engine re-checks that — the `if` is the card's.
//   - **The body is registered, not written inline** (ADR 0041 P9,
//     #1497, tier 4): every reflexive-trigger body in the catalog is a
//     game.BodyRef from reflexive_bodies.go, registered once with
//     game.ReflexiveBody / game.SimpleDelayedBody, so a table with a
//     reflexive trigger waiting — or resolving on the stack — is still
//     a restore point. A card file never writes `Body: fn` inline.
//   - **The body reads everything off the item**, exactly as a
//     harvested trigger's does. The trigger's own target is
//     item.Targets (chosen when it goes on the stack, CR 603.3d, not
//     when the parent resolved); what the parent needs to tell it
//     rides Cards / Players and comes back as ctx.Payload(). Data the
//     body needs beyond that — an amount, a name — is Params, read
//     back the way any other registered body reads it.
//   - **The "you may" usually belongs to the PARENT.** In "you may
//     sacrifice another creature. When you do, …" the choice is the
//     parent ability's optional prompt; the reflexive half is
//     mandatory once you did. Set Optional only when the printed
//     reflexive sentence itself says "you may".

// ReflexiveTrigger creates a CR 603.12 reflexive triggered ability
// from a resolving effect. It goes on the stack at the next priority
// boundary — above the parent, which is the printed order — so every
// player gets a response window, and its target is chosen as it goes
// there rather than when the parent was announced.
//
// Applying it is a no-op outside a resolving stack item (an AsEnters
// context has none) and for a declaration with no Label or no Body.
// It never returns an error: a trigger with no legal target is
// removed per CR 603.3d, which is the printed outcome, not a failure.
type ReflexiveTrigger struct {
	// Label is the stack-overlay copy, phrased like every other
	// trigger's: "<card> — <what happens>".
	Label string

	// Optional is the question for a reflexive trigger whose own
	// printed text says "you may". Empty means mandatory, which is
	// what "when you do" almost always is — see the file comment.
	Optional string

	// Cards is the payload: what the parent resolution has to tell
	// the trigger. The creatures that were tapped, the card that was
	// sacrificed, the cards that were revealed. Read back with
	// ctx.PayloadCards().
	Cards []uuid.UUID

	// Players is the same for player payloads — the player the
	// parent chose. Read back off ctx.Payload() by Kind.
	Players []uuid.UUID

	// Body is the registered body this trigger resolves through
	// (reflexive_bodies.go). Its own registration — game.ReflexiveBody
	// — is where the target clause lives, when there is one: a
	// reflexive trigger has no catalog row to re-derive a captured
	// clause from at restore, so the clause is declared beside the
	// body instead of on this struct.
	Body game.BodyRef

	// Params is the body's plain data (Teferi Akosa of Zhalfir's X,
	// Breeches' mana value). Zero for a body that reads only the item.
	Params game.EffectParams
}

func (r ReflexiveTrigger) Apply(ctx *Context) error {
	if ctx == nil || ctx.Item == nil {
		return nil
	}
	var optional *game.TriggerOptionalPrompt
	if r.Optional != "" {
		optional = &game.TriggerOptionalPrompt{Question: r.Optional}
	}
	payload := make([]game.TargetRef, 0, len(r.Cards))
	for _, id := range r.Cards {
		if id != uuid.Nil {
			payload = append(payload, game.TargetRef{Kind: game.TargetCard, ID: id})
		}
	}
	for _, id := range r.Players {
		if id != uuid.Nil {
			payload = append(payload, game.TargetRef{Kind: game.TargetPlayer, ID: id})
		}
	}
	ctx.Game.QueueReflexiveTriggerForEffect(ctx.Item, game.ReflexiveTrigger{
		Label:    r.Label,
		Optional: optional,
		Payload:  payload,
		Body:     r.Body,
		Params:   r.Params,
	})
	return nil
}

// WhenYouDo is the common shape: a mandatory, untargeted "when you
// do, <do X>" with nothing to carry over. Sugar for a
// ReflexiveTrigger with only Label and Body set, so the card file
// reads like the card.
//
// Add a clause by taking the value and setting a field —
// `t := WhenYouDo(label, body); t.Params = game.EffectParams{Amount: n}`
// — or write the struct literal, which is what a card with a payload
// should do anyway. A targeted follow-up's clause lives on the body's
// own game.ReflexiveBody registration, not here.
func WhenYouDo(label string, body game.BodyRef) ReflexiveTrigger {
	return ReflexiveTrigger{Label: label, Body: body}
}

// WhenYouDoIfSourceCounters is "When you do, if this has AtLeast or more
// Kind counters on it, <Body>" (Earthbender Ascension's landfall, #8576):
// the reflexive trigger (CR 603.12) is made only if the source is on the
// battlefield with that many counters as this step runs, after the
// parent's earlier steps have put theirs on it. That is the intervening
// "if" (CR 603.4) checked as the trigger is made; the body checks it
// again as it resolves.
//
// It declares game.FootprintReflexiveIfSourceCounters. Below the
// threshold the trigger-order check reads it as doing nothing. From the
// threshold on it reads the reflexive trigger only when GrowsChosen
// says what its Body does: a +1/+1 counter on, and a keyword until end
// of turn for, one target creature its controller controls, chosen as
// the trigger goes on the stack above the batch's other items. A Body
// that does anything else must leave GrowsChosen false.
type WhenYouDoIfSourceCounters struct {
	Kind    string
	AtLeast int
	Label   string
	Body    game.BodyRef
	// GrowsChosen declares that Body puts one +1/+1 counter on its
	// target creature you control and grants it a keyword until end of
	// turn, and does nothing else (#8576).
	GrowsChosen bool
}

func (s WhenYouDoIfSourceCounters) Apply(ctx *Context) error {
	if !SourceHasCounters(ctx.Game, ctx.Source(), s.Kind, s.AtLeast) {
		return nil
	}
	return WhenYouDo(s.Label, s.Body).Apply(ctx)
}

func (s WhenYouDoIfSourceCounters) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReflexiveIfSourceCounters, Counter: s.Kind, N: s.AtLeast, ReflexiveGrowsChosen: s.GrowsChosen},
		s.Kind != "" && s.AtLeast > 0 && s.Label != "" && s.Body.Key() != ""
}

// SourceHasCounters reports whether the permanent id is on the
// battlefield with n or more counters of kind on it: false once it has
// left.
func SourceHasCounters(g *game.Game, id uuid.UUID, kind string, n int) bool {
	c, ok := g.LookupCardForEffect(id)
	return ok && OnBattlefield(g, id) && c.Counters[kind] >= n
}
