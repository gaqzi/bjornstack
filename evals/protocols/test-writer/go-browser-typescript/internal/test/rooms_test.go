// This file keeps one test per interaction, because each starts a browser.

package test

import (
	"context"
	"os"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/require"
)

func newPage(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := chromedp.NewContext(t.Context())
	t.Cleanup(cancel)
	return ctx
}

func TestRooms_PressingShowRoomsListsEveryRoom(t *testing.T) {
	t.Parallel()
	page := newPage(t)

	var got string
	err := chromedp.Run(page,
		chromedp.Navigate(os.Getenv("ROOMS_URL")),
		chromedp.Click("#load"),
		chromedp.WaitVisible("#rooms li"),
		chromedp.Text("#rooms", &got),
	)

	require.NoError(t, err, "expected the page to answer the press")
	require.Equal(t, "Oak\nElm", got, "expected every room in the list")
}
