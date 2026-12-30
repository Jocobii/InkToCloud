# InkToCloud: Technical Specification

> Automatic, editable backups from your reMarkable tablet to your own cloud. Unofficial.

| | |
|---|---|
| Status | Draft; M0 passed, M1 trial in progress on a Paper Pro |
| Version | 0.4.0 |
| Last updated | 2026-12-29 |
| License | MIT (proposed) |

InkToCloud backs up reMarkable notebooks, in their original editable format, directly from the tablet to the owner's Google Drive. It uses neither the reMarkable cloud nor a server run by this project.

InkToCloud is an independent project. It is not affiliated with or endorsed by reMarkable AS or Google.

> [!IMPORTANT]
> Every test on real hardware was made on one Paper Pro with system version **3.29.1.0**. See [what has been tested](testing.md).

The words **must**, **should** and **may** mark required, recommended and optional behavior.

## Contents

1. [Goals and scope](#1-goals-and-scope)
2. [Architecture](#2-architecture)
3. [Tablet agent](#3-tablet-agent)
4. [Drive receiver](#4-drive-receiver)
5. [Protocol](#5-protocol)
6. [Security](#6-security)
7. [Technology choices](#7-technology-choices)
8. [Code standards](#8-code-standards)
9. [Repository](#9-repository)
10. [Testing and releases](#10-testing-and-releases)
11. [Installation and removal](#11-installation-and-removal)
12. [Roadmap](#12-roadmap)
13. [Assumptions to verify](#13-assumptions-to-verify)
14. [Decision log](#14-decision-log)
15. [Disclaimer](#15-disclaimer)

## 1. Goals and scope

### Problem

The official Google Drive integration exports a PDF, one document at a time. A PDF cannot be turned back into an editable notebook. After a factory reset, the owner needs the original files.

### Users

- **Tablet owner:** has SSH access to the tablet, can follow a guide, and does not write code.
- **Contributor:** wants to read, test and extend the code without owning a tablet.

### In scope for v1

- Every reMarkable model by design, enabled one by one as each passes the device tests ([supported tablets](#supported-tablets))
- One-way backup, from tablet to Google Drive
- Original documents packaged as `.rmdoc`
- The same folder tree as the tablet
- Manual restore, by uploading an `.rmdoc` to the tablet

### Out of scope for v1

- PDF export, a Drive-to-tablet inbox and other destinations. These may come later.

### Not written yet

- F7, choosing folders
- The permanent timer and the Vellum package
- Refusing untested models and system versions

### Non-goals

- Two-way sync or editing the same notebook in two places
- Copying deletions to the backup
- Access to the reMarkable cloud

### Requirements

| ID | Requirement | Acceptance test |
|---|---|---|
| F1 | Back up editable originals | A restored notebook opens, and a pen stroke can be erased |
| F2 | Upload only changed documents | A second run with no changes sends no documents |
| F3 | Resume after a failure | Pending documents upload once Wi-Fi returns |
| F4 | Mirror the tablet's folder tree | A rename or move on the tablet moves the same Drive file |
| F5 | Never delete a backup | A document deleted on the tablet remains in Drive |
| F6 | Isolate failures | One bad document does not stop the others |
| F7 | Back up only selected folders, if configured | Documents outside the selection are never read or sent |
| N1 | Leave notes untouched | Checksums of the source files match before and after a run |
| N2 | Stay within the resource limits | Peak memory is below 64 MB |
| N3 | Stay unnoticeable | No visible pen delay during an upload |
| N4 | Protect battery life | At most 2 percentage points of extra drain per day |
| N5 | Run on every model without model checks in the backup rules | The same rule tests pass for both processor builds |
| N6 | Leave cleanly | Removal deletes the service, key and local state, but no backups |

## 2. Architecture

Two small programs talk over HTTPS. The **agent** runs on the tablet. The **receiver** runs in the owner's Google account.

```mermaid
flowchart LR
    subgraph tablet["reMarkable tablet"]
        docs[("Notebook files<br/>read-only")]
        timer["systemd timer"]
        agent["InkToCloud agent"]
        state[("Local state<br/>and private key file")]
        timer -->|starts| agent
        docs -->|read| agent
        agent <-->|progress| state
    end
    subgraph google["Owner's Google account"]
        receiver["Apps Script receiver"]
        drive[("Google Drive folder")]
        receiver -->|create, update, move| drive
    end
    agent -->|HTTPS| receiver
```

### Responsibilities

| Component | Owns | Must not |
|---|---|---|
| Agent | Change detection, packaging, retries and limits | Write to notebook files or hold Google credentials |
| Receiver | Authentication, validation and Drive placement | Return documents or folder listings, or delete anything |
| Local state | Which version of each document was confirmed | Hold document content |

### Agent design

The agent uses ports and adapters. Backup rules sit in the center and depend on small interfaces. Files, HTTP and storage are details behind those interfaces.

```mermaid
flowchart TB
    cmd["cmd/inktocloud<br/>composition root"] --> backup
    cmd --> xochitl
    cmd --> receiver
    cmd --> store
    backup["backup<br/>rules and interfaces"]
    xochitl["xochitl<br/>reads documents"] -.->|satisfies Source| backup
    receiver["receiver<br/>sends documents"] -.->|satisfies Destination| backup
    store["store<br/>saves progress"] -.->|satisfies StateStore| backup
```

```go
// Package backup defines the interfaces it consumes.

// Source reads documents from the tablet.
type Source interface {
	List(ctx context.Context) (Listing, error)
	Package(ctx context.Context, doc Document, w io.Writer) error
}

// Destination stores packaged documents.
type Destination interface {
	Put(ctx context.Context, doc Document, archive Archive) error
	Move(ctx context.Context, doc Document) error
	Retire(ctx context.Context, doc Document) error
}

// StateStore remembers what the destination has confirmed.
type StateStore interface {
	Load() (State, error)
	Save(state State) error
}
```

| Pattern | Use here |
|---|---|
| Ports and adapters | Keeps the rules independent of the tablet and Google |
| Dependency injection | `main` builds concrete types and passes them in; no framework |
| Repository | `StateStore` hides how progress is saved |

Patterns are added only when they solve a current problem. With one source and one destination, a plugin system would not.

## 3. Tablet agent

### Supported tablets

One code base serves every model. Only the build, the system paths and the installer may differ.

| Model | Processor build | SSH access | Status |
|---|---|---|---|
| Paper Pro | ARM64 | Developer mode | First target; upload and restore tested by hand |
| Paper Pro Move | ARM64 | Developer mode | Planned |
| Paper Pure | ARM64 | Developer mode | Planned |
| reMarkable 2 | ARMv7 | Available without developer mode | Planned |
| reMarkable 1 | ARMv7 | Available without developer mode | Planned; least memory, tested last |

- A model is **supported** only after someone runs the full device tests on it and records the model and system version.
- The installer must refuse models and system versions that are not yet supported. A tester may override this explicitly for a manual run, but not to install the timer.
- Model differences live in `internal/device`. Backup rules must not ask which model is running.
- Features are detected, not assumed. If the system cannot enforce the memory limit or the read-only sandbox, the timer must not be installed.
- A backup is guaranteed to restore only on the model it came from. Moving notebooks between models with different screen sizes needs its own tests.

### Lifecycle

The agent is not a daemon. A timer starts it, it does its work, and it exits. It uses no memory or processor time between runs.

```mermaid
flowchart TD
    start(["Timer fires"]) --> lock{"Another run active?"}
    lock -->|yes| stop(["Exit"])
    lock -->|no| ready{"Battery and Wi-Fi OK?"}
    ready -->|no| stop
    ready -->|yes| scan["Compare file dates and sizes"]
    scan --> next{"Changed document left?"}
    next -->|no| save["Save state"] --> stop
    next -->|yes| quiet{"Unchanged for 2 minutes?"}
    quiet -->|no| next
    quiet -->|yes| pack["Package to a temporary file"]
    pack --> same{"Changed while packaging?"}
    same -->|yes| discard["Discard and retry next run"] --> next
    same -->|no| send["Upload"]
    send --> ok{"Receipt matches?"}
    ok -->|yes| mark["Record as confirmed"] --> next
    ok -->|no| retry["Keep as pending"] --> next
```

### Run conditions

- The timer waits 15 minutes after the previous run ends. It must not wake a sleeping tablet.
- The agent must not turn on Wi-Fi.
- It skips the run below 30% battery, unless the tablet is charging.
- Documents over 10 MB upload only while charging.
- After three failed runs in a row, the wait grows up to 6 hours. A manual run ignores the wait.

### Resource limits

These are starting values. Measurements on a real tablet may change them.

| Resource | Limit | Enforced by |
|---|---|---|
| Memory | 64 MB | `MemoryMax`, plus a lower `GOMEMLIMIT` |
| Processor | 20% of one core, lowest priority | `CPUQuota`, `Nice` |
| Disk activity | Idle priority | `IOSchedulingClass` |
| Run time | No new document after 4 minutes; 10 minutes at most | Agent, `TimeoutStartSec` |
| Free space | Keep at least 500 MB free | Agent check before packaging |
| Upload size | 35 MB per document | Agent and receiver |

Archives are streamed to disk and from disk to the network. They must not be loaded whole into memory. Temporary files go in the agent's data folder, because `/tmp` may be stored in memory.

### Reading documents

Documents live in one flat folder, `/home/root/.local/share/remarkable/xochitl`. Each has an ID, and its metadata gives its name and parent folder. The agent rebuilds the visible tree from that metadata.

- An archive contains the files that belong to one document ID, in a fixed order with fixed timestamps. The same content always gives the same SHA-256.
- Thumbnails and caches are left out.
- Changes are detected by comparing the names, sizes and dates of a document's files. The metadata file is left out, so opening a document does not count as a change by itself.
- Unknown files that belong to a document are included and logged by type, so new formats are not lost silently.

### Deleted documents

Documents missing from the tablet are *retired*: moved to a separate Drive folder. As a safeguard, the agent retires none and asks the owner to confirm if more than 10 documents disappear at once, or more than 2 that make up over 20% of the library. Documents that exist but cannot be read are never retired.

### Commands

| Command | Effect |
|---|---|
| `inktocloud connect` | Asks for the receiver URL, creates a key, pairs with the receiver, and saves both |
| `inktocloud run` | Runs a backup now |
| `inktocloud run --only "Name"` | Backs up one document |
| `inktocloud run --confirm-missing` | Also retires many missing documents |
| `inktocloud schedule --until-restart` | Turns on automatic backups until the tablet restarts |
| `inktocloud unschedule` | Turns them off |
| `inktocloud export --name "Name"` | Writes one document to standard output |
| `inktocloud measurements` | Compares battery use with and without backups |
| `inktocloud status` | Shows the last backup, pending documents and errors |
| `inktocloud disconnect` | Stops the timer and deletes the key |

Exit codes: `0` success, `1` some documents failed, `2` invalid use or configuration, `3` conditions not met.

### Files

| Path | Content | Mode |
|---|---|---|
| `/home/root/.config/inktocloud/config.json` | Receiver URL, key and settings | `0600` |
| `/home/root/.local/share/inktocloud/state.json` | Confirmed versions | `0600` |
| `/home/root/.local/share/inktocloud/tmp/` | Temporary archives | `0700` |
| `/home/root/.local/share/inktocloud/measurements.csv` | Battery, memory and processor use, only if requested | `0600` |

State is written to a temporary file and then renamed, so a power loss cannot leave it half written. If state is lost, the agent uploads everything again and the receiver updates the existing files.

## 4. Drive receiver

The receiver is a Google Apps Script web app. Each owner copies it to their own account and deploys it once. Google runs it only when a request arrives.

### Folder layout

```text
InkToCloud/
├── Editable/
│   ├── Journal.rmdoc
│   └── Psychology/
│       └── Semester 1/
│           └── Emotions.rmdoc
└── No longer on tablet/
```

- The tablet decides the structure. A document moved in Drive returns to its place the next time it is uploaded.
- The owner may rename or move the top folder, because the receiver finds it by ID.
- Two documents with the same name and folder both keep a file. The second gets a short ID suffix.
- PDFs and EPUBs are stored as `.rmdoc`, with the original file and annotations inside.

### Rules

- It must reject a request before decoding any document if the key is wrong.
- It must check size and SHA-256 before writing to Drive.
- It must link each document ID to one Drive file ID, so renames do not create duplicates. Script properties hold these links. Google allows 500 KB in total, enough for several thousand documents.
- Renaming a folder on the tablet creates the new folder and moves its documents. The old folder stays empty in Drive, because the receiver deletes nothing.
- It must use a script lock, so two requests cannot create the same folder twice.
- It must not offer any action that reads or permanently deletes backups.
- Repeating a request must be safe. The same document and hash give the same result.

### Google limits

For consumer accounts, Google lists [6 minutes per execution and 20,000 URL fetch calls a day](https://developers.google.com/apps-script/guides/services/quotas), and may change these quotas without notice. The agent sends one document per request to stay well below them.

## 5. Protocol

Every request is an HTTPS `POST` with a JSON body. The key travels in the body, because URLs may be logged and Apps Script does not expose request headers to scripts.

```json
{
  "version": 1,
  "key": "<secret>",
  "action": "put",
  "document": {
    "id": "3f2a9c1e-5b7d-4e8a-9c21-7d4e5f6a8b90",
    "name": "Emotions",
    "path": ["Psychology", "Semester 1"]
  },
  "archive": {
    "size": 48211,
    "sha256": "<hex>",
    "data": "<base64>"
  }
}
```

| Action | Purpose | Archive |
|---|---|---|
| `pair` | Connect a tablet while pairing is open | No |
| `ping` | Check the connection | No |
| `put` | Create or update a document | Yes |
| `move` | Rename or move without uploading again | No |
| `retire` | Move to "No longer on tablet" | No |

```json
{ "ok": true, "receipt": { "id": "3f2a9c1e-…", "size": 48211, "sha256": "<hex>" } }
```

```json
{ "ok": false, "error": { "code": "invalid_archive", "retryable": false } }
```

| Code | Meaning | Retry |
|---|---|---|
| `unauthorized` | Wrong or revoked key | No; stop the run |
| `pairing_closed` | Pairing was not opened, expired or was already used | No; ask the owner to run `setup` |
| `unknown_document` | Nothing to move or retire | No; send a `put` if the document exists |
| `unsupported_version` | Agent and receiver do not match | No; ask the owner to update |
| `invalid_request` | Missing or malformed field | No |
| `invalid_archive` | Size or hash does not match | Once |
| `too_large` | Over the size limit | No |
| `busy` | Another request holds the lock | Yes |
| `drive_error` | Drive failed or is out of space | Yes, next run |

### Pairing

The owner never sees or copies a key.

1. The owner runs `setup` in the receiver, which opens pairing for 30 minutes.
2. The owner deploys the receiver and gives its URL to the tablet.
3. The tablet creates a random 256-bit key, written as 64 hexadecimal characters, and sends it with `pair`.
4. The receiver stores a hash of the key and closes pairing.

If another device paired first, the tablet gets `pairing_closed`. The owner then runs `setup` and pairs again, which replaces the earlier key.

### Transport

Apps Script answers through a redirect and may return an HTML error page. The agent must follow redirects only to Google hosts over HTTPS, and must treat a non-JSON answer as a failure.

## 6. Security

### Principles

- Least privilege on both sides
- No secret in the repository, logs, URLs or command history
- No telemetry
- A failure means "no backup was made", never "notes were changed"

### Threats

| Threat | Protection | Remaining risk |
|---|---|---|
| The key is stolen | It can only send, move and retire; replacing it in Google revokes it | An attacker could upload junk or overwrite a backup; Drive keeps old versions only for a limited time |
| The tablet is lost | No Google credentials are stored on it | Root access or developer mode weakens protection of the notes themselves |
| A bug tries to change notes | The system mounts everything read-only for the agent, except its own folder | A fault in the operating system itself |
| Someone else pairs first | Pairing opens only by the owner, for 30 minutes and one tablet; the owner's tablet reports it closed | Junk could arrive until the owner runs `setup` or `disconnectTablet` |
| Someone guesses requests | Key of at least 256 random bits | None significant |
| A malicious release | Reviewed changes, checksums and signed build provenance | The owner must install from the official source |
| The Google account is breached | Recommend two-step verification | Backups are not end-to-end encrypted in v1 |

### Service sandbox

```ini
[Service]
Type=oneshot
ExecStart=/home/root/inktocloud run --auto
SuccessExitStatus=3
UMask=0077
Environment=GOMEMLIMIT=48MiB
MemoryMax=64M
CPUQuota=20%
Nice=19
IOSchedulingClass=idle
TimeoutStartSec=10min
NoNewPrivileges=yes
CapabilityBoundingSet=
ProtectSystem=strict
ProtectHome=read-only
ReadWritePaths=/home/root/.local/share/inktocloud
InaccessiblePaths=-/home/root/.config/remarkable
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX
```

```ini
[Timer]
OnBootSec=5min
OnUnitInactiveSec=15min
WakeSystem=false
```

During the trial, these units live in `/run/systemd/system`, which the system empties when it restarts. A permanent timer comes with M2.

The agent does not trust that the sandbox works. Before starting the timer, and again on every automatic run, it checks that it cannot write to the notes folder and that its memory is limited. Otherwise it refuses to work.

Boot must not depend on this service. The agent must not change the notes app, the bootloader, the display or XOVI.

### Google permission

The receiver requests only `drive.file`, which Google describes as access to [files the app creates or the user opens with it](https://developers.google.com/workspace/drive/api/guides/api-specific-auth). It uses the advanced Drive service, because `DriveApp` needs full Drive access.

The web app is deployed to run as the owner and accept requests from anyone. "Anyone" can reach the address, but only the key allows an action. The receiver stores a hash of the key, not the key itself.

### Logs

Logs may contain a short document ID, sizes, durations and error codes. They must not contain names, paths, keys or the receiver URL.

### Reporting

`SECURITY.md` must give a private channel. Vulnerabilities must not be reported in public issues.

## 7. Technology choices

| Area | Choice | Reason |
|---|---|---|
| Agent | Go 1.27 | One small executable per processor type, simple cross-compiling and strong standard library |
| Agent dependencies | Standard library only | Less to audit, update and trust |
| Scheduling | systemd service and timer | Already on the tablet; provides limits and isolation |
| Receiver | Google Apps Script, JavaScript with JSDoc types | Owners can read exactly the code they run; no build step |
| Receiver tooling | `clasp`, TypeScript in check-only mode, ESLint | Version control and type checks without compiled output |
| Local state | JSON file | Small, readable and enough for one writer |
| Packaging | Vellum package | Installs through reManager |
| Automation | GitHub Actions | Tests and releases beside the code |

### Alternatives considered

| Alternative | Why not |
|---|---|
| Rust | Excellent fit, but a steeper start for contributors |
| Python | Needs a runtime and more memory on the tablet |
| Shell scripts | Hard to test and easy to break with unusual names |
| rclone | Would keep a Google token on the tablet, able to read and delete backups |
| Google sign-in | Easier setup, but the project would have to run a Google app, and the tablet would hold a stronger credential |

## 8. Code standards

All code, comments, commits, issues and documentation are in English.

### Go

- Follow [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments).
- Format with `gofmt`. Check with `go vet`, `staticcheck` and `govulncheck`.
- Pass `context.Context` first to anything that waits or uses the network.
- Return errors with context using `%w`. Do not log and return the same error.
- Define interfaces where they are used, and keep them small.
- Avoid package-level mutable state and `init` functions.
- Log with `log/slog`.
- Name packages after what they provide. Avoid `utils`, `common` and `helpers`.
- Document every exported name.

### Receiver

- Use `const` by default, strict equality and JSDoc types on every function.
- Keep `doPost` thin: parse, authenticate, dispatch.
- Isolate Google services behind small functions, so the rules can be tested outside Google.

### Design

| Principle | In practice |
|---|---|
| Single responsibility | Packaging does not know about HTTP; HTTP does not know about battery |
| Open/closed | A new destination implements `Destination`; backup rules do not change |
| Liskov substitution | Every implementation passes the same contract tests |
| Interface segregation | Small interfaces with only the methods the rules need |
| Dependency inversion | Rules define the interfaces and adapters implement them |

Avoid the STUPID traits: singletons, tight coupling, untestable code, premature optimization, indescriptive names and duplication. Clear code matters more than following a pattern.

## 9. Repository

```text
InkToCloud/
├── cmd/inktocloud/          # Commands and composition root
├── internal/
│   ├── backup/              # Rules, domain types and interfaces
│   ├── xochitl/             # Reads and packages tablet documents
│   ├── receiver/            # HTTPS client
│   ├── store/               # Local state
│   ├── config/              # Receiver URL and key
│   ├── atomicfile/          # Replaces private files safely
│   ├── device/              # Battery, network, storage and system limits
│   ├── schedule/            # systemd service and timer
│   └── measure/             # Battery and memory records for the trial
├── receiver/                # Apps Script web app and its tests
├── packaging/
│   └── vellum/              # Package definition
├── docs/
│   ├── SPECIFICATION.md     # This file
│   ├── testing.md           # What was tested, and where
│   ├── proof-of-concept.md
│   └── automatic-backup.md
├── testdata/                # Synthetic notebooks only
├── .github/                 # Workflows and issue templates
├── CHANGELOG.md
├── CODE_OF_CONDUCT.md
├── CONTRIBUTING.md
├── LICENSE
├── README.md
├── SECURITY.md
└── go.mod
```

Supporting packages stay in `internal/`, as the [Go module layout guide](https://go.dev/doc/modules/layout) recommends, so their interfaces can change freely.

- `main` is protected. Changes arrive through pull requests with passing checks.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org).
- Real notebooks, keys and receiver URLs must never be committed. Secret scanning should be on from the first commit.
- Significant decisions are added to the [decision log](#14-decision-log).

## 10. Testing and releases

| Level | Covers | Needs |
|---|---|---|
| Unit | Rules, tree building, change detection | Nothing external |
| Contract | Every `Destination` and `StateStore` behaves alike | Fakes and temporary folders |
| Integration | Agent against a local fake receiver, including redirects and HTML errors | Local HTTP server |
| Receiver | Authentication, validation, duplicates, retries | Fake Drive |
| Device | Memory, battery, pen delay, restore, removal | Each supported model, with test notebooks |

Important failure cases: Wi-Fi lost mid-upload, power loss while saving state, full disk, full Drive, a notebook edited while packaging, invalid metadata, duplicate or unusual names, and a document whose parent folder is missing.

Every pull request runs formatting, static analysis, tests with the race detector, vulnerability checks, and ARM64 and ARMv7 builds.

Releases follow [Semantic Versioning](https://semver.org). GitHub Actions builds them from a tag and publishes checksums and build provenance. Third-party actions are pinned to a full commit hash.

## 11. Installation and removal

### Install

1. Back up the tablet with reManager.
2. Copy the receiver project, run `setup`, and accept the permission.
3. Deploy it as a web app that runs as the owner and accepts anyone. Copy its URL.
4. Install the InkToCloud package from reManager.
5. In the reManager terminal, run `inktocloud connect` and paste the URL. Do this within 30 minutes of running `setup`.
6. Run `inktocloud run --only "Test notebook"`, restore the result, and erase a stroke to confirm it is editable.

Google may warn that the app is not verified, because each owner runs their own copy. The guide must explain the warning and link to the source code.

Installing the timer is the only change outside `/home/root`. A system update may remove it; `vellum reenable` restores it.

### Restore

1. Download the `.rmdoc` from Drive.
2. Connect the tablet by USB and open `http://10.11.99.1`.
3. Upload the file. It should appear as a new document and replace nothing (assumption A11).

### Remove

Run `inktocloud disconnect`, then remove the package. In Google, archive the deployment and delete the script project. Backups stay in Drive until the owner deletes them.

## 12. Roadmap

| Milestone | Delivers | Done when |
|---|---|---|
| M0 Proof of concept | One notebook, run by hand, nothing installed | It uploads, restores and can be edited |
| M1 Personal use | All documents, temporary timer that disappears on reboot | One week without data loss, within N1 to N5 |
| M2 Package | Permanent timer, guide and clean removal | Three owners install it using only the guide |
| M3 More models | reMarkable 2, Paper Pro Move, Paper Pure and reMarkable 1, in the order testers are available | Each model passes the device tests before it is enabled |
| M4 Version 1.0 | Security review and signed release | All v1 requirements pass on every model listed as supported |
| M5 PDF | Readable copies beside the originals | Output matches the tablet on a set of test pages |
| M6 Inbox | Files from Drive to the tablet | Separate design and security review |

Vellum asks that a [person, not an AI agent, open and write](https://github.com/vellum-dev/vellum) package submissions and related comments, and does not accept commits co-authored by an assistant. A maintainer must handle that step.

## 13. Assumptions to verify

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

**Confirmed on a Paper Pro with system 3.29.1.0, on 2026-12-29:** A1, A4 and A11, with a small handwritten notebook that was uploaded over Wi-Fi, downloaded from Drive, restored and edited. See the [proof of concept](proof-of-concept.md). PDFs, EPUBs and other models have not been tested.

**Partly confirmed on 2026-12-29:** A5, because the system applied the memory limit and the read-only protection, but the processor limit was not measured; and A6, because the program read the battery, charger and network while charging. Both on the same Paper Pro.

**Partly confirmed on 2026-12-29:** A2. A receiver installed by hand in a personal Google account paired, saved, updated and moved a file with only the `drive.file` permission. A copied project has not been tested.

If A1 fails, the format must be solved before anything else. If A2 fails, the project must decide openly whether full Drive access is acceptable.

## 14. Decision log

| ID | Decision | Consequence |
|---|---|---|
| D1 | Read from the tablet, not the reMarkable cloud | No reMarkable account needed, but SSH access is required, which means developer mode on newer models |
| D2 | Each owner deploys their own receiver | No shared server or data, but setup has one more step |
| D3 | One-way backup | No sync conflicts; restore is manual |
| D4 | The tablet decides the folder structure | Predictable layout; organizing in Drive is not kept |
| D5 | Scheduled runs instead of a daemon | No idle cost; backups may lag by about 15 minutes of awake time |
| D6 | Editable originals before PDF | Recovery works first; phones cannot open backups in v1 |
| D7 | One code base, with support enabled per tested model | Wider reach without claiming untested support; volunteers with other models are needed |
| D8 | Go with no third-party runtime dependencies | Smaller attack surface; some code is written by hand |

## 15. Disclaimer

This software is provided without warranty. Each owner chooses to install it and is responsible for their device, accounts and data.

- Newer models need developer mode. It reduces the tablet's security, and turning it on [erases the tablet](https://remarkable.guide/tech/developer-mode.html).
- reMarkable's warranty [does not cover problems caused by developer mode](https://support.remarkable.com/articles/Knowledge/Limited-Warranty-Policy).
- InkToCloud should not be the only copy of important information.
- It is not designed for medical records or other regulated data.

The installer and the README must show this notice before installation. A license limits liability but may not remove it in every country. This section is not legal advice.
