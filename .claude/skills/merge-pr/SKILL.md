---
name: merge-pr
description: Take a pull request in elaous/opendocs from draft to merged following PLAN.md's rules (draft, fresh review, subscribe, answers, green checks, squash merge). Use for every pull request of a phase.
---

# Draft, review and merge a pull request

1. Branch: develop on the branch the environment names. After a merge, `git fetch origin main && git checkout -B <branch> origin/main`; the remote branch is gone, so `git push -u origin <branch>` again.
2. Run `make vet test` (`make lint` MAY fail locally on the Go version; CI lint is the check). Commit with an imperative subject; push.
3. Open a draft PR with `gh api repos/elaous/opendocs/pulls -F draft=true -F body=@FILE`, filling the headings of `.github/PULL_REQUEST_TEMPLATE.md`.
4. Start a fresh subagent with no authoring context and a short brief naming the PR, the files and what to check. Use `model: sonnet`; use `model: opus` only for security-sensitive changes. It MUST NOT edit files or comment on GitHub.
5. Call `subscribe_pr_activity` and end the turn; do not poll.
6. Fix or answer every finding. Push the fixes and post one comment listing the answers, ending with the Claude Code footer.
7. When CI completes, run `.claude/skills/merge-pr/scripts/check.sh <PR>`. Merge only on `READY` for the current head (an event for an older head does not count).
8. `gh api -X POST repos/elaous/opendocs/pulls/<PR>/ccr/ready_for_review` (the session's proxy endpoint for GraphQL-only operations), then `gh api -X PUT repos/elaous/opendocs/pulls/<PR>/merge -f merge_method=squash`. If either is denied, stop and ask the maintainer.
9. Call `unsubscribe_pr_activity` if the merge did not unsubscribe the session, then update `PLAN.md`'s status in the next PR.
