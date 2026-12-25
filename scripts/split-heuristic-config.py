#!/usr/bin/env python3
"""Move the heuristic's Config fields into one file per theme.

server/internal/aiseat/heuristic/heuristic.go held every switch of the bot in
three parallel lists: the Config struct, DefaultConfig and BaselineConfig.
Each theme now has a config_<theme>.go with its own struct, defaults and
baseline, and Config (config.go) embeds them all.

  scripts/split-heuristic-config.py
      Split the working copy of heuristic.go. This is how the file was first
      split; it does nothing once the lists are gone from it.

  scripts/split-heuristic-config.py --carry
      For a branch that still adds to the three lists. Run this when `git merge
      origin/develop` on the branch, or a `git cherry-pick` or `git rebase` of
      its commits onto develop, stops on heuristic.go. Every field the branch
      added goes in its theme file, after the field of that theme it followed;
      a comment or value the branch changed is updated; the rest of heuristic.go
      is merged as git would. What both sides changed is reported, not written.

  --theme Name=theme
      Put the field Name in that theme instead of the one its name suggests.

  scripts/split-heuristic-config.py --list
      Print each theme and its fields.
"""

import argparse
import os
import re
import subprocess
import sys
import tempfile

DIR = "server/internal/aiseat/heuristic"
PAGE = DIR + "/heuristic.go"

# theme: (Go type, what the file holds)
THEMES = {
    "lands": ("LandConfig", "land drops, fetches and searches, landfall, and what a land is worth"),
    "mana": ("ManaConfig", "rocks, ramp, treasures, taxes and what spare mana is spent on"),
    "plan": ("PlanConfig", "planning a turn's casts, the order of plays, and the lookahead"),
    "timing": ("TimingConfig", "which window a play waits for, and what is held up"),
    "hand": ("HandConfig", "mulligans, discards and which cards are kept"),
    "cards": ("CardFlowConfig", "draws, looks, tutors, impulse exile and the library"),
    "graveyard": ("GraveyardConfig", "reanimation, returns, mills, dredge and fuel"),
    "answers": ("AnswerConfig", "removal, damage, sweeps, edicts, fights, bounce and theft"),
    "stack": ("StackConfig", "counterspells, and reading what is on the stack"),
    "saves": ("SaveConfig", "wards, shields and saves"),
    "attack": ("AttackConfig", "attacks, races and what stays home"),
    "block": ("BlockConfig", "blocks and the attack that comes back"),
    "lethal": ("LethalConfig", "finding a kill and playing up to it"),
    "bodies": ("BodyConfig", "pumps, counters, tokens, copies, equipment and grants"),
    "permanents": ("PermanentConfig", "enter effects, engines, sacrifices, planeswalkers and other permanents"),
    "life": ("LifeConfig", "life as a cost, a payoff and a total"),
    "choices": ("ChoiceConfig", "prompts, modes, votes and picks"),
    "general": ("GeneralConfig", "the evaluation weights, the thresholds and what fits no other theme"),
}

