# Flag Your Changes, step step-3
TENET: Many More Much Smaller Steps

3. Wire the code behind the flag, defaulting to OFF. The new path is
   deployed but inert — integrated on main, buildable by the team,
   but no behavior changes until explicitly enabled. Both flag states
   need coverage: the same test exercised with the flag on and off,
   with assertions appropriate to each state — the OFF path proves
   prod safety, the ON path proves the new behavior is correct.
