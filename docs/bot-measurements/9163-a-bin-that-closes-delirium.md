# #9163: a surveil or discard that closes delirium or threshold is priced by it

**What changed.** A static that waits for its controller's graveyard count
declares it through its constructor (`StaticAbility.GraveyardCount`, set by
`effects.DeliriumSelfPump`, `FraThresholdSelfPT` and `FraThresholdSelfKeywords`).
It is on the card's purpose as `graveyard_count` (ADR 0126 amendment
2026-12-29), projected and never declared. A surveil or a discard that closes a
count one of the bot's own creatures waits for is credited with the P/T that
creature then gets.

**Switch.** `PriceGraveyardCount`; off with `heuristic-without:PriceGraveyardCount`.

**The window.** Seed 24920005's turn-3 surveil 3 beside Grim Flayer with an empty
graveyard (Eternal Witness, Forest, Demonic Covenant): the bot now bins all three
(`TestASurveilBinsWhatTurnsDeliriumOn`). Switched off, and with no reader on the
battlefield, it keeps them on top. With four card types already in the graveyard
it keeps them too.

**Games.** Two chairs a side, lockstep, rotation, each deal played twice with the chairs swapped, no stalls.

| table | seeds | games | wins | share (95% Wilson) | same policy won both seatings |
|---|---|---:|---:|---|---:|
| dsc-death-toll, m3c-graveyard-overdrive, mkc-revenant-recon, dsc-endless-punishment | 9163000 to 9163015 | 32 | 16 | 50.0% (33.6% to 66.4%) | 0 of 16 |

Against the switch off. `boteval strength --seeds 4` against `heuristic-pinned`
(curated, seeds 1000 to 1003): 16 of 24, 66.7% (46.7% to 82.0%), Elo +120, the
same as develop `6a22a272c`.

**Suite.** 2841 of 3028 on this branch, 0 new misses.

**Replay.** An 8-game all-heuristic arena on the same table (seeds 9163000 to
9163007, decision log `all`) offered one surveil beside a reader (Grim Flayer,
game `3ba26077`, turn 10). Delirium was already on there, so the rule added
nothing, and develop and the branch rank that window the same.

**What the games cannot show.** Any gain: every deal split, and a reader beside
an open count at a surveil or discard is rare.

**Known limits.** 47 delirium and threshold statics are still undeclared (keyword
grants, closures), pinned by `TestGraveyardCountStatics`. Winter, Cynical
Opportunist's end-step delirium is a triggered ability and is not read, nor is a
mill choice. A bin that brings the count closer without closing it adds nothing.

**Why it is kept.** It removes a clearly wrong decision (keeping three cards on
top that turn a 2/2 into a 4/4) and changes nothing measured.
