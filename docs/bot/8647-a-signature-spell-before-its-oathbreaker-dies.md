# A signature spell before its Oathbreaker dies (#8647)

**`Config.SignatureSpellBeforeItsOathbreaker`** (`aiseat/heuristic/signature_spell_rescue.go`;
without it: `heuristic-without:SignatureSpellBeforeItsOathbreaker`).

At an Oathbreaker table ([ADR 0249](../decisions/0249-oathbreaker.md)
rule 7, official rule 906.11) the signature spell can be cast only while its
Oathbreaker is on the battlefield. `hold_removal.go` (#6596) keeps instant
removal for an opponent's turn. With an opponent's spell on the stack it lets the
removal go only where that spell touches the removal's own pick
(`stack_hold.go`). So in judged104's games on develop `7a5b0cf71` (seed 10430001)
the bot held Swords to Plowshares while two red spells on the stack killed
Elspeth, Knight-Errant, and held Infernal Grasp while Liliana, Death's Majesty
died. Each spell was then locked in the command zone until its Oathbreaker came
back at a higher tax.

Now, when an opponent's item on the stack destroys, exiles or deals at least its
loyalty in damage to one of the bot's Oathbreakers (`stackHarmTo`,
`stack_doom.go`), the bot's signature spell is not held: this window is the last
one it has. A partner pair (ADR 0249 §8) is read as one, so either Oathbreaker
being doomed releases both spells. A non-lethal ping at the Oathbreaker leaves the
hold as it was. Away from an Oathbreaker table no card is a signature spell, so
nothing changes.

The games are in
[8647-a-signature-spell-before-its-oathbreaker-dies.md](../bot-measurements/8647-a-signature-spell-before-its-oathbreaker-dies.md).
