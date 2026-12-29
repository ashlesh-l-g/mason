# Decisions

This log records important technical decisions. An entry becomes Accepted only with the project owner's explicit agreement. An accepted entry is not rewritten; a new entry supersedes it.

**Proposed means preferred, not decided.** For proposed entries, "Decision" describes the proposal.

| Entry | Status |
| --- | --- |
| D-001: Go for the core application | Proposed |
| D-002: llama.cpp for local inference | Proposed |
| D-003: GGUF as the model format | Proposed |
| D-004: SQLite FTS5 for documentation retrieval | Proposed |
| D-005: Go as the first target language | Accepted |
| D-006: llama.cpp and GGUF for M1 only | Accepted |
| D-007: Translate detailed instructions into web code | Accepted |

## D-001: Go for the core application

- **Status:** Proposed
- **Date:** 2026-12-29
- **Problem:** The application needs a language that keeps its own memory use low and handles files, processes and text well.
- **Decision:** Write the core application in Go. It compiles to a single program and has a broad standard library, which helps limit dependencies.
- **Alternatives considered:** Rust gives finer memory control, with more development effort. Python has the widest machine-learning ecosystem, but needs a runtime and usually more packages. Deciding later is possible, because M1 does not necessarily need application code.
- **Trade-offs:** Go has garbage collection and fewer machine-learning libraries. Using C or C++ libraries directly complicates builds. The application's memory use is expected to be small beside the model's (estimated, not measured). Changing language later would mean a rewrite.
- **Revisit if:** The chosen inference or retrieval approach is hard to use from Go.

## D-002: llama.cpp for local inference

- **Status:** Proposed
- **Date:** 2026-12-29
- **Problem:** Mason must run a language model locally on a consumer CPU, with optional GPU acceleration.
- **Decision:** Use llama.cpp. It runs quantized models on a CPU and can offload work to a GPU. How Mason would connect to it is not part of this proposal.
- **Alternatives considered:** Ollama makes model management easier, but adds a service and another layer. ONNX Runtime is a general runtime that uses a different model format. Other runtimes can be compared during M1.
- **Trade-offs:** It is an external dependency that changes quickly, so versions would need pinning. Memory use depends mainly on the model, quantization and context size, and is unknown until measured.
- **Revisit if:** M1 shows poor memory use, speed or model support on the target machine.

## D-003: GGUF as the model format

- **Status:** Proposed
- **Date:** 2026-12-29
- **Problem:** Models must be stored in a format the runtime supports, with quantization to reduce memory use.
- **Decision:** Use GGUF, the format llama.cpp loads. It supports quantized weights and keeps the model and its metadata in one file.
- **Alternatives considered:** ONNX or Safetensors, with a runtime that supports them. This could also be merged into D-002, because the runtime largely determines the format.
- **Trade-offs:** It ties model files to runtimes that support GGUF. Models published in other formats need conversion. The format itself does not determine memory use; the model and quantization do.
- **Revisit if:** D-002 is rejected or superseded.

## D-004: SQLite FTS5 for documentation retrieval

- **Status:** Proposed
- **Date:** 2026-12-29
- **Problem:** Mason must find relevant passages in local Markdown documentation without using much memory.
- **Decision:** Start with keyword search using SQLite FTS5. It is embedded, keeps its index on disk and needs no second model.
- **Alternatives considered:** Embedding search can match meaning as well as words, but needs an embedding model and more memory. Plain file search needs no index, but offers no ranking by itself. Doing nothing yet is viable until M3; M1 can use passages selected by hand.
- **Trade-offs:** Keyword search can miss passages that use different wording. From Go it needs a third-party SQLite driver with FTS5 enabled. Memory use is expected to be low (estimated, not measured).
- **Revisit if:** Sample queries in M3 often miss the right passage.

## D-005: Go as the first target language

- **Status:** Accepted
- **Date:** 2026-12-29
- **Problem:** Model evaluation, documentation and validation all need a specific language to start with. The brief did not name one.
- **Decision:** Mason's first tasks will target Go projects. This is separate from D-001, which concerns the language Mason is written in.
- **Alternatives considered:** Python as the first target, or leaving the choice open until the first milestone is agreed.
- **Trade-offs:** Go's standard tools cover building, testing and formatting, which keeps validation simple. Results for Go may not carry over to other languages. Go builds and tests will share the 8 GB with the model; their memory use is unknown.
- **Revisit if:** M1 shows that candidate models handle Go poorly.

## D-006: llama.cpp and GGUF for M1 only

- **Status:** Accepted
- **Date:** 2026-12-29
- **Problem:** M1 needs a runtime and a model format to run its two models.
- **Decision:** Use one pinned llama.cpp build and GGUF files for the M1 experiment. D-002 and D-003, which concern Mason itself, stay Proposed.
- **Alternatives considered:** Ollama is easier to set up, but adds a background service and hides some settings.
- **Trade-offs:** llama.cpp must be built and pinned. It stays outside Git and can be deleted after M1.
- **Revisit if:** M1 ends. Its results should inform D-002 and D-003.

## D-007: Translate detailed instructions into web code

- **Status:** Accepted
- **Date:** 2026-12-29
- **Problem:** "Well-defined tasks" was too broad to test or design for. M1 used tasks that needed more reasoning than Mason is meant to do.
- **Decision:** For now, Mason translates detailed instructions, in plain English or pseudocode, into code for web applications. The person or tool writing the instructions supplies the logic. CRUD endpoints are the first target, in Go (D-005). The M1b test uses the same runtime and model format as D-006.
- **Alternatives considered:** Keep general programming tasks as the target, or stop after M1.
- **Trade-offs:** The scope is smaller and easier to check, but more work falls on whoever writes the instructions. Leaving out a stated step becomes the most important kind of failure.
- **Revisit if:** M1b fails, or the instructions take about as long to write as the code.
