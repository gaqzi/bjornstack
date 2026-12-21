package iface

type Listed interface { //nolint:ifaceconsumer // implemented here on purpose
	Get() string
}

type Bare interface { //nolint
	Get() string
}

type Other interface { //nolint:errcheck // want `exported interface Other is implemented by store in its own package`
	Get() string
}

type Plain interface { // want `exported interface Plain is implemented by store in its own package`
	Get() string
}

type store struct{}

func (store) Get() string { return "" }
