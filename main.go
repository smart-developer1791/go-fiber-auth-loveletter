package main

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primarykey"`
	Email     string    `gorm:"uniqueIndex;not null"`
	Phone     string    `gorm:"not null"`
	Password  string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]Session
}

type Session struct {
	UserID    uint
	ExpiresAt time.Time
}

var (
	db       *gorm.DB
	sessions = &SessionStore{sessions: make(map[string]Session)}
)

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("loveletter.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	db.AutoMigrate(&User{})
	seedDefaultUser()
	sessions.StartCleanup(15 * time.Minute)

	engine := html.New("./templates", ".html")
	app := fiber.New(fiber.Config{
		Views: engine,
	})

	// Pages
	app.Get("/", handleIndex)

	// API
	app.Post("/api/login", handleLogin)
	app.Post("/api/register", handleRegister)
	app.Post("/api/validate", handleValidation)
	app.Get("/api/user", handleGetUser)
	app.Put("/api/user", handleUpdateUser)
	app.Post("/api/logout", handleLogout)
	app.Get("/api/check-session", handleCheckSession)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("💌 Love Letter Auth running on http://localhost:%s", port)
	log.Fatal(app.Listen(":" + port))
}

func seedDefaultUser() {
	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("love2025"), bcrypt.DefaultCost)
		defaultUser := User{
			Email:    "beloved@loveletter.heart",
			Phone:    "+1 (214) 214-2025",
			Password: string(hashedPassword),
		}
		db.Create(&defaultUser)
		log.Println("💌 Default user created: beloved@loveletter.heart / love2025")
	}
}

func (s *SessionStore) Set(sessionID string, userID uint, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[sessionID] = Session{
		UserID:    userID,
		ExpiresAt: time.Now().Add(ttl),
	}
}

func (s *SessionStore) GetUserID(sessionID string) (uint, bool) {
	s.mu.RLock()
	session, exists := s.sessions[sessionID]
	s.mu.RUnlock()
	if !exists {
		return 0, false
	}

	if time.Now().After(session.ExpiresAt) {
		s.Delete(sessionID)
		return 0, false
	}

	return session.UserID, true
}

func (s *SessionStore) Delete(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
}

func (s *SessionStore) CleanupExpired() {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()

	for sessionID, session := range s.sessions {
		if now.After(session.ExpiresAt) {
			delete(s.sessions, sessionID)
		}
	}
}

func (s *SessionStore) StartCleanup(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			s.CleanupExpired()
		}
	}()
}

func generateSessionID() (string, error) {
	sessionIDBytes := make([]byte, 32)
	if _, err := rand.Read(sessionIDBytes); err != nil {
		return "", err
	}

	return hex.EncodeToString(sessionIDBytes), nil
}

func shouldUseSecureCookies(c *fiber.Ctx) bool {
	override := strings.ToLower(strings.TrimSpace(os.Getenv("COOKIE_SECURE")))
	if override != "" {
		return override == "1" || override == "true" || override == "yes"
	}

	if strings.EqualFold(c.Protocol(), "https") {
		return true
	}

	return strings.EqualFold(strings.TrimSpace(c.Get("X-Forwarded-Proto")), "https")
}

func handleIndex(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{})
}

func handleCheckSession(c *fiber.Ctx) error {
	sessionID := c.Cookies("session_id")
	if sessionID == "" {
		return c.JSON(fiber.Map{"authenticated": false})
	}

	userID, exists := sessions.GetUserID(sessionID)
	if !exists {
		return c.JSON(fiber.Map{"authenticated": false})
	}

	var user User
	if err := db.First(&user, userID).Error; err != nil {
		return c.JSON(fiber.Map{"authenticated": false})
	}

	return c.JSON(fiber.Map{
		"authenticated": true,
		"user": fiber.Map{
			"email": user.Email,
			"phone": user.Phone,
		},
	})
}

type LoginRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	RememberMe bool   `json:"rememberMe"`
}

type RegisterRequest struct {
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
}

type UpdateUserRequest struct {
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	NewPassword string `json:"newPassword,omitempty"`
}

