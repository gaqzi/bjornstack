Provisional: agent-drafted, not owner-approved

# Stand-in owner: standard drinks

The owner's real tool, ~/workspace/tools/standard-drinks (bs-s8z).
Every fact below is taken from that repo's beads; its source is in
brackets and is stripped from standin.txt. No Claude Code session of
the tool was found to mine: its commits point to claude.ai web
sessions. The ruling gives the purpose, comparing drinks when making
a menu; the beads say a tasting or an evening. The owner ruled that
a tasting and an evening are examples of a menu.

The text of ../standin-base.md, then:

Facts you know as the owner:

- A standard drink is 12 g of alcohol, as in Sweden. Others use other sizes: UK 8 g; Australia, New Zealand and Ireland 10 g; US 14 g. I want to set it, with those figures explained next to the setting. [t-9f2 design, UI]
- Grams of alcohol are millilitres of alcohol times 0.789. [t-9f2 design, alcohol.js]
- The time until the alcohol has left the body is a rough estimate: one standard drink an hour, shown as an estimate for an average person. No weight, no sex, no blood alcohol. [t-9f2 notes, "Sober estimate"]
- A drink is made of liquids only. A drink is never part of another drink. A large beer is a drink with one liquid. [t-9f2 notes, first bullet; t-9f2 design, Drink]
- When I change a liquid's percentage, every drink and list that uses it shows the new figures. [t-9f2 design, "Updating a liquid's %"]
- The exported file must be readable, and fixable by hand, without a program. [t-9f2 notes, "Rejected uuids"]
- A file to import where a drink names a liquid that is not in the file, or a list names a missing drink, is refused, and the message names what is missing. [t-9f2 design, UI; t-9f2 acceptance]
- Removing a liquid that a drink uses is refused, and the message names the drinks. Same for a drink a list uses. Renaming carries to everything that uses the name. [t-9f2 design, "Upward contract"]
- Names are unique among liquids, among drinks and among lists. Case and surrounding spaces do not make a new name. [t-9f2 design, Entities]
- Starter liquids, at the strength sold in Sweden: gin 40, vodka 40, whisky 40, Campari 25, sweet vermouth 15, dry vermouth 18, lager 5, light white wine 11, white wine 12.5, red wine 13.5, full-bodied red 14.5, sparkling wine 12, port 20, soda water 0, lime juice 0. [t-9f2 design, seed; t-9f2.5 notes, Campari corrected from 23 to 25]
- When something I click is refused, the message shows next to what I clicked, not at the bottom of the page. [t-xsc description]
- Fixing a mistake: take a liquid out of a drink or a drink out of a list, rename or remove a drink or a list, and change an amount or a quantity in place in the table. [t-09o description; t-0nd; t-vmc]
- One change I make is saved once. [t-bv4 design, "One user action = one save"]
- I compare by reading each drink's figures in the drinks table and each list's totals in the lists table. [t-9f2 design, UI; inferred, no source says more about comparing]
