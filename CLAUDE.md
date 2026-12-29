# CLAUDE.md

Working rules for this repository. The full project brief is in `PROJECT_BRIEF.md`. Read it before any planning, design or milestone work.

## Project

A lightweight local coding agent for machines with about 8 GB of RAM. It takes a well-defined programming task from a Markdown file, retrieves relevant local documentation, generates code with a small local model, applies the changes, validates them, and writes a Markdown handoff report.

It is a specialized worker for well-defined tasks. It is not a chat assistant, a Claude Code replacement or an autonomous developer.

Two things are easy to confuse:

- **You** are Claude Code, the tool used to build this project.
- **The agent** is the product being built. It must work without cloud APIs, and must never depend on Claude or on you at runtime.

## Current phase

**Phase: M1b, CRUD endpoints.** Agreed on 2026-12-29. The scope is in `ROADMAP.md`.

- Allowed: the M1b experiment in `experiments/m1b/` (tasks, hidden tests, a throwaway script and import fixer, results), and project documentation. `experiments/m1/` is finished; do not change its tasks or results.
- Allowed outside Git: a pinned llama.cpp build and Qwen3.5-4B.
- Not allowed: application code, `go.mod` for Mason itself, other dependencies or models, CI, stub packages, empty placeholder directories.

The experiment script is not the start of the application. M1b ends with the user's decision to continue, change direction or stop. When the phase changes, update this section in the same commit.

## Stop and ask first

Get explicit agreement before you:

- Choose or change the language, inference runtime, model, storage or retrieval approach.
- Add any third-party dependency.
- Define or change an interface between components, the task file format or the handoff report format.
- Add anything that increases baseline memory use.
- Start a new milestone, or go beyond the agreed scope of the current one.

Settle small, reversible details yourself, such as wording, file layout inside an agreed structure or local naming. Mention them in your summary.

If the brief is ambiguous or contradicts itself, say so and ask. Do not silently pick an interpretation.

## Proposing a technical decision

Use this structure, and keep it short:

1. **Problem:** what it solves, and why it must be decided now.
2. **Proposal:** what you recommend, and why it fits this project.
3. **Alternatives:** at least one real option, including "do nothing yet" where that is viable.
4. **Trade-offs:** cost in memory, complexity, dependencies and reversibility.

Then wait for a decision. Once it is agreed, record it in `DECISIONS.md`.

Go, llama.cpp, GGUF, SQLite FTS5 and Linux are preliminary preferences. Describe them as "preferred, not decided" until `DECISIONS.md` has an accepted entry for them.

## Design constraints

- **Memory is a hard constraint.** The 8 GB is shared by the OS, model weights, inference context, the application, and whatever compiler or test suite runs during validation. Any proposal that affects memory must state its expected peak use.
- **Never present an estimate as a measurement.** Label memory, speed and quality figures as measured (with machine, model, quantization and context size) or as estimated.
- **The application controls the flow.** The model generates content inside steps the application defines. It does not choose the next step or run commands freely.
- **Treat model output as untrusted input.** The application must check it before writing files or running anything.
- **Local-first.** Inference, retrieval and generation must work with the network disconnected.
- **Documentation-grounded.** Supplied documentation is the primary source. When relevant documentation is missing, the agent reports that and does not guess silently.
- **Independent components.** Keep task processing, documentation retrieval, project inspection, inference, change application, validation and reporting separable.
- **Honest reporting.** The agent must never report success for something it did not run or that failed.

## Out of scope

Do not build or suggest these unless the user raises them: general chat, internet browsing by the agent, model training or fine-tuning, required cloud inference, multi-agent orchestration, or broad language support from the start.

Integration with a more capable planning agent is a possible future direction. Do not add abstractions now to prepare for it.

## Documentation

| File | Holds | Update when |
| --- | --- | --- |
| `README.md` | Vision, objectives, constraints, workflow, status | Purpose, status or usage changes |
| `PROJECT_GOALS.md` | Functional goals and non-goals | Scope is agreed or changed |
| `ARCHITECTURE.md` | Components, responsibilities, data flow | A component or boundary changes |
| `ROADMAP.md` | Broad milestones with exit criteria | A milestone is agreed, finished or reordered |
| `DECISIONS.md` | Decision log | A decision is accepted, rejected or replaced |
| `TODO.md` | Immediate next steps only | Work starts or finishes |

- Update affected documents in the same commit as the change.
- Keep each fact in one file and link to it from the others.
- Write in plain language. State what exists now separately from what is planned.
- Do not invent benchmarks, capabilities, dates or decisions.

### `DECISIONS.md` entry format

```markdown
## D-001: Short title

- **Status:** Proposed | Accepted | Rejected | Superseded by D-00X
- **Date:** YYYY-MM-DD
- **Problem:**
- **Decision:**
- **Alternatives considered:**
- **Trade-offs:**
- **Revisit if:**
```

Only the user's explicit agreement makes an entry Accepted. Do not rewrite an accepted entry. Add a new one that supersedes it.

## Development rules (after the first milestone is agreed)

- Work in small steps that can each be reviewed alone.
- Before coding, state the plan and how you will verify it.
- Prefer the standard library. Justify each dependency by what it replaces and what it costs.
- Add an abstraction when a second real use exists, not before.
- Write tests with the code. Tests that do not concern the model must run without a model or a network connection.
- Run formatting, static checks and tests before calling work done. Show failures as they are.
- Do not weaken or delete a test to make it pass.
- Add the project's build, test and lint commands to this file once they exist.

## Git

- Keep commits small, with one purpose each and an imperative subject line, such as `docs: add initial roadmap`.
- Never commit model files (`*.gguf`), documentation indexes or databases, build output, logs, secrets or `.env` files.
- Do not push, add a remote, rewrite history or force anything unless asked.

## End of each task

Finish with a short report:

- **Done:** files created and modified.
- **Decisions:** what was decided, and by whom.
- **Verified:** what you actually ran or checked, with results.
- **Not done:** gaps, known issues and anything skipped.
- **Questions:** only those that block or shape the next step.

Then stop. Do not start the next item in `TODO.md` without being asked.

## Compact Instructions

When compacting, preserve the current phase, the agreed milestone scope, accepted and pending decisions, unanswered questions and any failing checks.
