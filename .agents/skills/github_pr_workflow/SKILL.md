---
name: github_pr_workflow
description: Standard workflow guidelines for creating Pull Requests, including branch creation, TDD implementation, commit cleanup, user permission requests before pushing, and monitoring CI status via gh pr checks --watch.
---

# GitHub PR Workflow Guidelines

When developing features or fixing issues that involve creating a Pull Request (PR), follow this mandatory workflow:

## 1. Branch Creation First

Before making any file modifications or running feature implementation commands, always create and switch to a dedicated topic branch:

```bash
git switch -c feature/<feature-name> # or fix/<issue-name>
```

Never perform work directly on the `main` branch.

## 2. Implement with TDD

When adding, modifying, or refactoring Go code or tests:

- Always read and follow the [tdd](../tdd/SKILL.md) skill before making code changes (Red → Green → Refactor cycle; see `AGENTS.md` for Go testing conventions).
- Skip this step only for non-code changes (e.g., documentation or workflow-only edits).

## 3. Commit Cleanup

When creating commits or before opening a Pull Request:

- Ensure all relevant code verification steps pass (see `code_verification` skill).
- Always read and strictly follow the [git_commit](../git_commit/SKILL.md) skill guidelines when creating git commits (individual staging, Conventional Commits format, and why-focused messages).
- Clean up and organize commits so they are logical, atomic, and follow Conventional Commits.
- **Do NOT amend or rewrite commits once pushed to remote**, unless explicitly instructed by the user.

## 4. Obtain User Approval Before Pushing / PR Creation

Before running `git push` or `gh pr create`:

- Explicitly ask the user for permission to push the branch and open the Pull Request.
- Wait for explicit user confirmation before executing `git push` or `gh pr create`.

## 5. Monitor CI Status Post-PR Creation

After creating the PR with `gh pr create`:

1. Wait a few seconds for GitHub Actions workflows to be triggered by the PR event.
2. Confirm that the CI run has started (e.g. status is `queued` or `in_progress`) using `gh run list --branch <branch>` or `gh pr checks`.
3. Run `gh pr checks <pr> --watch > /dev/null 2>&1; gh pr checks <pr>` to monitor and wait for CI completion without polluting the context with periodic polling updates, ensuring only the final status table is captured.
4. If any check fails, fetch and inspect the failed logs using `gh run view <run-id> --log-failed` (or `gh run view <run-id> --job <job-id>`) to diagnose and resolve the issue.
