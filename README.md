# ergo

**A shared backlog for you and your coding agents.**

[![License](https://img.shields.io/github/license/sandover/ergo)](LICENSE)
[![CI](https://github.com/sandover/ergo/actions/workflows/ci.yml/badge.svg)](https://github.com/sandover/ergo/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/sandover/ergo/v6)](https://goreportcard.com/report/github.com/sandover/ergo/v6)
[![Go Reference](https://pkg.go.dev/badge/github.com/sandover/ergo/v6.svg)](https://pkg.go.dev/github.com/sandover/ergo/v6)

The `ergo` CLI is a way for coding agents to keep implementation plans, progress, and results inside your project -- outside the agent harness. This way, your backlog is independent of any one agent, model, session, or machine. Open a fresh chat halfway through a feature, tell the agent to continue, and it can see what's done, what the last agent found, and what's ready next.

Have your agent write out its plans using `ergo` instead of Markdown files or an internal plan tool. Agents are poor judges of their own progress on long plans: they skip steps, redo finished work, and declare victory with half the job left. In `ergo`, a task is ready only when the tasks it depends on are finished, so the next agent looks up what to do instead of guessing.

- Tasks have a state, such as draft, todo, doing, or done.
- Tasks can depend on one another, so the “Build the signup endpoint” task can wait for the “Create the database tables” task.
- Tasks can be grouped into epics.

Your agent writes the backlog, but it's easy for you to read and review it. Run `ergo list`:

![An Ergo backlog in the terminal](docs/img/ergo-list-screenshot.png)

## What a handoff looks like

Say your agent planned a password-reset feature and you've approved the plan. "Send password reset email" depends on "Store reset tokens", so only one task is ready:

```console
$ ergo list --ready
EGWRTE  ○ Store reset tokens

1 ready
```

The agent claims the task, writes the code, and notes what it checked when it finishes. `ergo` replies with the task that just became ready:

```console
$ ergo done EGWRTE -m "Tokens hashed, expire after 30 minutes, expiry tested"
EGWRTE - Store reset tokens
State: done
Claim: cleared
Message: appended
Ready: LYS6ZR - Send password reset email
```

Now close the chat. Tomorrow, open a new one -- with the same agent or a different one -- and say "continue the work in the Ergo backlog." The new agent runs `ergo list --ready`, finds the email task, and reads the earlier note:

```console
$ ergo show EGWRTE
...
## Journal

- **created** — 2026-12-03T21:05:56.7988Z
- **claim** — 2026-12-03T21:05:56.831941Z — `claude@laptop`
- **done** — 2026-12-03T21:05:56.841626Z — `claude@laptop`: Tokens hashed, expire after 30 minutes, expiry tested
```

## Install

```sh
brew install sandover/tap/ergo                            # macOS
winget install --id Sandover.Ergo --exact                 # Windows
go install github.com/sandover/ergo/v6/cmd/ergo@latest    # anywhere with Go 1.27+
```

The [latest release](https://github.com/sandover/ergo/releases/latest) also has
prebuilt archives for macOS, Linux, and Windows. The macOS binary requires macOS
13 Ventura or later. On Windows, extract `ergo.exe`, add its directory to your
user `PATH`, and open a new terminal.

## Try it

In your project's directory, run:

```sh
ergo init
```

Add this to your `AGENTS.md`:

> Use Ergo to manage the implementation backlog. Run `ergo --help` and
> `ergo quickstart` to learn it.

Then ask your agent:

> Plan the password-reset feature in Ergo.

Review the plan with `ergo list` and use `ergo show <id>` to read a task's
details. When you're ready, tell the agent:

> Implement the plan

In any new session, just tell your agent to read the Ergo backlog and continue the work.

## View in VS Code

Install the [Ergo Backlog](https://marketplace.visualstudio.com/items?itemName=sandover.ergo-backlog)
extension alongside the Ergo CLI, then open `.ergo/backlog.jsonl` to browse
tasks and their details. Search by title or ID, filter for ready work, and
click a task ID to read its details. The extension is read-only; agents change
the backlog through the CLI.

You can also run **Ergo: Backlog** from the Command Palette to find a task.

For remote, WSL, SSH, or development-container windows, install Ergo in that
environment. See the [extension guide](editors/vscode/README.md) for setup.

![An Ergo backlog in VS Code](docs/img/ergo-vscode-backlog.png)

## Your backlog stays with your code

Ergo is a small command-line tool with no database or background service to
manage. Everyday commands take 10–20 ms, even for large backlogs. It stores the backlog in `.ergo/backlog.jsonl` and work history,
including notes and results, in `.ergo/journal.jsonl`. Track these plain-text
files in Git, or add them to `.gitignore` for local use.

Ergo holds one project's implementation plan. It has no due dates, priorities,
labels, or comment threads, so keep your issue tracker for that kind of work.
There's no server, either; to share a backlog, share it through Git. If you run
agents in separate Git worktrees, each worktree gets its own copy of the
backlog, so let one supervisor agent in the main checkout claim and close
tasks.

## Learn more

The manual lives in the CLI: `ergo --help` gives the overview, `ergo quickstart`
gives the complete guide, and `ergo <command> --help` explains each command.
You can also read the [overview](internal/ergo/help.txt) and
[guide](internal/ergo/quickstart.txt) here before installing.

The optional [backlog-planning skill](skills/ergo-backlog-planning/SKILL.md)
helps agents write well-structured tasks.

Ergo draws inspiration from [Beads](https://github.com/gastownhall/beads).
