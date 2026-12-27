# A graveyard exile that pays its owner (#8220, S75)

Nineteen cards declare `ExilesFromGraveyard` on an "exile target card from a
graveyard" row, and `Config.GraveyardExilePaysPayoffs`
(`heuristic/graveyard_exile_payoffs.go`, the switch in `config_graveyard.go`; on
in `DefaultConfig`, off in `BaselineConfig`; off =
`heuristic-without:GraveyardExilePaysPayoffs`) charges a graveyard exile what its
owner's permanents take from the bot for it.
[How it decides](../bot/8220-a-graveyard-exile-that-pays-its-owner.md).

| run | result |
|---|---|
| `boteval strength --no-games`, develop `9f66c3d609` plus #8821 | 2764 / 2958 |
| the same, branch | 2765 / 2959: the new position passes, the misses are the same |
| `strength --no-suite --seeds 4`, seeds 8220000, 8220100 and 8220200, on against off | 24 / 48, 50.0% (95% CI 36.4%–63.6%); all 24 deals split |

The tables were `mono-green-stompy,mono-black-aristocrats,esper-control,simic-ramp`
and `mono-green-stompy,mono-black-aristocrats,orzhov-aristocrats,mono-red-aggro`:
the first deck has Scavenging Ooze and the second Syr Konrad, the Grim, the only
curated pair where the switch can act. In every deal the deck that won, won from
both seatings, so the games show no effect. The card dump held only the built-in
decks' cards.

**What the games cannot show.** They compare the switch, not the nineteen
declarations, which have no switch. No built-in deck holds one of those cards, and
the lists that found #8220 are not in the repository, so those games were not
replayed.

**The new position**, `judged-6e67dd6b-2169-s1`: turn 9, the bot's upkeep, at 8
life with six untapped mana sources. Its graveyard holds Deadeye Navigator,
Venser, Shaper Savant and four more. Ghost Vacuum may exile an opponent's card or
the bot may pass. Sentinel Totem's exile-all was +9.00: 12.0 for the opponents'
34 cards less 3.0 for the bot's own six. Syr Konrad's controller has five creature
cards among theirs, so it also deals the bot 5 damage, which `LifeCostValue` puts
at 9.6 from 8 life.

The Totem is not accepted. Every opponent is tapped out and the stack is empty, so
the bot gives up nothing by waiting for its main phase, where Oblivion Ring can
take Konrad first. The label is arguable in one respect: the same damage would
kill the seat at 3 life and leave another at 1. The heuristic does not credit
that.

Tests: `heuristic/graveyard_exile_payoffs_test.go` (refused when lethal, held at 5
and 8 life, still made at 40, and unchanged when Konrad's controller is not the
graveyard's owner), `heuristic/graveyard_card_exile_test.go`,
`suite/issue8220_test.go`, and `effects/tests/g/graveyard_card_exile_purpose_test.go`
for the declarations.
