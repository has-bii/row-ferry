---
name: no-comments
description: Review a diff for comments that break the comment rules, fix the accepted findings, and encode constraints.
disable-model-invocation: true
---

# No comments

The rulebook is `docs/agents/comments.md`. Comment Sicko reviews; you judge its report and do the fixes.

## Scope

Use the files or diff the user names. Otherwise use the diff against `main`, including the working tree.

## Steps

1. Spawn the `comment-sicko` agent with the scope and base branch. Done when its report covers every comment in scope.
2. Audit the report and its diff. Reject any edit to application code, any change outside scope, and any verdict whose reason misstates the rule. Trace every `KEEP`; one without proof it is about something we cannot change becomes a `MUST KILL`. Check for suppressions it missed. If a report fails the audit, revert its edits and rerun it once with the failure named; a second failure ends the run with the failure reported. Done when every verdict is accepted or overturned.
3. Fix each accepted `MUST KILL` at its root, in scope: delete the dead path, use the real API, rename until the code reads clearly, fix the code a suppression hid, open a GitHub issue for each TODO. When the root cause sits outside scope, land the smallest in-scope fix and report the rest open. Done when every accepted kill is deleted and its cause fixed or reported.
4. For each `CONSTRAINT`, offer the user the cheapest encoding and wait for approval. Approved: encode it, verify it fails without the guarded behaviour, then delete the comment. Declined: delete the comment and report the constraint as unenforced.
5. Run the checks for touched code: `make` targets in `backend/` for Go, `bun run` scripts in `frontend/` for TS. Done when they pass.
6. Report: comments deleted, kept (with reason), overturned verdicts, reruns, fixes, encodings, unenforced constraints, issues opened, open work.
