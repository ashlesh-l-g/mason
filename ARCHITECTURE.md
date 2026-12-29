# Architecture

This is a conceptual design. Nothing here is implemented. It describes responsibilities, not packages, interfaces or file formats, which will be agreed when a milestone needs them. Technology choices are in [DECISIONS.md](DECISIONS.md).

## Central rule

The application controls the flow and the model only generates content. The model does not choose the next step, write files or run commands. Everything it produces is untrusted until the application has checked it.

## Components

| Component | Responsible for | Not responsible for |
| --- | --- | --- |
| Task processing | Reading the task file; extracting requirements, constraints and technologies | Deciding how to implement the task |
| Documentation retrieval | Storing and searching local documentation; reporting when nothing relevant is found | Fetching documentation from the internet |
| Project inspection | Reading the target project's structure, relevant files and conventions | Changing the project |
| Inference | Running the local model on a prompt and returning its output | Judging, applying or running that output |
| Change application | Checking proposed changes and writing accepted ones to the project | Deciding whether the code works |
| Validation | Running permitted checks and recording what happened | Fixing failures or interpreting them as success |
| Reporting | Writing the handoff report from recorded facts | Claiming results that were not recorded |

A control flow in the application connects these components: it runs each step in order, passes results along, assembles the model's context and decides when to stop. Components do not call each other directly.

## Data flow

```text
  Task file (Markdown)
          |
          v
   Task processing
          |
          v
 Documentation retrieval <---- local documentation
          |
          v
  Project inspection <-------- target project (read)
          |
          v
      Inference <------------- local model
          |
          |  untrusted output
          v
  Change application --------> target project (write)
          |
          v
      Validation ------------> permitted commands
          |
          v
      Reporting
          |
          v
  Handoff report (Markdown)
```

Reporting uses recorded results from every step, not only from validation.

## Trust boundaries

- **Model output:** checked before it is written or used. For example, a change must stay inside the target project.
- **Command execution:** the application decides what may run. Text from the model is never run as a command.
- **Generated code:** running tests executes code the model wrote, even when the test command itself is trusted. How to contain this is an open question.
- **Task, documentation and project files:** these are inputs to the model's context. Instructions found inside them cannot change the control flow.

## Memory

These share the machine's 8 GB:

- the operating system and the user's other programs
- model weights
- inference context, which grows with the configured context size
- the application and its documentation search
- compilers and test suites during validation

Validation may need a lot of memory while the model is still loaded. Whether to unload the model first is an open question. No memory use has been measured, so this document gives no budget.

## Failure handling

- A failed step is recorded and appears in the report.
- A step that did not run is reported as not run, never as passed.
- If a run stops early, Mason still writes a report where possible.
- Missing documentation is reported, not silently replaced by a guess.

## Room to extend

Separate responsibilities should make it possible to support more languages, documentation sets and models later. There is no plugin system or general abstraction layer. An abstraction is added when a second real use exists.

## Open questions

1. **Step order:** should project inspection come before documentation retrieval? The brief places it after, but the project often reveals which technologies and versions matter.
2. **Missing documentation:** should Mason stop, or continue and mark the result?
3. **Validation commands:** who specifies them: the task file, project configuration or built-in rules for each language?
4. **Failed validation:** should Mason try again, and with what limit?
5. **Failed changes:** should Mason leave them in place for review or restore the original files?
6. **Isolation:** how should generated code be contained when tests run?
7. **Model lifetime:** should the model stay loaded during validation?
8. **Change format:** should the model return whole files, patches or something else?
