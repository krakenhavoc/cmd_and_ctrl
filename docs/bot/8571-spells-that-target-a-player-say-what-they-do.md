# Spells that target a player say what they do (#8571, S75)

`Config.CounterPlayerTargetByHarm` (`counter_player_target.go`) stopped the bot
spending a counter on an opponent's Gitaxian Probe aimed at it, but only for a
spell whose row declares what it does. 443 rows that target a player declared
nothing, and an undeclared spell is still countered at `CounterValue`, harmless
or not. Two things followed from declaring them.

## The declarations

214 cards now declare, on the player they name, what an existing
`game.TargetPurpose` field already says: a fixed discard, life lost or gained,
cards drawn (a number or the announced X), an extra turn, tokens, fixed or
announced-X damage, or one permanent of a kind sacrificed. A card the caster
picks from a revealed hand ("you choose a nonland card from it") is
`Discards: 1`, as Thrull Surgeon's is.

`TestSpellsDeclareWhatTheyDoToATargetPlayer`
(`cards/coverage/player_target_purpose_test.go`) reads the printed text of every
such spell and fails when a whole plain sentence, "Target player discards two
cards.", has no entry. It leaves out sentences a field can't say: counted or
conditional amounts, narrow picks (Duress), mills, hand looks, theft, and edicts
for more than one permanent.

## A declared discard is still cast: `PlayerHarmKeepsProxy`

`player_harm_cast.go`, on in `DefaultConfig`, off in `BaselineConfig` and
`heuristic-without:PlayerHarmKeepsProxy`.

**What was wrong.** An undeclared Mind Rot is priced as a spell aimed at a
player, plus the mana-value proxy, less the card. A declared one was priced by
how much the opponent's strength drops, with no proxy. One opponent's card is
less than the card the bot spends, so the bot hardly ever cast Stupor, which had always
declared itself, and declaring the others would have benched Thoughtseize, Mind
Rot, Hymn to Tourach and Sovereign's Bite too.

**What it does now.** An instant or sorcery whose priced picks are all harm to an
opponent (discards or life lost, and nothing given) keeps the undeclared price,
and the declaration sharpens it. Discards count only as far as the player has
cards: nothing at an empty hand, half for two discards at one card. `LethalBonus`
is paid only when the declared loss is a kill. Before, it was paid at any player
near `FinishLife`.

**Unchanged.** Burn that declares only `Damage`, a pick that also gives the
player something, a pick of the bot or a teammate, and a permanent's enters
trigger.

## A cantrip that answers something is not harmless

Abeyance and Leadership Vacuum declare `Draws: 1` for the bot's own card, and
their harm to the player they name has no amount to declare. `harmlessPlayerTarget`
read them as Peek. A spell that declares any answer but `value` now keeps
`CounterValue`.

Measured in [the measurement note](../bot-measurements/8571-declared-discards-are-cast.md).
