package database

import (
	"fmt"
	"time"

	"github.com/workshopin/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func seed(db *gorm.DB) {
	seedRoles(db)
	seedBanks(db)
	seedCategories(db)
	seedFacilities(db)
	seedUsers(db)
	seedOrganizers(db)
	seedBankAccountOrganizers(db)
	seedEvents(db)
	seedEventFacilities(db)
	seedTickets(db)
	seedParticipants(db)
	seedTransactions(db)
	seedSettlements(db)
	seedRefunds(db)
	seedSupportTickets(db)
	seedCheckins(db)
}

func seedRoles(db *gorm.DB) {
	roles := []models.Role{
		{Name: "Administrator", KdRole: "admin"},
		{Name: "Organizer", KdRole: "organizer"},
		{Name: "Participant", KdRole: "participant"},
	}
	for _, r := range roles {
		var existing models.Role
		if err := db.Where("kd_role = ?", r.KdRole).First(&existing).Error; err != nil {
			db.Create(&r)
		}
	}
}

func seedBanks(db *gorm.DB) {
	banks := []models.Bank{
		{BankName: "Bank BCA", KdBank: "014"},
		{BankName: "Bank Mandiri", KdBank: "008"},
		{BankName: "Bank BNI", KdBank: "009"},
		{BankName: "Bank BRI", KdBank: "002"},
		{BankName: "Bank Permata", KdBank: "013"},
		{BankName: "Bank Danamon", KdBank: "011"},
		{BankName: "Bank CIMB Niaga", KdBank: "022"},
		{BankName: "Bank Panin", KdBank: "019"},
		{BankName: "Bank OCBC NISP", KdBank: "028"},
		{BankName: "Bank BTN", KdBank: "200"},
	}
	for _, b := range banks {
		var existing models.Bank
		if err := db.Where("kd_bank = ?", b.KdBank).First(&existing).Error; err != nil {
			db.Create(&b)
		}
	}
}

func seedCategories(db *gorm.DB) {
	categories := []models.Category{
		{CategoryName: "Creative Arts"},
		{CategoryName: "Technology"},
		{CategoryName: "Photography"},
		{CategoryName: "Music"},
		{CategoryName: "Cooking"},
		{CategoryName: "Fitness"},
		{CategoryName: "Business"},
		{CategoryName: "Language"},
	}
	for _, c := range categories {
		var existing models.Category
		if err := db.Where("category_name = ?", c.CategoryName).First(&existing).Error; err != nil {
			db.Create(&c)
		}
	}
}

func seedFacilities(db *gorm.DB) {
	facilities := []models.Facility{
		{FacilityName: "WiFi"},
		{FacilityName: "Parking"},
		{FacilityName: "Snacks & Drinks"},
		{FacilityName: "Lunch Included"},
		{FacilityName: "Certificate"},
		{FacilityName: "Workshop Kit"},
		{FacilityName: "Air Conditioning"},
		{FacilityName: "Projector & Screen"},
		{FacilityName: "Recording"},
		{FacilityName: "Live Streaming"},
	}
	for _, f := range facilities {
		var existing models.Facility
		if err := db.Where("facility_name = ?", f.FacilityName).First(&existing).Error; err != nil {
			db.Create(&f)
		}
	}
}

func seedUsers(db *gorm.DB) {
	users := []struct {
		Name     string
		Email    string
		Password string
		KdRole   string
	}{
		{"Admin Workshopin", "admin@workshopin.com", "admin12345", "admin"},
		{"Sarah Mitchell", "mitchell@example.com", "org12345678", "organizer"},
		{"John Doe", "doe@example.com", "user12345678", "participant"},
		{"Jane Wilson", "jane@example.com", "user12345678", "participant"},
		{"Mike Chen", "mike@example.com", "user12345678", "participant"},
	}
	for _, u := range users {
		var existing models.User
		if err := db.Where("email = ?", u.Email).First(&existing).Error; err == nil {
			continue
		}
		var role models.Role
		if err := db.Where("kd_role = ?", u.KdRole).First(&role).Error; err != nil {
			continue
		}
		hash, _ := bcrypt.GenerateFromPassword([]byte(u.Password), 12)
		now := time.Now()
		user := models.User{
			RoleID:          role.ID,
			Name:            u.Name,
			Email:           u.Email,
			Password:        string(hash),
			EmailVerifiedAt: &now,
		}
		db.Create(&user)
	}
}

