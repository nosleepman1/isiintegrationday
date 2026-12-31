package domain

import (
	"strings"
	"time"
)

type Role string

const (
	RoleSuperAdmin Role = "SUPER_ADMIN"
	RoleTreasurer  Role = "TREASURER"
	RoleScanner    Role = "SCANNER"
)

func (r Role) IsValid() bool {
	return r == RoleSuperAdmin || r == RoleTreasurer || r == RoleScanner
}

type PaymentMethod string

const (
	PaymentWave PaymentMethod = "WAVE"
	PaymentCash PaymentMethod = "CASH"
)

type PaymentStatus string

const (
	PaymentPending  PaymentStatus = "PENDING"
	PaymentApproved PaymentStatus = "APPROVED"
	PaymentRejected PaymentStatus = "REJECTED"
)

type TicketStatus string

const (
	TicketValid   TicketStatus = "VALID"
	TicketUsed    TicketStatus = "USED"
	TicketRevoked TicketStatus = "REVOKED"
)

type ClassOption struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Level string `json:"level"`
}

type EventSettings struct {
	EventName          string        `json:"eventName"`
	Subtitle           string        `json:"subtitle"`
	EventDate          string        `json:"eventDate"`
	EventLocation      string        `json:"eventLocation"`
	L1TicketPrice      int           `json:"l1TicketPrice"`
	TicketPrice        int           `json:"ticketPrice"`
	TargetParticipants int           `json:"targetParticipants"`
	TicketingEnabled   bool          `json:"ticketingEnabled"`
	WavePaymentLink    string        `json:"wavePaymentLink"`
	WaveMerchantName   string        `json:"waveMerchantName"`
	WavePhone          string        `json:"wavePhone"`
	Classes            []ClassOption `json:"classes"`
	UpdatedAt          time.Time     `json:"updatedAt"`
}

// PriceForLevel returns L1TicketPrice (6000 FCFA) for L1 students and TicketPrice (7000 FCFA) for L2 through Master 2.
func (e EventSettings) PriceForLevel(level string) int {
	if strings.EqualFold(strings.TrimSpace(level), "L1") && e.L1TicketPrice > 0 {
		return e.L1TicketPrice
	}
	return e.TicketPrice
}

type Participant struct {
	ID               string    `json:"id"`
	RegistrationCode string    `json:"registrationCode"`
	FirstName        string    `json:"firstName"`
	LastName         string    `json:"lastName"`
	Phone            string    `json:"phone"`
	ClassCode        string    `json:"classCode"`
	ClassLabel       string    `json:"classLabel"`
	Level            string    `json:"level"`
	PhotoPath        string    `json:"photoPath,omitempty"`
	PhotoURL         string    `json:"photoUrl,omitempty"`
	PosterGenerated  bool      `json:"posterGenerated"`
	PosterCount      int       `json:"posterCount"`
	WantsTicket      bool      `json:"wantsTicket"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type Payment struct {
	ID                  string        `json:"id"`
	ParticipantID       string        `json:"participantId"`
	ParticipantName     string        `json:"participantName,omitempty"`
	ParticipantPhone    string        `json:"participantPhone,omitempty"`
	ParticipantClass    string        `json:"participantClass,omitempty"`
	ParticipantPhotoURL string        `json:"participantPhotoUrl,omitempty"`
	Method              PaymentMethod `json:"method"`
	Amount              int           `json:"amount"`
	Status              PaymentStatus `json:"status"`
	WaveTransactionID   string        `json:"waveTransactionId,omitempty"`
	WavePayerPhone      string        `json:"wavePayerPhone,omitempty"`
	ProofPath           string        `json:"proofPath,omitempty"`
	ProofURL            string        `json:"proofUrl,omitempty"`
	Note                string        `json:"note,omitempty"`
	RejectionReason     string        `json:"rejectionReason,omitempty"`
	RecordedByID        string        `json:"recordedById,omitempty"`
	RecordedByName      string        `json:"recordedByName,omitempty"`
	ReviewedByID        string        `json:"reviewedById,omitempty"`
	ReviewedByName      string        `json:"reviewedByName,omitempty"`
	ReviewedAt          *time.Time    `json:"reviewedAt,omitempty"`
	CreatedAt           time.Time     `json:"createdAt"`
}

type Ticket struct {
	ID                  string        `json:"id"`
	TicketCode          string        `json:"ticketCode"`
	QRPayload           string        `json:"qrPayload"`
	ParticipantID       string        `json:"participantId"`
	PaymentID           string        `json:"paymentId"`
	PaymentMethod       PaymentMethod `json:"paymentMethod"`
	Amount              int           `json:"amount"`
	Status              TicketStatus  `json:"status"`
	ParticipantName     string        `json:"participantName"`
	ParticipantPhone    string        `json:"participantPhone"`
	ParticipantClass    string        `json:"participantClass"`
	ParticipantLevel    string        `json:"participantLevel"`
	ParticipantPhotoURL string        `json:"participantPhotoUrl,omitempty"`
	IssuedByName        string        `json:"issuedByName,omitempty"`
	IssuedAt            time.Time     `json:"issuedAt"`
	CheckedInAt         *time.Time    `json:"checkedInAt,omitempty"`
	CheckedInByID       string        `json:"checkedInById,omitempty"`
	CheckedInByName     string        `json:"checkedInByName,omitempty"`
}

type StaffUser struct {
	ID           string    `json:"id"`
	FullName     string    `json:"fullName"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone,omitempty"`
	Role         Role      `json:"role"`
	Active       bool      `json:"active"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Notification struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	ActorID   string    `json:"actorId,omitempty"`
	ActorName string    `json:"actorName,omitempty"`
	MetaJSON  string    `json:"metaJson,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}
