# Issue tracker: GitHub

Issues and specs live in GitHub Issues for `has-bii/row-ferry`. Use `gh` and target `--repo has-bii/row-ferry` for issue operations.

- Publish a spec or ticket with `gh issue create`. Use a heredoc for multi-line bodies.
- Fetch a ticket with `gh issue view <number> --json number,title,body,labels,comments`.
- List tickets with `gh issue list`; filter by state and label as needed.
- Link child tickets with native GitHub sub-issues and blockers with native GitHub issue dependencies. If unavailable, use `Part of #<parent>` or `Blocked by: #<number>` in the ticket body. A ticket is unblocked when all of its blockers are closed.
- Use `gh issue edit` to apply or remove labels. Post the resolution with `gh issue comment` before closing with `gh issue close`.

**PRs as a request surface: no.**
