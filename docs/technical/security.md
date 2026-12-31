# Security

[Technical documentation](README.md)

## Principles

- Least privilege on both sides
- No secret in the repository, logs, URLs or command history
- No telemetry
- A failure means "no backup was made", never "notes were changed"

## Threats

| Threat | Protection | Remaining risk |
|---|---|---|
| The key is stolen | It can only send, move and retire; replacing it in Google revokes it | An attacker could upload junk, fill the Drive storage or replace backups. One replaced version per document and day is kept for good, up to 200, so at most the last day of changes can be lost |
| The tablet is lost | No Google credentials are stored on it | Root access or developer mode weakens protection of the notes themselves |
| A bug tries to change notes or the system | Automatic runs see files as read-only, except the agent's own folder, and cannot reach storage devices or kernel settings | A fault in the operating system itself. **Commands that the owner runs by hand do not have these protections** |
| Someone else tries to pair | Only the owner opens pairing, for 30 minutes, and only the owner sees the code | None significant |
| A stranger learns the URL | Without the key they cannot save, read or change anything | They could send enough requests to use up the owner's daily Apps Script quota, which stops backups until the next day. Archiving the deployment and creating a new one ends it |
| Someone guesses requests | Key of at least 256 random bits | None significant |
| A malicious release | GitHub builds it from a tag on `main` after all checks pass, signs where it was built, and a person publishes it. The installer verifies the checksum | A checksum in the same download does not stop someone who takes over the GitHub account. The owner must install from the official page |
| The Google account is breached | Recommend two-step verification | Backups are not end-to-end encrypted in v1 |

## Service sandbox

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
TimeoutStartSec=12min
NoNewPrivileges=yes
CapabilityBoundingSet=
ProtectSystem=strict
ProtectHome=read-only
ReadWritePaths=/home/root/.local/share/inktocloud
InaccessiblePaths=-/home/root/.config/remarkable
RestrictAddressFamilies=AF_INET AF_INET6
PrivateDevices=yes
PrivateTmp=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectKernelLogs=yes
ProtectControlGroups=yes
ProtectClock=yes
ProtectHostname=yes
RestrictNamespaces=yes
RestrictRealtime=yes
RestrictSUIDSGID=yes
LockPersonality=yes
MemoryDenyWriteExecute=yes
SystemCallArchitectures=native
```

```ini
[Timer]
OnActiveSec=1s
OnCalendar=*:0/15
AccuracySec=1min
WakeSystem=false
```

During the trial, these units live in `/run/systemd/system`, which the system empties when it restarts. A permanent timer comes with M2.

The agent does not trust that the sandbox works. Before starting the timer, and again on every automatic run, it checks that the notes folder is mounted read-only, that it cannot see storage devices and that its memory is limited. Otherwise it refuses to work.

Boot must not depend on this service. The agent must not change the notes app, the bootloader, the display or XOVI.

## Google permission

The receiver requests only `drive.file`, which Google describes as access to [files the app creates or the user opens with it](https://developers.google.com/workspace/drive/api/guides/api-specific-auth). It uses the advanced Drive service, because `DriveApp` needs full Drive access.

The web app is deployed to run as the owner and accept requests from anyone. "Anyone" can reach the address, but only the key allows an action. The receiver stores a hash of the key, not the key itself.

## Logs

Logs may contain a short document ID, sizes, durations and error codes. They must not contain names, paths, keys or the receiver URL.

## Reporting

`SECURITY.md` must give a private channel. Vulnerabilities must not be reported in public issues.