# The first rule that matches a field's name gives its theme.
RULES = [
    ("block", r"^(Block|CrackBack)"),
    ("plan", r"^(Plan|Lookahead)"),
    ("bodies", r"^Clamp|Animate(?!Attacks)|^HasteMove|^LandAuras|UntappedSourceCounters"),
    ("attack", r"^(Race|Attrition)"),
    ("cards", r"^Tutor|^(Impulse|DrawFits)|LookPicks|LookWants"),
    ("graveyard", r"^(Reanimate|Delve)"),
    ("permanents", r"^PriceLanding"),
    ("stack", r"^(CounterGuards(Kill|Life)|KillGuardValue|CounterReanimations|CounterOpposingShields|PriceCounter(Relevance|Threat|Saves)|"
              r"CounterPrices\w+|KeepCounterThreat|PriceUncounterable|CounterBarAtMe|Stack\w+|\w+OnStack|PriceStack\w+|\w*ReadsStack|"
              r"DoomSkipsCounteredSpells|RemovalPastCounter|\w+ThroughStack|CounterReadsYield|AnswerWaitsForOwnCopy|"
              r"SalvageYieldsToOwnAnswer|CounterOffer\w+)$"),
    ("general", r"^(Weights|PassThreshold|InstantThreshold|SpellFloor|Concede\w*|ActivateBase|UnsupportedCasts|"
                r"SpellPerMana|Commander(Bonus|FirstCastBonus|CapYield|AwaitsReturn|PickByRecast)|LeaderBoost|"
                r"SelfTargetPenalty|OwnPermanentTarget|CounterValue|PriceCommandZoneRows|SpecialActionValue|"
                r"Stop\w*Loops|PricePurposes|PriceRiders|\w*IdleRows?|PriceUnusedRows|PriceIdlePumps|PriceUtilityBodies|"
                r"CompanionWaits|RefuseEmpty\w+|PriceCastEngines|RareCastEngines|PriceCastLockout|PricePreconRows|"
                r"ActBeforeLockedTurn|PriceCastTriggerPicks|RowCounterPicksBeneficial|DuplicateLegendCasts)$"),
    ("hand", r"^(Keep(Min|Max|Needs|Cast|Flood|Counts|TwoLands)|Mulligan|MaxMulligans|Opening|LandsWanted|LandFloor)|"
             r"Discard|DrawEngines_|DeadWipeKeep|DistanceDiscount|ShortPays|PriceHandSwaps|CastBeforeLoot|PriceOwnUpkeep|"
             r"ReleaseBeforeCleanup|CleanupKeeps"),
    ("lethal", r"Lethal|Kill(s|Drains)?$|^Kill|InKill|^Pings?Kill|PingsKeep|Finish|PushOverkill|PushLeast|^TrimLethal|PushByKill|"
               r"SweepAfterKill|DrainWins|DrainBefore|^BeforeKill|^SearchLethal|HoldTaxed(Kill|Swing)|AfterKill|KillPiece|"
               r"SwingAtLethal|CommanderClock|TowardKill|NextKillBonus|DuelFaceBurn|CantBlockSpells|DamageAmplifiers|KillLine|"
               r"OpensCommanderTrack|LandBeforeKill"),
    ("block", r"^(Block|CrackBack|RecastChump|Horizon|ReserveCountsBlockers|ShieldsMakeBlockers|ExtraBodiesBlock|"
              r"SplitHalf|Lifelink(Blocks)|MenaceBlocks|TapKeep|PurposedRowsKeepBlocker|HeldFog|CounterDamageDoublers|"
              r"OwnTurnLifeDoublers|TokenLossShare|StationStops|GrantCombatSaves|ReadBlockerBars)|FlashReleaseNeedsABlock"),
    ("attack", r"Attack|^Race|^Attrition|Goad|^Swing|Overflow|Outnumber|Crown|^Reserve|ScaleReserve|LowLifePicks|"
               r"Gang|Swing|^WideKeeps|^WalkerKill|OwedJoins|RunawayLeader|^Release|BestPick|ThroughChip|"
               r"Leader(Runaway|BoostMax|TieRatio)|GradeLeader|^Focus|UntaxedFocus|LeaveForRecursion|MenaceNeedsTwo|"
               r"FreeCommanderNeedsTax|DoomedKeepsNothing|EvasiveAttack|CombatDoomFrees|CommanderSwing|PricePlayerPick_|"
               r"PriceNinjutsu|Ninjas|NinjutsuPassBar|DamageToOpponent|DesperateDamage|BorrowedCreatures"),
    ("lands", r"Land(s|fall|Drop|Text|Entry|Order|Worth|Swaps|Cost|Colors?|Give|Untaps|Subtype|Loot|TwoTurns|Type|Hold)?|^FetchBefore|"
              r"^Search(Next|Fills|Reads|Entry|Colors|Later)|^RampFirst|IdleTapland|ShockPay|LandWorth"),
    ("plan", r"^Plan|^Lookahead|PowerUnlock|FreeBeforeHold|FreeCastFirst|LoyaltyBeforeCast|^Order(Triggers)|"
             r"CreatureBeforeEquip|LookBeforeDraw|FlashBeforeSearch|DrawForLand|RockFundsActivation|RampCreatureWaits|"
             r"OneShotCastYields|FirstMainRows|LifeLossDrawsAfter|DelveIsLeftover|LandBeforeX|DeckingMillBefore"),
    ("saves", r"Shield|Save(s|Others)?|Ward|Phase|^Protection|FogBefore|Uncounterable|^Survive|Prevent"),
    ("answers", r"Removal|Answer|Sweep|Wipe|Edict|Bounce|Steal|Threaten|Destroy|Counter(Threat|Relevance|BarAtMe|spell|Bar|sPrices)|"
                r"KeepCounter|PriceCounterRel|CounterPrices|CounterReanim|CounterOpposing|CounterOffer|CounterReads|"
                r"Indestructible|Fight|Bites|DamageBy|DamageChip|DamageToPlayer|DamageKills|DamageFeeds|^Damage|StackDoom|OnStack|"
                r"StackExile|StackShrink|StackTrigger|GuardsKill|GuardValue|GuardsLife|Shrink|Doom|XDamage|PriceTapPicks|TapStops|Stun|"
                r"PriceMinus|PriceVictim|RedirectChoices|ReflectedDamage|ForeignPermanent|PassingControl|ManaDenial|WastedTargets|"
                r"ByThreat|SpreadTrigger|OwnLossUntapped|OpposingLossUntapped|FullestTargetSets|PriceTargetOutcomes|PriceTargetPurposes|"
                r"NetRemoval|CastMVDamage|BareModes|Overkill|RowsHarm|SalvageDoomed|SalvageYields|LordAnthems|DoomSkips"),
    ("timing", r"^(Hold|WaitFor|WaitPast|Leftover|TapByTiming|ActivationsWait|ActivationWaits|CastWaits|SinkWaits|SinkKeeps|"
               r"OnceOffered|OpensAttack|InstantKeeps|EndStep|Later|LoyaltyInEndStep|ActivationsKeep|FlashHold|CombatGrantWindows)|"
               r"EndStep|ForOwn|OwnStack|HoldOnLasting|BeforeHold|AnyHold"),
    ("graveyard", r"Graveyard|Reanimat|Return|Dredge|Mill|^Fuel|Recur|Recast|Regrowth|Flashback|Binned|Disturb|Delve|SelfExile|"
                  r"CommanderByRecast"),
    ("mana", r"Mana|Rock|Ramp|Treasure|Tax|Tapland|Untap|CashSpare|CrackOneShots|Phyrexian|Energy|^SinkMana|Unpaid|Discount|"
             r"ColorKeep|CostCuts|Reductions|OneShot|Kicked"),
    ("life", r"Life|Lifelink|Drain|Punish|Food|Gains?$|Sylvan|Painless|PriceEachUpkeep|PriceSymmetricDamage"),
    ("cards", r"Draw|Look|Tutor|Scry|Surveil|Impulse|Library|Decking|^Search|LibraryPicks|Learn|Discover|Piles?|KeepOrderedTop|"
              r"OpponentTop|FreeCast|Exile(Puts|KeepsNext|ByBoard)?|Puts|Hideaway|PlayFree|FreeFaceUp|HandlesTop|^Put|LandingAbility|"
              r"FreeChoice|Lends|Cascade|Forced"),
    ("bodies", r"Pump|Counter|Token|Cop(y|ies)|Equip|Attach|Aura|Grant|Haste|Evasion|Clamp|FaceDown|FaceUp|Populate|Proliferate|"
               r"Offspring|Bestow|Awaken|Adapt|Monstrosity|Keyword|Reconfigure|Hosts?|Amass|AnimateN|Animate|TeamBase|Exert|Army|"
               r"FirstStrike|Growth|Menace|Suspect"),
    ("permanents", r"Class|Saga|Enter|Sacrific|Outlet|Walker|Loyalty|Vehicle|Crew|Flicker|Engine|Devotion|Upkeep|Legend|Convert|"
                   r"Payoff|Battle|Yield|Death|Dies|Fodder|Sac|Devour|Legs|Exposed|Station|CostWeight|Ultimates|Dying|DiesCredit"),
    ("choices", r"Pick|Mode|Bullet|Vote|Prompt|Gift|Choice|Clash|Clause|Decline|Beneficial|TapOffers|KeepOne|Type"),
]

