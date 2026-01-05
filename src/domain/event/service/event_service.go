package service

import (
	"errors"

	"github.com/xprasetio/event-system/src/domain/event/repository"
)

type EventService struct {
	repo repository.EventRepository
}

func NewEventService(repo repository.EventRepository) *EventService {
	return &EventService{
		repo: repo,
	}
}

func (s *EventService) Publish(event any) error {
	if event == nil {
		return errors.New("event cannot be nil")
	}
	if s.repo != nil {
		return s.repo.Save(event)
	}
	return nil
}
