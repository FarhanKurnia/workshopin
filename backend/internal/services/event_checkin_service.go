package services

import (
	"errors"
	"time"

	"github.com/workshopin/backend/internal/constants"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// EventCheckinService defines the interface for event check-in operations.
type EventCheckinService interface {
	CheckIn(participantUUID string) error
	ListByEvent(eventUUID string, p pagination.Params) ([]dto.ParticipantResponse, int64, error)
}

type eventCheckinService struct {
	checkinRepo     repositories.EventCheckinRepository
	participantRepo repositories.ParticipantRepository
	eventRepo       repositories.EventRepository
}

// NewEventCheckinService creates a new EventCheckinService instance.
func NewEventCheckinService(
	checkinRepo repositories.EventCheckinRepository,
	participantRepo repositories.ParticipantRepository,
	eventRepo repositories.EventRepository,
) EventCheckinService {
	return &eventCheckinService{
		checkinRepo:     checkinRepo,
		participantRepo: participantRepo,
		eventRepo:       eventRepo,
	}
}

// CheckIn processes a participant check-in for an event.
func (s *eventCheckinService) CheckIn(participantUUID string) error {
	// Find participant by UUID
	participant, err := s.participantRepo.FindByUUID(participantUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("participant not found")
		}
		logger.Log.Errorf("failed to find participant by uuid %s: %v", participantUUID, err)
		return errors.New("failed to retrieve participant")
	}

	// Check not already checked in
	if participant.AttendanceStatus == constants.AttendanceCheckedIn {
		return errors.New("participant is already checked in")
	}

	// Check not cancelled
	if participant.AttendanceStatus == constants.AttendanceCancelled {
		return errors.New("cannot check in a cancelled registration")
	}

	// Check for existing check-in record
	existingCheckin, err := s.checkinRepo.FindByParticipantID(participant.ID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Log.Errorf("failed to check existing check-in: %v", err)
		return errors.New("failed to verify check-in status")
	}
	if existingCheckin != nil {
		return errors.New("check-in record already exists for this participant")
	}

	// Update participant attendance status
	participant.AttendanceStatus = constants.AttendanceCheckedIn
	if err := s.participantRepo.Update(participant); err != nil {
		logger.Log.Errorf("failed to update participant status: %v", err)
		return errors.New("failed to update participant status")
	}

	// Create check-in record
	checkin := &models.EventCheckin{
		ParticipantID: participant.ID,
		CheckedInAt:   time.Now(),
	}

	if err := s.checkinRepo.Create(checkin); err != nil {
		logger.Log.Errorf("failed to create check-in record: %v", err)
		// Attempt to revert participant status
		participant.AttendanceStatus = constants.AttendanceRegistered
		_ = s.participantRepo.Update(participant)
		return errors.New("failed to create check-in record")
	}

	return nil
}

// ListByEvent returns a paginated list of checked-in participants for a given event.
func (s *eventCheckinService) ListByEvent(eventUUID string, p pagination.Params) ([]dto.ParticipantResponse, int64, error) {
	// Find event by UUID to get internal ID
	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return nil, 0, errors.New("failed to retrieve event")
	}

	// Get check-in records for the event
	checkins, total, err := s.checkinRepo.FindByEventID(event.ID, p)
	if err != nil {
		logger.Log.Errorf("failed to list check-ins for event %s: %v", eventUUID, err)
		return nil, 0, errors.New("failed to retrieve check-ins")
	}

	// Build participant responses from check-in records
	responses := make([]dto.ParticipantResponse, 0, len(checkins))
	for _, checkin := range checkins {
		participant, err := s.participantRepo.FindByID(checkin.ParticipantID)
		if err != nil {
			// Skip if participant not found (shouldn't happen with FK constraints)
			logger.Log.Warnf("failed to find participant %d for check-in: %v", checkin.ParticipantID, err)
			continue
		}
		responses = append(responses, *toParticipantResponse(participant))
	}

	return responses, total, nil
}