type ValidationRequest struct {
	Field string `json:"field"`
	Value string `json:"value"`
	Extra string `json:"extra,omitempty"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Field   string      `json:"field,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func handleLogin(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(APIResponse{Success: false, Message: "Invalid request", Field: "general"})
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Email == "" {
		return c.JSON(APIResponse{Success: false, Message: "Please write your address", Field: "email"})
	}

	if req.Password == "" {
		return c.JSON(APIResponse{Success: false, Message: "Please write your secret", Field: "password"})
	}

	var user User
	if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return c.JSON(APIResponse{Success: false, Message: "No letter found from this address", Field: "email"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.JSON(APIResponse{Success: false, Message: "The secret word is incorrect", Field: "password"})
	}

	sessionID, err := generateSessionID()
	if err != nil {
		return c.JSON(APIResponse{Success: false, Message: "Failed to create session", Field: "general"})
	}

	sessionTTL := 24 * time.Hour
	if req.RememberMe {
		sessionTTL = 30 * 24 * time.Hour
	}
	maxAge := int(sessionTTL.Seconds())
	sessions.Set(sessionID, user.ID, sessionTTL)

	c.Cookie(&fiber.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		HTTPOnly: true,
		Secure:   shouldUseSecureCookies(c),
		MaxAge:   maxAge,
		SameSite: "Lax",
	})

	return c.JSON(APIResponse{
		Success: true,
		Message: "Your letter has been opened 💌",
		Data: fiber.Map{
			"email": user.Email,
			"phone": user.Phone,
		},
	})
}

func handleRegister(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(APIResponse{Success: false, Message: "Invalid request", Field: "general"})
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)

	if err := validateEmail(req.Email); err != "" {
		return c.JSON(APIResponse{Success: false, Message: err, Field: "email"})
	}

	if err := validatePhone(req.Phone); err != "" {
		return c.JSON(APIResponse{Success: false, Message: err, Field: "phone"})
	}

	if err := validatePassword(req.Password); err != "" {
		return c.JSON(APIResponse{Success: false, Message: err, Field: "password"})
	}

	if req.Password != req.ConfirmPassword {
		return c.JSON(APIResponse{Success: false, Message: "The words don't match", Field: "confirmPassword"})
	}

	var existing User
	if db.Where("email = ?", req.Email).First(&existing).Error == nil {
		return c.JSON(APIResponse{Success: false, Message: "This address already exists", Field: "email"})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(APIResponse{Success: false, Message: "Failed to seal your letter", Field: "general"})
	}

	user := User{
		Email:    req.Email,
		Phone:    req.Phone,
		Password: string(hashedPassword),
	}

	if err := db.Create(&user).Error; err != nil {
		return c.JSON(APIResponse{Success: false, Message: "Failed to send letter", Field: "general"})
	}

	sessionID, err := generateSessionID()
	if err != nil {
		return c.JSON(APIResponse{Success: false, Message: "Failed to create session", Field: "general"})
	}
	sessions.Set(sessionID, user.ID, 24*time.Hour)

	c.Cookie(&fiber.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		HTTPOnly: true,
		Secure:   shouldUseSecureCookies(c),
		MaxAge:   86400,
		SameSite: "Lax",
	})

	return c.JSON(APIResponse{
		Success: true,
		Message: "Your love letter is complete 💌",
		Data: fiber.Map{
			"email": user.Email,
			"phone": user.Phone,
		},
	})
}

func handleValidation(c *fiber.Ctx) error {
	var req ValidationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(APIResponse{Success: false, Message: "Invalid request"})
	}

	switch req.Field {
	case "email":
		if err := validateEmail(req.Value); err != "" {
			return c.JSON(APIResponse{Success: false, Message: err, Field: "email"})
		}
		var existing User
		if db.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Value))).First(&existing).Error == nil {
			return c.JSON(APIResponse{Success: false, Message: "This address is taken", Field: "email"})
		}
		return c.JSON(APIResponse{Success: true, Message: "Address available ✓", Field: "email"})

	case "email_update":
		if err := validateEmail(req.Value); err != "" {
			return c.JSON(APIResponse{Success: false, Message: err, Field: "email"})
		}

		sessionID := c.Cookies("session_id")
		if sessionID == "" {
			return c.Status(401).JSON(APIResponse{Success: false, Message: "Not authenticated", Field: "email"})
		}

		userID, exists := sessions.GetUserID(sessionID)
		if !exists {
			return c.Status(401).JSON(APIResponse{Success: false, Message: "Session expired", Field: "email"})
		}

		var existing User
		if db.Where("email = ? AND id != ?", strings.ToLower(strings.TrimSpace(req.Value)), userID).First(&existing).Error == nil {
			return c.JSON(APIResponse{Success: false, Message: "This address is taken", Field: "email"})
		}
		return c.JSON(APIResponse{Success: true, Message: "Address available ✓", Field: "email"})

	case "phone":
		if err := validatePhone(req.Value); err != "" {
			return c.JSON(APIResponse{Success: false, Message: err, Field: "phone"})
		}
		return c.JSON(APIResponse{Success: true, Message: "Valid ✓", Field: "phone"})

	case "password":
		if err := validatePassword(req.Value); err != "" {
			return c.JSON(APIResponse{Success: false, Message: err, Field: "password"})
		}
		return c.JSON(APIResponse{Success: true, Message: "Strong secret ✓", Field: "password"})

	case "confirmPassword":
		if req.Value != req.Extra {
			return c.JSON(APIResponse{Success: false, Message: "Words don't match", Field: "confirmPassword"})
		}
		return c.JSON(APIResponse{Success: true, Message: "Words match ✓", Field: "confirmPassword"})

	case "login_email":
		email := strings.ToLower(strings.TrimSpace(req.Value))
		if email == "" {
			return c.JSON(APIResponse{Success: false, Message: "Write your address", Field: "email"})
		}
		var user User
		if db.Where("email = ?", email).First(&user).Error != nil {
			return c.JSON(APIResponse{Success: false, Message: "No letter found", Field: "email"})
		}
		return c.JSON(APIResponse{Success: true, Message: "Letter found ✓", Field: "email"})
	}

	return c.JSON(APIResponse{Success: true})
}

