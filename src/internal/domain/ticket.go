package domain

type Ticket struct {
	ID       int
	Title    string
	Status   string
	AuthorID int
}

const StatusOpen = "open"
