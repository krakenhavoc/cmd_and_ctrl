# A cast of another face reads that face's purpose (#8034, S75)

Two changes together:

- **The view.** It stamps a castable face's own declared purpose on that
  face (`CardFaceView.purpose`, additive). The purpose is read off the
  face's catalog key, for a face other than the one that is up.
- **The heuristic.** With `Config.FaceCastReadsPurpose` (`face_purpose.go`),
  a cast of that face is priced by that purpose.

Before this, `castFaceOf` dropped the front face's purpose and nothing took
its place. Every second face, whether an aftermath half, an MDFC back or an
adventure, was priced at the flat cast rate.

## The miss

judged68 (#3615) caught it in `judged-506f1cd3-1633-s3` (seed 6868101, T1,
round 10). heuristic3 (otc-desert-bloom) was on 2 life, heads-up against
Hideous Taskmaster 7/2 (trample) and Eldrazi Displacer 3/3, neither of them
flying.

- **Earth for X=3**, cast from its graveyard, was priced +3.00 ("cast
  spell"). It would have killed both creatures.
- **Genesis Hydra for X=3** (+3.70) was cast instead. Next turn it chumped
  the Taskmaster and took 4 trample, and the bot died.

The suite position's frozen view has Earth's face purpose set the way the
server now sends it. `TestEarthFromTheGraveyard8034` shows two things.
Today's heuristic casts Earth. With the switch off, it does not.
`TestEarthsFaceCarriesItsOwnPurposeInTheGraveyard` builds a real game and
checks that the graveyard view carries Earth's sweep on `faces[1]`.

## Measurements

Every run is on develop `9f717eed6` plus the branch. The settings are
lockstep, rotation, `--block-grace 0`, turn budget 40 and `GOMAXPROCS=1`,
with the `work/s82-cards` dump.

- **Head to head.** Two seats with the switch and two without
  (`heuristic-without:FaceCastReadsPurpose`), in both seatings, on judged68's
  T1 and T2 lineups. Seeds 6868600–607 and 6868700–707, 32 games.
  - The result is 16 / 32 (50.0%, Wilson 33.6–66.4).
  - Every deal was won by the same chair in both seatings: 0 deals won by
    the same policy, 16 split. The switch never changed a game here.
- **Replay of judged68's T1 deals** (seeds 6868100–107), with all seats on,
  against the logged games: it changes 1 game, the judged one. heuristic3
  still lost, and the same seat won. The other 7 games were identical.
- **`boteval strength --seeds 4`** against the pin, develop against the branch, was identical.
  Both were 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1 / 6 split,
  0 stalls.
- **The suite** goes from 2561 / 2783 to 2562 / 2784. The new position
  passes, and no other position changes. The pin passes 840.
