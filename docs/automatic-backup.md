# Automatic backup trial

This trial backs up the whole library and then repeats every 15 minutes while the tablet is awake. It lasts **until the tablet restarts**. Nothing is installed permanently.

> [!WARNING]
> In development. Steps 1 and 2 have started on one Paper Pro with system version 3.29.1.0. The battery comparison is not finished. See [what has been tested](testing.md).

## Before you start

- Complete the [proof of concept](proof-of-concept.md), including step 6. The tablet must be connected to your receiver.
- Back up the tablet with reManager.
- Check that your Google account has enough free space for your library.
- Build and copy the new version, as in steps 1 and 2 of the proof of concept.

The commands below run on the tablet. Open a session first:

```sh
ssh root@10.11.99.1
```

## 1. Back up everything once

Plug in the tablet, then:

```sh
/home/root/inktocloud run
```

Run it again. The second time, every document should be "Up to date".

## 2. Turn on automatic backups

```sh
/home/root/inktocloud schedule --until-restart --measure
```

Before starting, the program checks that the system keeps your notes read-only for it and limits its memory. If it cannot confirm both, it turns nothing on and explains why.

Write a few strokes in a notebook, close it and wait 20 minutes with the tablet awake. Then:

```sh
/home/root/inktocloud status
```

An automatic run is skipped if:

- the battery is below 30% and not charging
- there is no Wi-Fi
- several runs in a row have failed; the wait then grows up to 6 hours

It leaves for later the notebooks edited in the last 2 minutes and, on battery, documents over 10 MB.

## 3. Compare battery use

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

## Problems

See what the last runs reported:

```sh
journalctl --unit inktocloud --lines 50 --no-pager
```

This log contains short document IDs, not names.

## Stop

Restart the tablet, or run:

```sh
/home/root/inktocloud unschedule
```

To remove everything:

```sh
/home/root/inktocloud disconnect
rm -r /home/root/inktocloud /home/root/.local/share/inktocloud
```

Your backups stay in Drive. Also run `disconnectTablet` in Apps Script.
