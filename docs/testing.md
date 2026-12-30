# What has been tested

Automated tests prove that the rules work. Only a real tablet proves that backups work. This page keeps the two apart.

## Real hardware

> [!IMPORTANT]
> **Every test on a real tablet was made on one reMarkable Paper Pro with system version 3.29.1.0.** Nothing has been tested on another model or another system version, older or newer.

| Date | What was tested | Result |
|---|---|---|
| 2026-12-29 | Export a one-page notebook over USB, and restore it | Passed: strokes were identical and could be erased; the original did not change. 4.6 MB of memory |
| 2026-12-29 | Receiver in a personal Google account with the `drive.file` permission: pair, refuse a wrong key, upload, repeat and move | Passed. This part ran from a computer |
| 2026-12-29 | Connect the tablet and upload a 9.5 KB notebook over Wi-Fi | Passed in 3.2 s with 13.1 MB of memory |
| 2026-12-29 | Download that backup from Drive, restore it and edit it | Passed |
| 2026-12-29 | Back up the whole library: 15 documents, 8.1 MB | Passed in 69.5 s with 17.1 MB of memory and no failures |
| 2026-12-29 | Back up again with no changes | Passed: nothing was uploaded; it took less than 0.1 s with 10.7 MB of memory |
| 2026-12-29 | Turn on automatic backups until restart | Passed: the system kept the notes read-only for the program and limited its memory. The first automatic run finished while charging, with nothing to upload |

The steps are in the [proof of concept](proof-of-concept.md).

## Simulated only

These parts pass automated tests on a computer. They have **not** run on a tablet yet:

- Uploading an edited notebook during an automatic run
- Repeated automatic runs over several hours or days
- Renamed, moved and deleted documents
- The processor limit
- Skipping a run because of low battery or missing Wi-Fi
- Battery use
- Continuing after losing Wi-Fi or power

## Not tested at all

- reMarkable 1, reMarkable 2, Paper Pro Move and Paper Pure
- Any system version other than 3.29.1.0
- Restoring notebooks with many pages, PDFs and EPUBs
- Restoring on a different model
- A receiver copied from another Google account

## Report a test

Include the model, the exact system version from **Settings > General > Software**, the InkToCloud commit, what you did and what happened. Never include notebooks, document names, the receiver URL or `config.json`.
