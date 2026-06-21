package money

type Money int64

func (m Money) Add(n Money) Money {
	return m + n
}

func (m Money) Sub(n Money) Money {
	return m - n
}

func (m Money) IsZero() bool {
	return m == 0
}

func (m Money) IsNegative() bool {
	return m < 0
}
