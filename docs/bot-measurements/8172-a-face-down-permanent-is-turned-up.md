# A face-down permanent is turned up for what it becomes (#8172)

**Change.** The controller's own view of its face-down permanent carries the
printed card underneath, `CardView.face_up` (owner decision of 2026-12-25,
CR 708.5; `protocol/face_up_view.go`). `Config.PriceFaceUpBody`
(`face_up_body.go`) credits the `turn_face_up` special action with
`Weights.CreatureValue` of that body less the face-down 2/2's, never below
zero. Off is `heuristic-without:PriceFaceUpBody`.

**Why.** In data89 (seed 8989304) a cloaked Hellkite Tyrant was offered face up
in 32 windows from round 6 at the flat +1.00 and turned up only in round 11;
Deathcap Cultivator (39 offers) and Grumgully (18) never were.

**Unit tests.** `TestFaceUpHellkiteIsTurnedUpAtTheEndStep` puts a Hellkite
Tyrant under the frozen Den Protector end step (`free-value-781de2d1-1708-s2`,
graveyard return off): +8.87 and turned up with the switch, a pass without it.
`TestFaceUpToAVanillaTwoTwoKeepsTheFlatPrice` checks every move is priced the
same either way for a Grizzly Bears under the back and with no `face_up`.
`TestFaceUpNonCreatureAddsNothing` covers an instant. The protocol tests
(`face_up_view_test.go`) show the field reaches the controller and never an
opponent, a look-grant holder, a spectator, the admin view or a replay.

## Games

On develop `f517d34bb` (roll-up 102) plus this change, from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened.

**Head to head** (`boteval strength --current heuristic --baseline
heuristic-without:PriceFaceUpBody`): two chairs of each, every deal played
twice with the chairs swapped, rotation, lockstep, turn budget 60, on the
Karlov Manor precon table (with `mkc-deadly-disguise`) and the Thunder Junction
one (with `otc-grand-larceny`).

| table | seeds | games | switch on wins | share | 95% CI | Elo |
|---|---|---:|---:|---:|---|---:|
| mkc precons | 8172000–023 | 48 | 23 | 47.9% | 34.5–61.7% | −14 |
| otc precons | 8172000–023 | 48 | 23 | 47.9% | 34.5–61.7% | −14 |
| **all** | | 96 | 46 | 47.9% | 38.2–57.8% | −14 |

Pairs: the same policy won both seatings in 8 deals (switch on 3, off 5), 40
split, 0 stalls. Mean turns of a win: 12.3 on, 12.8 off. No difference is
detectable.

**Decisions** (`boteval arena`, `heuristic` ×2 against
`heuristic-without:PriceFaceUpBody` ×2, decks `mkc-deadly-disguise,
otc-grand-larceny, mkc-revenant-recon, dsc-jump-scare`, seeds 8172100–107,
lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, decision log
`all`). The arena keeps each deck with its policy, so this is evidence of the
decision and not of strength. All 420 windows that offered a flip carried
`face_up` on the seat's own permanent. With the switch the big bodies turned up
at the first window: Gisela, Blade of Goldnight in an upkeep at +7.85, Frontier
Warmonger in an upkeep at +3.90, Tesak in declare attackers at +2.31, while a
2/1 Ainok Survivalist stayed at the flat +1.00. Without it, Hydra Omnivore,
Titania, Hooded Hydra and Kheru Spellsnatcher were turned up only at +1.00, in
a main phase with nothing else to do.

## Strength against the pin

`boteval strength --seeds 8` (the curated tables, 48 games) against the pin
`7f9090ce8b6f`, on this change and on develop `f517d34bb` with the same dump:

| | games | current wins | share | 95% CI | Elo | pairs: current both / pin both / split |
|---|---:|---:|---:|---|---:|---|
| this change | 48 | 29 | 60.4% | 46.3–73.0% | +73 | 6 / 1 / 17 |
| develop | 48 | 29 | 60.4% | 46.3–73.0% | +73 | 6 / 1 / 17 |

Identical game for game (48 of 48): the curated decks turn nothing face down.
Strength suite: 2688 of 2893 on both, 0 new misses.

The change is kept because it removes a clearly wrong decision (a large body
left face down for rounds at the flat price) with no regression in games or the
suite.
