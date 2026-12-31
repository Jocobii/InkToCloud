# Decisions

[Technical documentation](README.md)

What was chosen, what was not, and why.

## Log

| ID | Decision | Consequence |
|---|---|---|
| D1 | Read from the tablet, not the reMarkable cloud | No reMarkable account needed, but SSH access is required, which means developer mode on newer models |
| D2 | Each owner deploys their own receiver | No shared server or data, but setup has one more step |
| D3 | One-way backup | No sync conflicts; restore is manual |
| D4 | The tablet decides the folder structure | Predictable layout; organizing in Drive is not kept |
| D5 | Scheduled runs instead of a daemon | No idle cost; backups lag by up to 15 minutes, or until the tablet is next woken up |
| D6 | Editable originals before PDF | Recovery works first; phones cannot open backups in v1 |
| D7 | One code base, with support enabled per tested model | Wider reach without claiming untested support; volunteers with other models are needed |
| D8 | Go with no third-party runtime dependencies | Smaller attack surface; some code is written by hand |

## Technology choices

| Area | Choice | Reason |
|---|---|---|
| Agent | Go 1.27 | One small executable per processor type, simple cross-compiling and strong standard library |
| Agent dependencies | Standard library only | Less to audit, update and trust |
| Scheduling | systemd service and timer | Already on the tablet; provides limits and isolation |
| Receiver | Google Apps Script, JavaScript with JSDoc types | Owners can read exactly the code they run; no build step |
| Receiver tooling (planned) | `clasp`, TypeScript in check-only mode, ESLint | Version control and type checks without compiled output |
| Local state | JSON file | Small, readable and enough for one writer |
| Packaging (planned) | Vellum package | Installs through reManager |
| Automation (planned) | GitHub Actions | Tests and releases beside the code |

### Alternatives considered

| Alternative | Why not |
|---|---|
| Rust | Excellent fit, but a steeper start for contributors |
| Python | Needs a runtime and more memory on the tablet |
| Shell scripts | Hard to test and easy to break with unusual names |
| rclone | Would keep a Google token on the tablet, able to read and delete backups |
| Google sign-in | Easier setup, but the project would have to run a Google app, and the tablet would hold a stronger credential |
