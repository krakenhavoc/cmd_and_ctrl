// Draft notes on the board (#6102, CR 905.2b): what a seat noted while
// drafting, as one line for the marker's hover.
import type { DraftNoteView } from "./protocol";

/** One note as a short phrase: "Garbage Fire 4", "Cogwork Tracker: seat 3". */
export function draftNoteText(n: DraftNoteView): string {
  switch (n.kind) {
    case "number":
      return `${n.card} ${n.number ?? 0}`;
    case "player":
      return `${n.card}: seat ${(n.seat ?? 0) + 1}`;
    case "guess":
      return `${n.card}: guessed ${n.name ?? "?"}${n.right ? " (right)" : ""}`;
    case "removed":
      return `${n.card}: removed ${n.name ?? "a card face down"}`;
    case "types":
    case "color":
      return `${n.card}: ${(n.values ?? []).join(" ")}`;
    default:
      return `${n.card}: ${n.name ?? ""}`;
  }
}

/** Every note, joined for a title. */
export function draftNotesText(notes: DraftNoteView[]): string {
  return notes.map(draftNoteText).join("; ");
}
