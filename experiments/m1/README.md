# M1: model feasibility experiment

The scope and pass mark are in [ROADMAP.md](../../ROADMAP.md#m1-model-feasibility). Everything here is for the experiment only and is not part of Mason.

- `tasks/`: for each task, the instructions, documentation excerpt, starting project, hidden tests and a reference solution. The model sees only the instructions, the file to change and, in runs with documentation, the excerpt. Paths in `target` name that file.
- `run.sh`: runs the experiment. `results/` holds its output once it has run.

The `tidemark` and `glyphtab` libraries are made up, so a model cannot know them from training.

## Fixed settings

llama.cpp v1.2.0, CPU only, 6 threads, prompt cache and context checkpoints off, 8,192-token context, temperature 0, thinking mode off, at most 1,500 output tokens. One attempt per run: 150 seconds to generate and 30 to test. The model is unloaded before its tests run. The better model is the one with more passes; a tie goes to the one that took less time.

Reported memory is what the processes themselves hold, sampled once per second. It leaves out file cache, which the system can reclaim.

## Safety stops

A watchdog checks once per second and kills the whole experiment if:

- the CPU reaches 96 °C, or stays at 92 °C or more for 4 checks
- the SSD reaches 75 °C
- the system has less than 1 GB of memory available, or starts swapping
- less than 10 GB of disk space is left
- the battery falls below 35% while the charger is unplugged
- 60 minutes have passed

## Cleanup

Models, the llama.cpp build and the Go build cache are all in `~/.cache/mason-m1`. `./run.sh clean` stops anything still running and deletes that folder. Nothing is installed system-wide.