func handleGetUser(c *fiber.Ctx) error {
	sessionID := c.Cookies("session_id")
	if sessionID == "" {
		return c.Status(401).JSON(APIResponse{Success: false, Message: "Not authenticated"})
	}

	userID, exists := sessions.GetUserID(sessionID)
	if !exists {
		return c.Status(401).JSON(APIResponse{Success: false, Message: "Session expired"})
	}

	var user User
	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(APIResponse{Success: false, Message: "User not found"})
	}

	return c.JSON(APIResponse{
		Success: true,
		Data: fiber.Map{
			"email": user.Email,
			"phone": user.Phone,
		},
	})
}

func handleUpdateUser(c *fiber.Ctx) error {
	sessionID := c.Cookies("session_id")
	if sessionID == "" {
		return c.Status(401).JSON(APIResponse{Success: false, Message: "Not authenticated"})
	}

	userID, exists := sessions.GetUserID(sessionID)
	if !exists {
		return c.Status(401).JSON(APIResponse{Success: false, Message: "Session expired"})
	}

	var user User
	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(APIResponse{Success: false, Message: "User not found"})
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(APIResponse{Success: false, Message: "Invalid request", Field: "general"})
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)

	if err := validateEmail(req.Email); err != "" {
		return c.JSON(APIResponse{Success: false, Message: err, Field: "email"})
	}

	if err := validatePhone(req.Phone); err != "" {
		return c.JSON(APIResponse{Success: false, Message: err, Field: "phone"})
	}

	// Check if email is taken by another user
	var existing User
	if db.Where("email = ? AND id != ?", req.Email, userID).First(&existing).Error == nil {
		return c.JSON(APIResponse{Success: false, Message: "This address is taken", Field: "email"})
	}

	user.Email = req.Email
	user.Phone = req.Phone

	if req.NewPassword != "" {
		if err := validatePassword(req.NewPassword); err != "" {
			return c.JSON(APIResponse{Success: false, Message: err, Field: "newPassword"})
		}
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			return c.JSON(APIResponse{Success: false, Message: "Failed to update", Field: "general"})
		}
		user.Password = string(hashedPassword)
	}

	if err := db.Save(&user).Error; err != nil {
		return c.JSON(APIResponse{Success: false, Message: "Failed to update", Field: "general"})
	}

	return c.JSON(APIResponse{
		Success: true,
		Message: "Your letter has been rewritten 💌",
		Data: fiber.Map{
			"email": user.Email,
			"phone": user.Phone,
		},
	})
}

func handleLogout(c *fiber.Ctx) error {
	sessionID := c.Cookies("session_id")
	if sessionID != "" {
		sessions.Delete(sessionID)
	}

	c.Cookie(&fiber.Cookie{
		Name:     "session_id",
		Value:    "",
		HTTPOnly: true,
		Secure:   shouldUseSecureCookies(c),
		MaxAge:   -1,
		SameSite: "Lax",
	})

	return c.JSON(APIResponse{Success: true, Message: "Letter sealed"})
}

func validateEmail(email string) string {
	email = strings.TrimSpace(email)
	if email == "" {
		return "Address is required"
	}
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return "Invalid address format"
	}
	return ""
}

func validatePhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return "Phone is required"
	}
	digits := regexp.MustCompile(`\d`).FindAllString(phone, -1)
	if len(digits) < 10 {
		return "At least 10 digits"
	}
	if len(digits) > 15 {
		return "Too many digits"
	}
	return ""
}

func validatePassword(password string) string {
	if password == "" {
		return "Secret word required"
	}
	if len(password) < 6 {
		return "At least 6 characters"
	}
	if len(password) > 72 {
		return "Too long"
	}

	hasLetter := false
	hasNumber := false
	for _, char := range password {
		if unicode.IsLetter(char) {
			hasLetter = true
		}
		if unicode.IsDigit(char) {
			hasNumber = true
		}
	}

	if !hasLetter {
		return "Include a letter"
	}
	if !hasNumber {
		return "Include a number"
	}

	return ""
}
