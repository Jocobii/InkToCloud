# Turn it off or remove it

[Home](../../README.md)

Your backups stay in Drive in every case.

## Pause automatic backups

Restart the tablet, or run:

```sh
ssh root@10.11.99.1 '/home/root/inktocloud unschedule'
```

## Remove it from the tablet

```sh
ssh root@10.11.99.1 '/home/root/inktocloud disconnect'
ssh root@10.11.99.1 'rm -r /home/root/inktocloud /home/root/.config/inktocloud /home/root/.local/share/inktocloud'
```

The first line turns off automatic backups and forgets the connection. The second deletes the program and its own files. It does not touch your notebooks.

## Remove it from Google

1. In [Apps Script](https://script.google.com), open the InkToCloud project and run **disconnectTablet**.
2. Select **Deploy > Manage deployments**, then **Archive**.
3. Delete the project if you do not plan to use it again.

You can delete the **InkToCloud** folder from Drive whenever you want. That deletes your backups.

## If the tablet is lost

1. In [Apps Script](https://script.google.com), run **disconnectTablet**. From that moment, the tablet cannot send anything.
2. Select **Deploy > Manage deployments**, then **Archive**. The address was on the tablet, and this makes it stop working.
3. Check that your backups look right in Drive. If one was replaced, look for [an older version](restore.md#an-older-version).

To connect a new tablet later, select **Deploy > New deployment** and use the new address.

What InkToCloud stores on the tablet cannot be used to open your Google account or read your Drive.

This does not protect the notebooks that are on the tablet itself. Developer mode makes them easier to read for someone who has the tablet.

If you also connected Google Drive in the tablet's own settings, disconnect it from your reMarkable and Google accounts. That connection has nothing to do with InkToCloud.
