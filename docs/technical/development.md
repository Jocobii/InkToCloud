# Development

[Technical documentation](README.md)

## Build and test

You need Go 1.27 or later, and Node.js 22 or later for the receiver.

```sh
go test ./...
(cd receiver && npm test)
./scripts/test.sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/inktocloud ./cmd/inktocloud
```

To test, build and install your changes on a connected tablet, run `./scripts/update-tablet.sh`. It does not update the receiver: paste changed files from `receiver/src` into Apps Script and deploy a new version.

| Script | Purpose |
|---|---|
| `scripts/install.sh` | Installs or updates a program that is already built. Releases include it |
| `scripts/update-tablet.sh` | Tests and builds this folder, and then runs `install.sh` |
| `scripts/uninstall.sh` | Removes InkToCloud from the tablet |
| `scripts/tablet.sh` | What the others share. Not run directly |
| `scripts/package.sh` | Builds the files of a release, without publishing them |
| `scripts/test.sh` | Tests the scripts without a tablet |

Tested models and system versions are listed at the top of `scripts/install.sh`. On others, it shows a warning, needs a `yes` every time, and does not turn on automatic backups.

For the reMarkable 1 and 2, use `GOARCH=arm GOARM=7`. Neither has been tested.

## Automatic checks

GitHub runs the tests on every push to `main` and every pull request. It also looks for known vulnerabilities in Go, and runs the script tests on Linux and macOS. The workflows are in `.github/workflows`. Other people's actions are pinned to an exact commit.

## Publish a release

1. In `CHANGELOG.md`, move what is new to a section such as `## 0.1.0-alpha.2 - 2027-01-15`. The release takes its notes from there.
2. Commit, push to `main` and wait until the checks pass.
3. Create the tag and push it:

   ```sh
   git tag v0.1.0-alpha.2
   git push origin v0.1.0-alpha.2
   ```

4. GitHub repeats the checks and prepares a **draft**. Nobody else can see it yet.
5. Download the ZIP file from the draft and install it on a tablet. Record the result in [Testing](testing.md).
6. Read the notes and select **Publish release**.

If something is wrong, delete the draft and use a new version number. Never move a tag that was published.

Anyone can check that GitHub built a file from this repository, if it was public when the tag was created:

```sh
gh attestation verify inktocloud-VERSION-remarkable.zip --repo Jocobii/InkToCloud
```

## Code standards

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
| Liskov substitution | The rules work the same with the real implementations and the fake ones in the tests |
| Interface segregation | Small interfaces with only the methods the rules need |
| Dependency inversion | Rules define the interfaces and adapters implement them |

Avoid the STUPID traits: singletons, tight coupling, untestable code, premature optimization, indescriptive names and duplication. Clear code matters more than following a pattern.

## Repository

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
├── docs/
│   ├── setup/               # Step by step, for anyone
│   ├── help/                # One problem per page, for anyone
│   └── technical/           # For developers
├── CHANGELOG.md
├── CONTRIBUTING.md
├── LICENSE
├── README.md
├── SECURITY.md
└── go.mod
```

Supporting packages stay in `internal/`, as the [Go module layout guide](https://go.dev/doc/modules/layout) recommends, so their interfaces can change freely.

- From the first release, changes to `main` should arrive through pull requests with passing checks.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org).
- Real notebooks, keys and receiver URLs must never be committed. Secret scanning should be on from the first commit.
- Significant decisions are added to the [decision log](decisions.md#log).

## Testing and releases

| Level | Covers | Needs |
|---|---|---|
| Unit | Rules, tree building, change detection | Nothing external |
| Integration | Agent against a local fake receiver, including redirects and HTML errors | Local HTTP server |
| Receiver | Authentication, validation, duplicates, retries | Fake Drive |
| Device | Memory, battery, pen delay, restore, removal | Each supported model, with test notebooks |

Failure cases that matter most, some still without a test: Wi-Fi lost mid-upload, power loss while saving state, full disk, full Drive, a notebook edited while packaging, invalid metadata, duplicate or unusual names, and a document whose parent folder is missing.

Versions follow [Semantic Versioning](https://semver.org).