# Names whose words point at the wrong theme.
OVERRIDE = {
    "PriceLandAuras": "bodies", "BeneficialLandsSkipCreatures": "choices", "CostSacrificeLandColors": "lands",
    "TaxReadsMainPhase": "mana", "DrawSavesFromLethal": "saves", "ManaDenialByHand": "answers",
    "ReleaseMarkedKills": "answers", "SacrificeExiledAnyway": "permanents", "SacrificeExiledTriggers": "permanents",
    "PriceKickedDamage": "lethal", "PriceKickedEach": "answers", "StealOwnDeclined": "answers",
    "TaxKeepsRemoval": "mana", "SpendDoomedLoyalty": "permanents", "PriceCantBlock": "attack",
    "PriceTemporaryBodies": "bodies", "PriceTemporaryEffects": "bodies", "ManifestKeepsCreature": "bodies",
    "PricePlusMinusX": "answers", "SpellKillFirst": "lethal", "PriceTriggerTargets": "choices",
    "PriceCountedBodies": "bodies", "OwnSeatLast": "choices", "HelpfulCastSparesOpponents": "choices",
    "PriceEntryPowerDamage": "answers", "PriceTapXHits": "lethal", "OrderDamageReplacements": "choices",
    "LowLifePicks": "choices", "PriceTokenPayoffs": "permanents", "PriceXLifeSweeps": "answers",
    "PaymentKeepsTarget": "mana", "PriceExert": "attack", "ExertCostWeight": "attack",
    "PriceLethalTokenEngine": "answers", "PriceLethalDrawPunisher": "answers", "AnswerGraveyardKill": "answers",
}