func seedOrganizers(db *gorm.DB) {
	var user models.User
	if err := db.Where("email = ?", "mitchell@example.com").First(&user).Error; err != nil {
		return
	}
	var existing models.Organizer
	if err := db.Where("user_id = ?", user.ID).First(&existing).Error; err == nil {
		return
	}
	org := models.Organizer{
		UserID:             user.ID,
		OrganizationName:   "Creative Hub Studio",
		Description:        "We host creative workshops for art lovers, photographers, and makers. Join our community of passionate creators.",
		VerificationStatus: "approved",
		FraudStatus:        "safe",
		InstagramURL:       "https://instagram.com/creativehub",
		WebsiteURL:         "https://creativehub.studio",
	}
	db.Create(&org)
}

func seedBankAccountOrganizers(db *gorm.DB) {
	var org models.Organizer
	if err := db.Joins("User").Where("User.email = ?", "mitchell@example.com").First(&org).Error; err != nil {
		return
	}
	var bank models.Bank
	if err := db.Where("kd_bank = ?", "014").First(&bank).Error; err != nil {
		return
	}
	var existing models.BankAccountOrganizer
	if err := db.Where("organizer_id = ?", org.ID).First(&existing).Error; err == nil {
		return
	}
	account := models.BankAccountOrganizer{
		OrganizerID:       org.ID,
		BankID:            bank.ID,
		BankAccountName:   "Creative Hub Studio",
		BankAccountNumber: "1234567890",
	}
	db.Create(&account)
}

