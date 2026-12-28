# The face-down 2/2 a card puts down, and the card it takes for it (#7916, S75)

2026-12-27 UTC, on #9157's commit. Switch: `Config.PriceFaceDownEntries`
(`heuristic/face_down_body.go`, in `config_bodies.go`; off =
`heuristic-without:PriceFaceDownEntries`). On in `DefaultConfig`, off in
`BaselineConfig`. It needs `PriceFaceDownBodies`, which already prices Mastery of the
Unseen's manifest and does not change here.

- **Scroll of Fate.** A new flag, `face_down_from_hand`, says the row's face-down cards
  come from its controller's hand. The row is worth its 2/2 less what the bot loses by
  the card it will pick: that card's keep value, less the half a creature card keeps
  because it can be turned up. The pick reads the same function, so the two agree. An
  empty hand is worth 0. Before, the row was a flat +0.50 whatever the hand held.
- **Upkeep and end-step rows.** Veiled Ascension's cloak, Whisperwood Elemental's and
  Primordial Mist's manifest count a 2/2 for each of the two turns the bot counts an
  engine for. An upkeep row's `your_upkeep` declaration already reached the cast's
  price, but nothing read a face-down 2/2 there. Nothing read one on an end-step row
  either.
- **Spells and enters triggers.** 21 more cards declare theirs on the card.

Off, the switch prices every one of these as if the card declared nothing, so the
comparison below needed no uncommitted line. What it does not cover: `Priced()`, which
asks only whether a card declares anything, now says yes for these cards on both sides
(the readers are the copy, sacrifice-in-response and removal-choice heuristics).

Card data: a partial dump (one printing of each arena deck's card, its tokens and the
basics, from Scryfall's collection API), so these games may not replay move for move on
a full one.

## Numbers

| run | result |
|---|---|
| `strength --no-games`, before and after | 2769 / 2960 both, the same misses |
| on against off, `dsc-jump-scare`, `mkc-deadly-disguise`, `mkc-blame-game`, `dsc-death-toll`, seeds 7916000–7916023, 48 games | 24 / 48, 50.0% (95% CI 36.4%–63.6%) |
| on against off, `dsc-jump-scare`, `mkc-blame-game`, `dsc-miracle-worker`, `mkc-deadly-disguise`, same seeds, 48 games | 23 / 48, 47.9% (34.5%–61.7%) |
| both | 47 / 96, 49.0% (39.2%–58.8%) |

**No strength difference shows**, and 96 games could show only a large one. In 11 deals
one side won both seatings: 5 with the switch on, 6 with it off. No position in the
suite holds Scroll of Fate or Veiled Ascension, so the suite cannot show the change.

## What the bot did

`arena --lockstep --rotate --block-grace 0`, 8 games a run, all four seats with the
switch on, then all four with it off. "New" is the second table above with `--pressure`,
seeds 7916200–7916207; "issue" is judged72's T2 lineup at its own seeds,
7272200–7272207. Windows offered, and taken:

| card | new, off | new, on | issue, off | issue, on |
|---|---|---|---|---|
| Veiled Ascension, cast | 29, 0 | 7, 3 | 10, 1 | 1, 1 |
| Primordial Mist, cast | 17, 0 | 1, 1 | | |
| Whisperwood Elemental, cast | 20, 6 | 6, 4 | | |
| Temur War Shaman, cast | 16, 3 | 8, 3 | | |
| They Came from the Pipes, cast | 12, 2 | 3, 2 | | |
| Curator Beastie, cast | 8, 2 | 1, 1 | | |
| Scroll of Fate, cast | 15, 1 | 17, 0 | | |
| Scroll of Fate, manifest | 4, 1 | none | | |

A card that is cast sooner is offered less, and the games part after the first
different cast, so the counts are not paired. Veiled Ascension now goes down at +6.68
where it was a flat +2.50.

**Scroll of Fate's manifest was not offered in a logged game with the switch on**: the
bot never cast it there. Its row is covered by tests, one of them a whole turn through
the production runner, not by these games.

## Declared, and left out

`TestFaceDownBodiesMatchTheOracleText` holds both lists: all 87 catalog cards whose text
has "manifest" or "cloak" in it. It fails on a new one that is in neither.

- **Declared, 26**: Mastery of the Unseen, which was already, and 25 here. Rows: Scroll
  of Fate, Veiled Ascension, Whisperwood Elemental, Primordial Mist. Spells: Soul
  Summons, Manifest Dread, Unnatural Summons, Write into Being, Ethereal Ambush, Hide in
  Plain Sight. Enters triggers: Temur War Shaman, They Came from the Pipes, Threats
  Around Every Corner, Growing Dread, Unsettling Twins, Ethrimik, Curator Beastie,
  Cryptic Coat, Killer's Mask, Dissection Tools, Conductive Machete, Cursed Windbreaker,
  Cloudform, Lightform, Rageform.
- **Could be, and left to keep this small**: Qarsi High Priest, Verdant Dread, and one
  mode each of Twist Reality and Break Down the Door.
- **Counters or a grant on the 2/2, or X of them**: Formless Nurturing, Fierce
  Invocation, Wildcall, Valgavoth's Onslaught, Harrowing Swarm. A bare 2/2 replaces the
  spell's mana proxy and would price them too low.
- **No reader for how often the row fires**: Sultai Emissary, Innocuous Rat, Bashful
  Beastie, Hauntwoods Shrieker, Abhorrent Oculus, Cryptic Pursuit.
- **Another player gets the creature, or it is another player's card**: Reality Shift,
  Unexplained Absence, Kozilek, Etrata and others.
- **Rooms**, whose doors are not the card's own purpose, and **conditional or
  half-declared effects** (Unnerving Grasp, Under the Skin, Ransom Note and others).
- **Vannifar, Evolved Enigma** cloaks from the hand, but its prompt is not tagged as a
  manifest, so the pick gives a creature card no credit and would not match the price.

## Not covered

- Scroll of Fate's own **cast** is priced as before: an activated row adds nothing to it.
- A card manifested from the top of the library is priced as a 2/2, with nothing for a
  creature that could be turned up. From the hand, the creature's half is a flat share,
  not checked against the mana to turn it up.
- A cloak's ward {2}, Veiled Ascension's flying counter and Curator Beastie's two
  counters are not priced, so those are worth a little more than the bot thinks.
