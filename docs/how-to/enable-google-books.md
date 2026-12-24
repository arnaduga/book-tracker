# Enable the Google Books source

Goal: let the ISBN lookup also query Google Books. Without a key the lookup still works with BnF and Open Library;
Google Books is skipped because anonymous requests have a zero quota.

## Prerequisites

- A Google account and a project in the [Google Cloud console](https://console.cloud.google.com/).
- Access to the application's `.env` (local) or Kubernetes Secret (cluster).

## Steps

1. In the Google Cloud console, open **APIs & Services > Library**, search for **Books API** and enable it for your
   project.
2. Open **APIs & Services > Credentials** and choose **Create credentials > API key**.
3. Edit the new key and, under **API restrictions**, restrict it to **Books API** only.
   Do not use an application restriction by IP or referrer: the requests come from your server, whose address may
   change.
4. Store the key where the application reads it:

   - Locally, in `.env`:

     ```sh
     GOOGLE_BOOKS_API_KEY=<your key>
     ```

   - In the cluster, in the Secret:

     ```sh
     kubectl -n book-tracker create secret generic book-tracker \
       --from-literal=GOOGLE_BOOKS_API_KEY='<your key>' \
       --dry-run=client -o yaml | kubectl apply -f -
     ```

     If the Secret already holds other keys, add this one to the same Secret instead of replacing it, then restart the
     pod (`kubectl -n book-tracker rollout restart deployment/book-tracker`).

5. Restart the application (`make run` again, or the rollout above).

## Check that it works

Open **Library > Create a new book**, type the ISBN `9782070612758` and press **Look up**. The result message lists the
sources that answered; Google Books should appear next to the BnF.

## Notes

- Never paste the key in a chat, an issue or a commit. `.env` is ignored by git.
- The application also accepts the variable name `BT_GOOGLE_BOOKS_API_KEY`.
- If Google answers with an error or does not answer within 8 seconds, the lookup keeps the other sources' results and
  writes the reason in the server log (`lookup google <isbn>: ...`); the reader sees nothing wrong.

See also: [Metadata sources explained](../explanation/metadata-sources.md), [Configuration](../reference/configuration.md).
