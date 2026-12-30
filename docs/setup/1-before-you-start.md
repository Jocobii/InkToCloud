# 1. Before you start

[Home](../../README.md) · **1. Before you start** · [2. Google Drive](2-google-drive.md) · [3. Tablet](3-tablet.md) · [4. First backup](4-first-backup.md)

Read this page before you change anything. If a part of it sounds uncomfortable, it is fine to stop here.

## You accept the risk

- InkToCloud is in development and comes without warranty.
- You are responsible for your tablet, your accounts and your notes.
- reMarkable's warranty [does not cover problems caused by developer mode](https://support.remarkable.com/articles/Knowledge/Limited-Warranty-Policy).
- Do not use it for medical records or other information that the law protects.
- Do not use it as your only backup.

## What you need

- [ ] A **Paper Pro with system version 3.29.1.0**. To check, open **Settings > General > Software** on the tablet. On a Paper Pro Move, a Paper Pure or another version, the installer warns you that nobody has tested it and asks if you want to continue. It does not work on the reMarkable 1 or 2 yet.
- [ ] **Developer mode** turned on. See below.
- [ ] A **Google account** with enough free space for your notebooks.
- [ ] A **computer** and the tablet's **USB cable**, only for the setup. These steps were tested on a Mac. They should also work on Linux. Windows needs different commands, which are not written yet.
- [ ] **Wi-Fi** on the tablet.

## Developer mode

Developer mode lets you add your own programs to the tablet.

> [!CAUTION]
> Turning on developer mode **erases everything on the tablet**. Before you do it, make sure that all your notebooks are synced or saved somewhere else.

It also makes the tablet less secure if someone else gets hold of it. Read [reMarkable's own explanation](https://developer.remarkable.com/documentation/developer-mode) and decide calmly.

If it is already on, you will see a "Developer mode" notice in **Settings > General > Software**.

## Make a backup first

Do not skip this, even if you only want to try InkToCloud. [reManager](https://github.com/rmitchellscott/reManager) is a free app that can copy your whole tablet to your computer: open **System > Backup & Restore**.

## Avoid surprise updates

A system update can break InkToCloud. In reManager you can turn off **Automatic OS updates**. Check for updates yourself from time to time, because they also fix security problems.

---

Next: [2. Prepare Google Drive](2-google-drive.md)
