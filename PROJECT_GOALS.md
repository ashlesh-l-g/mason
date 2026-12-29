# Project goals

This file defines Mason's scope. All goals are planned; none is implemented yet.

## Purpose

Find out whether a small local model, supported by curated documentation and a controlled execution flow, can do useful programming work on a machine with about 8 GB of RAM. If it can, build a dependable worker around it.

## Functional goals

**Task input**

- Accept a programming task as a Markdown file.
- Extract its requirements and constraints, and identify the technologies involved.

**Documentation**

- Store documentation locally for languages, frameworks, libraries and conventions.
- Retrieve the relevant parts and give them to the model as context.
- Report when relevant documentation is missing.

**Project inspection**

- Read the target project's structure, source files and conventions.

**Code generation**

- Generate code that follows the task's requirements, the documentation and the project's conventions.

**Applying changes**

- Create and modify files in the target project, after checking the model's output.

**Validation**

- Run appropriate validation and tests, and record the actual results.

**Handoff report**

Write a structured Markdown report containing:

- task description
- implementation status
- files created
- files modified
- implementation decisions
- validation results
- known issues
- remaining work
- information the next developer or coding agent needs

## Quality goals

- **Memory:** the whole workflow, including validation, fits on an 8 GB machine.
- **Local operation:** inference, retrieval and generation work offline.
- **Predictability:** the application decides which step runs next.
- **Honesty:** the report never claims success for something that failed or was not run.
- **Extensibility:** support for other languages, frameworks and models can be added over time.

## Initial scope

For now, Mason translates detailed instructions, in plain English or pseudocode, into code for web applications, starting with CRUD endpoints ([D-007](DECISIONS.md#d-007-translate-detailed-instructions-into-web-code)). The instructions supply the logic; Mason is not expected to work it out.

The first tasks will target Go projects ([D-005](DECISIONS.md#d-005-go-as-the-first-target-language)).

## Non-goals

The initial project will not:

- replace sophisticated coding agents such as Claude Code
- support open-ended conversation
- perform unrestricted autonomous development
- browse the internet
- train or fine-tune a model
- require cloud inference
- implement complex multi-agent orchestration
- support every language and framework from the start

## Long-term direction

A more capable agent or a person could one day split a large task into small ones, hand suitable ones to Mason, and review its reports. This is a possibility, not a requirement, and the initial design does not prepare for it.

## Not yet defined

- **Success measure:** the brief asks for "useful" and "reliable" work without defining either. [M1](ROADMAP.md#m1-model-feasibility) and [M1b](ROADMAP.md#m1b-crud-endpoints) have agreed measures that apply only to those experiments. "Reliable" is still undefined.
- **Suitable tasks:** the size and kinds of task Mason should accept.
- **Acceptable run time:** how long one task may take on the target machine.

Open design questions are listed in [ARCHITECTURE.md](ARCHITECTURE.md#open-questions).
