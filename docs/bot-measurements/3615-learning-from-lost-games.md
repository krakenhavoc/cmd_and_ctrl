# Learning from lost games (#3615 round 9, S75)

Which decisions lose games against the pin? On develop `800e46342`, today's
heuristic played `heuristic-pinned` in 240 games: two chairs each, the
curated tables A–C and the wide tables D–E, seeds 5000–5023, both seatings
of every deal, lockstep and rotation. It won 139, the pin won 100, and one
was a draw. No game stalled. Every game was decision-logged (a throwaway
driver over `botarena.Play`; it replays `boteval strength`'s games move for
move). The 100 games the pin won were condensed to a turn-by-turn record:
boards, every move, and the heuristic's own ranking where it was contested.
Reviewers then named, for each game, the turn it turned and the heuristic
decision that caused it. 129 flagged windows (each one a reviewer marked
clear) were then judged **blind**: `boteval suite render`'s board text, the
seats renamed, the bot's pick and scores hidden.

The blind check matters. The reviewers knew which seats were the pin, and
they read the game as two against two. They called the choice of whom to
attack the largest class, but the blind judge called the bot's attack right
in 13 of the 19 such windows it saw. Of the 129, the blind judge confirmed
54 as the bot's mistake, called 46 right, and was unclear on 29 (it named
neither the bot's move nor the reviewer's).

| cause (issue) | lost games where it was decisive | blind on those windows |
|---|---:|---|
| attack target: a weak seat attacked while another runs away, or a kill missed (#6723) | 23 (11 marked clear) | 3 confirmed, 6 bot right, 2 unclear, 12 not judged |
| removal at a non-threat while the winner's engine stays (#6719) | 13 (9) | 3 bot right, 6 unclear, 4 not judged; 8 secondary windows confirmed |
| the answer held while the board that kills it grows (#6722) | 9 (8) | 1 confirmed, 5 bot right, 2 unclear |
| a kill on board not taken (#6724) | 7 (7) | 1 confirmed, 2 bot right, 3 unclear |
| Toxic Deluge's X paid in life, free and at the largest X (#6711) | 5 (5) | 5 confirmed |
| other life paid for little: Beledros, Sylvan Library, Feed the Swarm, Descent into Avernus (#6713) | 5 (5) | 5 confirmed |
| Lord Windgrace's −11 offered one target at a time (#6716) | 4 (4) | the six-target move is never offered |
| blocks against a big swing | 4 (4) | 4 bot right |
| an over-extended attack | 4 (2) | 1 bot right |
| tapped out or a Fog wasted (mana) | 4 (4) | 2 confirmed, 2 bot right |
| wipe into the opponents' death drains (#6712) | 3 (3) | 2 confirmed, 1 bot right |
| symmetric draws near death: Folio of Fancies (#6714) | 3 (3) | 3 confirmed |
| counterspells (#6717) | 3 (2) | 2 confirmed |
| a beneficial effect at an opponent: Fertilid, Qarsi Revenant (#6715) | 2 (2) | 2 confirmed |
| the turn plan loses a wipe (#6710) | 2 (2) | 1 confirmed, 1 unclear (Damnation the judge's only pick) |
| no decision mattered: mana screw, deck, draws | 3 | — |
| other single causes: a discard choice, Promise of Loyalty's keep, Ugin −X on its own board, a commander cast before its own wipe, a library run out | 6 | 4 confirmed |

Three causes follow an existing pattern and are fixed in their own PRs:
#6710 (the plan orders a body after its sweep and never defers a sweep),
#6711 (the X life is charged; choosing a smaller X needs a seam), and #6712
(a wipe pays the declared death drains it sets off). The rest need a seam,
a catalog declaration, or a design decision, and their issues say which.

**In the suite.** The 33 blind-confirmed windows marked clear or trivial,
apart from those the fix PRs carry, are strength-suite positions in the
`judged` area (`judged-<game>-<seq>-s<seat>`). Their third tag is the
reviewer's cause, and the note is the blind judge's reason, with the
renamed seats (Opponent-A to C). Each one accepts the judge's best moves
and rejects the bot's. All 33 are known misses: today's heuristic passes
0 and the pin 4. They were sampled from today's mistakes, so the pin's
number is not a comparison.
