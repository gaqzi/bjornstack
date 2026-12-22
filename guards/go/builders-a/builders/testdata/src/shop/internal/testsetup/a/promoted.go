package a

type PriceBuilder struct{ cents int }

// WithCents sets the cents. // want "builder method WithCents has a doc comment"
func (b PriceBuilder) WithCents(n int) PriceBuilder { b.cents = n; return b }

func (b *PriceBuilder) Build() int { return b.cents }

type InvoiceBuilder struct{ base }

// WithNumber sets the number. // want "builder method WithNumber has a doc comment"
func (b InvoiceBuilder) WithNumber(n int) InvoiceBuilder { b.id = n; return b }

type RefundBuilder struct{ *base }

// WithRefundID sets the id. // want "builder method WithRefundID has a doc comment"
func (b RefundBuilder) WithRefundID(n int) RefundBuilder { b.base = &base{id: n}; return b }

type intBuilder interface{ Build() int }

type CreditBuilder struct{ intBuilder }

// WithSource sets the source. // want "builder method WithSource has a doc comment"
func (b CreditBuilder) WithSource(s intBuilder) CreditBuilder { b.intBuilder = s; return b }

// FakeAssembler is a double with a Build field, not a Build method.
type FakeAssembler struct{ Build func() int }

// Assemble calls Build.
func (f *FakeAssembler) Assemble() int { return f.Build() }
