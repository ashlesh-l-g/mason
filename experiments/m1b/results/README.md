# M1b results

Run on 2026-12-29. **The success measure was not met.** Qwen3.5-4B passed 2 of 6 CRUD tasks; at least 5 were needed.

## Official results

| Task | As written | Imports fixed | After retry | Cause of failure |
| --- | --- | --- | --- | --- |
| 1 create | fail | fail | no retry | `Location` header: converted the ID to a character instead of decimal text |
| 2 get | does not compile | fail | no retry | Summary view also contained `price` and `stock`, set to zero |
| 3 list | fail | fail | no retry | Crashed when a page held fewer products than the page size |
| 4 update | **pass** | **pass** | not needed | |
| 5 delete | **pass** | **pass** | not needed | |
| 6 orders | does not compile | does not compile | timed out | Used the saved order where its ID was expected |
| **Passed** | **2 of 6** | **2 of 6** | **2 of 6** | |

Only code that did not compile could get a retry, as agreed beforehand. That happened once, for task 6.

## Measurements

- **Peak memory:** 3.5 GB for the model and tests together, under a 5.5 GB cap.
- **Speed:** 7.4 to 7.6 output tokens/s and about 32 prompt tokens/s.
- **Time to generate:** 69 to 166 s for each first answer. The whole run took about 15 minutes.
- **Heat:** CPU at most 63 °C.
- **Conditions:** Intel Core i5-11260H, 14 GiB of RAM, 4 threads, power-saver mode, Q4_K_M, 8,192-token context, llama.cpp v1.2.0.

## Side analysis: one correction each

This was done by hand after seeing the results, so it does **not** change them. In each of the four failed answers, one spot was corrected. All four then passed every hidden test.

So each failed answer had a single mistake that the tests could detect. No numbered step had been left out. The mistakes were in how a step was expressed in Go, not in understanding the instructions.

## What this suggests

- Detailed plain-English instructions suit this model better than the M1 tasks did, but its first answer is not dependable enough to use without checking.
- Correcting imports made one more answer compile, but turned no failure into a pass here.
- Three of the four mistakes were visible only when the code ran. A retry limited to compiler errors cannot catch those.
- Whether the model can repair such mistakes when shown a failing check was **not tested**.

## Limits

- Six tasks and one attempt each give a rough signal only.
- The task 6 retry had too little time. At the measured speeds, reading the longer prompt and writing an answer of the same length takes more than the 170 seconds allowed. This was a flaw in the experiment's time limit, so the retry says nothing about whether the model could fix the error.
- One example endpoint was visible to the model. Real databases, authentication and web frameworks were not tested.

## Files

`results.tsv` has one line per result and `hardware.txt` has the hardware summary. `raw/` has each response, the extracted code before and after the import correction, and the test output. The model's folder path was shortened to its file name in the responses; nothing else was changed.
