package domain

type Role string

const (
	RoleRequester Role = "requester"
	RoleAgent     Role = "agent"
)

type User struct {
	ID   int
	Role Role
}