FIELD = re.compile(r"^\t([A-Z]\w*)\s+(\S+)$")
KEYED = re.compile(r"^\t\t([A-Z]\w*):\s+(.+),$")
ASSIGN = re.compile(r"^\tc\.([A-Z]\w*)((?:\.\w+)*) = (.+)$")


def theme_of(name, forced=None):
    if forced and name in forced:
        return forced[name]
    if name in OVERRIDE:
        return OVERRIDE[name]
    for theme, rule in RULES:
        if re.search(rule, name):
            return theme
    return "general"


def die(msg):
    sys.exit(f"split-heuristic-config: {msg}")


def git(*args):
    return subprocess.run(["git", *args], check=True, capture_output=True, text=True).stdout


def commit(ref):
    run = subprocess.run(["git", "rev-parse", "--verify", "-q", ref], capture_output=True, text=True)
    return run.stdout.strip()


def entries(lines, pattern, where):
    """(name, lines) per matching line, each with the comments above it."""
    out, buf = [], []
    for line in lines:
        buf.append(line)
        m = pattern.match(line)
        if m:
            out.append((m.group(1), buf))
            buf = []
        elif line.strip() and not line.lstrip().startswith("//"):
            die(f"{where}: cannot read {line!r}")
    if any(line.strip() for line in buf):
        die(f"{where}: a comment after the last field: {buf}")
    return out


def cut(lines, first, last):
    """The lines strictly between the line `first` and the next line `last`."""
    if first not in lines:
        return None
    i = lines.index(first)
    j = lines.index(last, i)
    return i, j, lines[i + 1:j]


def doc_start(lines, i):
    while i and lines[i - 1].startswith("//"):
        i -= 1
    return i


class Lists:
    """The three lists of a heuristic.go from before the split.

    fields, defaults and baseline are ordered (name, lines) pairs in the form
    a theme file holds them; rest is the file without the lists.
    """

    def __init__(self, text):
        lines = text.split("\n")
        spec = cut(lines, "type Config struct {", "}")
        self.ok = spec is not None and any(FIELD.match(x) for x in spec[2])
        if not self.ok:
            return
        default = cut(lines, "func DefaultConfig() Config {", "}")
        literal = cut(default[2], "\treturn Config{", "\t}")
        base = cut(lines, "func BaselineConfig() Config {", "}")
        body = base[2]
        if body[0] != "\tc := DefaultConfig()" or body[-1] != "\treturn c" or literal[0] != 0:
            die("DefaultConfig or BaselineConfig is not in the form this script reads")

        def tidy(pairs):
            return [(n, [x for x in ls if x.strip()]) for n, ls in pairs]

        self.fields = tidy(entries(spec[2], FIELD, "Config"))
        self.defaults = []
        for name, ls in tidy(entries(literal[2], KEYED, "DefaultConfig")):
            value = KEYED.match(ls[-1]).group(2)
            self.defaults.append((name, [x[1:] for x in ls[:-1]] + [f"\tc.{name} = {value}"]))
        self.baseline = tidy(entries(body[1:-1], ASSIGN, "BaselineConfig"))
        # The type of a field, one space after its name; gofmt lines up
        # neighbours without a comment, so those get a blank line instead.
        self.fields = [
            (n, (ls[:-1] or [""]) + ["\t{} {}".format(*FIELD.match(ls[-1]).groups())]) for n, ls in self.fields
        ]
        blocks, self.docs = [], {}
        for key, (i, j, _) in (("Config", spec), ("DefaultConfig", default), ("BaselineConfig", base)):
            s = doc_start(lines, i)
            self.docs[key] = lines[s:i]
            blocks.append((s, j + 1))
        keep, at = [], 0
        for s, e in blocks:
            keep += lines[at:s]
            at = e + 1 if e < len(lines) and not lines[e].strip() else e
        self.rest = "\n".join(keep + lines[at:])


