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

## The rest: triggers, "you may" and planeswalkers

`Config.DeclineOwnFlicker` and `Config.OwnFlickerResetsLoyalty`, and 37 cards that
now declare their flicker. Base: develop `3eb6676594`.

| run | result |
|---|---|
| `boteval strength --no-games` | 2768 / 2959, no new miss |
| `strength --no-suite --seeds 12 --seed 8223600`, on against `heuristic-without:DeclineOwnFlicker+OwnFlickerResetsLoyalty+OwnFlickersPriced` | 14 / 24, 58.3% (95% CI 38.8%–75.5%) |
| the same, `--seed 8223700`, on against `heuristic-without:DeclineOwnFlicker` | 12 / 24, 50.0% (95% CI 31.4%–68.6%) |

No stalls. The table was `audit-blink,orzhov-aristocrats,audit-blink,gruul-counters`,
where `audit-blink` is a local 100-card white-blue flicker list under Yorion, Sky
Nomad (not in the repository; the built-in decks hold almost none of these cards).

**What the games show.** No difference either way. The change is rare: with the
prompts logged, the first run declined at most 4 of about 80, Restoration Angel on
a Walking Ballista with one counter and Conjurer's Closet on a Yorion that would
have lost what it wore. **The second run declined none**, so its 12 of 24 says
nothing about the switch. The declared cards can't be switched off, so
`OwnFlickersPriced` off stands in for the old flat price; it also turns off the
flickers priced before this change.

Tests: `heuristic/own_flicker_prompt_test.go` (each kind of loss, a save from a
removal under the trigger, loyalty) and `aiseat/own_flicker_prompt_test.go`, which
plays Soulherder's end step with Hangarback Walker as its only target on the real
engine: the Walker keeps its counters with the switch and dies without it.

## Brago and twelve more cards

The runs above left out Brago, King Eternal, the main case in #8223, and twelve
other cards that return their pick at once. With them declared, and a tapped rock
priced (`flickerUntaps`), on develop `96cf96b236`:

| run | result |
|---|---|
| `boteval strength --no-games` | 2769 / 2960, no new miss |
| `strength --no-suite --seeds 24 --seed 8223800`, on against `heuristic-without:OwnFlickersPriced+DeclineOwnFlicker+OwnFlickerResetsLoyalty` | 26 / 48, 54.2% (95% CI 40.3%–67.4%) |

No stalls. The table is the one above with the local list under Brago instead of
Yorion. **No difference is detectable**, and how often Brago's trigger chose
differently was not counted.

Tests: `TestARunnerLeavesCountersOutOfBragosFlicker` (`aiseat`) deals Brago's combat
damage on the real engine: Hangarback Walker keeps its counters, and loses them with
`OwnFlickerChargesLoss` off. `TestATriggersFlickerUntapsARock` (`heuristic`) picks a
tapped Sol Ring over a countered creature, and Cloudblazer over the Sol Ring.
