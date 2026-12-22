---
name: funneler
description: Use the Funneler CLI for funnel, page, course, user, scheduling, and email work, with tenant-aware safety checks.
triggers:
  - funneler
  - funnel CLI
  - Funnel CLI
  - ファネル
  - ファネルページ
  - ニュースレター
  - ステップメール
  - コース管理
  - 予約管理
  - 配信メール
invocable: true
argument-hint: "[command] [args...]"
---

# Funneler CLI

Use this skill when the task requires the `funnel` command-line client. The binary is
named `funnel`, even though this skill is named `funneler`.

## Discovery-first workflow

1. Infer the deepest applicable command from the user's request.
2. Before executing it, inspect the leaf command:

   ```bash
   funnel <group> <subcommand> --agent --help
   ```

   If the leaf is unclear, inspect its parent, then use `funnel --agent --help` as
   the last resort.
3. Treat `path`, `usage`, `flags`, and `subcommands` from structured help as the
   source of truth. Do not guess flags, IDs, payload shapes, aliases, or whether a
   group can run without a subcommand.
4. Use `--json` for the actual operation. Structured help is local and non-mutating;
   all other commands may contact the configured Funneler instance.

The CLI's `--agent --help` output is JSON and is intended for agent discovery. Do not
load root help merely to confirm global flags already documented here.

## Scope

The CLI can read and change the authenticated tenant's funnels, workflow pages,
triggers, actions, campaigns, products, courses, users, enrollments, site settings,
schedules, events, bookings, tags, webhooks, and email resources. It can also log in,
show authentication status, and upgrade itself.

Do not use this skill to invent API endpoints or to perform operations that are not
available in `funnel --help`. When the CLI and the requested operation disagree, report
the limitation instead of falling back to an unreviewed HTTP request.

## Preconditions

1. Check that the binary is installed: `funnel version`.
2. For local development, use `go run ./cmd/funnel ...` from `cli/` or install with
   `go install ./cmd/funnel`.
3. Check authentication before an API operation:

   ```bash
   funnel auth status
   ```

4. Use `--profile` (or `FUNNEL_PROFILE`) when more than one tenant or environment is
   configured. Use `--base-url` (or `FUNNEL_BASE_URL`) for a non-production instance.
   Never assume that the default profile or base URL is the intended target.
5. For scripts and agent inspection, add `--json`. Treat the response as data and
   preserve IDs from the response; do not parse the human-readable summary.

In CI, `FUNNEL_ACCESS_TOKEN` may be used instead of browser login. Never print it,
inspect its value, or ask a user to paste it into chat. Profile and base URL selection
still apply.

`funnel auth login` opens the OAuth login flow. `funnel auth logout` removes the
selected profile's credentials. Never ask the user to paste an access token, refresh
token, or API key into chat or a command line.

## Safety invariants

- Identify the profile, base URL, tenant, and target resource before every write.
- Resolve names with a list or show command and use the returned numeric ID or UUID.
  Never guess an ID or reuse an ID from another tenant.
- Before a write, display the exact command, target ID, relevant payload or content
  summary, and expected effect to the user. Ask for explicit confirmation immediately
  before running it when the request did not already clearly authorize that exact
  change.
- Treat create and update as writes even when they produce drafts. Re-read the result
  with `--json` and report its ID and status after a successful write.
- Always ask for confirmation immediately before `publish`, `send`, `delete`, course
  or lesson publication, booking cancellation, subscription cancellation, or any
  operation that changes a public page or contacts recipients. Include the recipient
  scope for email operations and the irreversible or recoverable nature of the action.
- A page update replaces the complete draft component array. Preserve existing
  component IDs when they should remain, and inspect the current page before writing.
- A failed write is an unknown outcome. Inspect the target and related list before
  retrying; never automatically repeat a failed create, update, send, publish, or
  delete.
- Do not put secrets, credentials, or full sensitive user data in logs, prompts, or
  generated files.

## Read-first workflows

### Inspect a tenant and find a target

```bash
funnel auth status
funnel tenant get --json
funnel funnels list --json
funnel funnels show --id <funnel-id> --json
funnel pages list --json
funnel pages show --id <page-id> --json
```

For nested resources, resolve each parent first: funnel → page → trigger → action,
course → section → lesson → content, and sequence → sequence mail. Use the returned
ID at the next step. For prices, use the returned `uuid`, not a numeric price ID.
If a list contains multiple matching names, stop and ask the user to choose an ID;
never update all matches implicitly.

### Prepare and publish a page

