package testsetup

// Request is what a test sends to create an order.
type Request struct {
	Tenant string
	ID     string
	Cents  int64
}

// RequestBuilder builds a Request.
type RequestBuilder struct{ r Request }

// Order starts from a valid order with a static id.
func Order() *RequestBuilder {
	return &RequestBuilder{r: Request{
		Tenant: "tenant-0b5c",
		ID:     "4d1e1f7a-0000-4000-8000-000000000001",
		Cents:  10000,
	}}
}

// WithID sets the id.
func (b *RequestBuilder) WithID(id string) *RequestBuilder { b.r.ID = id; return b }

// WithTenant sets the tenant.
func (b *RequestBuilder) WithTenant(t string) *RequestBuilder { b.r.Tenant = t; return b }

// Build returns the request.
func (b *RequestBuilder) Build() Request { return b.r }
