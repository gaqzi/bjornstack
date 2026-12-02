# Thin Vertical Slice, step slice-one-useful-sooner
TENET: Many More Much Smaller Steps

4. **slice-one-useful-sooner.** When step 3 splits the feature, make
   slice 1 the first thing someone can use: the most wanted part, or
   the first thing the user does in that part. It shows use, not just
   wiring, and stops at a point the user can see, even though it does
   less than was wanted.
   It lands sooner than the whole feature would, so you see what works
   before building the rest. When slice 1 is cut by layer, its
   layers are slice 1a, 1b and so on, the practical exception to one
   story per slice, and the last of them is the one that shows use.
   Later slices each add the next thing the user does, or the next part.
   - Good: slice 1 is usable and leaves the rest out; such as reports
     for three kinds of account where slice 1 covers one kind, or a
     report request that ends on a page saying it will reload when the
     report is built, before anything builds it.
   - Bad: slice 1 is only the storage for the feature, and nothing
     anyone can use. This is about the slice, not the changes inside
     it: landing the storage as its own change within a slice, or as
     a horizontal slice when step 3 cuts by layer, is still a valid
     small step.