class ThemeFile:
    """A config_<theme>.go, kept so that render() gives back what was read."""

    def __init__(self, theme, text):
        self.theme = theme
        typ = THEMES[theme][0]
        fn = typ[0].lower() + typ[1:-len("Config")]
        lines = text.split("\n")
        self.parts, at = [], 0
        for head, pattern in (
            (f"type {typ} struct {{", FIELD),
            (f"func {fn}Defaults(c *{typ}) {{", ASSIGN),
            (f"func {fn}Baseline(c *{typ}) {{", ASSIGN),
        ):
            found = cut(lines, head, "}")
            if found is None:
                die(f"{path_of(theme)} has no line {head!r}")
            i, j, body = found
            self.parts += [lines[at:i + 1], entries(body, pattern, path_of(theme))]
            at = j
        self.parts.append(lines[at:])
        self.fields, self.defaults, self.baseline = self.parts[1], self.parts[3], self.parts[5]

    def render(self):
        out = []
        for i, part in enumerate(self.parts):
            out += part if i % 2 == 0 else [x for _, ls in part for x in ls]
        text = "\n".join(out)
        return re.sub(r"(struct \{\n)\n", r"\1", text)


def path_of(theme):
    return f"{DIR}/config_{theme}.go"


def new_theme_file(theme):
    typ, holds = THEMES[theme]
    fn = typ[0].lower() + typ[1:-len("Config")]
    doc = wrap(f"{typ} holds the switches and numbers for {holds}. Config embeds it.")
    return ThemeFile(theme, "\n".join([
        "package heuristic", "", *doc, f"type {typ} struct {{", "}", "",
        f"// {fn}Defaults sets the shipped values.", f"func {fn}Defaults(c *{typ}) {{", "}", "",
        f"// {fn}Baseline turns off what BaselineConfig leaves out.", f"func {fn}Baseline(c *{typ}) {{", "}", "",
    ]))


def wrap(text, width=70):
    out, line = [], "//"
    for word in text.split():
        if len(line) + 1 + len(word) > width:
            out.append(line)
            line = "//"
        line += " " + word
    return out + [line]


def config_go(docs):
    names = [t[0] for t in THEMES.values()]
    fns = [n[0].lower() + n[1:-len("Config")] for n in names]
    return "\n".join([
        "package heuristic", "",
        *docs["Config"], "//",
        *wrap("The fields live by theme in the config_<theme>.go files. A new switch goes "
              "in the file of its theme, beside the switches it is related to and not at "
              "the end: a line in the struct, one in the defaults and one in the "
              "baseline. Embedding makes each a field of Config, read as cfg.OrderLandDrops."),
        "type Config struct {", *[f"\t{n}" for n in names], "}", "",
        *docs["DefaultConfig"],
        "func DefaultConfig() Config {", "\tvar c Config",
        *[f"\t{f}Defaults(&c.{n})" for f, n in zip(fns, names)], "\treturn c", "}", "",
        *docs["BaselineConfig"],
        "func BaselineConfig() Config {", "\tc := DefaultConfig()",
        *[f"\t{f}Baseline(&c.{n})" for f, n in zip(fns, names)], "\treturn c", "}", "",
    ])


def split(forced):
    with open(PAGE) as f:
        old = Lists(f.read())
    if not old.ok:
        print("heuristic.go has no Config lists left to split")
        return 0
    files = {t: new_theme_file(t) for t in THEMES}
    for kind in ("fields", "defaults", "baseline"):
        for name, lines in getattr(old, kind):
            getattr(files[theme_of(name, forced)], kind).append((name, lines))
    for theme, tf in files.items():
        write(path_of(theme), tf.render())
        print(f"{theme:<11} {len(tf.fields):4d} fields")
    write(f"{DIR}/config.go", config_go(old.docs))
    write(PAGE, old.rest)
    return 0


