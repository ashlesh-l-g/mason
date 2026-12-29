# Roadmap

This roadmap is preliminary. It has no dates. M1 and M1b have been run, and the next step awaits a decision; later milestones are not agreed. Each milestone needs explicit agreement on its scope and exit criteria before work starts.

Model feasibility comes first because the project depends on it: if a small model cannot do useful work within 8 GB, the other components have little value.

## M0: Initialization (finished)

**Goal:** establish the project's purpose, scope and working documents.

**Exit criteria:**

- The repository and its documentation exist.
- The first development milestone has been explicitly agreed.

## M1: Model feasibility

**Goal:** find out whether a small local model can do useful Go tasks within the memory limit.

**Status:** agreed and run on 2026-12-29. The success measure was **not met**: both models passed 1 of 6 tasks with documentation. The [results](experiments/m1/results/README.md) led to M1b, a second test closer to the intended use. This is an experiment, not the start of the application.

**Scope:**

- Six small Go tasks, each changing one file: two new functions, two edits or bug fixes, and two using a made-up library that a model can know only from its documentation.
- Two models, Qwen3.5-4B and Qwen2.5-Coder-7B-Instruct, both Q4_K_M, on CPU only.
- Eighteen runs: both models on all tasks with hand-picked documentation, then the better model on all tasks without it.
- Three minutes per run including tests, and a hard stop after 60 minutes. Runs not reached are reported as not run.
- Model and tests share a 5.5 GB memory cap. This stands in for an 8 GB machine; it does not replace testing on one.
- Tests run in a sandbox without network access.
- A watchdog stops the experiment if the hardware is under strain.

**Success measure:** at least 4 of 6 tasks pass on the first attempt with documentation, within the memory cap. With 2 or 3 passes the direction is discussed. With 0 or 1, stopping is recommended. Reliability is not measured, because no run is repeated.

**Not included:** application code, documentation search, retries, GPU runs, or changing prompts after seeing results.

**Exit criteria:**

- The success measure, tasks and tests were committed before any model attempted them.
- Peak memory, speed and task results are recorded as measurements, with machine, model, quantization and context size.
- There is an agreed decision to continue, change direction or stop.

## M1b: CRUD endpoints

**Goal:** find out whether a small local model can turn detailed plain-English instructions into working web endpoints ([D-007](DECISIONS.md#d-007-translate-detailed-instructions-into-web-code)).

**Status:** agreed and run on 2026-12-29. The success measure was **not met**: 2 of 6 tasks passed. The [results](experiments/m1b/results/README.md) await a decision to continue, change direction or stop.

**Scope:**

- Six Go tasks: create, get, list with paging, update, delete, and one resource with three endpoints.
- Instructions are numbered steps in plain English. They contain no code or pseudocode and do not mention language features.
- The model also sees the existing project files, including one finished example endpoint.
- Hidden tests send HTTP requests and check status codes, JSON and stored data.
- Qwen3.5-4B only, Q4_K_M, on CPU, under the 5.5 GB cap and the M1 watchdog.
- A program corrects the imports. If the code still does not compile, the model gets one retry and sees only the compiler errors.
- Three minutes per attempt including tests, and a hard stop after 45 minutes.

**Success measure:** at least 5 of 6 tasks pass, counting the import correction and the retry. Scores before each of those are reported too.

**Not included:** real databases, authentication, web frameworks, or languages other than Go.

**Exit criteria:**

- The success measure, tasks and tests were committed before the model attempted them.
- Results are recorded as measurements.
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