func seedEvents(db *gorm.DB) {
	var org models.Organizer
	if err := db.Joins("User").Where("User.email = ?", "mitchell@example.com").First(&org).Error; err != nil {
		return
	}

	catMap := make(map[string]uint64)
	var cats []models.Category
	db.Find(&cats)
	for _, c := range cats {
		catMap[c.CategoryName] = c.ID
	}

	now := time.Now()
	events := []models.Event{
		{
			CategoryID:  catMap["Creative Arts"],
			OrganizerID: org.ID,
			Title:       "Watercolor Painting for Beginners",
			Slug:        "watercolor-painting-beginners",
			Description: "Learn the basics of watercolor painting in this hands-on workshop. Perfect for absolute beginners who want to explore their creative side. We provide all materials including brushes, paints, and premium watercolor paper.",
			EventType:   "offline",
			BannerURL:   "https://images.unsplash.com/photo-1460661419201-fd4cecdf8a8b?w=800&h=400&fit=crop",
			Location:    "Creative Hub Studio, Jakarta Selatan",
			StartDate:   now.AddDate(0, 0, 7),
			EndDate:     now.AddDate(0, 0, 7).Add(3 * time.Hour),
			Quota:       20,
			Visibility:  "published",
		},
		{
			CategoryID:  catMap["Photography"],
			OrganizerID: org.ID,
			Title:       "Street Photography Masterclass",
			Slug:        "street-photography-masterclass",
			Description: "Master the art of street photography with award-winning photographer. Learn composition, timing, and storytelling through your lens. We will explore the streets of Jakarta together and capture authentic moments.",
			EventType:   "offline",
			BannerURL:   "https://images.unsplash.com/photo-1452587925148-ce544e77e70d?w=800&h=400&fit=crop",
			Location:    "Meeting Point: Monas, Central Jakarta",
			StartDate:   now.AddDate(0, 0, 14),
			EndDate:     now.AddDate(0, 0, 14).Add(4 * time.Hour),
			Quota:       15,
			Visibility:  "published",
		},
		{
			CategoryID:  catMap["Technology"],
			OrganizerID: org.ID,
			Title:       "Introduction to Web Development",
			Slug:        "intro-web-development",
			Description: "Start your journey into web development. This workshop covers HTML, CSS, and JavaScript fundamentals with hands-on projects. By the end, you will have built your first website from scratch.",
			EventType:   "online",
			BannerURL:   "https://images.unsplash.com/photo-1461749280684-dccba630e2f6?w=800&h=400&fit=crop",
			Location:    "Zoom Online",
			StartDate:   now.AddDate(0, 0, 10),
			EndDate:     now.AddDate(0, 0, 10).Add(5 * time.Hour),
			Quota:       50,
			Visibility:  "published",
		},
		{
			CategoryID:  catMap["Cooking"],
			OrganizerID: org.ID,
			Title:       "Japanese Home Cooking",
			Slug:        "japanese-home-cooking",
			Description: "Learn to cook authentic Japanese dishes at home. From ramen to tamagoyaki, discover the secrets of Japanese home cuisine. All ingredients and tools provided.",
			EventType:   "offline",
			BannerURL:   "https://images.unsplash.com/photo-1556910103-1c02745aae4d?w=800&h=400&fit=crop",
			Location:    "Cooking Lab, Kemang, Jakarta Selatan",
			StartDate:   now.AddDate(0, 0, 21),
			EndDate:     now.AddDate(0, 0, 21).Add(3 * time.Hour),
			Quota:       12,
			Visibility:  "published",
		},
		{
			CategoryID:  catMap["Music"],
			OrganizerID: org.ID,
			Title:       "Ukulele for Beginners",
			Slug:        "ukulele-beginners",
			Description: "Pick up the ukulele and learn to play your favorite songs in just one session. No prior music experience needed. Ukulele provided for the workshop duration.",
			EventType:   "offline",
			BannerURL:   "https://images.unsplash.com/photo-1510915361894-db8b60106cb1?w=800&h=400&fit=crop",
			Location:    "Music Room, Gandaria City, Jakarta",
			StartDate:   now.AddDate(0, 0, 5),
			EndDate:     now.AddDate(0, 0, 5).Add(2 * time.Hour),
			Quota:       25,
			Visibility:  "published",
		},
		{
			CategoryID:  catMap["Fitness"],
			OrganizerID: org.ID,
			Title:       "Morning Yoga Flow",
			Slug:        "morning-yoga-flow",
			Description: "Start your weekend with a refreshing yoga session. Suitable for all levels, focusing on flexibility, strength, and mindfulness. Bring your own mat or rent one at the venue.",
			EventType:   "offline",
			BannerURL:   "https://images.unsplash.com/photo-1544367567-0f2fcb009e0b?w=800&h=400&fit=crop",
			Location:    "Car Free Day, Sudirman, Jakarta",
			StartDate:   now.AddDate(0, 0, 3),
			EndDate:     now.AddDate(0, 0, 3).Add(2 * time.Hour),
			Quota:       30,
			Visibility:  "published",
		},
		{
			CategoryID:  catMap["Business"],
			OrganizerID: org.ID,
			Title:       "Digital Marketing Strategy Workshop",
			Slug:        "digital-marketing-strategy",
			Description: "Learn the latest digital marketing strategies to grow your business. Covers social media, SEO, content marketing, and paid advertising with real case studies.",
			EventType:   "hybrid",
			BannerURL:   "https://images.unsplash.com/photo-1557804506-669a67965ba0?w=800&h=400&fit=crop",
			Location:    "WeWork, Sudirman, Jakarta + Zoom",
			StartDate:   now.AddDate(0, 0, 12),
			EndDate:     now.AddDate(0, 0, 12).Add(6 * time.Hour),
			Quota:       40,
			Visibility:  "published",
		},
		{
			CategoryID:  catMap["Language"],
			OrganizerID: org.ID,
			Title:       "Conversational Bahasa Indonesia",
			Slug:        "conversational-bahasa-indonesia",
			Description: "Learn practical Bahasa Indonesia for daily conversation. Perfect for expats and travelers who want to communicate with locals. Interactive and fun learning approach.",
			EventType:   "online",
			BannerURL:   "https://images.unsplash.com/photo-1457369804613-52c61a468e7d?w=800&h=400&fit=crop",
			Location:    "Google Meet",
			StartDate:   now.AddDate(0, 0, 9),
			EndDate:     now.AddDate(0, 0, 9).Add(2 * time.Hour),
			Quota:       20,
			Visibility:  "published",
		},
		{
			CategoryID:  catMap["Creative Arts"],
			OrganizerID: org.ID,
			Title:       "Pottery Making Workshop",
			Slug:        "pottery-making-workshop",
			Description: "Get your hands dirty and create beautiful pottery pieces. Learn hand-building techniques and wheel throwing. All materials and firing included.",
			EventType:   "offline",
			BannerURL:   "https://images.unsplash.com/photo-1565193566173-7a0ee3dbe261?w=800&h=400&fit=crop",
			Location:    "Clay Studio, Bintaro, Tangerang Selatan",
			StartDate:   now.AddDate(0, -1, 0),
			EndDate:     now.AddDate(0, -1, 0).Add(4 * time.Hour),
			Quota:       10,
			Visibility:  "completed",
		},
		{
			CategoryID:  catMap["Technology"],
			OrganizerID: org.ID,
			Title:       "Data Science with Python",
			Slug:        "data-science-python",
			Description: "Draft workshop — Learn data analysis and visualization using Python, pandas, and matplotlib.",
			EventType:   "online",
			Location:    "Zoom",
			StartDate:   now.AddDate(0, 1, 0),
			EndDate:     now.AddDate(0, 1, 0).Add(5 * time.Hour),
			Quota:       30,
			Visibility:  "draft",
		},
	}

	for _, e := range events {
		var existing models.Event
		if err := db.Where("slug = ?", e.Slug).First(&existing).Error; err != nil {
			db.Create(&e)
		}
	}
}