def write(path, text):
    with open(path, "w") as f:
        f.write(text)


def carry(forced):
    # A merge brings develop in; a cherry-pick or a rebase puts one commit of
    # the branch on top of it.
    if merging := commit("MERGE_HEAD"):
        branch, theirs = "HEAD", merging
        base = git("merge-base", branch, theirs).strip()
    elif picked := commit("CHERRY_PICK_HEAD") or commit("REBASE_HEAD"):
        branch, theirs, base = picked, "HEAD", f"{picked}^"
    else:
        die("run this when git merge, cherry-pick or rebase has stopped on heuristic.go")
    old, ours = Lists(git("show", f"{base}:{PAGE}")), Lists(git("show", f"{branch}:{PAGE}"))
    if not old.ok or not ours.ok:
        die("this branch already has the split; resolve heuristic.go as usual")
    files = {}
    for theme in THEMES:
        files[theme] = ThemeFile(theme, git("show", f"{theirs}:{path_of(theme)}"))
    home = {n: t for t, tf in files.items() for n, _ in tf.fields}
    trouble = []
    for kind in ("fields", "defaults", "baseline"):
        before, after = group(getattr(old, kind)), group(getattr(ours, kind))
        order = [n for n in after]
        for name in before:
            if name not in after:
                trouble.append(f"{name}: the branch removes it from the {kind}")
        for i, name in enumerate(order):
            if name in before and before[name] == after[name]:
                continue
            theme = home.get(name) or theme_of(name, forced)
            home[name] = theme
            there = getattr(files[theme], kind)
            now = group(there).get(name)
            if now == after[name]:
                continue
            if now is None and name not in before:
                at = 0
                for prev in reversed(order[:i]):
                    if home.get(prev) == theme and prev in group(there):
                        at = max(k for k, (n, _) in enumerate(there) if n == prev) + 1
                        break
                there.insert(at, (name, after[name]))
                if kind == "fields":
                    print(f"{name}: added to config_{theme}.go")
            elif now is not None and now == before.get(name):
                at = next(k for k, (n, _) in enumerate(there) if n == name)
                there[:] = [e for e in there if e[0] != name]
                there.insert(at, (name, after[name]))
                print(f"{name}: updated in the {kind} of config_{theme}.go")
            else:
                trouble.append(f"{name}: both sides changed its {kind}; see config_{home[name]}.go")
    for theme, tf in files.items():
        write(path_of(theme), tf.render())
    with tempfile.TemporaryDirectory() as tmp:
        names = []
        for label, text in (("branch", ours.rest), ("base", old.rest), ("develop", git("show", f"{theirs}:{PAGE}"))):
            names.append(os.path.join(tmp, label))
            write(names[-1], text)
        merged = subprocess.run(["git", "merge-file", "-p", "-L", "branch", "-L", "base", "-L", "develop", *names],
                                capture_output=True, text=True)
    write(PAGE, merged.stdout)
    if merged.returncode:
        trouble.append("heuristic.go: conflicts outside the lists, marked in the file")
    for line in trouble:
        print("BY HAND  " + line)
    if not trouble:
        print("done: git add " + DIR + ", run the tests, then commit or --continue")
    return 1 if trouble else 0


def group(pairs):
    out = {}
    for name, lines in pairs:
        out.setdefault(name, []).extend(lines)
    return out


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--carry", action="store_true")
    ap.add_argument("--list", action="store_true")
    ap.add_argument("--theme", action="append", default=[], metavar="Name=theme")
    args = ap.parse_args()
    os.chdir(git("rev-parse", "--show-toplevel").strip())
    forced = dict(x.split("=", 1) for x in args.theme)
    for theme in forced.values():
        if theme not in THEMES:
            die(f"no theme {theme}; there are {', '.join(THEMES)}")
    if args.list:
        with open(PAGE) as f:
            old = Lists(f.read())
        for theme in THEMES:
            if old.ok:
                names = [n for n, _ in old.fields if theme_of(n, forced) == theme]
            else:
                with open(path_of(theme)) as f:
                    names = [n for n, _ in ThemeFile(theme, f.read()).fields]
            print(f"{theme} ({len(names)}): {' '.join(names)}")
        return 0
    return carry(forced) if args.carry else split(forced)


if __name__ == "__main__":
    sys.exit(main())
