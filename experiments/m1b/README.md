# M1b: CRUD endpoint experiment

The scope and pass mark are in [ROADMAP.md](../../ROADMAP.md#m1b-crud-endpoints). Everything here is for the experiment only and is not part of Mason.

- `common/`: the small web project shared by all tasks. `store.outline` is what the model sees of `store.go`: the types and functions without their bodies.
- `tasks/`: for each task, the instructions, `server.go`, hidden tests and a reference solution.
- `fiximports.go`: removes unused imports and adds missing ones from a fixed list of standard packages. It changes nothing else.
- `run.sh`: runs the experiment. `./run.sh prompt 1-create` prints exactly what the model is sent for a task.

## Fixed settings

Qwen3.5-4B Q4_K_M, llama.cpp v1.2.0, CPU only, 4 threads, power-saver mode, 8,192-token context, temperature 0, thinking mode off, at most 1,500 output tokens. Each attempt has 170 seconds to generate and 10 to test.

A retry happens only if the code does not compile after the imports are corrected. The model then sees its own code and the compiler errors, never test results. Code that compiles but behaves wrongly gets no retry.

## Safety and cleanup

The watchdog limits are the same as in [M1](../m1/README.md#safety-stops), except for a time limit of 45 minutes. Everything outside the repository is in `~/.cache/mason-m1b`, and `./run.sh clean` deletes it.

## Heat during setup

Building llama.cpp in the normal power mode heated the CPU to 94 °C, and the watchdog does not cover the build. The build was paused and finished in power-saver mode at 65 to 68 °C. Any future build should use power-saver mode from the start.
