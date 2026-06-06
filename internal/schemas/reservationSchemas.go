package schemas

type ReservationStats struct {
	TotalReservations int64
	Pending           int64
	Confirmed         int64
	Cancelled         int64
	CompletionRate    float64
}
