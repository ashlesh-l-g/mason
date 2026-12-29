# M1 results

Run on 2026-12-29. **The success measure was not met.** Each model passed 1 of 6 tasks with documentation; at least 4 were needed. Under the agreed rule, 0 or 1 passes means stopping is recommended.

## Official results

| Task | Qwen3.5-4B, docs | Qwen2.5-Coder-7B, docs | Qwen3.5-4B, no docs |
| --- | --- | --- | --- |
| 1 topwords (new function) | does not compile | does not compile | does not compile |
| 2 config (new function) | does not compile | does not compile | **pass** |
| 3 lru (bug fix) | **pass** | **pass** | **pass** |
| 4 retry (edit) | does not compile | wrong behaviour | does not compile |
| 5 tidemark (made-up library) | does not compile | does not compile | does not compile |
| 6 glyphtab (made-up library) | does not compile | does not compile | does not compile |
| **Passed** | **1 of 6** | **1 of 6** | **2 of 6** |

The models tied, so the 4B was used for the runs without documentation because it took less time (416 s against 439 s).

## Measurements

| | Qwen3.5-4B | Qwen2.5-Coder-7B-Instruct |
| --- | --- | --- |
| Peak memory while generating | 3.4 GB | 5.4 GB |
| Output speed | 7.5 to 7.8 tokens/s | 5.2 to 5.3 tokens/s |
| Prompt speed | 31.6 to 32.5 tokens/s | 18.8 to 19.1 tokens/s |
| Time to generate one answer | 31 to 143 s | 52 to 102 s |

- **Conditions:** Intel Core i5-11260H, 14 GiB of RAM, 4 threads, power-saver mode, Q4_K_M, 8,192-token context, llama.cpp v1.2.0, 5.5 GB cap.
- **Whole run:** about 22 minutes, with a CPU maximum of 65 °C. No run reached a time or memory limit.
- **Test memory:** the recorded test peaks (2 to 40 MB) are not reliable. Tests finished in about a second, and memory was sampled once per second.

## Side analysis: imports corrected

This was done after seeing the results, so it does **not** change them. Many failures were compile errors caused only by unused or missing imports. The saved answers were tested again with nothing changed except the import lines.

| | Official | Imports corrected |
| --- | --- | --- |
| Qwen3.5-4B, docs | 1 of 6 | 3 of 6 (topwords, config, lru) |
| Qwen2.5-Coder-7B, docs | 1 of 6 | 3 of 6 (topwords, config, lru) |
| Qwen3.5-4B, no docs | 2 of 6 | 2 of 6 (config, lru) |

What still failed with documentation:

- **retry:** the 4B did not include the last error from `fn` when cancelled. The 7B did not stop waiting on cancellation, and waited after the last attempt.
- **tidemark:** both invented an error name, `ErrInvalidBatchSize`. Both also poured every item into one basin and did not split them into batches.
- **glyphtab:** the 4B added the headings twice and rejected an empty list. The 7B did not sort the rows.

## What this suggests

- Memory is not the obstacle. Both models fit, and the 4B leaves about 2 GB of the cap free.
- Import mistakes are common, and a program can correct them without a model.
- With documentation, both models used the real function names of the made-up libraries. Without it, the 4B invented them. Even so, neither model solved a made-up library task.
- Both models missed requirements that were stated in the task. Correcting imports does not help with that.

## Limits

Six tasks and one attempt each give a rough signal only. A difference of one task between columns means little. Reliability was not measured, and this was not an 8 GB machine.

## Files

`results.tsv` has one line per run and `hardware.txt` has the hardware summary. `raw/` has each model response, the extracted code and the test output. The model's folder path was shortened to its file name in the responses; nothing else was changed.
