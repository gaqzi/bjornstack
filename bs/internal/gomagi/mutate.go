package gomagi

import (
	"context"

	"github.com/gaqzi/bjornstack/bs/internal/listing"
)

// Mutate is Report followed by Read: it returns the mutants of the changed
// lines of target, and the names of those whose tests did not run. It fails as
// those do, with their errors as they are, as they say what bs-mutate prints.
func Mutate(ctx context.Context, run Run, path string, target Target) ([]listing.Mutant, []string, error) {
	report, notRun, err := Report(ctx, run, path, target)
	if err != nil {
		return nil, nil, err
	}
	mutants, err := Read(report)
	if err != nil {
		return nil, nil, err
	}

	return mutants, notRun, nil
}