func seedEventFacilities(db *gorm.DB) {
	// Only seed if event_facilities is empty
	var count int64
	db.Model(&models.EventFacility{}).Count(&count)
	if count > 0 {
		return
	}

	// Build a facility name -> ID map
	var allFacilities []models.Facility
	db.Find(&allFacilities)
	facMap := make(map[string]uint64)
	for _, f := range allFacilities {
		facMap[f.FacilityName] = f.ID
	}

	// Assign facilities to events by slug
	type eventFacility struct {
		slug       string
		facilities []string
	}
	links := []eventFacility{
		{"watercolor-painting-beginners", []string{"WiFi", "Snacks & Drinks", "Workshop Kit", "Certificate"}},
		{"pottery-making-workshop", []string{"WiFi", "Parking", "Workshop Kit", "Certificate"}},
		{"street-photography-masterclass", []string{"WiFi", "Certificate"}},
		{"guitar-basics-workshop", []string{"WiFi", "Parking", "Air Conditioning"}},
		{"sushi-making-class", []string{"WiFi", "Parking", "Lunch Included", "Workshop Kit"}},
		{"morning-yoga-session", []string{"Parking", "Workshop Kit", "Certificate"}},
		{"digital-marketing-seminar", []string{"WiFi", "Parking", "Projector & Screen", "Snacks & Drinks"}},
		{"japanese-conversation-club", []string{"WiFi", "Air Conditioning"}},
		{"data-science-python-workshop", []string{"WiFi", "Parking", "Projector & Screen", "Certificate", "Recording"}},
		{"figure-drawing-session", []string{"WiFi", "Workshop Kit"}},
		{"modern-dance-workshop", []string{"WiFi", "Air Conditioning", "Workshop Kit"}},
		{"entrepreneurship-bootcamp", []string{"WiFi", "Parking", "Projector & Screen", "Lunch Included", "Certificate", "Live Streaming"}},
	}

	for _, link := range links {
		var event models.Event
		if err := db.Where("slug = ?", link.slug).First(&event).Error; err != nil {
			continue
		}
		for _, fname := range link.facilities {
			fid, ok := facMap[fname]
			if !ok {
				continue
			}
			ef := models.EventFacility{
				EventID:    event.ID,
				FacilityID: fid,
			}
			db.Create(&ef)
		}
	}
}

