package a

// FakeLedger is a shared double: it has no Build.
type FakeLedger struct{ posted []int64 }

// Post records cents.
func (f *FakeLedger) Post(cents int64) error {
	f.posted = append(f.posted, cents)
	return nil
}
