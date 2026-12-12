# Repository rules

## Complete bugs and features through a merge request

- For every new bug fix or feature, create a new source branch and pull request (merge request), run the relevant checks, resolve any conflicts with the target branch, and merge it when checks and required reviews pass.
- Carry this workflow through to merge without requiring the user to repeat the instruction. If an external blocker prevents completion, report it and continue monitoring when supported.
- Follow the branch cleanup rules below after merging.

## Review each pull request before merging

1. Start each review round with a fresh subagent without inherited conversation history. Send exactly `$mreview XXX`, replacing `XXX` with the PR number. Include no other text or context.
2. If `$mreview` is unavailable on this machine, the main agent performs a standard code review and runs the relevant tests instead. Verify the expected behavior for features. For bug fixes, confirm the original issue is resolved and check for regressions.
3. The main agent independently evaluates each finding against the requirements, intended behavior, and evidence. Weigh the impact against the cost and risk of a fix. Briefly explain any dismissed findings, including cases of intentional behavior.
4. Fix confirmed issues that warrant changes, run the relevant tests, and push the fixes to the PR. Repeat the review on the updated PR until the main agent determines that no remaining findings warrant a fix.

## Delete branches after merge

- After a pull request (merge request) is confirmed merged, delete its source branch from the remote repository.
- Keep GitHub's automatic deletion of head branches enabled for this repository.
- Fetch and prune remote references, then delete the corresponding local branch once its tip is confirmed to be included in the target branch. Switch away from it first; preserve worktree files and uncommitted work.
- For bulk cleanup, delete only branches whose tips are confirmed merged into the current default branch. Preserve the default branch, protected branches, branches used by open pull requests, and branches with unmerged commits.
- If deletion is blocked, report the remaining branch and the reason rather than forcing deletion or discarding work.
