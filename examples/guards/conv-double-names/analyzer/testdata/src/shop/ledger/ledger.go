package ledger

type Ledger interface{ Post(int) error }
