package edgefake_test // want `tests of //bs:edge package edgefake start no httptest server or container`

import (
	"context"
	"testing"

	"edgefake"
)

type fakeClient struct{} // want `test type fakeClient imitates edgefake.client`

func (fakeClient) Get(context.Context, string) (string, error) { return "", nil }

type unrelated struct{}

func (unrelated) Put() {}

func TestStore_Get(t *testing.T) { _ = edgefake.Store{} }
