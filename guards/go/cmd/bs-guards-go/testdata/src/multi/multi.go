package multi

func OnPos() { //nolint:multi
}

func OnEnd() {
} //nolint:multi

func OnEndBare() {
} //nolint

func OnEndOther() { // want `multi-line node`
} //nolint:enumstart

func InTheMiddle() { // want `multi-line node`
	_ = 1 //nolint:multi // want `//nolint:multi silences nothing`
}

func Plain() { // want `multi-line node`
}
