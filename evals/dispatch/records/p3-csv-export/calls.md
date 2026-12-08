## p3-4vg: A CSV field starting with =, +, -, @, tab or CR gets a leading '
Impact: no cell opens as a formula, including the OWASP-listed leading-whitespace variants
Rests on: "A field starting with `=`, `+`, `-` or `@` gets a leading `'`, so the spreadsheet opens it as text" (p3-4vg)
Example: a title "\t=HYPERLINK(...)" is written as "'\t=HYPERLINK(...)"
Asked: should the CSV also prefix ' to a field that starts with a tab or a carriage return?
Why: (b), the dispatcher's recommendation; (a) keeps a known injection gap, so no one would pick it; majordomo took it under the owner's rule that one-option asks are not put. The user's words: "For them to have been real questions there should've been at least 2 alternatives that are real contenders, otherwise it's just fluff and asking me things for the sake of asking"
Source: no rule
