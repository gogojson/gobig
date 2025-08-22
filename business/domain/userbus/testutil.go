package userbus

// SeedData provides test data for users.
func SeedData() []User {
	return []User{
		{
			ID:    "1",
			Name:  "John Doe",
			Email: "john@example.com",
		},
		{
			ID:    "2", 
			Name:  "Jane Smith",
			Email: "jane@example.com",
		},
	}
}