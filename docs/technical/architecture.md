# Architecture

[Technical documentation](README.md)

InkToCloud is two small programs. The **agent** runs on the tablet, finds what changed and sends it. The **receiver** runs in the owner's Google account and saves it to Drive.

> [!NOTE]
> This page describes the design. It has only run on one Paper Pro with system version **3.29.1.0**. See [Testing](testing.md).

The words **must**, **should** and **may** mark required, recommended and optional behavior.

## Goals and scope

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

## Architecture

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

## Tablet agent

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
- The installer must say where InkToCloud was tested. On any other model or system version it must show a warning and continue only if the owner types `yes`. It must not turn on automatic backups there, and must refuse a processor that the program was not built for.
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

- The timer follows the clock: a run every quarter of an hour. It must not wake a sleeping tablet. If a run was missed while it slept, one starts when the owner wakes it up.
- A run waits up to 1 minute for the Wi-Fi, because it takes a moment to connect after waking up.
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
| Run time | No new document after 4 minutes; 12 minutes at most | Agent, `TimeoutStartSec` |
| Free space | At least 500 MB free to start a run, and only one temporary archive of up to 35 MB at a time | Agent |
| Upload size | 35 MB per document. Writing the archive stops at that size | Agent and receiver |

Archives are streamed to disk and from disk to the network. They must not be loaded whole into memory. Temporary files go in the agent's data folder, because `/tmp` may be stored in memory.

### Reading documents

Documents live in one flat folder, `/home/root/.local/share/remarkable/xochitl`. Each has an ID, and its metadata gives its name and parent folder. The agent rebuilds the visible tree from that metadata.

- An archive contains the files that belong to one document ID, in a fixed order with fixed timestamps. The same content always gives the same SHA-256.
- Thumbnails and caches are left out.
- Changes are detected by comparing the names, sizes and dates of a document's files. The metadata file is left out, so opening a document does not count as a change by itself.
- Unknown files that belong to a document are included and logged by type, so new formats are not lost silently.

### Documents that fail

One document must never hold back the others:

- Documents that failed before are sent last. After three failures in a row, automatic runs also wait before trying them again, from 30 minutes up to 6 hours. `inktocloud run` tries them at once.
- A document that the receiver refuses is not sent again until it changes.
- Only runs that could not be completed, for example without a connection, delay the next automatic run.
- Empty names are replaced by "Untitled", and names over 250 characters are cut, because the receiver would refuse them.

### Deleted documents

Documents missing from the tablet are *retired*: moved to a separate Drive folder. As a safeguard, the agent retires none and asks the owner to confirm if more than 10 documents disappear at once, or more than 2 that make up over 20% of the library. Documents that exist but cannot be read are never retired.

### Commands

| Command | Effect |
|---|---|
| `inktocloud connect` | Asks for the receiver URL and the code from `setup`, creates a key, pairs with the receiver, and saves both |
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
| `/home/root/.local/share/inktocloud/state.json` | Versions confirmed by one receiver | `0600` |
| `/home/root/.local/share/inktocloud/tmp/` | Temporary archives | `0700` |
| `/home/root/.local/share/inktocloud/measurements.csv` | Battery, memory and processor use, only if requested | `0600` |

State is written to a temporary file and then renamed, so a power loss cannot leave it half written. If state is lost, the agent uploads everything again and the receiver updates the existing files. State also keeps a hash of the receiver URL. If the tablet is connected to another receiver, the old state is ignored and everything is uploaded.

## Drive receiver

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
- It must check size and SHA-256 before writing to Drive. Afterwards it must compare the SHA-256 that Drive calculated from the stored file, and only then confirm.
- It must link each document ID to one Drive file ID, so renames do not create duplicates. Script properties hold these links. Google allows 500 KB in total, enough for several thousand documents.
- Renaming a folder on the tablet creates the new folder and moves its documents. The old folder stays empty in Drive, because the receiver deletes nothing.
- It must use a script lock, so two requests cannot create the same folder twice.
- It must not offer any action that reads or permanently deletes backups.
- Before replacing a file, it must ask Drive to keep the current version for good, at most once every 24 hours per document. Google allows 200 kept versions per file. After that, backups continue and the kept versions stay.
- Repeating a request must be safe. The same document and hash give the same result.

### Google limits

For consumer accounts, Google lists [6 minutes per execution and 20,000 URL fetch calls a day](https://developers.google.com/apps-script/guides/services/quotas), and may change these quotas without notice. The agent sends one document per request to stay well below them.