func seedTickets(db *gorm.DB) {
	var org models.Organizer
	if err := db.Joins("User").Where("User.email = ?", "mitchell@example.com").First(&org).Error; err != nil {
		return
	}

	var events []models.Event
	db.Where("organizer_id = ?", org.ID).Find(&events)

	now := time.Now()
	ticketDefs := map[string][]models.Ticket{
		"watercolor-painting-beginners": {
			{Name: "Early Bird", Price: 150000, Quantity: 10, SalesStart: now.AddDate(0, 0, -30), SalesEnd: now.AddDate(0, 0, 3)},
			{Name: "Regular", Price: 250000, Quantity: 10, SalesStart: now.AddDate(0, 0, -15), SalesEnd: now.AddDate(0, 0, 6)},
		},
		"street-photography-masterclass": {
			{Name: "Regular", Price: 350000, Quantity: 15, SalesStart: now.AddDate(0, 0, -20), SalesEnd: now.AddDate(0, 0, 12)},
		},
		"intro-web-development": {
			{Name: "Free Tier", Price: 0, Quantity: 30, SalesStart: now.AddDate(0, 0, -30), SalesEnd: now.AddDate(0, 0, 8)},
			{Name: "Premium", Price: 199000, Quantity: 20, SalesStart: now.AddDate(0, 0, -20), SalesEnd: now.AddDate(0, 0, 9)},
		},
		"japanese-home-cooking": {
			{Name: "Regular", Price: 300000, Quantity: 12, SalesStart: now.AddDate(0, 0, -15), SalesEnd: now.AddDate(0, 0, 19)},
		},
		"ukulele-beginners": {
			{Name: "Regular", Price: 175000, Quantity: 25, SalesStart: now.AddDate(0, 0, -10), SalesEnd: now.AddDate(0, 0, 4)},
		},
		"morning-yoga-flow": {
			{Name: "Regular", Price: 100000, Quantity: 30, SalesStart: now.AddDate(0, 0, -14), SalesEnd: now.AddDate(0, 0, 2)},
		},
		"digital-marketing-strategy": {
			{Name: "Early Bird", Price: 400000, Quantity: 20, SalesStart: now.AddDate(0, 0, -25), SalesEnd: now.AddDate(0, 0, 5)},
			{Name: "Regular", Price: 550000, Quantity: 20, SalesStart: now.AddDate(0, 0, -10), SalesEnd: now.AddDate(0, 0, 11)},
		},
		"conversational-bahasa-indonesia": {
			{Name: "Regular", Price: 125000, Quantity: 20, SalesStart: now.AddDate(0, 0, -20), SalesEnd: now.AddDate(0, 0, 7)},
		},
		"pottery-making-workshop": {
			{Name: "Regular", Price: 350000, Quantity: 10, SalesStart: now.AddDate(0, 0, -60), SalesEnd: now.AddDate(0, -1, -1)},
		},
	}

	for _, event := range events {
		tickets, ok := ticketDefs[event.Slug]
		if !ok {
			continue
		}
		for _, t := range tickets {
			var existing models.Ticket
			if err := db.Where("event_id = ? AND name = ?", event.ID, t.Name).First(&existing).Error; err != nil {
				t.EventID = event.ID
				db.Create(&t)
			}
		}
	}
}

