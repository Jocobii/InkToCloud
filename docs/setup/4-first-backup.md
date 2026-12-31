# 4. Check your first backup

[Home](../../README.md) · [1. Before you start](1-before-you-start.md) · [2. Google Drive](2-google-drive.md) · [3. Tablet](3-tablet.md) · **4. First backup**

The installer already made the first backup. You will look at it, check that you can get it back, and then let the tablet do it by itself.

## Look at your backup

Open **InkToCloud > Editable** in your Drive. You should find the same folders as on your tablet.

The files end in `.rmdoc`. Drive may show them as ZIP files and cannot open them. That is normal.

To make a backup by hand at any time, check that the tablet has Wi-Fi and run:

```sh
ssh root@10.11.99.1 '/home/root/inktocloud run'
```

**You should see** something like this:

```text
Finished in 69.5 s
Uploaded: 15 (8.1 MB)
```

## Check that you can get a notebook back

A backup is only useful if it can be restored. Follow [Get a notebook back](../help/restore.md) with one notebook now, before you need it.

## Turn on automatic backups

If you did not turn them on during the installation, or after a restart, run:

```sh
ssh root@10.11.99.1 '/home/root/inktocloud schedule --until-restart'
```

**You should see:** "Automatic backups are on until the tablet restarts."

First, the program checks that the tablet keeps your notes protected from changes. If it cannot confirm that, it turns nothing on and tells you why.

From now on, the tablet checks for changes every 15 minutes while it is awake, and also **when you wake it up** if it slept through a check. It never wakes up by itself.

So the last thing you wrote may only reach your Drive the next time you open the tablet. It also waits if:

- the battery is below 30%
- there is no Wi-Fi
- you edited the notebook in the last 2 minutes

> [!IMPORTANT]
> Automatic backups stop when the tablet restarts. Run the command again to turn them back on.

## Check on it

```sh
ssh root@10.11.99.1 '/home/root/inktocloud status'
```

It shows when the last backup happened and whether something failed.

---

You are done. Keep your other backup too, because InkToCloud is still being tested.
