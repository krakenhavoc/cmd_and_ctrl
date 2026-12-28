package game

import "slices"

// token_copy_faces.go — a copy effect's exceptions on a double-faced token
// (CR 707.8a, 707.9; ADR 0185), and on a token copy of a flip card, whose
// other half is up once it flips (CR 710.1c, 710.2, #9426). A preparation
// card's prepare spell takes no exception (CR 722.3c), so it is left alone.
//
// A token copy of a transforming permanent has both faces. "Except it isn't
// legendary" (Helm of the Host) or "except it's an artifact in addition to
// its other types" (Feldon of the Third Path) is part of the token's
// copiable values, whichever face is up. A card file writes the exception
// into the template's flat fields, which are the face that is up, so the
// first transform would read the other face as printed and lose it: a
// nonlegendary copy of Tovolar, Dire Overlord became legendary at nightfall
// and the legend rule took one of them.

// spreadCopyExceptions writes what the flat fields of a token say
// differently from the face they were copied from onto both of its faces.
// A token with no exception, and one with a single face, is left alone.
// The faces are rewritten in a fresh slice: every token minted from one
// template shares the template's.
func (c *Card) spreadCopyExceptions() {
	if (c.Layout != LayoutTransform && c.Layout != LayoutFlip) || len(c.Faces) != 2 || c.ActiveFace < 0 || c.ActiveFace > 1 {
		return
	}
	was := c.Faces[c.ActiveFace]
	faces := slices.Clone(c.Faces)
	for i := range faces {
		f := &faces[i]
		f.TypeLine = typeLineWithException(f.TypeLine, was.TypeLine, c.TypeLine)
		if c.Name != was.Name {
			f.Name = c.Name
		}
		if c.ManaCost != was.ManaCost {
			f.ManaCost = c.ManaCost
		}
		if !slices.Equal(c.Colors, was.Colors) {
			f.Colors = withException(f.Colors, was.Colors, c.Colors)
		}
		_, types, _ := ParseTypeLine(f.TypeLine)
		if slices.Contains(types, "Creature") &&
			(c.PTCDADropped || c.Power != was.Power || c.Toughness != was.Toughness || c.VariableToughness != was.VariableToughness) {
			// PTCDADropped is "an exception set the size" (SetCopyExceptionPT),
			// which has already written it onto the face that is up.
			f.Power, f.Toughness, f.VariableToughness = c.Power, c.Toughness, c.VariableToughness
			f.PTCDADropped = c.PTCDADropped
		}
		// Faces that carry no keywords of their own leave the card's list
		// alone when the token turns over (SetFace), so it keeps its own.
		if facesCarryKeywords(c.Faces) && !slices.Equal(c.Keywords, was.Keywords) {
			f.Keywords = keywordsWithException(f.Keywords, was.Keywords, c.Keywords)
		}
	}
	c.Faces = faces
}

// typeLineWithException applies to `line` the change that turned `was`
// into `now`.
func typeLineWithException(line, was, now string) string {
	if was == now {
		return line
	}
	supers, types, subs := ParseTypeLine(line)
	wasSupers, wasTypes, wasSubs := ParseTypeLine(was)
	nowSupers, nowTypes, nowSubs := ParseTypeLine(now)
	// "Isn't legendary" takes one supertype and says nothing of the rest.
	supers = keywordsWithException(supers, wasSupers, nowSupers)
	replaced := len(withoutAll(wasTypes, nowTypes)) > 0
	if replaced {
		types = slices.Clone(nowTypes)
	}
	// A creature type goes only to a face that is a creature (CR 205.3d).
	if !slices.Contains(nowTypes, "Creature") || slices.Contains(types, "Creature") {
		subs = withException(subs, wasSubs, nowSubs)
	}
	v := PrintedValues{TypeLine: composeTypeLine(supers, types, subs)}
	if !replaced {
		for _, t := range withoutAll(nowTypes, wasTypes) {
			v.AddCardType(t)
		}
	}
	return v.TypeLine
}

// withException is one list of characteristics under the change from `was`
// to `now`. An exception that took something away set the whole list
// ("except it's a 4/4 black Zombie"); one that only added to it is "in
// addition to" the others.
func withException(list, was, now []string) []string {
	if len(withoutAll(was, now)) > 0 {
		return slices.Clone(now)
	}
	return append(slices.Clone(list), withoutAll(withoutAll(now, was), list)...)
}

// keywordsWithException is withException for a list an exception edits one
// entry at a time: what it took away goes, what it added is added.
func keywordsWithException(list, was, now []string) []string {
	kept := withoutAll(list, withoutAll(was, now))
	return append(kept, withoutAll(withoutAll(now, was), kept)...)
}

// withoutAll is list without the entries of drop, in a fresh slice.
func withoutAll(list, drop []string) []string {
	var out []string
	for _, s := range list {
		if !slices.Contains(drop, s) {
			out = append(out, s)
		}
	}
	return out
}
