package repository

type EventRepository interface {
	Save(event any) error
}
