# InkToCloud

**Back up your reMarkable notebooks to your own Google Drive, and get them back still editable.**

> [!WARNING]
> **In development. This is an early version for testing.**
>
> - You use InkToCloud **at your own risk**. It comes without warranty.
> - It has only been tested on **one Paper Pro with system version 3.29.1.0**.
> - It must not be your only backup.
> - It is not made or approved by reMarkable or Google.

## What it does

You write on your tablet as usual. InkToCloud notices what changed and saves a copy in your Google Drive, over Wi-Fi.

- **Editable copies.** If you lose a notebook or reset your tablet, you can put it back and keep writing in it. A PDF cannot do that.
- **The same folders** you see on your tablet.
- **Only what changed** is sent.
- **It never deletes a backup,** even if you delete the notebook.
- **It does not use the reMarkable cloud,** and it is free.

It does not make PDFs yet, so you cannot read the copies on your phone. It also does not bring files from Drive to the tablet by itself.

## How it works

```mermaid
flowchart LR
    A["Your reMarkable"] -->|"Wi-Fi"| B["A small helper in<br/>your Google account"] --> C["Your Google Drive"]
```

1. A small program on the tablet finds the notebooks that changed.
2. It sends them to a small helper that lives in **your** Google account.
3. The helper saves them in a Drive folder called **InkToCloud**.

There is no InkToCloud server. The people who make InkToCloud never receive your notes.

## Is it for me?

| Your tablet | Can I use it? |
|---|---|
| Paper Pro with system version 3.29.1.0 | Yes, for testing |
| Paper Pro with another version | Nobody has tested it. The installer warns you and asks if you accept the risk |
| Paper Pro Move or Paper Pure | The same as above |
| reMarkable 1 or 2 | Not yet. The program is not built for them |

Where nobody has tested it, the installer leaves automatic backups off.

You also need a Google account and a computer for the setup. A Mac is not required, but the guides have only been tested on one. On Linux the same commands should work. On Windows some of them are different, and that guide is not written yet.

After the setup, backups do not need the computer.

**Important:** a Paper Pro must be in *developer mode*. Turning it on **erases the tablet** and makes it less secure. If that worries you, wait: InkToCloud is not ready for everyone yet.

## Set it up

Follow these in order:

1. [Before you start](docs/setup/1-before-you-start.md): what you need and what could go wrong
2. [Prepare Google Drive](docs/setup/2-google-drive.md)
3. [Prepare the tablet](docs/setup/3-tablet.md): one script installs the program, connects it and makes the first backup
4. [Check your first backup](docs/setup/4-first-backup.md), and that you can restore it

## Common questions

**Can anyone else read my notes?**
Your notes go from your tablet to your Google account, and nobody else is in between. Google stores them like any other file in your Drive. They are not locked with a separate password.

**Can it damage my tablet or my notes?**
It only reads your notes. For automatic backups, the tablet itself blocks the program from changing them. Still, no software is free of risk, so make another backup first.

**Does it use a lot of battery?**
We do not know yet. The tests are in progress. It works for a moment every 15 minutes while the tablet is awake, or when you wake it up. It never wakes the tablet by itself.

**What if a notebook gets damaged and the damaged copy is saved?**
InkToCloud asks Drive to keep one earlier version for each day with changes. See [An older version](docs/help/restore.md#an-older-version).

**What happens if I restart the tablet?**
Automatic backups stop, and you have to turn them on again. This will change in a later version.

**What if I lose my tablet?**
You can block it from Google. Nobody can open your Google account with what is stored on the tablet. See [If the tablet is lost](docs/help/uninstall.md#if-the-tablet-is-lost).

**How do I remove it?**
See [Turn it off or remove it](docs/help/uninstall.md). Your backups stay in Drive.

## Need help?

- [Get a notebook back](docs/help/restore.md)
- [Something does not work](docs/help/troubleshooting.md)

## For the curious

Want to know how it is built and why? Start with the [technical documentation](docs/technical/README.md). To help, read [how to contribute](CONTRIBUTING.md). To report a security problem, read the [security policy](SECURITY.md).

InkToCloud is free software under the [MIT license](LICENSE).
