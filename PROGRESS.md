# Progress and findings

A summary of what has been tried and learned. The linked results hold the full figures and limits.

## Where things stand

**Paused on 2026-12-29** for further study. Mason itself has not been started; there are only documents and two finished experiments. Neither experiment met its pass mark, and no next step has been agreed.

## Timeline

| Date | Step | Outcome |
| --- | --- | --- |
| 2026-12-29 | Initialization | Goals, conceptual architecture, roadmap and decision log written |
| 2026-12-29 | [M1: general Go tasks](experiments/m1/results/README.md) | Not met: 1 of 6 with documentation, for each of two models (4 needed) |
| 2026-12-29 | Focus narrowed ([D-007](DECISIONS.md#d-007-translate-detailed-instructions-into-web-code)) | Mason translates detailed instructions into web code |
| 2026-12-29 | [M1b: CRUD endpoints](experiments/m1b/results/README.md) | Not met: 2 of 6 with Qwen3.5-4B (5 needed) |

## Findings

**The model**

- Detailed plain-English steps worked better than tasks where the model had to work out more itself. The two experiments used different tasks, so their scores are not directly comparable.
- In M1b, no numbered step was left out of the failed answers. Each had one mistake that the tests detected, and passed after one spot was corrected by hand. This was checked after the results were known and does not change the score.
- Three of those four mistakes appeared only when the code ran. Compiling is not enough to check an answer.
- Wrong imports are common. A program can correct them without a model.
- In M1, supplied documentation gave no clear benefit. It led the 4B to use the made-up libraries' real function names, but no task using them passed.
- The 7B coding model scored the same as the 4B in M1, while using more memory and running slower.

**The hardware** (measured on an Intel Core i5-11260H laptop with 14 GiB of RAM, CPU only, Q4_K_M)

- Memory was not the obstacle: the 4B peaked at about 3.5 GB and the 7B at about 5.4 GB, under a 5.5 GB cap.
- Heat was. In the normal power mode the CPU reached 92 to 95 °C, even with fewer threads. Power-saver mode kept it at 68 °C or below.
- In power-saver mode the 4B wrote about 7.5 tokens per second, so one endpoint took about 1 to 3 minutes.

**How to run experiments**

- Commit the tasks, tests and pass mark before a model sees them.
- Allow enough time for retries. Their prompts are longer; the only M1b retry ran out of time because of this.
- Build llama.cpp in power-saver mode too.
- Download the model and build llama.cpp once, and keep them outside the repository. Deleting them after M1 meant doing both again for M1b.

## Not known yet

- Whether the model can repair its own mistakes when shown a failing check.
- How reliable it is over repeated attempts. Every task was tried once.
- How it performs on a real 8 GB machine.
- Real databases, authentication, web frameworks, and languages other than Go.

## To be pursued

These are directions to study, not agreed plans.

### First: a repair loop

Show the model which check failed and allow up to two fixes. This comes first because it targets the main problem found: in M1b, three of the four mistakes appeared only when the code ran, and each failed answer had a single mistake that the tests detected. Whether the model can fix its own mistakes is still untested. Mason would need a source of checks, and each retry needs enough time.

### Questions to answer before continuing

1. **Is Go the right language for the intended web work?** Both experiments used Go, so the results may not carry over to JavaScript, Python or others.
2. **Who writes the checks:** the person writing the instructions, or Mason? Without checks, mistakes that appear only at run time go unnoticed.
3. **How long may one endpoint take?** It took about 1 to 3 minutes on the test laptop in power-saver mode. Retries add to that.

### Other ideas

- **Notes on common mistakes:** for example, converting numbers to text, or keeping a page within the end of a list. They would have to be tested on new tasks, not the ones they were written from.
- **More example code:** give the model finished endpoints that are closer to the one it must write.
- **Templates:** let the application produce the repetitive parts, so that the model writes less.
- **Other small models:** compare them on the same kind of task.
- **Keep the model:** download it and build llama.cpp once, then reuse both.
