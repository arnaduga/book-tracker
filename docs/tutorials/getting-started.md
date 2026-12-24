# Getting started: log your first book

In this tutorial you will run Book tracker on your own computer, create a book, record that you read it, and look at
your statistics. It takes about ten minutes and needs no account on any other service.

You will learn how the main pieces fit together: the catalog, your reads, and the statistics.

## Before you begin

You need:

- [Go](https://go.dev/dl/) 1.25 or newer (the project fetches the exact toolchain it needs).
- [Node.js](https://nodejs.org/) (a recent version), only to run the front-end tests at the end.
- A terminal and a web browser.

## 1. Get the code and prepare the settings

From the project folder, create your local settings file:

```sh
cp .env.example .env
```

`.env` is ignored by git, so it is the right place for settings that are yours alone.

Open `.env` and add this line at the end. It turns on a passwordless **development login**, which is meant for
learning and local testing:

```sh
BT_DEV_LOGIN=1
```

Leave the other lines empty. The identity provider (pocket-id) and the Google Books key are optional and are covered
in the [how-to guides](../README.md#how-to-guides).

## 2. Start the application

```sh
make run
```

The first start downloads the Go dependencies, then prints a line such as `listening on :8080`. Your data is stored
in the `data/` folder of the project.

Open <http://localhost:8080> in your browser. You see the sign-in page with a **Development user** field.

> The labels in this tutorial are the English ones. If your browser is set to French the interface is in French; switch
> it later in **Settings**, or follow the French labels (*Bibliothèque*, *Mes lectures*, *Statistiques*…).

## 3. Sign in

Keep the suggested name `alice` and press **Sign in**. The user is created the first time a name is used.

You land on **My reads**. It is empty: you have not logged anything yet.

## 4. Create a book

1. In the menu, open **Library**. The catalog is empty too.
2. Press **Create a new book**.
3. Type a title, for example `Dune`, and an author, `Frank Herbert`. Add `600` as the number of pages.
4. Press **Create the book**.

You are taken to the book sheet. The book now belongs to the shared catalog: every reader of this installation can
find it and edit its sheet.

> Pages matter later: reading pace is computed from them. A book without a page count is left out of page statistics.

## 5. Record a reading

1. On the book sheet, press **Add a read**.
2. Choose a start date three weeks ago and leave the end date empty: you are still reading it.
3. Press **Add this read**. You land on **My reads**, where *Dune* is listed under **Reading now**.
4. Press **Finish today**. The book moves to **Finished** and shows the duration and the pace in pages per day.

Dates are never locked. Press **Edit dates** and change the start date to see the duration and the pace update.
This is on purpose: people often fill in a day or two late.

## 6. Look at your statistics

Open **Statistics**. You see the number of books and pages, your pace, the average time per book, and charts by
month. Hover a bar, or reach it with the keyboard, to read its value. Under each chart, **View as a table** shows the
same numbers as text.

With a single book the charts are small. Create two or three more books and log reads with different dates to see
the pace chart fill up.

## 7. Meet a second reader

Open a private window (or another browser) and sign in as `bob`. In the menu, open **Readers**: alice is listed with
her counts, and you can open her reads and statistics but not change them.

Back as `alice`, open **Settings** and untick **Share my reads with other readers**. Reload bob's **Readers** page:
alice has disappeared. Tick the box again to restore it.

## 8. Run the tests

Stop the server with `Ctrl+C`, then:

```sh
make test
```

It runs the Go checks and the front-end tests. All of them should pass.

## What you have done

You started the app, created a catalog entry, logged a reading with editable dates, read your statistics and saw how
sharing works between readers.

## Where to go next

- Look books up by ISBN: [Enable Google Books](../how-to/enable-google-books.md) (BnF and Open Library already work).
- Sign in with your identity provider: [Connect pocket-id](../how-to/connect-pocket-id.md).
- Understand the design: [Architecture](../explanation/architecture.md).
