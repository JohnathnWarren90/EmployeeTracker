package models

type User struct {
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Role      string  `json:"role"`
	Shift     []Shift `json:"shift"`
	ID        int     `json:"ID"`
}

type Shift string

const (
	shiftFirst  Shift = "1st Shift"
	shiftSecond Shift = "2nd Shift"
	shiftThird  Shift = "3rd Shift"
)
