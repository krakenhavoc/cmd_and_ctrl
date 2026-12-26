# Heads-up, the last opponent counts once (#8116, S75)

`ScoreEval` subtracts the opponents' mean Strength times `OpponentMean`
(1.0) and the strongest opponent's times `OpponentMax` (0.5). With two
seats left the mean and the max are the same seat, so that opponent was
counted 1.5 times and the bot's own Strength once. Any sweep that cost the
bot less than 1.5 times what it cost the opponent read as a gain, even
with the bot well ahead. On seed 9900300, round 9 (bot99), the bot was at
33 life to 27 with ten tokens against Gonti, Cold-Eyed Selkie and Lobelia,
three cards to none. It cast Blasphemous Act: 15.0 off its own board,
12.66 off the opponent's, a change to the score of +3.99 at 1.5 times. It then rebuilt
one creature at a time and died to Gonti's commander damage on round 15.

With `Config.CountLastOpponentOnce` (on, `score.go`), when exactly one
opponent is left `ScoreEval` weighs it `OpponentMean` alone, so both sides
count once and that wipe changes the score by −2.34. A table of three or more seats is
unchanged. The owner chose this over pricing only a sweep's own losses at
1.5 times (Ian, 2026-12-25, on #8116), because it is the score, not the
sweep, that was asymmetric: it moves every heads-up decision. Off it is
`heuristic-without:CountLastOpponentOnce`, and `BaselineConfig()` turns it
off. `NewWithConfig` copies the switch into the policy's `Weights`, since
`ScoreEval` is a `Weights` method; the package-level `Score` and a bare
`DefaultWeights()` keep the old weighting.

A heads-up move that does the same for both players now nets zero: Loran
of the Third Path's "you and target opponent each draw a card" is worth
nothing either way, where it was a loss of half a card.

The window is the strength suite's `judged-250e3fda-1518-s3`
(`suite/issue8116_test.go`), the decision rule is ADR 0126 §4's
[amendment of 2026-12-26](../decisions/0126-bots-that-play-their-decks.md#amendment-2026-12-26-heads-up-the-last-opponent-counts-once-owner-decision),
and the games are in
[8116-heads-up-the-last-opponent-counts-once](../bot-measurements/8116-heads-up-the-last-opponent-counts-once.md).
