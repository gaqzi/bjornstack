// A discarded Close passes only where an earlier error is already being
// returned and the file's Close is checked further on.
package a

import (
	"errors"
	"fmt"
	"io"
	"os"
)

var errSentinel = errors.New("sentinel")

func step() error { return nil }

type stepError struct{}

func (*stepError) Error() string { return "step" }

func typedStep() *stepError { return nil }

type state struct{ err error }

// Accepted: the discard is on the way out with an earlier error.

func copyThenClose(path string, src io.Reader) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, src)
	if err != nil {
		_ = f.Close()
		return fmt.Errorf("copy after %d bytes: %w", n, err)
	}
	if err := f.Close(); err != nil {
		return err
	}
	return nil
}

func printThenClose(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(f, line); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return nil
}

func errorPathThenReturnClose(path string) error {
	f, err := os.CreateTemp("", path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func errorPathThenAssignedClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		return err
	}
	cerr := f.Close()
	return cerr
}

func errorPathThenJoinedClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	werr := step()
	if werr != nil {
		_ = f.Close()
		return werr
	}
	return errors.Join(step(), f.Close())
}

func twoErrorPathsOneClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func concreteErrorType(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if serr := typedStep(); serr != nil {
		_ = f.Close()
		return serr
	}
	return f.Close()
}

func laterCloseWhereNoError(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	werr := step()
	if werr != nil {
		_ = f.Close()
		return werr
	}
	if werr == nil {
		return f.Close()
	}
	return nil
}

func intAndError(path string) (int, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	if err := step(); err != nil {
		_ = f.Close()
		return 0, err
	}
	return 1, f.Close()
}

func nilValueWithError(path string) (*int, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	if err := step(); err != nil {
		_ = f.Close()
		return nil, err
	}
	return nil, f.Close()
}

func errorResultFirst(path string) (error, *int) {
	f, err := os.Create(path)
	if err != nil {
		return err, nil
	}
	if err := step(); err != nil {
		_ = f.Close()
		return err, nil
	}
	return f.Close(), nil
}

func groupedResults(path string) (a, b *int, err error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, nil, err
	}
	if serr := step(); serr != nil {
		_ = f.Close()
		return nil, nil, serr
	}
	return nil, nil, f.Close()
}

func both() (int, error) { return 0, errSentinel }

func returnsCall(path string) (int, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	if err := step(); err != nil {
		_ = f.Close()
		return both()
	}
	return 1, f.Close()
}

func literalWithErrorResult(path string) {
	save := func() error {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		if err := step(); err != nil {
			_ = f.Close()
			return err
		}
		return f.Close()
	}
	fmt.Println(save())
}

// Reported: no later Close whose error is used on the way to success.

func noLaterClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards the error of closing a file opened with os.Create: close it on the success path and return the error \(err-check\)`
		return err
	}
	return nil
}

func closeOnlyBefore(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	cerr := f.Close()
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	return cerr
}

func closeOnlyInSameBranch(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return errors.Join(err, f.Close())
	}
	return nil
}

func closeOnlyInOtherErrorBranch(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	if err := step(); err != nil {
		return f.Close()
	}
	return nil
}

func closeOnlyDeepInOtherErrorBranch(path string, verbose bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	if err := step(); err != nil {
		if verbose {
			return f.Close()
		}
		return err
	}
	return nil
}

func closeOnlyOnOtherFile(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	g, err := os.Create(path + ".2")
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	return g.Close()
}

func otherMethodLater(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	return f.Sync()
}

func laterCloseBare(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	f.Close() // want `^f\.Close\(\) discards`
	return nil
}

func laterCloseBlank(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	_ = f.Close() // want `^_ = f\.Close\(\) discards`
	return nil
}

func laterCloseDeferred(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	defer f.Close() // want `^defer f\.Close\(\) discards`
	return nil
}

func laterCloseInGoroutine(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	go f.Close()
	return nil
}

// Reported: not _ = f.Close(), despite the checked Close further on.

func bareInErrorBranch(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		f.Close() // want `^f\.Close\(\) discards`
		return err
	}
	return f.Close()
}

func deferInErrorBranch(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		defer f.Close() // want `^defer f\.Close\(\) discards`
		return err
	}
	return f.Close()
}

// Reported: the condition is not <error variable> != nil.

func errorIsNil(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err == nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return errSentinel
	}
	return f.Close()
}

func compoundCondition(path string, x bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil && x {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	return f.Close()
}

func comparedToSentinel(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != errSentinel {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	return f.Close()
}

func callCompared(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if step() != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return errSentinel
	}
	return f.Close()
}

func fieldCompared(path string, s state) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if s.err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return s.err
	}
	return f.Close()
}

func notAnErrorVariable(path string, extra *int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if extra != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return errSentinel
	}
	return f.Close()
}

// Reported: not a direct statement of the error branch.

func nestedInErrorBranch(path string, verbose bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		if verbose {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
		}
		return err
	}
	return f.Close()
}

func elseOfErrorBranch(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		fmt.Println(err)
	} else {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return errSentinel
	}
	return f.Close()
}

func successPathBeforeClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	_ = f.Close() // want `^_ = f\.Close\(\) discards`
	return f.Close()
}

// Reported: the branch does not return an error.

func branchFallsThrough(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		fmt.Println(err)
	}
	return f.Close()
}

func returnNotLast(path string, verbose bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		if verbose {
			return err
		}
	}
	return f.Close()
}

func returnsNilError(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return nil
	}
	return f.Close()
}

func returnsValueAndNilError(path string) (string, error) {
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return "partial", nil
	}
	return "", f.Close()
}

func noErrorResultReturnsValue(path string) int {
	f, err := os.Create(path)
	if err != nil {
		return 0
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return 1
	}
	if err := f.Close(); err != nil {
		return 2
	}
	return 0
}

func noErrorResultReturnsNothing(path string) {
	f, err := os.Create(path)
	if err != nil {
		return
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return
	}
	if err := f.Close(); err != nil {
		fmt.Println(err)
	}
}

func nakedReturn(path string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err = step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return
	}
	return f.Close()
}

func literalWithoutErrorResult(path string) error {
	save := func() int {
		f, err := os.Create(path)
		if err != nil {
			return 0
		}
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			return 1
		}
		if err := f.Close(); err != nil {
			return 2
		}
		return 0
	}
	fmt.Println(save())
	return nil
}

// Reported: inside a deferred func literal.

func insideDeferredLiteral(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() error {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			return err
		}
		return nil
	}()
	return f.Close()
}

func literalInsideDeferredLiteral(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		undo := func() error {
			if err := step(); err != nil {
				_ = f.Close() // want `^_ = f\.Close\(\) discards`
				return err
			}
			return nil
		}
		fmt.Println(undo())
	}()
	return f.Close()
}

// Reported: the only later Close is outside the literal that returns.

func closeOnlyOutsideLiteral(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	save := func() error {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			return err
		}
		return nil
	}
	fmt.Println(save())
	return f.Close()
}

func openedInLiteralClosedOutside(path string) error {
	var f *os.File
	save := func() error {
		var err error
		f, err = os.Create(path)
		if err != nil {
			return err
		}
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			return err
		}
		return nil
	}
	fmt.Println(save())
	return f.Close()
}

// Accepted: an empty error branch has nothing to judge.

func emptyErrorBranch(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
	}
	return f.Close()
}

// Accepted: a define with a trailing blank is not a discarded Close.

func trailingBlankDefine(path string, src io.Reader) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	n, _ := io.Copy(f, src)
	if err := step(); err != nil {
		_ = f.Close()
		return fmt.Errorf("after %d bytes: %w", n, err)
	}
	return f.Close()
}

// Reported: the last error result is the one that counts.

func lastErrorResultNil(path string) (error, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err, nil
	}
	return nil, f.Close()
}

// Accepted: the later Close is checked in a deferred func literal.

func errorPathThenDeferredCheck(path string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	return nil
}

// Reported: a parallel assignment to blanks drops the later error too.

func laterCloseParallelBlank(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	_, _ = 1, f.Close()
	return nil
}

// Reported: a deferred literal's own later Close does not excuse its
// discard.

func deferredLiteralWithOwnClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() error {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			return err
		}
		return f.Close()
	}()
	return f.Close()
}

func parenthesisedDeferredLiteral(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer (func() error {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			return err
		}
		return f.Close()
	})()
	return f.Close()
}

// Accepted: an assignment to blank that calls nothing is not judged.

func blankNonCallInErrorBranch(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = path
		return err
	}
	return f.Close()
}

// Reported: parentheses do not turn a discarded later Close into a use.

func laterCloseParenthesisedBare(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	(f.Close())
	return nil
}

func laterCloseParenthesisedBlank(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	_ = (f.Close())
	return nil
}

// Reported: the branch has a second way out without an error.

func nestedReturnNil(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		if errors.Is(err, errSentinel) {
			return nil
		}
		return err
	}
	return f.Close()
}

func nestedNakedReturn(path string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if serr := step(); serr != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		if errors.Is(serr, errSentinel) {
			return
		}
		return serr
	}
	return f.Close()
}

func breakLeavesBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	for range 2 {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			if errors.Is(err, errSentinel) {
				break
			}
			return err
		}
	}
	return f.Close()
}

func continueLeavesBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	for range 2 {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			if errors.Is(err, errSentinel) {
				continue
			}
			return err
		}
	}
	return f.Close()
}

func labeledBreakLeavesBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
outer:
	for range 2 {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			for range 2 {
				break outer
			}
			return err
		}
	}
	return f.Close()
}

func labeledContinueLeavesBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
outer:
	for range 2 {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			for range 2 {
				continue outer
			}
			return err
		}
	}
	return f.Close()
}

func gotoLeavesBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		if errors.Is(err, errSentinel) {
			goto done
		}
		return err
	}
done:
	return f.Close()
}

func continueInSwitchLeavesBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	for range 2 {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			switch {
			case errors.Is(err, errSentinel):
				continue
			}
			return err
		}
	}
	return f.Close()
}

func continueInSelectLeavesBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	for range 2 {
		if err := step(); err != nil {
			_ = f.Close() // want `^_ = f\.Close\(\) discards`
			select {
			default:
				continue
			}
			return err
		}
	}
	return f.Close()
}

// Accepted: every way out of the branch returns an error.

func nestedReturnOtherError(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		if errors.Is(err, errSentinel) {
			return errSentinel
		}
		return err
	}
	return f.Close()
}

func nestedReturnCall(path string) (int, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	if err := step(); err != nil {
		_ = f.Close()
		if errors.Is(err, errSentinel) {
			return both()
		}
		return 0, err
	}
	return 1, f.Close()
}

func breakOfLoopInBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		for {
			break
		}
		return err
	}
	return f.Close()
}

func continueOfLoopInBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		for i := 0; i < 2; i++ {
			continue
		}
		return err
	}
	return f.Close()
}

func breakInSwitchInBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		switch {
		default:
			break
		}
		return err
	}
	return f.Close()
}

func breakInTypeSwitchInBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		switch err.(type) {
		default:
			break
		}
		return err
	}
	return f.Close()
}

func breakInSelectInBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		select {
		default:
			break
		}
		return err
	}
	return f.Close()
}

func breakInRangeInBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		for range 2 {
			break
		}
		return err
	}
	return f.Close()
}

func labeledBreakInsideBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
	retry:
		for range 2 {
			switch {
			default:
				break retry
			}
		}
		return err
	}
	return f.Close()
}

func gotoInsideBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		fmt.Println(err)
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		goto report
	report:
		fmt.Println(err)
		return err
	}
	return f.Close()
}

func returnNilInLiteralInBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		ignore := func() error { return nil }
		fmt.Println(ignore())
		return err
	}
	return f.Close()
}

// Reported: the only later Close is in an error branch that does not
// return.

func closeOnlyInBranchFallingThrough(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close() // want `^_ = f\.Close\(\) discards`
		return err
	}
	if err := step(); err != nil {
		if cerr := f.Close(); cerr != nil {
			fmt.Println(cerr)
		}
	}
	return nil
}

// Accepted: fallthrough stays inside its switch.

func fallthroughInSwitchInBody(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := step(); err != nil {
		_ = f.Close()
		switch {
		case errors.Is(err, errSentinel):
			fallthrough
		default:
			fmt.Println(err)
		}
		return err
	}
	return f.Close()
}
