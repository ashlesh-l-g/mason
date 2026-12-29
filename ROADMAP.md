# Roadmap

This roadmap is preliminary. It has no dates, and no development milestone has been agreed. Each milestone needs explicit agreement on its scope and exit criteria before work starts.

Model feasibility comes first because the project depends on it: if a small model cannot do useful work within 8 GB, the other components have little value.

## M0: Initialization (current)

**Goal:** establish the project's purpose, scope and working documents.

**Exit criteria:**

- The repository and its documentation exist.
- The first development milestone has been explicitly agreed.

## M1: Model feasibility

**Goal:** find out whether a small local model can do useful Go tasks within the memory limit.

**Scope:** agree on a success measure and a small set of Go tasks, then run candidate models on them with and without supplied documentation. This is an experiment, not the start of the application.

**Exit criteria:**

- The success measure was agreed before any model was run.
- Peak memory, speed and task results are recorded as measurements, with machine, model, quantization and context size.
- There is an agreed decision to continue, change direction or stop.

## M2: Task input and project inspection

**Goal:** turn a task file and a target project into a clear description of the work.

**Exit criteria:**

- The task file format is agreed and documented.
- Valid tasks are read correctly, and invalid ones produce clear errors.
- Relevant project files can be identified without changing the project.
- Tests run without a model or network connection.

## M3: Documentation retrieval

**Goal:** find the parts of the local documentation that help with a task.

**Exit criteria:**

- A small Go documentation set can be indexed and searched offline.
- Retrieval is checked against sample queries with known answers.
- Missing documentation is reported.
- Memory use is measured.

## M4: Generation and change application

**Goal:** generate changes with the local model and apply them safely.

**Exit criteria:**

- The application assembles the context and controls each model call.
- Malformed or out-of-project changes are rejected.
- Accepted changes are applied, and every affected file is recorded.
- Checking and applying changes can be tested without a model.

## M5: Validation and handoff report

**Goal:** check the result and report it honestly.

**Exit criteria:**

- Only permitted commands run.
- Passed, failed and not-run checks are clearly distinguished.
- The report format is agreed and covers every item in [PROJECT_GOALS.md](PROJECT_GOALS.md#functional-goals).

## M6: End-to-end evaluation

**Goal:** measure the complete workflow on an 8 GB machine.

**Exit criteria:**

- An agreed set of Go tasks runs from task file to report with the network disconnected.
- Results are compared with the agreed success measure.
- Peak memory is measured across the whole run, including validation.
- Known limits are documented.

## Later possibilities

These are not planned milestones:

- other languages and frameworks
- other local models
- working with a more capable planning agent
