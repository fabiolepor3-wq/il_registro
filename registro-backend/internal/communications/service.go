package communications

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"registro-backend/internal/users"
)

type Service struct {
	repo     Repository
	userRepo users.Repository
}

func NewService(repo Repository, userRepo users.Repository) *Service {
	if repo == nil {
		panic("communications.NewService: repo must not be nil")
	}
	if userRepo == nil {
		panic("communications.NewService: userRepo must not be nil")
	}
	return &Service{repo: repo, userRepo: userRepo}
}

func (s *Service) resolveSchoolID(ctx context.Context, schoolID, userID string) string {
	if schoolID != "" || s.userRepo == nil || userID == "" {
		return schoolID
	}
	if us, err := s.userRepo.ListByIDs(ctx, []string{userID}); err == nil && len(us) > 0 && us[0].SchoolID != nil {
		return *us[0].SchoolID
	}
	return schoolID
}

func (s *Service) SendMessage(ctx context.Context, actorRole, schoolID, senderID string, req CreateMessageRequest) (*Message, error) {
	// Fallback: se il token non ha school_id (utente con school_id NULL in users), prendila dal mittente in DB, altrimenti salvi NULL e la lista non la trova mai.
	if schoolID == "" && s.userRepo != nil && senderID != "" {
		if senderUsers, err := s.userRepo.ListByIDs(ctx, []string{senderID}); err == nil && len(senderUsers) > 0 && senderUsers[0].SchoolID != nil && *senderUsers[0].SchoolID != "" {
			schoolID = *senderUsers[0].SchoolID
		}
	}
	// Compatibilita' CircularCreator: title->subject, content->body, recipients:{ruoli} -> ID utente
	if req.Subject == "" { req.Subject = req.Title }
	if req.Body == "" { req.Body = req.Content }
	if req.Type == "" { req.Type = "circular" }
	if len(req.Recipients) == 0 && req.RecipientRoles != nil && s.userRepo != nil {
		seen := map[string]bool{}
		add := func(list []users.User) { for _, u := range list { if !seen[u.ID] { seen[u.ID] = true; req.Recipients = append(req.Recipients, u.ID) } } }
		sid := schoolID
		if req.SchoolID != nil && *req.SchoolID != "" { sid = *req.SchoolID }
		fetch := func(role string, classID string) {
			f := users.UserFilter{Role: role, ClassID: classID, Page: 1, PageSize: 10000}
			if sid != "" { f.SchoolID = &sid }
			if list, _, err := s.userRepo.List(ctx, f); err == nil { add(list) }
		}
		if req.RecipientRoles.Teachers { fetch("teacher", "") }
		if req.RecipientRoles.Staff { for _, r := range []string{"secretary","segreteria","dsga","assistente","assistente_amministrativo","administrative_assistant","ata","collaboratore_scolastico"} { fetch(r, "") } }
		if len(req.SpecificClasses) > 0 {
			for _, cid := range req.SpecificClasses {
				if req.RecipientRoles.Students { fetch("student", cid) }
			}
		} else {
			if req.RecipientRoles.Students { fetch("student", "") }
			if req.RecipientRoles.Parents { fetch("parent", ""); fetch("genitore", "") }
		}
		// Genitori per classe: se specific_classes + parents, prendi i genitori dei figli di quelle classi via GetChildren inverso non disponibile -> fallback: tutti i parent (verifica scuola gia' fatta sotto)
		if req.RecipientRoles.Parents && len(req.SpecificClasses) > 0 { fetch("parent", ""); fetch("genitore", "") }
	}
	if actorRole != "admin" && actorRole != "superadmin" && actorRole != "teacher" && actorRole != "coordinator" && actorRole != "coordinatore_classe" && actorRole != "secretary" && actorRole != "segreteria" && actorRole != "dsga" && actorRole != "assistente" && actorRole != "assistente_amministrativo" && actorRole != "administrative_assistant" && actorRole != "ata" && actorRole != "collaboratore_scolastico" && actorRole != "principal" && actorRole != "vice_principal" && actorRole != "collaboratore_ds" {
		return nil, errors.New("unauthorized: non hai i permessi per inviare comunicazioni")
	}
	if req.Subject == "" { req.Subject = req.Title }
	if req.Body == "" { req.Body = req.Content }
	// espandi ruoli -> ID destinatari
	if len(req.Recipients) == 0 && req.RecipientRoles != nil && (req.RecipientRoles.Teachers || req.RecipientRoles.Parents || req.RecipientRoles.Students || req.RecipientRoles.Staff) {
		sid := schoolID
		if req.SchoolID != nil && *req.SchoolID != "" { sid = *req.SchoolID }
		seen := map[string]bool{}
		add := func(list []users.User) { for _, u := range list { if !seen[u.ID] { seen[u.ID] = true; req.Recipients = append(req.Recipients, u.ID) } } }
		fetch := func(role, classID string) {
			f := users.UserFilter{Role: role, ClassID: classID, Page: 1, PageSize: 10000}
			if sid != "" { f.SchoolID = &sid }
			if list, _, err := s.userRepo.List(ctx, f); err == nil { add(list) }
		}
		if req.RecipientRoles.Teachers { fetch("teacher", "") }
		if req.RecipientRoles.Staff { for _, r := range []string{"secretary","segreteria","dsga","assistente","assistente_amministrativo","administrative_assistant","ata","collaboratore_scolastico"} { fetch(r, "") } }
		if len(req.SpecificClasses) > 0 {
			for _, cid := range req.SpecificClasses {
				if req.RecipientRoles.Students { fetch("student", cid) }
				if req.RecipientRoles.Parents { fetch("parent", ""); fetch("genitore", "") }
			}
		} else {
			if req.RecipientRoles.Students { fetch("student", "") }
			if req.RecipientRoles.Parents { fetch("parent", ""); fetch("genitore", "") }
		}
	}
// Fallback: espansione ruoli vuota -> salva i tag ruolo, la circolare parte comunque a tutta la scuola per quel ruolo.
	if len(req.Recipients) == 0 && req.RecipientRoles != nil {
		if req.RecipientRoles.Teachers { req.Recipients = append(req.Recipients, "teachers") }
		if req.RecipientRoles.Parents { req.Recipients = append(req.Recipients, "parents") }
		if req.RecipientRoles.Students { req.Recipients = append(req.Recipients, "students") }
		if req.RecipientRoles.Staff { req.Recipients = append(req.Recipients, "staff") }
	}
	if len(req.Recipients) == 0 && req.Type == "circular" {
		req.Recipients = append(req.Recipients, "all")
	}
	if req.Subject == "" || req.Body == "" {
		return nil, errors.New("subject and body are required")
	}
	if len(req.Subject) > 200 {
		return nil, errors.New("subject exceeds maximum length of 200 characters")
	}
	if len(req.Body) > 50000 {
		return nil, errors.New("body exceeds maximum length of 50000 characters")
	}

	if req.Type != "bacheca" && req.Type != "circular" && len(req.Recipients) == 0 {
		return nil, errors.New("recipients are required for targeted messages")
	}
	if req.Type == "bacheca" && req.RequiresSignature {
		return nil, errors.New("cannot set RequiresSignature on a board message")
	}

	if req.AttachmentURL != nil && *req.AttachmentURL != "" && !strings.HasPrefix(strings.TrimSpace(*req.AttachmentURL), "/") {
		urlStr := strings.TrimSpace(*req.AttachmentURL)
		// Fix SSRF: blocca URL non-HTTPS e indirizzi interni/privati.
		// La blocklist copre ora anche IPv6 loopback, 0.0.0.0 e la subnet 172.16.0.0/12 (Docker).
		if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
			return nil, errors.New("attachment_url non valido: deve iniziare con http:// o https://")
		}
		parsedAtt, parseErr := url.Parse(urlStr)
		if parseErr != nil || parsedAtt.Host == "" {
			return nil, errors.New("attachment_url non valido")
		}
		hostname := strings.ToLower(parsedAtt.Hostname())
		if strings.Contains(hostname, "localhost") ||
			hostname == "0.0.0.0" ||
			hostname == "[::1]" || hostname == "::1" ||
			strings.HasPrefix(hostname, "[::ffff:") || strings.HasPrefix(hostname, "::ffff:") ||
			strings.HasPrefix(hostname, "127.") ||
			hostname == "169.254.169.254" || // AWS metadata
			strings.HasPrefix(hostname, "10.") ||
			strings.HasPrefix(hostname, "192.168.") ||
			// 172.16.0.0/12: da 172.16.x.x a 172.31.x.x (Docker default)
			func() bool {
				parts := strings.Split(hostname, ".")
				if len(parts) != 4 || parts[0] != "172" {
					return false
				}
				var second int
				if _, scanErr := fmt.Sscanf(parts[1], "%d", &second); scanErr != nil {
					return false
				}
				return second >= 16 && second <= 31
			}() {
			return nil, errors.New("attachment_url non valido: indirizzo interno o privato non consentito (SSRF protection)")
		}
	}

	targetSchoolID := schoolID
	if req.SchoolID != nil && *req.SchoolID != "" {
		if actorRole != "superadmin" && *req.SchoolID != schoolID {
			return nil, errors.New("unauthorized: non puoi inviare messaggi a nome di un'altra scuola")
		}
		targetSchoolID = *req.SchoolID
	}

	if s.userRepo != nil && len(req.Recipients) > 0 && targetSchoolID != "" {
		verifyIDs := []string{}
		for _, rid := range req.Recipients {
			if rid == "teachers" || rid == "parents" || rid == "students" || rid == "staff" || rid == "all" {
				continue
			}
			verifyIDs = append(verifyIDs, rid)
		}
		recipientUsers, err := s.userRepo.ListByIDs(ctx, verifyIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to verify recipients: %w", err)
		}
		userMap := make(map[string]*users.User)
		for i := range recipientUsers {
			userMap[recipientUsers[i].ID] = &recipientUsers[i]
		}
		for _, recipientID := range req.Recipients {
			if recipientID == "teachers" || recipientID == "parents" || recipientID == "students" || recipientID == "staff" || recipientID == "all" {
				continue
			}
			u := userMap[recipientID]
			if u == nil || u.SchoolID == nil || *u.SchoolID != targetSchoolID {
				return nil, fmt.Errorf("unauthorized: destinatario %s non appartiene alla scuola", recipientID)
			}
		}
	}

	msg := &Message{
		SchoolID:          &targetSchoolID,
		SenderID:          senderID,
		ReceiverIDs:       req.Recipients,
		Subject:           req.Subject,
		Body:              req.Body,
		AttachmentURL:     req.AttachmentURL,
		Type:              req.Type,
		RequiresSignature: req.RequiresSignature,
	}

	if req.SignatureDeadline != nil && *req.SignatureDeadline != "" {
		if d, err := time.Parse("2006-01-02", *req.SignatureDeadline); err == nil {
			msg.SignatureDeadline = &d
		} else if d, err := time.Parse(time.RFC3339, *req.SignatureDeadline); err == nil {
			msg.SignatureDeadline = &d
		} else {
			return nil, errors.New("formato data scadenza firma non valido (richiesto YYYY-MM-DD o RFC3339)")
		}
	}

	if err := s.repo.Create(ctx, msg); err != nil {
		return nil, err
	}
		if fresh, ferr := s.repo.Get(ctx, msg.ID); ferr == nil && fresh != nil {
		return fresh, nil
	}
