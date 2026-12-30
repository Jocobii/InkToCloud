# Proof of concept: export and restore one notebook

This test answers one question: can an archive built from the tablet's files be restored as an editable notebook?

It copies one program to the tablet, runs it by hand and removes it. It installs no service and sends nothing to the internet.

## Before you start

- Back up the tablet with reManager.
- Create a notebook called `Backup test` with a few pen strokes, then close it. Do not use an important notebook.
- Connect the tablet by USB and unlock it.
- Install Go 1.27 or later on your computer.

Run every command from the root of this repository. SSH asks for the tablet's password each time.

## 1. Build

For the Paper Pro, Paper Pro Move and Paper Pure:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/inktocloud ./cmd/inktocloud
```

For the reMarkable 1 and 2, use `GOARCH=arm GOARM=7` instead of `GOARCH=arm64`.

## 2. Copy the program to the tablet

```sh
ssh root@10.11.99.1 'cat > /home/root/inktocloud && chmod 700 /home/root/inktocloud' < dist/inktocloud
```

## 3. Export the notebook

```sh
ssh root@10.11.99.1 '/home/root/inktocloud export --name "Backup test"' > dist/backup-test.rmdoc
```

The summary shows the size, SHA-256 and peak memory. Check that the copy arrived complete by comparing the SHA-256:

```sh
shasum -a 256 dist/backup-test.rmdoc
```

## 4. Remove the program

```sh
ssh root@10.11.99.1 'rm /home/root/inktocloud'
```

## 5. Restore

1. Rename the original notebook on the tablet to `Backup original`. This makes the two easy to tell apart.
2. Open `http://10.11.99.1` on your computer. If it does not load, turn on the USB web interface in the tablet's storage settings.
3. Upload `dist/backup-test.rmdoc`.

The test passes if:

- [ ] A second notebook appears, and the original is still there
- [ ] The strokes look the same
- [ ] A stroke in the restored notebook can be erased
- [ ] Erasing it does not change the original

## Results

| Date | Model | System | Restored | Editable | Peak memory |
|---|---|---|---|---|---|
| 2026-12-29 | Paper Pro | 3.29.1.0 | Yes | Yes | 4.6 MB (one page) |