func seedParticipants(db *gorm.DB) {
	var event models.Event
	if err := db.Where("slug = ?", "pottery-making-workshop").First(&event).Error; err != nil {
		return
	}
	var ticket models.Ticket
	if err := db.Where("event_id = ? AND name = ?", event.ID, "Regular").First(&ticket).Error; err != nil {
		return
	}

	participants := []struct {
		Email string
		Name  string
	}{
		{"doe@example.com", "John Doe"},
		{"jane@example.com", "Jane Wilson"},
		{"mike@example.com", "Mike Chen"},
	}

	for i, p := range participants {
		var user models.User
		if err := db.Where("email = ?", p.Email).First(&user).Error; err != nil {
			continue
		}
		var existing models.Participant
		if err := db.Where("user_id = ? AND event_id = ?", user.ID, event.ID).First(&existing).Error; err == nil {
			continue
		}
		status := "registered"
		if i == 0 {
			status = "checked_in"
		}
		part := models.Participant{
			UserID:           user.ID,
			EventID:          event.ID,
			TicketID:         ticket.ID,
			ParticipantName:  p.Name,
			ParticipantEmail: p.Email,
			ParticipantPhone: fmt.Sprintf("0812345678%d", i),
			AttendanceStatus: status,
		}
		db.Create(&part)
	}

	// Also register John for watercolor painting
	var watercolorEvent models.Event
	if err := db.Where("slug = ?", "watercolor-painting-beginners").First(&watercolorEvent).Error; err != nil {
		return
	}
	var watercolorTicket models.Ticket
	if err := db.Where("event_id = ? AND name = ?", watercolorEvent.ID, "Regular").First(&watercolorTicket).Error; err != nil {
		return
	}
	var johnUser models.User
	if err := db.Where("email = ?", "doe@example.com").First(&johnUser).Error; err != nil {
		return
	}
	var existingJohn models.Participant
	if err := db.Where("user_id = ? AND event_id = ?", johnUser.ID, watercolorEvent.ID).First(&existingJohn).Error; err != nil {
		db.Create(&models.Participant{
			UserID:           johnUser.ID,
			EventID:          watercolorEvent.ID,
			TicketID:         watercolorTicket.ID,
			ParticipantName:  "John Doe",
			ParticipantEmail: "doe@example.com",
			ParticipantPhone: "08123456780",
			AttendanceStatus: "registered",
		})
	}
}

func seedTransactions(db *gorm.DB) {
	var event models.Event
	if err := db.Where("slug = ?", "pottery-making-workshop").First(&event).Error; err != nil {
		return
	}
	var ticket models.Ticket
	if err := db.Where("event_id = ? AND name = ?", event.ID, "Regular").First(&ticket).Error; err != nil {
		return
	}

	var participants []models.Participant
	db.Where("event_id = ?", event.ID).Find(&participants)

	for i, p := range participants {
		var existing models.Transaction
		if err := db.Where("participant_id = ?", p.ID).First(&existing).Error; err == nil {
			continue
		}
		paidAt := time.Now().AddDate(0, -1, -1)
		status := "paid"
		extRef := fmt.Sprintf("TXN-POTTER-%d", i+1)
		if i == 2 {
			status = "pending"
			extRef = fmt.Sprintf("TXN-POTTER-PEND-%d", i+1)
		}
		tx := models.Transaction{
			ParticipantID:     p.ID,
			PaymentMethod:     "qris",
			PaymentGateway:    "xendit",
			ExternalReference: extRef,
			GrossAmount:       ticket.Price,
			PlatformFee:       ticket.Price * 0.05,
			OrganizerAmount:   ticket.Price * 0.95,
			PaymentStatus:     status,
		}
		if status == "paid" {
			tx.PaidAt = &paidAt
		}
		db.Create(&tx)
	}
}

