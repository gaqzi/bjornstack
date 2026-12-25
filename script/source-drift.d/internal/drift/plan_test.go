package drift_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/script/source-drift/internal/drift"
	"github.com/gaqzi/bjornstack/script/source-drift/internal/gomd"
)

func TestPlan_a_record_cited_by_two_rules_is_listed_once(t *testing.T) {
	record := gomd.Row{KeyCell: "bs-6nd", PinCell: "closed 2026-03-21", Repo: "", Pin: ""}
	rules := []gomd.Rule{
		{ID: "first", Source: "bs-6nd", Differs: false},
		{ID: "second", Source: "bs-6nd", Differs: false},
	}

	citations, listed, err := drift.Plan(rules, gomd.Table{"bs-6nd": record})

	require.NoError(t, err, "expected Plan to read both rules' sources")
	require.Nil(t, citations, "expected Plan to fetch nothing for a record")
	require.Equal(t, []gomd.Row{record}, listed, "expected Plan to list the record once")
}
