# What has been tested

[Technical documentation](README.md)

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
| 2026-12-30 | Turn on automatic backups with the stricter protections | Passed: the program confirmed read-only notes, hidden storage devices and limited memory |
| 2026-12-30 | Delete six documents, and later one, on the tablet | Passed: six at once waited for the owner's confirmation; one was set aside by an automatic run |
| 2026-12-30 | Install an update with `update-tablet.sh`, from a Mac | Passed, reported by the owner |
| 2026-12-30 | Leave automatic backups on for 18 hours, mostly asleep | Passed: changed notebooks were uploaded in three to four seconds with the stricter protections. Runs missed while asleep were made up on waking up |
| 2026-12-30 | Update with the ZIP file of a draft release, built by GitHub, from a Mac | Passed: the installer verified the download, recognized the tablet, replaced the program and turned automatic backups on again, with one password |

The tablet also woke up briefly by itself while it slept. A run started in one of those moments, was paused with the tablet, and finished when the owner woke it up.

The steps are in [Device tests](device-tests.md).

## Simulated only

These parts pass automated tests on a computer. They have **not** run on a tablet yet:

- Stopping at 35 MB while packaging a very large document
- Uploading everything after connecting to a different receiver
- Detecting an incomplete file in Drive
- Connecting with the code that `setup` shows
- Trying failed documents last, and refused ones only once
- Installing for the first time with the script, and uninstalling. Both also ran over a real SSH connection to a computer
- Keeping one replaced version a day in Drive. This also needs a test in a real Google account
- Automatic runs over several days
- Renamed and moved documents
- The processor limit
- Skipping a run because of low battery or missing Wi-Fi
- Battery use
- Continuing after losing Wi-Fi or power, or when the tablet falls asleep during an upload

## Not tested at all

- reMarkable 1, reMarkable 2, Paper Pro Move and Paper Pure
- Any system version other than 3.29.1.0
- Restoring notebooks with many pages, PDFs and EPUBs
- Restoring on a different model
- A receiver copied from another Google account

## Report a test

Include the model, the exact system version from **Settings > General > Software**, the InkToCloud version (`inktocloud version`), what you did and what happened. Never include notebooks, document names, the receiver URL or `config.json`.

## Assumptions

The design depends on these. The milestones are in the [roadmap](roadmap.md).

Only the assumptions listed under the table have been tested. The rest are still open.

| ID | Assumption | Milestone |
|---|---|---|
| A1 | An archive built from local files restores as an editable notebook | M0 |
| A2 | The receiver works with only the `drive.file` permission, including in a copied project | M0 |
| A3 | Apps Script accepts a 35 MB document encoded as base64 | M0 |
| A4 | The tablet has usable root certificates for HTTPS | M0 |
| A5 | The tablet's kernel enforces the systemd memory and processor limits | M1 |
| A6 | Battery, charging and network status can be read without the notes app | M1 |
| A7 | Two quiet minutes are enough to avoid incomplete notebooks | M1 |
| A8 | Notebook files are readable after a restart, before or after unlocking | M1 |
| A9 | All models use the same document folder and metadata format | M3 |
| A10 | The limits suit older tablets, especially the reMarkable 1 | M3 |
| A11 | Uploading an archive creates a new document, even if the original is still on the tablet | M0 |

**Confirmed on a Paper Pro with system 3.29.1.0, on 2026-12-29:** A1, A4 and A11, with a small handwritten notebook that was uploaded over Wi-Fi, downloaded from Drive, restored and edited. See [Device tests](device-tests.md). PDFs, EPUBs and other models have not been tested.

**Partly confirmed on 2026-12-29:** A5, because the system applied the memory limit and the read-only protection, but the processor limit was not measured; and A6, because the program read the battery, charger and network while charging. Both on the same Paper Pro.

**Partly confirmed on 2026-12-29:** A2. A receiver installed by hand in a personal Google account paired, saved, updated and moved a file with only the `drive.file` permission. A copied project has not been tested.

If A1 fails, the format must be solved before anything else. If A2 fails, the project must decide openly whether full Drive access is acceptable.
