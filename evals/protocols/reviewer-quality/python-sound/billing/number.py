def invoice_number(year, sequence):
    """Return the number printed on an invoice, such as INV-2020-0042."""
    return f"INV-{year}-{sequence:04d}"
