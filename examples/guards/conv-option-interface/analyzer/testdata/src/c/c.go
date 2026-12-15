package c

// Settings is exported so other packages can define options.
type Settings struct{ Retries int }

// Option changes Settings.
type Option interface{ Apply(*Settings) }
