# Working in parallel: claims and roll-ups

Several agents and people work the issue list at once. These rules stop two of
them building the same fix, and stop taken branches piling up (#7510).

## Claim an issue before you write code

1. Look first. Stop if the issue has the `in-progress` label, or if a remote
   branch already carries a fix:

   ```bash
   git fetch origin && git log --remotes=origin --not origin/develop --since=7.days --grep="#<n>\b" -E --format='%h %an %cr %s'
   ```

2. Add the `in-progress` label and comment the branch you will work on, before
   the first line of code. If two claims cross, the earlier comment wins.
3. Look again just before you commit.
4. Drop the claim (remove the label and say so) if you stop without a fix. The
   label comes off by itself when the issue closes
   (`.github/workflows/issue-claim-release.yml`, or the script that closed it).
   A reopened issue is unclaimed: claim it again before you work on it.

A claim is **stale** when 24 hours have passed with no comment from the claimant
and no new commit on the branch they named. Comment that you are taking it over,
then claim it as above. A label with no branch comment counts from when the label
was added. A branch announced `READY` on the
[roll-up queue](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6980) is never
stale: it is waiting to be merged, not to be built.

## Delete the branches a roll-up took

A roll-up cherry-picks its branches, so GitHub's "Automatically delete head
branches" removes only the roll-up's own. The rest go like this:

1. When the roll-up lane takes a branch, it writes the commit it took on the
   queue issue, in a comment that starts with `TAKEN into #<pr>` and names each
   branch as `` `<branch>` at <full sha> ``.
2. Once that PR has **merged** into `develop`,
   `.github/workflows/rollup-branch-cleanup.yml` deletes each branch it names,
   only if the branch still points at that commit. A branch that has moved
   holds work the roll-up did not take, so it stays.

The job reads records only from the owner, members and collaborators, because
anyone can comment on the queue. It never deletes a branch that a later
`RETURNED` comment names, one with an open pull request, or `develop`, `main`
or a `promote/` branch.

If a roll-up is folded into another PR, write a new `TAKEN into #<that pr>`
record: the job reads the record of the PR that merged. To rerun it for one
roll-up, dispatch the workflow with its number (a dry run by default). To
delete one branch by hand, use the same guard, which Git refuses with
`stale info` when the branch has moved:

```bash
git push --force-with-lease=refs/heads/<branch>:<full sha> origin :refs/heads/<branch>
```
