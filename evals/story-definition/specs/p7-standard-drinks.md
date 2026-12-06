Provisional: agent-drafted, not owner-approved

---

I keep small single-purpose HTML tools in one repository. I want a new one for drinks: when I put together a menu of mixed drinks, I want to compare how much alcohol is in each drink, and in the whole menu, such as a tasting or the drinks someone has over an evening.

What exists today:

- The repository holds one tool, a water-temperature calculator. Each tool is one folder, copied to a web server as it is.
- The repository has a written rules file. It says: HTML, CSS and JavaScript as the browser runs them, with no framework and no build step; a tool never imports from outside its own folder, so small things are copied, not shared; logic lives in modules that never touch the page or storage, and is tested in Node; the page is built from web components and tested in a real browser with Playwright, only where the interaction is worth it.
- script/test runs the Node tests, then the browser tests. script/server serves the repository at http://localhost:8000/.
- There is no server. A tool keeps its data in the browser.

What I want:

1. I can enter the liquids I pour, each with its alcohol percentage. Some, like lime juice or soda water, have none.
2. I can make a drink from liquids, with how many millilitres of each.
3. Some drinks are one thing poured, like a large beer.
4. I can put drinks together in a named list, with how many of each, such as a menu, for example a tasting or one evening.
5. For each drink and each list I see the volume, the alcohol percentage, the millilitres of alcohol and the number of standard drinks.
6. For a list I also see roughly how long until the alcohol has left the body.
7. Countries define a standard drink differently.
8. What I enter is still there the next time I open the tool, so the catalogue builds up over time.
9. I can move my catalogue to another browser.
10. The tool is useful the first time I open it, before I have entered anything.
11. I can fix a mistake in a drink or a list without making it again.
