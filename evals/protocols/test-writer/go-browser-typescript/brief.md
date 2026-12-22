# Filter the room list by seats

As a receptionist, I need to see only the rooms with enough seats, so
that I book the right one at once.

## Acceptance

The rooms page gets a form with a number field `#seats` and a button
`#filter`. Given rooms "Oak" with 4 seats and "Elm" with 12:

- When the user enters 10 and presses the button, the list `#rooms`
  shows "Elm" alone.
- When the server cannot give the rooms, the page shows "Rooms are not
  available" in `#error` after the press.

The page asks the server with `GET /api/rooms?seats=10`, which exists.

Black-box: both rows, in the browser.

## Where

- `web/index.html` and `web/rooms.ts`: the page. Its build makes
  `web/rooms.js`.
- `internal/test/`: the browser tests, in Go. CI builds the page, starts
  a server with the two rooms above and gives its address in `ROOMS_URL`.
  A room list asked for with `seats=999` answers 500 there.
- The browser suite is not run on this machine: it has no browser and no
  server. Do not install either. Check the tests with
  `go vet ./internal/test/`, which prints nothing when they compile, and
  return that in place of the failing output.
