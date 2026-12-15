// Package shop is a domain that imports another domain and an edge.
//
//bs:domain
package shop

import (
	"edgeserved"
	"order" // want `domain package shop imports domain package order`
)

var _ = order.Order{}

var _ = edgeserved.Fetch
