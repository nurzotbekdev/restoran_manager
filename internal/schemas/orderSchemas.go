package schemas

type OrderStatistics struct {
	TotalOrders   int32
	PendingOrders int32
	ServedOrders  int32
	TotalRevenue  float64
}
