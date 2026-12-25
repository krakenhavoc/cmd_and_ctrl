# Removing a blocker opens the kill (#6699, S75)

The kill search counted a line's spells toward the swing (pumps, hasty
bodies, Taunt) but never a removal spell that takes a blocker out of
its way. In `judged-848aa8f2-1122-s2` heuristic0 was at 4 with two
untapped blockers, Trostani and a summoning-sick Wurmcoil Engine,
against Meren, Warren Soultrader and a Human, and the bot cast Damnation.
With `Config.KillRemovesBlockers` (on, `lethal_search.go`), a cast whose
pick `removalPick` reads as removal of an opposing untapped creature is
a piece of the kill search before combat, and its line's attack meets
the defender's blockers without that creature. Damage counts only when
it reaches the creature's toughness left. An indestructible creature is
never counted, because an exile is not told apart from a destroy. A
removal that hands its controller a creature (Pongify's Ape) is not
counted, and neither is a creature whose trigger makes creature tokens.
The bot now exiles Wurmcoil with Withering Torment, which is lethal: if
Wurmcoil were left to block, its lifelink would gain 7 during the
swing's damage. The judged label (Trostani) was written without that, so
the position accepts both picks. `BaselineConfig()` turns it off;
`heuristic-noblockerremoval` seats today's heuristic without it.

**A manifest blocks too (#6724, S75).** Reality Shift exiles a creature
and its controller manifests the top card of their library: a face-down
2/2 that can block. The kill search counted the exiled blocker gone, so
in judged17's `judged-554ab998-1244-s0` it cast Reality Shift on Ms.
Bumbleflower, the only blocker of a seat on 2, and the manifest blocked
Stella. A removal's `returns` now declares `face_down`, the face-down
2/2 creatures the target's controller gets (Reality Shift's manifest,
Unwanted Remake's manifest dread), and with `Config.KillCountsFaceDown`
such a blocker stays in the count, as Pongify's Ape does. The bot then
casts Finale of Promise for X=5 recasting Mass Mutiny, the judge's line.
The frozen views that hold either card carry the declaration, as a live
view does. `BaselineConfig()` turns it off;
`heuristic-nofacedownblocker` seats today's heuristic without it.
