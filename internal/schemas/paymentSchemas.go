package schemas

type PaymentStats struct {
	TotalIncome     float64
	TotalPayments   int64
	SuccessPayments int64
	FailedPayments  int64
}
