# Which colour a bot names (#780)

Every `choose_color` prompt (CR 105.4) offers five legal answers and, on
its own, says nothing about which one the card wants. So a bot with no
other information named the colour its hand needed most — right for
Coldsteel Heart, right by accident for Selective Obliteration, and a
self-inflicted board wipe for Wash Out, where a mono-green bot named
green and bounced its own permanents while leaving the opposition's
alone.

The prompt now carries the card's own declaration of what it will do
with the answer (`color_purpose` on the wire, `game.ColorPurpose` in the
catalog), and the policy is one function switching on it —
`colorChoiceValue` in `aiseat/heuristic/choices.go`. There are no
per-card branches anywhere in it.

| Purpose | Cards | What the bot names |
|---|---|---|
| `mana` | Coldsteel Heart, the Thriving lands, the Gates, and the one-colour lands (Uncharted Haven, Crossroads Village, Mirage Mesa, Valgavoth's Lair) | the colour its **hand** asks for most — the pre-#780 rule, unchanged |
| `benefit` | Heraldic Banner, Selective Obliteration | the same, with the colour it has most of on its **own board** breaking ties. Selective Obliteration's prompt is the exception below |
| `harm` | Wash Out | the colour that costs the **opposition** most net of what it costs the bot, priced with the same `permanentValue` the board evaluation uses |
| `filter` | Oona, Queen of the Fae | the colour most common among the opponents' **known** cards — their battlefield, their graveyards and the stack. Libraries and hands are counts on the wire and stay that way ([ADR 0033 §3](../decisions/0033-ai-bot-seat.md)), so this is a proxy, and on a board that has shown nothing every colour ties and the enumerator's order decides |
| `protect` | Mother of Runes (Story Circle and the Circles of Protection are unwritten) | the colour of an opponent's spell or ability on the stack that targets one of the bot's permanents, first (#4312: what the grant is answering); then the **biggest threat** pointed this way: a declared attacker first (doubled, because protection is bought a beat before it is needed), then any creature, then any other permanent, then a spell on the stack. A creature in combat reads the opponent it is fighting instead (#7641, [below](6723-protection-is-evasion.md)) |

**A colour that keeps only itself (`PriceColorKeep`, `color_keep.go`,
#7696).** Selective Obliteration exiles every permanent unless it is
colourless or *only* its controller's chosen colour, so a multicoloured
permanent goes whatever its controller names. Under the benefit arm the
hand led: in data57's seed 7800205 a seat holding a mono-black 9/10
Fandaniel and a black-green Hazel named green for the green cards in its
hand and lost both. A benefit prompt whose source on the stack is a
partial exile or destroy sweep of all permanents (the card's declared
`Sweep{all_permanents, exile, Partial}`) is now priced by the
`permanentValue` of the bot's own permanents of exactly that one colour,
the hand's need only breaking ties. `heuristic-without:PriceColorKeep`.

**An undeclared prompt keeps the old rule.** The purpose is a string,
its zero value is "nothing was said", and the default arm is the
hand-need scoring exactly as it was — so a card nobody has annotated
plays no worse than it did yesterday. What stops one *staying*
unannotated is a catalog guard rather than a runtime check:
`cards/effects/color_purpose_guard_test.go` scans the catalog's source
and fails the build for a `choose_color` prompt whose first argument is
not one of the declared constants, in the style of #806's and #810's
lints.

**The ENUMERATOR orders by the purpose too (#986).** The table above is
the policy's scoring; it is not the only reader. Until #986 the
enumerator offered every colour prompt's answers in one order — "what
this seat has most of on the battlefield" — whatever the prompt was
for, which meant the `random` tier, a heuristic that scored two colours
the same, and any future "take the first offered answer" all got the
Coldsteel Heart answer for a Wash Out. `legal.OrderColorOptionsLocked`
(`server/internal/legal/color_order.go`) now ranks them by the same
purpose, in battlefield counts only:

| Purpose | Ranked by |
|---|---|
| `mana`, `benefit`, undeclared | permanents the chooser controls of that colour — the pre-#986 rule, unchanged |
| `harm` | permanents the OTHER seats control of that colour, minus the chooser's own |
| `filter` | permanents the other seats control of that colour; the chooser's own board is not a term |
| `protect` | the greatest POWER among creatures other seats control of that colour — one 8/8 outranks four 1/1s |

It is an ORDERING and never a filter: every answer the engine accepts
is still offered, so the policy still sees all five and still re-ranks
them. It is not a second scorer either — it is battlefield counts, not
`Weights`, and it is deliberately the crudest public proxy for each of
the questions `colorChoiceValue` asks properly. What it fixes is the
seats that have no policy: the `random` tier, a tie-broken heuristic,
and the human, whose `color_options` buttons come off the same call so
that the first button and the first enumerated move are always the same
colour.

This is a FUNCTION and not an `Options` hook, which is the difference
from #687's `OrderTargets`. Ranking a board by what a spell is worth
against it is a policy question and `legal` may not import `aiseat`, so
the target ordering is injected by the seat. A colour prompt's order is
a reading of the card's own printed text against public counts, it has
to be identical for a bot and for a human because both read it off the
same prompt, and `legal` is the layer both already go through.
