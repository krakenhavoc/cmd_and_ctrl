# A flicker costs the counters and Auras it drops (#8223, S75)

`Config.OwnFlickerChargesLoss` (`heuristic/flicker_loss.go`, the switch in
`config_permanents.go`; on in `DefaultConfig`, off in `BaselineConfig`; off =
`heuristic-without:OwnFlickerChargesLoss`).
[How it decides](../bot/8223-a-flicker-costs-the-counters-and-auras-it-drops.md).

| run | result |
|---|---|
| `boteval strength --no-games`, switch off | 2765 / 2959 |
| the same, switch on | 2765 / 2959, the same misses, none new |
| `strength --no-suite --seeds 2`, seeds 8223000, 8223100, 8223200 and 8223300, on against off | 24 / 48, 50.0% (95% CI 36.4%–63.6%); all 24 deals split |

Base: develop `9f66c3d609` plus #8821 and #8220. The tables were
`boros-voltron,mono-white-weenie,lcc-veloci-ramp-tor,mardu-vampires`,
`lcc-blood-rites,blc-squirreled-away,boros-voltron,lcc-ahoy-mateys` and
`mono-green-stompy,wubrg-dragons,boros-voltron,lcc-explorers-of-the-deep`.
boros-voltron has Sword of Hearth and Home, four Auras and Archangel of Thune's
counters. The card dump held only the built-in decks' cards.

**What the games cannot show.** The switch acts only on a declared flicker of a
creature with counters or an Aura, and how often one came up was not counted. In
every deal the deck that won, won from both seatings. The `audit-blink` list that
found #8223 is not in the repository, so its games were not replayed.

**No suite position.** The issue describes seed 12212107 T9 as Cloudshift on the
bot's own Soulherder "with nothing on the stack". The captured window
(`judged-49fb010c-1772-s3`, never merged) has an opponent's Meteor Golem trigger
on the stack, "destroy target nonland permanent an opponent controls", aimed at
that Soulherder. So the Cloudshift was a save, and the label that rejects it rests
on a false reading. It keeps a 1/1 with Soulherder's end-step flicker for one mana
and a card, which a good player may well do. Prices there:

| move | off | on |
|---|---:|---:|
| Restoration Angel | +5.23 | +5.23 |
| Relic of Progenitus, exile all graveyards and draw | +3.60 | +3.60 |
| Cloudshift on Soulherder | +2.57 | −0.33 |
| pass | 0 | 0 |
| the same Cloudshift, the trigger taken off the stack | −1.20 | −4.10 |

With an empty stack the Cloudshift was already below passing. The best move is
probably Restoration Angel, whose own flicker saves Soulherder and leaves a 3/4
flier. It is priced highest and not cast, because `Config.HoldFlashCreatures`
(`flash_hold.go`) holds a flash creature even with a removal on the stack that its flicker would
answer; with that switch off, the Angel is cast. The Relic is what is left, with
or without this change. Whether to spend it into three graveyards with one creature card
between them is arguable. The position is left out, not relabelled.

Tests: `heuristic/flicker_loss_test.go` (counters, the bot's Aura, an opponent's
Aura, −1/−1 counters, a Hangarback Walker that a flicker can't save, Equipment
charged once, Sword of Hearth and Home's pick declined with the switch and taken
without). A flicker of a creature with nothing to lose keeps its price.
