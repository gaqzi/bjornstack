package gomagi_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
)

func TestRead(t *testing.T) {
	cases := []struct {
		name   string
		report string
		names  string
	}{
		{
			name: "refuses a status it does not know",
			report: `{"files": {"a.go": {"source": "x := 1\n", "mutants": [
				{"mutatorName": "CHANGE_NUMBERS", "location": {"start": {"line": 1}}, "status": "Ignored"}
			]}}}`,
			names: "gomagi's report has a status this version does not know: Ignored",
		},
		{name: "refuses what is not a report", report: "", names: "read gomagi's report"},
		{
			name: "refuses a line before the first of the source",
			report: `{"files": {"a.go": {"source": "x := 1\n", "mutants": [
				{"mutatorName": "CHANGE_NUMBERS", "location": {"start": {"line": 0}}, "status": "Survived"}
			]}}}`,
			names: "gomagi's report names line 0 of a.go, which its source does not have",
		},
		{
			name: "refuses a line after the last of the source",
			report: `{"files": {"a.go": {"source": "x := 1\n", "mutants": [
				{"mutatorName": "CHANGE_NUMBERS", "location": {"start": {"line": 2}}, "status": "Survived"}
			]}}}`,
			names: "gomagi's report names line 2 of a.go, which its source does not have",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mutants, err := gomagi.Read([]byte(c.report))

			require.ErrorContains(t, err, c.names)
			require.Nil(t, mutants, "expected no mutants")
		})
	}
}
