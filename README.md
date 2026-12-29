# Mason

> **Work in progress.** Mason is at the research stage. This repository holds documents and two small experiments, not a working tool.

Mason is a planned local coding agent for machines with about 8 GB of RAM. It will take a well-defined programming task from a Markdown file, carry it out with a small local language model and local documentation, and write a report of what it did.

## Status

**M1, model feasibility, has been run and did not meet its success measure.** It was a short experiment to find out whether a small local model can do useful Go tasks within the memory limit. Both models fit in memory, but each passed only 1 of 6 tasks with documentation. See the [results](experiments/m1/results/README.md). A second experiment, [M1b](ROADMAP.md#m1b-crud-endpoints), tested the intended use more directly: turning detailed plain-English instructions into web endpoints. It passed 2 of 6 tasks, also below its success measure, although each failed answer had only one mistake that the tests detected. See the [results](experiments/m1b/results/README.md). The project is paused while the [findings](PROGRESS.md) are studied. Mason itself does not exist yet, so there is nothing to install or use.

Everything below describes what is intended, not what exists.

## Vision

Capable coding agents usually depend on costly cloud models. Mason explores whether a small local model can do useful development work when it has:

- curated programming documentation to work from
- a narrow, well-defined task
- an application that controls every step

Mason is a specialized coding worker, not a general assistant. Doing well-defined tasks reliably matters more than autonomy or range.

## Objectives

- Run on a consumer machine with about 8 GB of RAM.
- Keep inference, retrieval and generation working without a network connection.
- Base generated code on supplied documentation, not only on what the model remembers.
- Follow a predictable flow controlled by the application.
- Report plainly what was implemented, what was tested and what is incomplete.

The full scope is in [PROJECT_GOALS.md](PROJECT_GOALS.md).

## Constraints

- **Memory:** the 8 GB is the machine's total. The operating system, the model, the application, and any compiler or test suite must share it.
- **Processor:** a consumer-grade CPU must be enough. GPU acceleration is optional.
- **Operating system:** Linux is the initial development environment. It is preferred, not decided, as the platform.
- **Cloud:** no cloud API is required at any point.

## Intended workflow

1. A developer provides a Markdown file with implementation instructions.
2. Mason parses the task and identifies the relevant technologies.
3. Mason retrieves relevant documentation from its local repository.
4. Mason inspects the target project's structure and conventions.
5. The local model generates the implementation.
6. The application checks the changes and applies them to the project.
7. The application runs validation and tests.
8. Mason writes a Markdown handoff report.

The first tasks will target Go projects. [ARCHITECTURE.md](ARCHITECTURE.md) describes the components behind these steps.

## What Mason is not

Mason is not a chat assistant, a replacement for tools such as Claude Code, or an autonomous developer. See the [non-goals](PROJECT_GOALS.md#non-goals).

## Technology

Go, llama.cpp, GGUF and SQLite FTS5 are preferred, not decided. [DECISIONS.md](DECISIONS.md) records the status of each choice and the alternatives.

## Documents

| File | Contents |
| --- | --- |
| [PROJECT_GOALS.md](PROJECT_GOALS.md) | Goals, non-goals and what is still undefined |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Conceptual components, data flow and open design questions |
| [ROADMAP.md](ROADMAP.md) | Preliminary milestones |
| [PROGRESS.md](PROGRESS.md) | Findings so far, open questions and what to pursue next |
| [DECISIONS.md](DECISIONS.md) | Decision log |
| [TODO.md](TODO.md) | Immediate next steps |
| [PROJECT_BRIEF.md](PROJECT_BRIEF.md) | The original project brief |
| [CLAUDE.md](CLAUDE.md) | Working rules for Claude Code, the tool used to build Mason |

Mason itself will not depend on Claude or any other cloud service.

## License

Mason is available under the [MIT License](LICENSE).
