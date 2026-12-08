package game

import (
	"errors"

	"github.com/google/uuid"
)

// entry_copy_colors.go — S9-10 (#6479): "You may have this creature enter
// as a copy of any creature on the battlefield, except ... it's the colors
// of your choice in addition to its other colors" (Higher Level Zone
// Monster).
//
// The colours are part of the copy effect's exception, so they are
// copiable values (CR 707.9b) and they are settled before the permanent
// enters: nothing ever sees it without them. So the question is asked over
// the same paused entry the copy pick paused (CopySelector.AddChosenColors),
// as The Mimeoplasm's second question is: a ColorMulti choose_color prompt
// whose replacementResume frame is the entry. ResolveColorChoice hands the
// answer here, and the entry resumes through the copy pick's own tail.
//
// No new prompt kind (so no wire change), no Game field and no func: the
// frame is the keyed entry frame every entry question writes as data
// (replacement_resume_keyed.go), so a restore point taken on the question
// resumes it.

// queueEntryCopyColorsLocked asks the chooser for one or more colours for
// the entering copy, over the paused entry `ev`.
//
// Caller must hold g.mu.
func (g *Game) queueEntryCopyColorsLocked(ev *ReplacementEvent, chosen activeReplacement, chooser uuid.UUID) {
	var source uuid.UUID
	if chosen.source != nil {
		source = chosen.source.InstanceID
	}
	reason := chosen.effect.Label
	if reason == "" {
		reason = "Enter as a copy"
	}
	g.QueueChoiceForEffect(PendingChoice{
		Kind:         PendingChoiceColor,
		Chooser:      chooser,
		FromPlayer:   chooser,
		Count:        1,
		Source:       source,
		Reason:       reason + " — choose one or more colors to add",
		ColorOptions: normaliseColorOptions(nil),
		ColorPurpose: ColorForBenefit,
		ColorMulti:   true,
		replacementResume: &replacementResumeFrame{
			ev: ev,
		},
	})
}

// resumeEntryCopyColorsLocked adds the chosen colour set (`set`, letters
// in WUBRG order) to the values the entry copies and lets the entry go
// on, exactly as ResolveCopyTarget does after its pick.
//
// Caller must hold g.mu.
func (g *Game) resumeEntryCopyColorsLocked(ev *ReplacementEvent, set string) error {
	if v := ev.EntersAsCopyOf; v != nil {
		v.AddColors(ColorSetLetters(set)...)
	}
	out, err := g.applyReplacementsLocked(ev)
	if errors.Is(err, errReplacementPending) {
		return nil
	}
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		g.clearReplacementEventLocked(ev.ID)
		return err
	}
	defer g.clearReplacementEventLocked(ev.ID)
	return g.finishSettledReplacementLocked(ev, out)
}

// AddColors is "it's <colors> in addition to its other colors" on a copy
// (CR 707.9b): each colour joins the copied ones, in WUBRG order, with no
// repeat. Also rewrites the active face's colours, so the flat printed
// fields still equal Faces[ActiveFace].
func (v *PrintedValues) AddColors(colors ...string) {
	v.Colors = withColors(v.Colors, colors)
	if v.ActiveFace >= 0 && v.ActiveFace < len(v.Faces) {
		v.Faces[v.ActiveFace].Colors = withColors(v.Faces[v.ActiveFace].Colors, colors)
	}
}

// withColors is `have` plus `add`, in WUBRG order, each once.
func withColors(have, add []string) []string {
	in := map[string]bool{}
	for _, c := range have {
		in[c] = true
	}
	for _, c := range add {
		in[c] = true
	}
	var out []string
	for _, c := range AllColors {
		if in[c] {
			out = append(out, c)
		}
	}
	return out
}
