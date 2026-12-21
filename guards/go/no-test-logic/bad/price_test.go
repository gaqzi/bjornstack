package bad_test

import (
	"errors"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/no-test-logic/bad"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		name    string
		cents   int
		want    string
		wantErr bool
	}{
		{name: "whole and cents", cents: 1234, want: "12.34"},
		{name: "a negative price", cents: -1, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := bad.Format(tc.cents)

			if tc.wantErr {
				if !errors.Is(err, bad.ErrNegative) {
					t.Fatalf("expected ErrNegative, got %v", err)
				}
				return
			}
			if got != tc.want {
				t.Errorf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestFormat_AllSmallPrices(t *testing.T) {
	for cents := range 100 {
		got, err := bad.Format(cents)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case cents < 10 && got[len(got)-2] != '0':
			t.Errorf("expected a leading zero in %q", got)
		}
	}
}
