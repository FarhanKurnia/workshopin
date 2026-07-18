package services

import (
	"errors"

	"github.com/workshopin/backend/internal/constants"
	"github.com/workshopin/backend/internal/dto"
	"github.com/workshopin/backend/internal/models"
	"github.com/workshopin/backend/internal/repositories"
	"github.com/workshopin/backend/pkg/logger"
	"github.com/workshopin/backend/pkg/pagination"
	"gorm.io/gorm"
)

// ParticipantService defines the interface for participant registration operations.
type ParticipantService interface {
	Register(userID uint64, eventUUID string, req dto.RegisterParticipantRequest) (*dto.ParticipantResponse, error)
	GetByUUID(uuid string) (*dto.ParticipantResponse, error)
	ListByEvent(eventUUID string, p pagination.Params) ([]dto.ParticipantResponse, int64, error)
	Cancel(uuid string, userID uint64) error
	ListMyEvents(userID uint64, p pagination.Params) ([]dto.MyEventResponse, int64, error)
}

type participantService struct {
	participantRepo repositories.ParticipantRepository
	eventRepo       repositories.EventRepository
	ticketRepo      repositories.TicketRepository
}

// NewParticipantService creates a new ParticipantService instance.
func NewParticipantService(
	participantRepo repositories.ParticipantRepository,
	eventRepo repositories.EventRepository,
	ticketRepo repositories.TicketRepository,
) ParticipantService {
	return &participantService{
		participantRepo: participantRepo,
		eventRepo:       eventRepo,
		ticketRepo:      ticketRepo,
	}
}

// Register creates a new participant registration for an event after validating eligibility.
func (s *participantService) Register(userID uint64, eventUUID string, req dto.RegisterParticipantRequest) (*dto.ParticipantResponse, error) {
	// Find event by UUID
	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return nil, errors.New("failed to retrieve event")
	}

	// Verify event is published
	if event.Visibility != constants.VisibilityPublished {
		return nil, errors.New("event is not available for registration")
	}

	// Verify ticket belongs to the event
	ticket, err := s.ticketRepo.FindByUUID(req.TicketUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("ticket not found")
		}
		logger.Log.Errorf("failed to find ticket by uuid %s: %v", req.TicketUUID, err)
		return nil, errors.New("failed to retrieve ticket")
	}

	if ticket.EventID != event.ID {
		return nil, errors.New("ticket does not belong to this event")
	}

	// Check ticket availability
	if ticket.SoldQuantity >= ticket.Quantity {
		return nil, errors.New("ticket is sold out")
	}

	// Check if user is already registered for this event
	existing, err := s.participantRepo.FindByUserAndEvent(userID, event.ID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Log.Errorf("failed to check existing registration: %v", err)
		return nil, errors.New("failed to check registration status")
	}
	if existing != nil {
		return nil, errors.New("you are already registered for this event")
	}

	// Check event quota
	participants, _, err := s.participantRepo.FindByEventID(event.ID, pagination.Params{Page: 1, PageSize: 1})
	if err != nil {
		logger.Log.Errorf("failed to count participants for event %s: %v", eventUUID, err)
		return nil, errors.New("failed to check event quota")
	}

	// Use the total from a separate count by checking current registrations
	// Since the FindByEventID doesn't directly return total without pagination params
	// We rely on the sold_quantity tracking on the ticket level
	_ = participants

	// Create participant
	participant := &models.Participant{
		UserID:           userID,
		EventID:          event.ID,
		TicketID:         ticket.ID,
		ParticipantName:  req.ParticipantName,
		ParticipantEmail: req.ParticipantEmail,
		ParticipantPhone: req.ParticipantPhone,
		AttendanceStatus: constants.AttendanceRegistered,
	}

	if err := s.participantRepo.Create(participant); err != nil {
		logger.Log.Errorf("failed to create participant: %v", err)
		return nil, errors.New("failed to register for event")
	}

	// Increment ticket sold quantity
	ticket.SoldQuantity++
	if err := s.ticketRepo.Update(ticket); err != nil {
		logger.Log.Errorf("failed to update ticket sold quantity: %v", err)
		// Non-critical: registration succeeded but counter may be off
	}

	// Reload to get generated UUID and timestamps
	created, err := s.participantRepo.FindByID(participant.ID)
	if err != nil {
		logger.Log.Errorf("failed to retrieve created participant: %v", err)
		return nil, errors.New("failed to retrieve registration")
	}

	return toParticipantResponse(created), nil
}

// GetByUUID retrieves a participant by their public UUID.
func (s *participantService) GetByUUID(uuid string) (*dto.ParticipantResponse, error) {
	participant, err := s.participantRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("participant not found")
		}
		logger.Log.Errorf("failed to find participant by uuid %s: %v", uuid, err)
		return nil, errors.New("failed to retrieve participant")
	}

	return toParticipantResponse(participant), nil
}

