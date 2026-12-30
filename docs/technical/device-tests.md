# Device tests

[Technical documentation](README.md)

How to repeat the tests that need a real tablet. Results go in [Testing](testing.md).

## Export, restore and upload one notebook

> [!IMPORTANT]
> This was done on one Paper Pro with system version **3.29.1.0**. Other models and versions have not been tested. See [Testing](testing.md).

This test answers one question: can an archive built from the tablet's files be restored as an editable notebook?

It copies one program to the tablet, runs it by hand and removes it. It installs no service. Steps 1 to 5 send nothing to the internet; step 6 uploads to your own Drive.

### Before you start

- Back up the tablet with reManager.
- Create a notebook called `Backup test` with a few pen strokes, then close it. Do not use an important notebook.
- Connect the tablet by USB and unlock it.
- Install Go 1.27 or later on your computer.

Run every command from the root of this repository. SSH asks for the tablet's password each time.

### 1. Build

For the Paper Pro, Paper Pro Move and Paper Pure:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/inktocloud ./cmd/inktocloud
```

For the reMarkable 1 and 2, use `GOARCH=arm GOARM=7` instead of `GOARCH=arm64`.

### 2. Copy the program to the tablet

```sh
ssh root@10.11.99.1 'cat > /home/root/inktocloud && chmod 700 /home/root/inktocloud' < dist/inktocloud
```

### 3. Export the notebook

```sh
ssh root@10.11.99.1 '/home/root/inktocloud export --name "Backup test"' > dist/backup-test.rmdoc
```

The summary shows the size, SHA-256 and peak memory. Check that the copy arrived complete by comparing the SHA-256:

```sh
shasum -a 256 dist/backup-test.rmdoc
```

### 4. Remove the program

```sh
ssh root@10.11.99.1 'rm /home/root/inktocloud'
```

### 5. Restore

1. Rename the original notebook on the tablet to `Backup original`. This makes the two easy to tell apart.
2. Open `http://10.11.99.1` on your computer. If it does not load, turn on the USB web interface in the tablet's storage settings.
3. Upload `dist/backup-test.rmdoc`.

The test passes if:

- [ ] A second notebook appears, and the original is still there
- [ ] The strokes look the same
- [ ] A stroke in the restored notebook can be erased
- [ ] Erasing it does not change the original

### 6. Upload over Wi-Fi

This part sends the notebook from the tablet to your Google Drive. Install the [receiver](../setup/2-google-drive.md) first.

1. Check that the tablet is connected to Wi-Fi.
2. Build and copy the program again, as in steps 1 and 2.
3. In Apps Script, run `setup`. It allows one tablet to connect during the next 30 minutes.
4. Connect the tablet and paste the web app URL when asked:

   ```sh
   ssh -t root@10.11.99.1 /home/root/inktocloud connect
   ```

5. Upload the notebook:

   ```sh
   ssh root@10.11.99.1 '/home/root/inktocloud run --only "Backup test"'
   ```

The test passes if:

- [ ] The notebook appears in Drive, under `InkToCloud/Editable`, in the same folder as on the tablet
- [ ] After adding a stroke and running the command again, there is still one file
- [ ] The file downloaded from Drive restores as in step 5

To undo everything, run `disconnectTablet` in Apps Script and remove the program and its files:

```sh
ssh root@10.11.99.1 'rm -r /home/root/inktocloud /home/root/.config/inktocloud /home/root/.local/share/inktocloud'
```

### Results

Export and restore:

| Date | Model | System | Restored | Editable | Peak memory |
|---|---|---|---|---|---|
| 2026-12-29 | Paper Pro | 3.29.1.0 | Yes | Yes | 4.6 MB (one page) |

Upload over Wi-Fi:

| Date | Model | System | Uploaded | Restored from Drive | Time | Peak memory |
|---|---|---|---|---|---|---|
| 2026-12-29 | Paper Pro | 3.29.1.0 | Yes | Yes, and editable | 3.2 s | 13.1 MB (9.5 KB notebook) |

## Compare battery use

Turn on [automatic backups](../setup/4-first-backup.md) at least once first. Run these commands on the tablet, after `ssh root@10.11.99.1`.

Battery use depends on how much you write, so compare days with similar use. Do not charge during a measurement if you can avoid it.

1. For two days, record battery use without backups:

   ```sh
   /home/root/inktocloud schedule --until-restart --baseline
   ```

2. For two more days, record it with backups:

   ```sh
   /home/root/inktocloud schedule --until-restart --measure
   ```

3. Compare:

   ```sh
   /home/root/inktocloud measurements
   ```

The goal is at most 2 more points per day, less than 64 MB of memory and no visible pen delay. If the tablet restarts, run the same command again; earlier measurements are kept.

## Read the log of automatic runs

```sh
journalctl --unit inktocloud --lines 50 --no-pager
```

The log contains short document IDs, not names.
