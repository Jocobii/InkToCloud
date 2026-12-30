# Something does not work

[Home](../../README.md)

Find the message you see.

## Connecting to the tablet

| What you see | What to do |
|---|---|
| `Permission denied` | The password is wrong. Check `l`, `1` and `I`, and `0` and `O`. Nothing appears while you type |
| `Connection refused` or `timed out` | Unlock the tablet, unplug the cable and plug it in again. Some cables only charge |
| `REMOTE HOST IDENTIFICATION HAS CHANGED` | Expected if the tablet was reset since you last connected. Run `ssh-keygen -R 10.11.99.1` and try again |

## Connecting to Google

| What you see | What to do |
|---|---|
| `the receiver is not accepting tablets` | In Apps Script, run **setup** and [connect again](#connect-again) within 30 minutes |
| `that is not the code that setup shows` | Type the newest code. Each time you run **setup**, the earlier code stops working |
| `the receiver reported wrong_code` | The program on the tablet is older than the receiver. [Copy it again](../setup/3-tablet.md) |
| `not a web app URL` | Copy the **Web app URL**. It starts with `https://script.google.com/` and ends in `/exec` |
| `Google returned a web page instead of an answer` | In Apps Script, check that **Who has access** is **Anyone** |
| `the receiver refused this tablet` | Another device was connected later, or access was removed. Run **setup** and [connect again](#connect-again) |

### Connect again

Use this if the tablet is already installed but must connect again, or to another Google account:

```sh
ssh -t root@10.11.99.1 /home/root/inktocloud connect
```

Paste the web app URL and type the newest code from **setup**. If it is another account, the next backup sends everything again.

## Installing

| What you see | What to do |
|---|---|
| `nobody has tested InkToCloud on your tablet` | Read the notice. Type `yes` only if you accept the risk. Anything else stops without changes |
| `this program cannot run on this tablet` | The reMarkable 1 and 2 are not supported yet |
| `does not match its checksum` | The download is damaged or was changed. Delete it and download it again from this project's page |
| `the copy does not work on the tablet` | Unlock the tablet, check the cable and run the script again. The earlier version is still there |

## Backing up

| What you see | What to do |
|---|---|
| `this tablet is not connected` | Follow [Install it](../setup/3-tablet.md#install-it) |
| `destination is unavailable` | Check the Wi-Fi. What is missing will be sent next time |
| `Left for later` | Nothing is wrong. The notebook was being edited, or it is large and waits for the charger |
| `Too large to back up` | The document is over 35 MB. InkToCloud cannot save it yet, so keep a copy yourself |
| `Refused by the receiver` | Try giving the document another name. If that does not help, please [report it](https://github.com/Jocobii/InkToCloud/issues) without including the name |
| `documents disappeared at once` | If you deleted them, run `inktocloud run --confirm-missing`. If you did not, check the tablet before doing anything else |
| `the notes folder is not protected`, `storage is not protected` or `does not limit this program's memory` | Your tablet did not apply the protections, so automatic backups stayed off. Manual backups still work. Please [report it](https://github.com/Jocobii/InkToCloud/issues) |

## Automatic backups stopped

They stop when the tablet restarts. [Turn them on again](../setup/4-first-backup.md#turn-on-automatic-backups).

## The pen feels slow

Turn off automatic backups or restart the tablet, and please report it. See [Turn it off or remove it](uninstall.md).

## Ask for help

Open an [issue](https://github.com/Jocobii/InkToCloud/issues) with your tablet model, its system version and the message.

> [!CAUTION]
> Issues are public. Never include the web app URL, a password, `config.json`, your notebooks or their names.
