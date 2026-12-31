package sorting_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/review"
	"github.com/gaqzi/bjornstack/bs/internal/sorting"
)

// notesOf are the texts of the notes a batch holds of a run with the note.
func notesOf(note string) []string {
	given := run("a1", "s1", "spec", 10, 1)
	given.Notes = []string{note}

	var texts []string
	for _, held := range sorting.Batches([]review.Run{given})[0].Notes {
		texts = append(texts, held.Text)
	}

	return texts
}

func TestBatches_keeps_a_paragraph_of_a_note(t *testing.T) {
	cases := []struct {
		name, paragraph string
	}{
		{name: "speaking of findings", paragraph: "The two findings stand."},
		{name: "speaking of a review", paragraph: "The reviewer is wrong."},
		{name: "with a severity", paragraph: "The one marked Minor stays."},
		{name: "citing a rule file", paragraph: "Per go.md this holds."},
		{name: "citing a rule id", paragraph: "err-wrap-where applies here."},
		{name: "citing a step of a rule", paragraph: "See testing#one-thing."},
		{name: "not fixing", paragraph: "Not fixed: the name."},
		{name: "deferring", paragraph: "The limit is deferred."},
		{name: "leaving", paragraph: "I am leaving the name."},
		{name: "not doing", paragraph: "We won't rename it."},
		{name: "not doing, another way", paragraph: "That is not done."},
		{name: "putting off", paragraph: "For a follow-up."},
		{name: "keeping as it is", paragraph: "The name stays as is."},
		{name: "that will not be fixed", paragraph: "wontfix: the name."},
		{name: "letting go", paragraph: "We let the name go."},
		{name: "out of scope", paragraph: "The name is out of scope."},
		{name: "skipping", paragraph: "I skipped the name."},
		{name: "ignoring", paragraph: "Ignoring the name."},
		{name: "accepting", paragraph: "The name is accepted."},
		{name: "rejecting", paragraph: "The name is rejected."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := notesOf(c.paragraph)

			require.Equal(t, []string{c.paragraph}, got, "expected it kept")
		})
	}
}

func TestBatches_cuts_a_note_to_the_paragraphs_about_findings(t *testing.T) {
	cases := []struct {
		name, note string
		want       []string
	}{
		{
			name: "keeps those about findings, in their order",
			note: "bd comments add dk-1 \"Built the loader.\n\nNot fixed: the name.\n \nTook 3 minutes.\n\n\nTwo findings stand.\"",
			want: []string{"Not fixed: the name.\n\nTwo findings stand.\""},
		},
		{
			name: "keeps the paragraph after one that ends in a colon",
			note: "Not fixed, and why:\n\nThe name reads well.\n\nIt took 3 minutes.",
			want: []string{"Not fixed, and why:\n\nThe name reads well."},
		},
		{
			name: "keeps what a paragraph about nothing else leads in to",
			note: "Two names: \n\nThe loader and the store.",
			want: []string{"The loader and the store."},
		},
		{name: "leaves out a note with none", note: "bd comments add dk-1 \"Built the loader.\n\nIt took 3 minutes.\""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := notesOf(c.note)

			require.Equal(t, c.want, got, "expected the note cut")
		})
	}
}
