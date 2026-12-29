# Project Initialization: Lightweight Local Coding Agent

I want to build a lightweight, locally running coding agent designed to operate on machines with approximately 8 GB of RAM.

The project is intended to explore whether a relatively small local language model, combined with curated programming documentation and a controlled execution environment, can perform useful software development tasks without relying on expensive cloud-based coding agents.

## 1. Core Vision

Build a local coding agent that acts as a specialized coding worker rather than a general-purpose AI assistant.

The agent should be capable of:

- Understanding programming tasks provided through Markdown instruction files.
- Accessing locally stored documentation for programming languages, frameworks, libraries and development conventions.
- Using relevant documentation as context when generating code.
- Inspecting existing project structures and source files.
- Creating and modifying code files.
- Following explicitly provided implementation requirements and constraints.
- Running appropriate validation and testing procedures.
- Producing a structured Markdown handoff report describing its work.

The agent does not need to be highly autonomous or capable of solving arbitrary problems.

Its primary responsibility is to execute well-defined programming tasks reliably.

## 2. Design Philosophy

The project should follow these principles:

**Resource efficiency:** The system should be designed around the possibility of running on an 8 GB RAM machine.

**Local-first:** Core inference, documentation retrieval and code generation should work without requiring cloud APIs.

**Documentation-grounded:** The agent should rely on explicitly supplied programming documentation rather than depending entirely on the model's pretrained knowledge.

**Predictable execution:** Avoid unnecessary autonomous behaviour. The execution flow should be controlled by the application.

**Modularity:** Model inference, documentation retrieval, task processing, code generation and validation should remain independent components.

**Transparency:** The agent must clearly communicate what it implemented, what it tested and what remains incomplete.

**Extensibility:** The architecture should eventually support different programming languages, frameworks and local models.

## 3. Initial Hardware Target

The initial target is a system with:

- 8 GB RAM.
- Consumer-grade CPU.
- Optional GPU acceleration.
- Linux as the initial development environment.

Memory consumption should be treated as an important engineering constraint.

Avoid architectural decisions that unnecessarily increase memory requirements.

## 4. Intended Workflow

The eventual system should support a workflow similar to this:

1. A developer provides a Markdown file containing implementation instructions.
2. The agent parses the task and identifies the relevant technologies.
3. The agent retrieves relevant documentation from its local knowledge repository.
4. The agent inspects the target project to understand its existing structure and conventions.
5. The local language model generates the required implementation.
6. The application applies the generated changes to the project.
7. The application runs appropriate validation and testing procedures.
8. The agent generates a Markdown handoff report.

The handoff report should communicate:

- Task description.
- Implementation status.
- Files created.
- Files modified.
- Implementation decisions.
- Validation results.
- Known issues.
- Remaining work.
- Information required by the next developer or coding agent.

## 5. Initial Technology Direction

These are preliminary preferences, not immutable architectural decisions.

- Core application: Go.
- Local inference: llama.cpp or another suitable local inference runtime.
- Model format: GGUF.
- Candidate models: Small quantized coding models.
- Documentation format: Markdown.
- Documentation retrieval: Initially explore lightweight approaches such as SQLite FTS5.
- Operating system: Linux.

Do not assume these choices are final. Evaluate alternatives when implementation decisions become necessary.

## 6. Explicit Non-Goals

The initial project is NOT intended to:

- Replace sophisticated coding agents such as Claude Code.
- Support arbitrary conversational assistance.
- Perform unrestricted autonomous software development.
- Browse the internet independently.
- Train or fine-tune its own language model.
- Require cloud-based inference.
- Implement complex multi-agent orchestration.
- Support every programming language and framework immediately.

Avoid introducing these capabilities unless future requirements justify them.

## 7. Long-Term Direction

The broader ambition is to develop an inexpensive local coding worker that can participate in a larger software development workflow.

For example:

A more capable AI agent could decompose a large development task into smaller, well-defined implementation tasks.

The local coding agent would execute suitable tasks using its local model and documentation repository.

It would then return implementation results and a standardized handoff report.

A more capable agent or human developer could review the results and continue development.

This is a possible future integration, not a requirement for the initial implementation.

## 8. What I Want You To Do Now

At this stage, DO NOT start implementing the agent.

Your immediate responsibility is project initialization.

Perform the following:

1. Create a clean initial repository structure.
2. Write a comprehensive README.md explaining the project's vision, objectives, constraints and intended workflow.
3. Create a PROJECT_GOALS.md documenting the functional goals and non-goals.
4. Create an ARCHITECTURE.md describing the conceptual components and their responsibilities without locking us into premature implementation decisions.
5. Create a ROADMAP.md containing broad development milestones.
6. Create a DECISIONS.md to record important architectural decisions as the project evolves.
7. Create a TODO.md containing immediate next steps.
8. Establish a clean Git repository with an appropriate .gitignore.

## 9. Working Agreement

I want to develop this project incrementally.

Do not make major architectural decisions without discussing their implications first.

Do not introduce unnecessary dependencies or abstractions.

When proposing a technical decision, explain:

- What problem it solves.
- Why the proposed approach is appropriate.
- What alternatives exist.
- What trade-offs it introduces.

Keep the project documentation updated as decisions are made.

Do not implement functionality until we explicitly agree on the first development milestone.

## 10. Definition of Completion for This Initialization

Project initialization is complete when:

- The repository exists.
- The documentation clearly communicates the project's purpose.
- The goals and non-goals are documented.
- The conceptual architecture is documented.
- A preliminary roadmap exists.
- No unnecessary implementation code has been introduced.

At the end, provide a concise report of the files created, decisions made and questions requiring discussion.

Remember: The objective is to establish a strong foundation for an engineering project, not to rush into building a prototype.