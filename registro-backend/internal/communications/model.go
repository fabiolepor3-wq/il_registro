package communications

import (
	"encoding/json"
	"time"
)

type Message struct {
	ID                 string     `json:"id" db:"id"`
	SchoolID           *string    `json:"school_id,omitempty" db:"school_id"`
	SenderID           string     `json:"sender_id" db:"sender_id"`
	ReceiverIDs        []string   `json:"receiver_ids" db:"receiver_ids"`
	Subject            string     `json:"subject" db:"subject"`
	Body               string     `json:"body" db:"body"`
	AttachmentURL      *string    `json:"attachment_url,omitempty" db:"attachment_url"`
	Type               string     `json:"type" db:"type"` // 'circular', 'notice', 'internal', 'email'
	RequiresSignature  bool       `json:"requires_signature" db:"requires_signature"`
	SignatureDeadline  *time.Time `json:"signature_deadline,omitempty" db:"signature_deadline"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	IsSigned           bool       `json:"is_signed"`
	IsOfficialCircular bool       `json:"is_official_circular"`
	CircularNumber     *int       `json:"circular_number,omitempty"`
	NumeroProgressivo  *int       `json:"numero_progressivo,omitempty" db:"numero_progressivo"`
}

type CommunicationSignature struct {
	ID              string    `json:"id" db:"id"`
	CommunicationID string    `json:"communication_id" db:"communication_id"`
	UserID          string    `json:"user_id" db:"user_id"`
	UserName        string    `json:"user_name,omitempty"`
	UserRole        string    `json:"user_role,omitempty"`
	SignedAt        time.Time `json:"signed_at" db:"signed_at"`
	IPAddress       string    `json:"ip_address,omitempty" db:"ip_address"`
}

type SignatureReportResponse struct {
	CommunicationID   string                   `json:"communication_id"`
	Subject           string                   `json:"subject"`
	TotalRecipients   int                      `json:"total_recipients"`
	SignedCount       int                      `json:"signed_count"`
	PendingCount      int                      `json:"pending_count"`
	SignatureDeadline *time.Time               `json:"signature_deadline,omitempty"`
	Signatures        []CommunicationSignature `json:"signatures"`
}

type RecipientRoles struct {
	Teachers bool `json:"teachers"`
	Parents  bool `json:"parents"`
	Students bool `json:"students"`
	Staff    bool `json:"staff"`
}
type CreateMessageRequest struct {
	SchoolID           *string  `json:"school_id,omitempty"`
	Recipients         []string `json:"recipients"`
	Subject            string   `json:"subject"`
	Body               string   `json:"body"`
	Title              string   `json:"title,omitempty"`
	Content            string   `json:"content,omitempty"`
	RecipientRoles     *RecipientRoles `json:"-"`
	SpecificClasses    []string `json:"specific_classes,omitempty"`
	AttachmentURL      *string  `json:"attachment_url,omitempty"`
	Type               string   `json:"type"` // 'circular', 'notice', 'internal'
	RequiresSignature  bool     `json:"requires_signature"`
	SignatureDeadline  *string  `json:"signature_deadline,omitempty"`
	IsOfficialCircular bool     `json:"is_official_circular"`
	CircularNumber     *int     `json:"circular_number,omitempty"`
}
func (r *CreateMessageRequest) UnmarshalJSON(data []byte) error {
	type alias CreateMessageRequest
	var a alias
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil { return err }
	if err := json.Unmarshal(data, &a); err != nil {
		// recipients come oggetto {teachers:bool,...} non e' []string: riprova senza recipients
		delete(raw, "recipients")
		b, _ := json.Marshal(raw)
		if err2 := json.Unmarshal(b, &a); err2 != nil { return err2 }
	}
	*r = CreateMessageRequest(a)
	if v, ok := raw["recipients"]; ok && len(v) > 0 && v[0] == '{' {
		var roles RecipientRoles
		if err := json.Unmarshal(v, &roles); err == nil { r.RecipientRoles = &roles }
		r.Recipients = nil
	}
	return nil
}
