# Technical documentation

[Home](../../README.md)

For anyone who wants to know how InkToCloud is built, check that it is safe, or help.

| I want to know | Read |
|---|---|
| What the parts are and how they work together | [Architecture](architecture.md) |
| What protects my notes, and what does not | [Security](security.md) |
| What travels between the tablet and Google | [Protocol](protocol.md) |
| Why it is built this way | [Decisions](decisions.md) |
| What has really been tested, and on which tablet | [Testing](testing.md) |
| How to repeat the tests on a tablet | [Device tests](device-tests.md) |
| How to build it, and the code standards | [Development](development.md) |
| What comes next | [Roadmap](roadmap.md) |

## In one minute

- The **agent** is a Go program with no third-party dependencies. A systemd timer starts it, it does its work and it exits.
- The **receiver** is a Google Apps Script that each owner deploys. It can only see files it created, and it has no action that returns or deletes a backup.
- They talk over HTTPS with one JSON request per document. The tablet creates its own key. The receiver keeps only a hash of it.
- The backup rules depend on three small interfaces: `Source`, `Destination` and `StateStore`. They know nothing about the tablet or Google.

## How this documentation is organized

It follows the idea of [Diátaxis](https://diataxis.fr): each page has one purpose.

| Folder | Purpose | Written for |
|---|---|---|
| `docs/setup/` | Learn, step by step and in order | Anyone |
| `docs/help/` | Solve one problem | Anyone |
| `docs/technical/` | Look up facts and understand reasons | Developers |

When you change something:

- State each fact in one place and link to it from the others.
- In `setup` and `help`, use one action per step, then say what the reader should see. Put a warning before the step it is about.
- Explain a technical word the first time, or leave it out.
- Say "tested" only for what [Testing](testing.md) lists, with the tablet model and system version.