1. Read the page with `funnel pages show --id <page-id> --json`.
2. Prepare a complete component array and summarize the content change.
3. After confirmation, run `funnel pages update --page-id <page-id> --components <file> --json`.
4. Re-read the page and verify the draft.
5. Only after a separate confirmation, run `funnel pages publish --id <page-id> --json`.
6. Re-read the page and report the published state. Use `unpublish` only after
   confirming its effect on the live page.

For large or shell-sensitive component JSON, use `--components -` and pipe the file
through stdin. Do not put secrets or unreviewed shell substitutions into the JSON.

### Prepare and send email

Use `broadcast-mails` for a newsletter and `sequence-mails` for a sequence email.
First inspect sender addresses, the draft, tags, sequence, and recipient scope:

```bash
funnel emails list --json
funnel tags list --json
funnel broadcast-mails list --json
funnel broadcast-mails get --id <broadcast-id> --json
funnel sequence-mails list --sequence-id <sequence-id> --json
```

Create or update a draft, show a concise subject/body preview, and verify the saved
draft. A scheduled time is still an external side effect. Before `broadcast-mails send`,
confirm the exact broadcast ID, sender, recipient tags or audience, subject, and send
timing. Do not infer that `status=ready` means it is safe to send.

Use `--content-file` for multiline mail content. Inspect the sender with
`emails list` and the audience with the broadcast details before creating or sending.

### Manage automation

```bash
funnel triggers list --page-id <page-id> --json
funnel actions list --trigger-id <trigger-id> --json
```

Before changing an automation, explain its trigger, action type, resource ID, and
whether it can send mail, add/remove a tag, register a product/course, start a
campaign, or call a webhook. Confirm before create, update, or delete.

## Command guide

Use the exact command names below; run the command's `--help` for flags that are not
shown here.

| Area | Read | Write / consequential operations |
| --- | --- | --- |
| Auth | `auth status` | `auth login`, `auth logout` |
| Funnels | `funnels list`, `show` | `create`, `update`, `delete` |
| Pages | `pages list`, `show` | `create`, `update`, `publish`, `unpublish`, `delete` |
| Automation | `triggers list`, `actions list` | `triggers/actions create`, `update`, `delete` |
| Email | `emails list`, `broadcast-mails list/get`, `sequence-mails list` | create/update/delete/send, domain `verify`, email `reconfirm` |
| Courses | `courses`, `sections`, `lessons`, and `contents` list/show | create/update/delete/sort/publish/unpublish |
| Commerce | `products`, `prices`, `campaigns` list/show | create/update/delete |
| People | `users list/show`, `enrollments list` | user import/create/update/delete, enrollment create/delete |
| Scheduling | `schedules`, `events`, `bookings` list/get | create/update/delete, booking cancel |
| Billing | `orders list/show`, `subscriptions list/show` | `subscriptions cancel` |
| Settings | site/legal pages, tags, webhooks, tenant, pricing pages | update/create/delete |

Global options apply to all commands:

```bash
funnel --profile <profile> --base-url <url> --json <command>
```

Put global options before the command when in doubt. `--json` is the stable format for
agent workflows; `--no-update-check` avoids update-check network traffic in automation.

## Troubleshooting

- `credentials not found` or expired login: run `funnel auth status`, then ask the
  user to complete `funnel auth login` for the selected profile.
- Wrong tenant or environment: stop, print the selected profile/base URL, and resolve
  the target again. Do not retry against another tenant silently.
- `401`/`403`: report that authentication or authorization failed. Do not request or
  expose a token and do not retry a write automatically.
- `404`: verify the parent and child IDs in the selected tenant; an ID from another
  profile is a common cause.
- `422` or validation error: show the field-level error, correct only the requested
  input, and re-confirm the changed write.
- Network or 5xx error during a write: inspect current state before any retry because
  the server may have accepted the request.
- JSON parsing failure: preserve raw output for local diagnosis, re-run with the same
  read command only, and check `funnel <command> --help`. Never convert an ambiguous
  response into a success claim.

The CLI currently reports API failures as human-readable errors such as
`<operation>: <error>` or `<operation>: HTTP <status>`, rather than a stable error
envelope. Treat the message as diagnostic text, not as a success response. If a future
CLI version adds a structured `code` or `retryable` field, follow that field before
retrying.

## Completion checklist

Before reporting completion, verify:

- the selected profile and base URL;
- the returned target ID(s) and parent relationships;
- the final state with a read command;
- for email, publication, cancellation, or deletion, the exact scope and outcome;
- any operation that was not executed because confirmation or authentication was
  missing.
