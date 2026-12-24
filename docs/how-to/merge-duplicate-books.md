# Merge duplicate books

Goal: two catalog entries describe the same book (for example one created by hand and one from an ISBN lookup); keep
one and move every reader's reads onto it.

You need the **administrator** role ([how to get it](make-someone-administrator.md)).

## Steps

1. Open **Administration**. In the **Catalog books** card, search for the title so that both entries are listed.
   Selections are remembered across searches, so you can also search for each one separately.
2. Tick the box of the **two** entries. The **Merge the 2 selected books** button stays disabled until exactly two are
   ticked; the other boxes are disabled once two are selected.
3. Press **Merge the 2 selected books**.
4. In the dialog, choose the book to **keep**. Nothing is preselected, and the **Merge** button stays disabled until you
   choose: the other book is deleted for good.
5. Read the sentence that appears ("Reads of A move to B, then A is deleted") and press **Merge**.

## What happens

- Every read of the deleted book now points to the kept book, whoever owns it.
- If the kept book has no cover, it takes the other one's cover.
- Fields of the deleted sheet (title, ISBN, description…) are **not** copied. Edit the kept sheet first if the deleted one
  holds better data.

## Delete a book instead

A book that nobody has read can be removed with **Delete book** on its row. The button is disabled for books that
have reads: merge them into another book instead.
