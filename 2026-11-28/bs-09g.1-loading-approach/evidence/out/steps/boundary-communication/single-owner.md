# Boundary Communication, step single-owner
TENET: No Shared Fate

2. **single-owner.** Assign a single owner — one unit owns the data: it decides what values
   are valid, accepts changes, and is the source of truth.
   - When ownership is obvious (one unit validates and changes the data,
     others only read): assign it.
   - When both units validate the data: check whether they enforce
     different rules — if so, they own different data that shares a name,
     and each gets its own version with conversion when data crosses
     between them. The pricing service says prices can't be negative; the
     admin service allows negative overrides — they own different data
     called "price."
   - When the rules genuinely overlap: present the finding — these units
     enforce identical rules on the same data and likely belong in one
     package.