func seedSettlements(db *gorm.DB) {
	var org models.Organizer
	if err := db.Joins("User").Where("User.email = ?", "mitchell@example.com").First(&org).Error; err != nil {
		return
	}
	var existing models.Settlement
	if err := db.Where("organizer_id = ?", org.ID).First(&existing).Error; err == nil {
		return
	}

	now := time.Now()
	requested := now.AddDate(0, -1, 0)
	settled := now.AddDate(0, 0, -7)

	settlements := []models.Settlement{
		{
			OrganizerID:      org.ID,
			Amount:           997500,
			SettlementStatus: "completed",
			RequestedAt:      &requested,
			SettledAt:        &settled,
		},
		{
			OrganizerID:      org.ID,
			Amount:           332500,
			SettlementStatus: "pending",
			RequestedAt:      &now,
		},
		{
			OrganizerID:      org.ID,
			Amount:           250000,
			SettlementStatus: "processing",
			RequestedAt:      &now,
		},
	}
	for _, s := range settlements {
		db.Create(&s)
	}
}

func seedRefunds(db *gorm.DB) {
	var event models.Event
	if err := db.Where("slug = ?", "pottery-making-workshop").First(&event).Error; err != nil {
		return
	}
	var janeUser models.User
	if err := db.Where("email = ?", "jane@example.com").First(&janeUser).Error; err != nil {
		return
	}
	var janePart models.Participant
	if err := db.Where("user_id = ? AND event_id = ?", janeUser.ID, event.ID).First(&janePart).Error; err != nil {
		return
	}
	var tx models.Transaction
	if err := db.Where("participant_id = ?", janePart.ID).First(&tx).Error; err != nil {
		return
	}
	var existing models.Refund
	if err := db.Where("transaction_id = ?", tx.ID).First(&existing).Error; err == nil {
		return
	}

	now := time.Now()
	refund := models.Refund{
		TransactionID:  tx.ID,
		RefundReason:   "I cannot attend due to a scheduling conflict. Please process my refund.",
		RefundStatus:   "pending",
		RefundedAmount: tx.GrossAmount,
		RequestedAt:    &now,
	}
	db.Create(&refund)
}

func seedSupportTickets(db *gorm.DB) {
	var johnUser models.User
	if err := db.Where("email = ?", "doe@example.com").First(&johnUser).Error; err != nil {
		return
	}

	tickets := []models.SupportTicket{
		{
			UserID:   johnUser.ID,
			Category: "platform_issue",
			Subject:  "Unable to upload profile photo",
			Message:  "I have been trying to upload a profile photo but keep getting an error. The file is under 2MB and is a JPG format. Please help me resolve this issue.",
			Status:   "open",
		},
		{
			UserID:   johnUser.ID,
			Category: "payment_issue",
			Subject:  "Payment not reflected in my account",
			Message:  "I made a payment for the Pottery Workshop via QRIS but the status still shows as pending. I have the payment receipt. Please check and update my registration status.",
			Status:   "in_progress",
		},
	}

	for _, t := range tickets {
		var existing models.SupportTicket
		if err := db.Where("user_id = ? AND subject = ?", t.UserID, t.Subject).First(&existing).Error; err != nil {
			db.Create(&t)
		}
	}
}

func seedCheckins(db *gorm.DB) {
	var johnUser models.User
	if err := db.Where("email = ?", "doe@example.com").First(&johnUser).Error; err != nil {
		return
	}
	var event models.Event
	if err := db.Where("slug = ?", "pottery-making-workshop").First(&event).Error; err != nil {
		return
	}
	var johnPart models.Participant
	if err := db.Where("user_id = ? AND event_id = ?", johnUser.ID, event.ID).First(&johnPart).Error; err != nil {
		return
	}
	var existing models.EventCheckin
	if err := db.Where("participant_id = ?", johnPart.ID).First(&existing).Error; err == nil {
		return
	}

	checkin := models.EventCheckin{
		ParticipantID: johnPart.ID,
		CheckedInAt:   time.Now().AddDate(0, -1, 0),
	}
	db.Create(&checkin)
}