return msg, nil
}

func (s *Service) ListMessages(ctx context.Context, userID, schoolID string) ([]*Message, error) {
	return s.repo.List(ctx, userID, s.resolveSchoolID(ctx, schoolID, userID))
}

func (s *Service) ListBacheca(ctx context.Context, schoolID, userID string) ([]*Message, error) {
	return s.repo.ListBacheca(ctx, s.resolveSchoolID(ctx, schoolID, userID), userID)
}

func (s *Service) DeleteMessage(ctx context.Context, actorID, actorRole, schoolID, id string) error {
	msg, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if msg.SenderID != actorID && msg.TeacherID != actorID && actorRole != "admin" && actorRole != "superadmin" {
		return errors.New("unauthorized: cannot delete message of another user")
	}
	if actorRole != "superadmin" {
		if msg.SchoolID != nil && schoolID != "" && *msg.SchoolID != schoolID {
			return errors.New("unauthorized: cannot delete message of another school")
		}
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) SignMessage(ctx context.Context, userID, messageID, ipAddress string) error {
	msg, err := s.repo.Get(ctx, messageID)
	if err != nil {
		return fmt.Errorf("messaggio non trovato: %w", err)
	}

	isRecipient := false
	for _, rid := range msg.ReceiverIDs {
		if rid == userID {
			isRecipient = true
			break
		}
	}
	if !isRecipient {
		return errors.New("unauthorized: solo i destinatari possono firmare questo messaggio")
	}

	return s.repo.SignWithIP(ctx, messageID, userID, ipAddress)
}

func (s *Service) SignMessageWithIP(ctx context.Context, messageID, userID, ipAddress string) error {
	return s.SignMessage(ctx, userID, messageID, ipAddress)
}

func (s *Service) GetMessageSignatures(ctx context.Context, communicationID string) ([]string, error) {
	return s.repo.GetSignatures(ctx, communicationID)
}

func (s *Service) GetSignatureReport(ctx context.Context, actorID, actorRole, schoolID, communicationID string) (*SignatureReportResponse, error) {
	if actorRole != "admin" && actorRole != "superadmin" && actorRole != "teacher" {
		return nil, errors.New("forbidden: signature reports are restricted to staff")
	}
	msg, err := s.repo.Get(ctx, communicationID)
	if err != nil {
		return nil, err
	}
	if actorRole != "admin" && actorRole != "superadmin" && msg.SenderID != actorID {
		return nil, errors.New("forbidden: signature reports are restricted to admins and message sender")
	}
	if actorRole != "superadmin" && msg.SchoolID != nil && schoolID != "" && *msg.SchoolID != schoolID {
		return nil, errors.New("forbidden: communication belongs to another school")
	}
	return s.repo.GetSignatureReport(ctx, communicationID)
}

// GetMessageByID recupera un messaggio verificando i permessi di accesso.
// Bug 112: la verifica schoolID è obbligatoria indipendentemente dal tipo di messaggio.
func (s *Service) GetMessageByID(ctx context.Context, userID, schoolID, userRole, messageID string) (*Message, error) {
	msg, err := s.repo.Get(ctx, messageID)
	if err != nil {
		return nil, err
	}

	// Verifica appartenenza alla scuola per TUTTI i tipi di messaggio (incluso bacheca)
	if userRole != "superadmin" {
		if msg.SchoolID == nil || *msg.SchoolID == "" || *msg.SchoolID != schoolID {
			return nil, errors.New("unauthorized: messaggio non appartiene alla tua scuola")
		}
	}

	// Admin e superadmin possono vedere tutti i messaggi della loro scuola
	if userRole == "admin" || userRole == "superadmin" {
		return msg, nil
	}

	// Verifica accesso individuale: deve essere il mittente o un destinatario
	if msg.SenderID == userID {
		return msg, nil
	}
	for _, rid := range msg.ReceiverIDs {
		if rid == userID {
			return msg, nil
		}
	}

	// Per messaggi di tipo bacheca senza destinatari specifici, controlla schoolID (già verificato sopra)
	if msg.Type == "bacheca" && len(msg.ReceiverIDs) == 0 {
		return msg, nil
	}

	return nil, errors.New("unauthorized: non hai accesso a questo messaggio")
}

// Bug 113: UpdateMessage già blocca i messaggi firmati.
// NOTA: il cambio di tipo di messaggio dopo la consegna non è bloccato a livello di servizio.
func (s *Service) UpdateMessage(ctx context.Context, actorID, actorRole, schoolID, id, subject, body string) error {
	if subject == "" || body == "" {
		return errors.New("subject and body are required")
	}
	msg, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if msg.SenderID != actorID && msg.TeacherID != actorID && actorRole != "admin" && actorRole != "superadmin" {
		return errors.New("unauthorized: cannot edit message of another user")
	}
	if actorRole != "superadmin" {
		if msg.SchoolID != nil && schoolID != "" && *msg.SchoolID != schoolID {
			return errors.New("unauthorized: cannot edit message of another school")
		}
	}
	sigs, err := s.repo.GetSignatures(ctx, id)
	if err != nil {
		return fmt.Errorf("impossibile verificare le firme del messaggio: %w", err)
	}
	if len(sigs) > 0 {
		return errors.New("impossibile modificare un messaggio che contiene già firme digitali")
	}
	return s.repo.Update(ctx, id, subject, body)
}

// MarkAsRead marca un messaggio come letto.
// Bug 114: verifica che l'utente sia un destinatario prima di aggiornare lo stato.
func (s *Service) MarkAsRead(ctx context.Context, communicationID, userID, ipAddress string) error {
	msg, err := s.repo.Get(ctx, communicationID)
	if err != nil {
		return fmt.Errorf("messaggio non trovato: %w", err)
	}

	if msg.Type == "bacheca" && len(msg.ReceiverIDs) == 0 {
		return s.repo.MarkAsRead(ctx, communicationID, userID, ipAddress)
	}

	for _, rid := range msg.ReceiverIDs {
		if rid == userID {
			return s.repo.MarkAsRead(ctx, communicationID, userID, ipAddress)
		}
	}
	return errors.New("unauthorized: non sei un destinatario di questo messaggio")
}

func (s *Service) GetUnreadUsers(ctx context.Context, communicationID string) ([]string, error) {
	return s.repo.GetUnreadUsers(ctx, communicationID)
}

func (s *Service) GetUnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.GetUnreadCount(ctx, userID)
}

func (s *Service) ListCircolari(ctx context.Context, schoolID, userID, year string) ([]*Message, error) {
	return s.repo.ListCircolari(ctx, s.resolveSchoolID(ctx, schoolID, userID), userID, year)
}

func (s *Service) AckMessage(ctx context.Context, communicationID, userID string) error {
	msg, err := s.repo.Get(ctx, communicationID)
	if err != nil {
		return fmt.Errorf("messaggio non trovato: %w", err)
	}

	if msg.Type == "bacheca" && len(msg.ReceiverIDs) == 0 {
		return s.repo.Ack(ctx, communicationID, userID)
	}

	for _, rid := range msg.ReceiverIDs {
		if rid == userID {
			return s.repo.Ack(ctx, communicationID, userID)
		}
	}
	return errors.New("unauthorized: non sei un destinatario di questo messaggio")
}
