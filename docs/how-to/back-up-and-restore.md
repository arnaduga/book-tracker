# Back up and restore the data

Goal: be able to recover the database and the covers.

Everything the application stores is in one folder (`BT_DATA_DIR`, `/data` in the cluster):

| Path | Content |
| --- | --- |
| `book-tracker.db`, `book-tracker.db-wal`, `book-tracker.db-shm` | the SQLite database (WAL mode: the three files go together) |
| `covers/` | cover images, named by content hash |

## Back up a local installation

While the application runs, use SQLite's online backup, which produces a consistent single file:

```sh
sqlite3 data/book-tracker.db ".backup 'backup-$(date +%F).db'"
cp -R data/covers "covers-backup-$(date +%F)"
```

Or stop the application and copy the whole `data/` folder.

## Download the database from the application

An administrator can download a consistent copy of the database without any shell access: open **Administration**,
section **Backup**, and press **Download the database**. The file is named `book-tracker-<date>-<time>.db`.

- It is taken while the application runs (SQLite `VACUUM INTO`), so it is a single, standalone file.
- It does **not** contain open sessions or pending sign-ins (they are removed from the copy), so restoring it signs
  everybody out. It does **not** contain the cover images: covers that were downloaded can be fetched again, covers
  that were uploaded by hand cannot, so back up the `covers/` folder as well.
- It holds e-mail addresses and every read, including those of readers who keep theirs private. Store it like a
  secret. Each download is written to the application log with the administrator's name.
- A session older than 24 hours must sign in again first (as for any administrator action), and downloads are limited
  to a few per minute.

## Back up in the cluster

The recommended way is a **Longhorn** backup of the `book-tracker-data` volume:

1. In the Longhorn UI, open the volume `book-tracker-data`.
2. Create a **recurring job** (snapshot, and backup to your backup target) so that it happens without you.
3. For a manual one, take a **snapshot** or a **backup** from the same page.

A snapshot taken while the application runs is *crash-consistent*: SQLite recovers from its write-ahead log when the
application starts again, so no committed reader data is lost.

The application image has no shell, so you cannot run `sqlite3` inside the pod. For a logical copy, scale the
deployment to zero and mount the volume in a temporary pod:

```sh
kubectl -n book-tracker scale deployment/book-tracker --replicas=0
# run a temporary pod that mounts the claim "book-tracker-data", copy /data out, then delete it
kubectl -n book-tracker scale deployment/book-tracker --replicas=1
```

## Restore

1. Stop the application (local: `Ctrl+C`; cluster: scale the deployment to 0).
2. Put the files back: replace the contents of the data folder with the backup (all three database files together, or
   the single `.db` file produced by `.backup`, with the `-wal` and `-shm` files removed), and the `covers/` folder.
   In the cluster, restore the Longhorn volume from the snapshot or backup instead.
3. Start the application again. Migrations are applied at startup and are safe to re-run.

## Test your backup

Once in a while, restore a copy into a scratch folder and start the application on another port:

```sh
BT_DATA_DIR=/path/to/restored BT_ADDR=:8099 BT_DEV_LOGIN=1 go run ./cmd/book-tracker
```

Check that your books and reads are there.
