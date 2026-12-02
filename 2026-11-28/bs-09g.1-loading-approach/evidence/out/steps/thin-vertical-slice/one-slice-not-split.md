# Thin Vertical Slice, step one-slice-not-split
TENET: Many More Much Smaller Steps

3. **one-slice-not-split.** Decide how the business work is cut into
   slices. A slice is one story that delivers one thing of value.
   Slice 0 (step 1) and a cut by layer (case 3) are the exceptions,
   each used only when its own condition holds. A vertical slice
   crosses every layer the feature touches; a horizontal slice is one
   layer. Ask of the whole feature, then again of each slice a case
   makes, and take the first case that fits:
   1. It has parts someone can use apart, such as kinds, cases or
      triggers: each part is its own vertical slice, the most wanted
      first.
   2. It is too large to review, and the user does it in several
      actions or it covers many of something: cut it along what the
      user does (ask, wait, receive) or by how much it covers (one
      tenant, then all).
      Each slice still crosses every layer and stops at a point the
      user can see, like a page saying it will reload when the result
      is ready.
   3. It is too large to review and no such cut is left: cut it by
      layer, behind a flag. Nothing reaches the user until the last
      of these slices lands.
   4. Otherwise it stays one slice; for the whole feature, that is
      slice 1.

   Too large to review depends on the work: about 500 changed lines
   for ordinary application code with its tests; about half that for
   code that handles money, security or concurrency; more for
   generated code or test data. When a slice mixes kinds, use the
   smallest; judge other kinds against these. Record the cut in the
   feature's design, and who made it. When the feature is split, mark
   each slice as slice 0, vertical or horizontal, and for each cut
   made because something was too large to review, say why.
   - Good: each slice crosses every layer and ends where the user sees
     something; such as refunds cut into full, partial and exchange,
     with full refunds first, or a slow report cut into asking for it
     and receiving it.
   - Bad: the CSV export of yesterday's orders split into an endpoint
     that returns an empty file and a later slice that fills it. It
     is one part and small enough to review, so it is one slice.
