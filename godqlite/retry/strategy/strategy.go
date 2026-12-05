package strategy

type Strategy func(attempt uint) bool

func Limit(n uint) Strategy { return func(a uint) bool { return a < n } }
