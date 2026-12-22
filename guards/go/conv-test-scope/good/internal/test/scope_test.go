// Holds no cases: newScope, the one helper every black-box test takes
// its identity from (v-test-scope).

package test_test

import (
	"crypto/rand"
	"testing"
)

// scope is one test's identity on the shared infrastructure.
type scope struct{ tenant string }

// newScope gives the test a fresh tenant.
func newScope(t *testing.T) scope {
	t.Helper()
	return scope{tenant: "tenant-" + rand.Text()}
}

// ID derives an id under the scope, unique to this test.
func (s scope) ID(name string) string { return s.tenant + "-" + name }

// Tenant returns the scope's tenant.
func (s scope) Tenant() string { return s.tenant }
