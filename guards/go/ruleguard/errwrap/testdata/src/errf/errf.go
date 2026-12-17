package errf

import (
	"errors"
	"fmt"
)

const namedTwoW = "a: %w b: %w"
const namedMiddleW = "load %w: more"
const namedFailed = "failed to load"

var msg = "x"

func format(s string) string { return s }

func oneW(e1, e2 error) {
	_ = fmt.Errorf("a: %w b: %w", e1, e2) // want `b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v \(go.md err-wrap-verb\)`
	_ = fmt.Errorf(`a: %w b: %w`, e1, e2) // want `b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v \(go.md err-wrap-verb\)`
	_ = fmt.Errorf("a: %v b: %w", e1, e2)
	_ = fmt.Errorf(namedTwoW, e1, e2)
	_ = fmt.Errorf("a: %w"+" b: %w", e1, e2) // want `b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v \(go.md err-wrap-verb\)`
	_ = fmt.Errorf("a: %v"+" b: %w", e1, e2)
	_ = fmt.Errorf(("a: %w b: %w"), e1, e2) // want `b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v \(go.md err-wrap-verb\)`
	_ = fmt.Errorf("a: %w"+msg+" b: %w", e1, e2)
	_ = fmt.Errorf("a: %w b: %w x", e1, e2)    // want `b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v \(go.md err-wrap-verb\)`
	_ = fmt.Errorf("failed to: %w %w", e1, e2) // want `b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v \(go.md err-wrap-verb\)`
}

func wPosition(e error) {
	_ = fmt.Errorf("load %w: more", e) // want `b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel \(go.md err-wrap-where\)`
	_ = fmt.Errorf(`load %w tail`, e)  // want `b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel \(go.md err-wrap-where\)`
	_ = fmt.Errorf("load: %w", e)
	_ = fmt.Errorf(`load: %w`, e)
	_ = fmt.Errorf("%w: sentinel", e)
	_ = fmt.Errorf("no verb: %v", e)
	_ = fmt.Errorf(namedMiddleW, e)
	_ = fmt.Errorf("load %w"+": more", e) // want `b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel \(go.md err-wrap-where\)`
	_ = fmt.Errorf("load: "+"%w", e)
	_ = fmt.Errorf("%w"+": sentinel", e)
	_ = fmt.Errorf(`%w: sentinel`, e)   // want `b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel \(go.md err-wrap-where\)`
	_ = fmt.Errorf(("load: %w"), e)     // want `b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel \(go.md err-wrap-where\)`
	_ = fmt.Errorf(("%w: sentinel"), e) // want `b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel \(go.md err-wrap-where\)`
	_ = fmt.Errorf("load %w"+msg, e)
	_ = fmt.Errorf(msg+": %w", e)
	_ = fmt.Errorf(fmt.Sprintf("load %w: more", msg), e)
	_ = fmt.Errorf(format("load %w: more"), e)
	_ = fmt.Errorf("failed to %w: x", e) // want `b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel \(go.md err-wrap-where\)`
}

func noFailedTo(e error) {
	_ = fmt.Errorf("failed to load: %w", e) // want `b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" \(go.md err-wrap-where\)`
	_ = errors.New("could not parse")       // want `b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" \(go.md err-wrap-where\)`
	_ = errors.New("Unable To connect")     // want `b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" \(go.md err-wrap-where\)`
	_ = errors.New(`couldn't open`)         // want `b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" \(go.md err-wrap-where\)`
	_ = errors.New("parse config")
	_ = errors.New("unfailed to start")
	_ = fmt.Errorf("load config: %w", e)
	_ = errors.New(namedFailed)
	_ = errors.New("failed " + "to load")
	_ = errors.New("failed to " + "load")      // want `b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" \(go.md err-wrap-where\)`
	_ = fmt.Errorf("failed to "+"load: %w", e) // want `b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" \(go.md err-wrap-where\)`
	_ = errors.New(("failed to load"))         // want `b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" \(go.md err-wrap-where\)`
	_ = errors.New("could not " + msg)
	_ = errors.New("could not " + msg + ": more")
	_ = fmt.Errorf("could not "+msg+": %w", e)
	_ = errors.New(fmt.Sprintf("failed to %s", msg))
	_ = errors.New(format("failed to load"))
}
