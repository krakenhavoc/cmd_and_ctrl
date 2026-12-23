package mcpseat

import (
	"context"
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/boardtext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lookup.go is the `card` tool. Oracle text stays on demand (ADR 0122's
// call 16), but one call can now ask for a whole hand or the whole stack:
// at one card a call, the first measured game looked up three cards in 154
// decisions and played the rest from memory.

// maxCardRefs bounds one `card` call. At five lookups a second it is a few
// seconds, well inside a client's tool timeout.
const maxCardRefs = 20

// cardZones maps the zone argument to eachCard's names.
var cardZones = map[string]string{
	"hand": "hand", "stack": "stack", "battlefield": "battlefield",
	"command": "command zone", "graveyard": "graveyard", "exile": "exile",
}

// Card shows cards' printed text, from the server's card route.
func (s *Seat) Card(ctx context.Context, in CardInput) (Result, error) {
	ref, zone := strings.TrimSpace(in.Ref), strings.ToLower(strings.TrimSpace(in.Zone))
	given := 0
	for _, set := range []bool{ref != "", len(in.Refs) > 0, zone != ""} {
		if set {
			given++
		}
	}
	if given != 1 {
		return errorResult("card takes exactly one of ref, refs or zone"), nil
	}
	if len(in.Refs) > maxCardRefs {
		return errorResult("refs takes at most %d cards a call", maxCardRefs), nil
	}
	s.mu.Lock()
	sess, view := s.sess, s.view
	s.mu.Unlock()
	if sess == nil || view == nil {
		return errorResult("not seated: call join first"), nil
	}
	if ref != "" {
		text, ok := s.cardText(ctx, sess, view, ref)
		if !ok {
			return errorResult("%s", text), nil
		}
		return Result{Text: hardCut(text, budgetCard)}, nil
	}

	refs := in.Refs
	var unread []string
	if zone != "" {
		want, ok := cardZones[zone]
		if !ok {
			return errorResult("zone is hand, stack, battlefield, command, graveyard or exile"), nil
		}
		var names []string
		refs, names = zoneRefs(view, want)
		if len(refs) == 0 {
			return textResult("no card you can see is in that zone (basic lands are left out)."), nil
		}
		if len(refs) > maxCardRefs {
			refs, unread = refs[:maxCardRefs], names[maxCardRefs:]
		}
	}
	var out []string
	size := 0
	for _, r := range refs {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if ctx.Err() != nil {
			unread = append(unread, r)
			continue
		}
		text, _ := s.cardText(ctx, sess, view, r)
		text = hardCut(text, budgetCard)
		if size+len(text) > budgetCards {
			name := r
			if c, _ := findCard(view, r); c != nil {
				name = boardtext.CardName(c)
			}
			unread = append(unread, name)
			continue
		}
		size += len(text)
		out = append(out, text)
	}
	if len(unread) > 0 {
		out = append(out, "not shown, ask for them with refs: "+cut(strings.Join(unread, ", "), 1000))
	}
	return textResult(strings.Join(out, "\n\n")), nil
}

// zoneRefs is one instance id, and the name, for each distinct card the
// seat can see in a zone. Basic lands say nothing worth a line.
func zoneRefs(v *protocol.GameView, zone string) (ids, names []string) {
	seen := map[string]bool{}
	eachCard(v, func(c *protocol.CardView, z string) bool {
		if z != zone || c.Name == "" || seen[c.Name] || c.IsFaceDownPermanent() || (c.FaceDown && !c.FaceVisible) {
			return true
		}
		if strings.Contains(c.TypeLine, "Basic") && strings.Contains(c.TypeLine, "Land") {
			return true
		}
		seen[c.Name] = true
		ids, names = append(ids, c.InstanceID), append(names, c.Name)
		return true
	})
	return ids, names
}

// cardText is one card's entry. ok is false when nothing the seat may see
// answers to ref, and the text then says so.
func (s *Seat) cardText(ctx context.Context, sess *savedSession, view *protocol.GameView, ref string) (text string, ok bool) {
	c, zone := findCard(view, ref)
	if c == nil {
		eachCard(view, func(cv *protocol.CardView, z string) bool {
			if cv.Name != "" && strings.EqualFold(cv.Name, ref) && (!cv.FaceDown || cv.FaceVisible) {
				c, zone = cv, z
				return false
			}
			return true
		})
	}
	if c == nil {
		return s.deckCardText(ctx, sess, ref)
	}
	if c.IsFaceDownPermanent() || (c.FaceDown && !c.FaceVisible) || c.Name == "" {
		return boardtext.CardName(c) + " (" + zone + "): you may not see its face.", true
	}
	lines := []string{fmt.Sprintf("%s (%s) [%s]", c.Name, zone, c.InstanceID)}
	if c.Unimplemented {
		lines = append(lines, boardtext.UnimplementedNote+". If it should do something, say so in chat for a person to resolve.")
	}
	if c.ScryfallID == "" {
		lines = append(lines, cardFromView(c)...)
	} else if meta, err := s.cardMeta(ctx, sess, c.ScryfallID); err != nil {
		lines = append(lines, cardFromView(c)...)
		lines = append(lines, "(oracle text unavailable: "+err.Error()+")")
	} else {
		lines = append(lines, cardFromMeta(meta)...)
	}
	if zone == "battlefield" {
		lines = append(lines, cardNow(c)...)
	}
	return strings.Join(lines, "\n"), true
}

// deckCardText answers for a card of the seat's own deck that is not on
// the table: a tutor's target, or what a draw could bring.
func (s *Seat) deckCardText(ctx context.Context, sess *savedSession, ref string) (string, bool) {
	for i := range sess.Deck {
		d := &sess.Deck[i]
		if !deckNameIs(d.Name, ref) {
			continue
		}
		lines := []string{d.Name + " (in your deck list)"}
		meta, err := s.cardMeta(ctx, sess, d.ScryfallID)
		if err != nil {
			lines = append(lines, "type: "+d.TypeLine, "cost: "+d.ManaCost, "(oracle text unavailable: "+err.Error()+")")
		} else {
			lines = append(lines, cardFromMeta(meta)...)
		}
		return strings.Join(lines, "\n"), true
	}
	return fmt.Sprintf("no card %q is visible to you or in your deck", cut(ref, 80)), false
}

// cardNow is what the battlefield has made of a permanent, where that can
// differ from the printed card.
func cardNow(c *protocol.CardView) []string {
	var out []string
	if strings.Contains(strings.ToLower(c.TypeLine), "creature") && c.ScryfallID != "" {
		out = append(out, fmt.Sprintf("power/toughness now: %d/%d", c.Power, c.Toughness))
	}
	if len(c.Abilities) > 0 {
		line := "keywords now: " + strings.Join(c.Abilities, ", ")
		if len(c.TemporaryKeywords) > 0 {
			line += " (until end of turn: " + strings.Join(c.TemporaryKeywords, ", ") + ")"
		}
		out = append(out, line)
	}
	for _, g := range c.GrantedAbilities {
		line := "granted: " + g.Text
		if g.SourceName != "" {
			line += " (from " + g.SourceName + ")"
		}
		out = append(out, line)
	}
	return out
}
