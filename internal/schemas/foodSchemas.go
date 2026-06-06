package schemas

type UpdateFood struct {
	CategoryID  *uint
	Name        *string
	Description *string
	Price       *float64
	ImagePath   *string
	IsAvailable *bool
}