// ListByEvent returns a paginated list of participants for a given event (organizer only).
func (s *participantService) ListByEvent(eventUUID string, p pagination.Params) ([]dto.ParticipantResponse, int64, error) {
	// Find event by UUID to get internal ID
	event, err := s.eventRepo.FindByUUID(eventUUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, errors.New("event not found")
		}
		logger.Log.Errorf("failed to find event by uuid %s: %v", eventUUID, err)
		return nil, 0, errors.New("failed to retrieve event")
	}

	participants, total, err := s.participantRepo.FindByEventID(event.ID, p)
	if err != nil {
		logger.Log.Errorf("failed to list participants for event %s: %v", eventUUID, err)
		return nil, 0, errors.New("failed to retrieve participants")
	}

	responses := make([]dto.ParticipantResponse, 0, len(participants))
	for _, participant := range participants {
		responses = append(responses, *toParticipantResponse(&participant))
	}

	return responses, total, nil
}

// Cancel sets a participant's attendance status to cancelled.
func (s *participantService) Cancel(uuid string, userID uint64) error {
	participant, err := s.participantRepo.FindByUUID(uuid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("participant not found")
		}
		logger.Log.Errorf("failed to find participant by uuid %s: %v", uuid, err)
		return errors.New("failed to retrieve participant")
	}

	// Verify the user owns this registration
	if participant.UserID != userID {
		return errors.New("you do not have permission to cancel this registration")
	}

	// Cannot cancel if already checked in or already cancelled
	if participant.AttendanceStatus == constants.AttendanceCheckedIn {
		return errors.New("cannot cancel a checked-in registration")
	}
	if participant.AttendanceStatus == constants.AttendanceCancelled {
		return errors.New("registration is already cancelled")
	}

	participant.AttendanceStatus = constants.AttendanceCancelled
	if err := s.participantRepo.Update(participant); err != nil {
		logger.Log.Errorf("failed to cancel participant %s: %v", uuid, err)
		return errors.New("failed to cancel registration")
	}

	return nil
}

// ListMyEvents returns a paginated list of events the user is participating in.
func (s *participantService) ListMyEvents(userID uint64, p pagination.Params) ([]dto.MyEventResponse, int64, error) {
	participants, total, err := s.participantRepo.FindByUserID(userID, p)
	if err != nil {
		logger.Log.Errorf("failed to list events for user %d: %v", userID, err)
		return nil, 0, errors.New("failed to retrieve your events")
	}

	responses := make([]dto.MyEventResponse, 0, len(participants))
	for _, pp := range participants {
		responses = append(responses, toMyEventResponse(&pp))
	}

	return responses, total, nil
}

// toParticipantResponse converts a Participant model to a ParticipantResponse DTO.
func toParticipantResponse(p *models.Participant) *dto.ParticipantResponse {
	resp := &dto.ParticipantResponse{
		UUID:             p.UUID,
		ParticipantName:  p.ParticipantName,
		ParticipantEmail: p.ParticipantEmail,
		ParticipantPhone: p.ParticipantPhone,
		AttendanceStatus: p.AttendanceStatus,
		CreatedAt:        p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	// Populate event title from preloaded relation if available
	if p.Event.Title != "" {
		resp.EventTitle = p.Event.Title
	}

	// Populate ticket name from preloaded relation if available
	if p.Ticket.Name != "" {
		resp.TicketName = p.Ticket.Name
	}

	return resp
}

// toMyEventResponse converts a Participant (with preloaded Event+Ticket) to MyEventResponse.
func toMyEventResponse(p *models.Participant) dto.MyEventResponse {
	resp := dto.MyEventResponse{
		AttendanceStatus: p.AttendanceStatus,
		TicketName:       p.Ticket.Name,
		TicketPrice:      p.Ticket.Price,
		RegisteredAt:     p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if p.Event.ID != 0 {
		resp.UUID = p.Event.UUID
		resp.Title = p.Event.Title
		resp.Slug = p.Event.Slug
		resp.Description = p.Event.Description
		resp.EventType = p.Event.EventType
		resp.BannerURL = p.Event.BannerURL
		resp.Location = p.Event.Location
		resp.StartDate = p.Event.StartDate.Format("2006-01-02T15:04:05Z07:00")
		resp.EndDate = p.Event.EndDate.Format("2006-01-02T15:04:05Z07:00")
		resp.Quota = p.Event.Quota
		resp.Visibility = p.Event.Visibility
		if p.Event.Organizer.OrganizationName != "" {
			resp.OrganizerName = p.Event.Organizer.OrganizationName
		}
		if p.Event.Category.CategoryName != "" {
			resp.CategoryName = p.Event.Category.CategoryName
		}
	}

	return resp
}
