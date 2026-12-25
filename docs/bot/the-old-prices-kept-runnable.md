# The old prices, kept runnable

Every term above is a `Config` or `Weights` field whose zero value is
the heuristic as it was before S66. `heuristic.BaselineConfig()` zeroes
all of them, and the arena's `heuristic-baseline` contestant plays it.
So two `heuristic` seats against two `heuristic-baseline` seats measure
exactly what S66 changed. `TestBaselineConfigRanksTheSuiteAsBefore`
holds the baseline to the rankings the policy gave every suite position
before S66. The measured effect is in ADR 0126's
[Measurements](../decisions/0126-bots-that-play-their-decks.md#measurements).
