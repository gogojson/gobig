package userbus

// OrderBy represents the ordering options for users.
type OrderBy int

const (
	OrderByID OrderBy = iota
	OrderByName
	OrderByEmail
	OrderByCreatedAt
)

// String returns the string representation of the order by field.
func (ob OrderBy) String() string {
	switch ob {
	case OrderByID:
		return "id"
	case OrderByName:
		return "name"
	case OrderByEmail:
		return "email"
	case OrderByCreatedAt:
		return "created_at"
	default:
		return "id"
	}
}