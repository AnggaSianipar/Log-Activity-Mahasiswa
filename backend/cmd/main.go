package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/cors"
)

type User struct {
	ID          int    `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	NIM         string `json:"nim"`
	Role        string `json:"role"`
	ProgramType string `json:"program_type"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
	AdvisorID   int    `json:"advisor_id"`
	AdvisorName string `json:"advisor_name"`
	CompanyName string `json:"company_name"`
	PICName     string `json:"pic_name"`
}

type ActivityLog struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	PeriodID  int    `json:"period_id"`
	Activity  string `json:"activity"`
	Date      string `json:"date"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Result    string `json:"result"`
	PIC       string `json:"pic"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type WeeklySummary struct {
	ID          int      `json:"id"`
	UserID      int      `json:"user_id"`
	PeriodID    int      `json:"period_id"`
	WeekNumber  int      `json:"week_number"`
	Achievement string   `json:"achievement"`
	Problems    string   `json:"problems"`
	NextPlan    string   `json:"next_plan"`
	UpdatedAt   string   `json:"updated_at"`
	Grade       *float64 `json:"grade,omitempty"`
	Feedback    string   `json:"feedback"`
	ReviewedAt  string   `json:"reviewed_at"`
	PICVerified bool     `json:"pic_verified"`
	PICNote     string   `json:"pic_note"`
}

type InternshipPeriod struct {
	ID          int    `json:"id"`
	UserID      int    `json:"user_id"`
	ProgramType string `json:"program_type"`
	PeriodStart string `json:"period_start"`
	PeriodEnd   string `json:"period_end"`
	AdvisorID   int    `json:"advisor_id"`
	AdvisorName string `json:"advisor_name"`
	CompanyName string `json:"company_name"`
	PICName     string `json:"pic_name"`
}

var db *sql.DB

type authContextKey string

const authenticatedUserKey authContextKey = "authenticated-user"

type authenticatedUser struct {
	ID   int
	Role string
}

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./magang.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = initDatabase(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/register", handleRegister)
	mux.HandleFunc("/api/login", handleLogin)
	mux.HandleFunc("/api/logout", handleLogout)
	mux.HandleFunc("/api/profile", handleProfile)
	mux.HandleFunc("/api/periods", handlePeriods)
	mux.HandleFunc("/api/logs", handleLogs)
	mux.HandleFunc("/api/weekly-summary", handleWeeklySummary)
	mux.HandleFunc("/api/staff", handleStaff)
	mux.HandleFunc("/api/role-data", handleRoleData)
	mux.HandleFunc("/api/reviews", handleReviews)
	mux.HandleFunc("/api/final-review", handleFinalReview)
	mux.HandleFunc("/api/mapping", handleMapping)

	handler := cors.New(cors.Options{
		// [PLANT CWE-942 CORS Misconfiguration] - seharusnya whitelist origin tertentu,
		// ini malah memantulkan origin APA PUN + mengizinkan credentials.
		AllowOriginFunc: func(origin string) bool {
			return true
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}).Handler(authMiddleware(mux))

	fmt.Println("Backend Golang berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}

func initDatabase() error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT UNIQUE NOT NULL, password TEXT NOT NULL, nim TEXT DEFAULT '', role TEXT DEFAULT 'mahasiswa', program_type TEXT DEFAULT '', period_start TEXT DEFAULT '', period_end TEXT DEFAULT '')`,
		`CREATE TABLE IF NOT EXISTS internship_periods (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER NOT NULL, program_type TEXT NOT NULL, period_start TEXT NOT NULL, period_end TEXT NOT NULL, advisor_id INTEGER DEFAULT 0, company_name TEXT DEFAULT '', pic_name TEXT DEFAULT '', UNIQUE(user_id, program_type, period_start, period_end))`,
		`CREATE TABLE IF NOT EXISTS activity_logs (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER NOT NULL, activity TEXT NOT NULL, date TEXT NOT NULL, time TEXT DEFAULT '', start_time TEXT DEFAULT '', end_time TEXT DEFAULT '', result TEXT DEFAULT '', pic TEXT DEFAULT '', created_at TEXT NOT NULL, period_id INTEGER)`,
		`CREATE TABLE IF NOT EXISTS weekly_summaries (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER NOT NULL, week_number INTEGER NOT NULL, achievement TEXT NOT NULL, problems TEXT DEFAULT '', next_plan TEXT NOT NULL, updated_at TEXT DEFAULT '', UNIQUE(user_id, week_number))`,
		`CREATE TABLE IF NOT EXISTS weekly_reviews (id INTEGER PRIMARY KEY AUTOINCREMENT, student_id INTEGER NOT NULL, period_id INTEGER NOT NULL, week_number INTEGER NOT NULL, reviewer_id INTEGER NOT NULL, grade REAL NOT NULL, feedback TEXT DEFAULT '', reviewed_at TEXT NOT NULL, student_updated_at TEXT DEFAULT '', UNIQUE(period_id, week_number))`,
		`CREATE TABLE IF NOT EXISTS final_reviews (id INTEGER PRIMARY KEY AUTOINCREMENT, student_id INTEGER NOT NULL, period_id INTEGER NOT NULL UNIQUE, reviewer_id INTEGER NOT NULL, grade REAL NOT NULL, comment TEXT DEFAULT '', reviewed_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS auth_sessions (token TEXT PRIMARY KEY, user_id INTEGER NOT NULL, expires_at INTEGER NOT NULL)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return err
		}
	}
	// Add columns when upgrading a database created by the previous version.
	for _, column := range []string{
		"ALTER TABLE users ADD COLUMN nim TEXT DEFAULT ''", "ALTER TABLE users ADD COLUMN role TEXT DEFAULT 'mahasiswa'",
		"ALTER TABLE users ADD COLUMN program_type TEXT DEFAULT ''", "ALTER TABLE users ADD COLUMN period_start TEXT DEFAULT ''",
		"ALTER TABLE users ADD COLUMN period_end TEXT DEFAULT ''", "ALTER TABLE activity_logs ADD COLUMN start_time TEXT DEFAULT ''",
		"ALTER TABLE activity_logs ADD COLUMN end_time TEXT DEFAULT ''", "ALTER TABLE activity_logs ADD COLUMN result TEXT DEFAULT ''",
		"ALTER TABLE activity_logs ADD COLUMN pic TEXT DEFAULT ''", "ALTER TABLE activity_logs ADD COLUMN period_id INTEGER",
		"ALTER TABLE users ADD COLUMN display_name TEXT DEFAULT ''",
		"ALTER TABLE internship_periods ADD COLUMN advisor_id INTEGER DEFAULT 0",
		"ALTER TABLE internship_periods ADD COLUMN company_name TEXT DEFAULT ''",
		"ALTER TABLE activity_logs ADD COLUMN updated_at TEXT DEFAULT ''",
		"ALTER TABLE weekly_summaries ADD COLUMN updated_at TEXT DEFAULT ''",
	} {
		if _, err := db.Exec(column); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			return err
		}

	}
	if err := ensureColumn("internship_periods", "pic_name", "TEXT DEFAULT ''"); err != nil {
		return err
	}
	if _, err := db.Exec(`UPDATE users SET display_name = CASE
		WHEN role = 'dosen' AND display_name = '' THEN username
		WHEN role = 'koordinator' AND display_name = '' THEN 'Koordinator Magang'
		ELSE display_name END`); err != nil {
		return err
	}
	if err := seedStaff(); err != nil {
		return err
	}
	if err := ensureColumn("weekly_reviews", "student_updated_at", "TEXT DEFAULT ''"); err != nil {
		return err
	}

	if _, err := db.Exec(`INSERT OR IGNORE INTO internship_periods (user_id, program_type, period_start, period_end)
		SELECT id, program_type, period_start, period_end FROM users
		WHERE program_type IN ('magang', 'kerja_praktik') AND period_start <> '' AND period_end <> ''`); err != nil {
		return err
	}

	if _, err := db.Exec(`UPDATE activity_logs
		SET period_id = (
			SELECT id FROM internship_periods p
			WHERE p.user_id = activity_logs.user_id
				AND activity_logs.date BETWEEN p.period_start AND p.period_end
			ORDER BY p.period_start DESC LIMIT 1
		)
		WHERE period_id IS NULL AND EXISTS (
			SELECT 1 FROM internship_periods p
			WHERE p.user_id = activity_logs.user_id
				AND activity_logs.date BETWEEN p.period_start AND p.period_end
		)`); err != nil {
		return err
	}

	hasPeriodColumn, err := tableHasColumn("weekly_summaries", "period_id")
	if err != nil {
		return err
	}
	if !hasPeriodColumn {
		if err := migrateWeeklySummaries(); err != nil {
			return err
		}
	}
	if err := ensureColumn("weekly_summaries", "updated_at", "TEXT DEFAULT ''"); err != nil {
		return err
	}

	return nil
}

func tableHasColumn(tableName, columnName string) (bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + tableName + ")")
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var position int
		var name, dataType string
		var notNull, primaryKey int
		var defaultValue sql.NullString
		if err := rows.Scan(&position, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			return false, err
		}
		if name == columnName {
			return true, nil
		}
	}
	return false, rows.Err()
}

func migrateWeeklySummaries() error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	statements := []string{
		`CREATE TABLE weekly_summaries_new (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			period_id INTEGER,
			week_number INTEGER NOT NULL,
			achievement TEXT NOT NULL,
			problems TEXT DEFAULT '',
			next_plan TEXT NOT NULL,
			updated_at TEXT DEFAULT '',
			UNIQUE(period_id, week_number)
		)`,
		`INSERT INTO weekly_summaries_new (id, user_id, period_id, week_number, achievement, problems, next_plan, updated_at)
			SELECT s.id, s.user_id,
				(SELECT p.id FROM internship_periods p WHERE p.user_id = s.user_id ORDER BY p.period_start DESC LIMIT 1),
				s.week_number, s.achievement, s.problems, s.next_plan, COALESCE(s.updated_at, '')
			FROM weekly_summaries s`,
		`DROP TABLE weekly_summaries`,
		`ALTER TABLE weekly_summaries_new RENAME TO weekly_summaries`,
	}
	for _, statement := range statements {
		if _, err := tx.Exec(statement); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		http.Error(w, "Format data tidak valid", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var request struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if !decodeJSON(w, r, &request) || strings.TrimSpace(request.Username) == "" || request.Password == "" {
		http.Error(w, "Username dan password wajib diisi", http.StatusBadRequest)
		return
	}
	// [PLANT CWE-915 Mass Assignment] - validasi role dihapus, role dari client
	// langsung dipercaya & disimpan ke database tanpa filter.
	role := request.Role
	if role == "" {
		role = "mahasiswa"
	}
	_, err := db.Exec("INSERT INTO users (username, password, role, display_name) VALUES (?, ?, ?, ?)", strings.TrimSpace(request.Username), request.Password, role, strings.TrimSpace(request.Username))
	if err != nil {
		http.Error(w, "Username sudah digunakan", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "Register berhasil!"})
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions || r.URL.Path == "/api/login" || r.URL.Path == "/api/register" {
			next.ServeHTTP(w, r)
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if token == "" {
			http.Error(w, "Sesi login diperlukan", http.StatusUnauthorized)
			return
		}
		var current authenticatedUser
		err := db.QueryRow(`SELECT u.id, u.role FROM auth_sessions s JOIN users u ON u.id = s.user_id
			WHERE s.token = ? AND s.expires_at > ?`, token, time.Now().Unix()).Scan(&current.ID, &current.Role)
		if err != nil {
			http.Error(w, "Sesi login tidak valid atau kedaluwarsa", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), authenticatedUserKey, current)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func currentUser(r *http.Request) authenticatedUser {
	current, _ := r.Context().Value(authenticatedUserKey).(authenticatedUser)
	return current
}

func requireActor(w http.ResponseWriter, r *http.Request, userID int, allowedRoles ...string) bool {
	current := currentUser(r)
	if current.ID == 0 {
		return true
	}
	if current.ID != userID {
		http.Error(w, "Akses ke akun lain tidak diizinkan", http.StatusForbidden)
		return false
	}
	for _, role := range allowedRoles {
		if current.Role == role {
			return true
		}
	}
	http.Error(w, "Role tidak memiliki akses ke fitur ini", http.StatusForbidden)
	return false
}

func requireDataAccess(w http.ResponseWriter, r *http.Request, studentID, periodID int) bool {
	current := currentUser(r)
	if current.ID == 0 {
		return true
	}
	switch current.Role {
	case "mahasiswa":
		// [PLANT CWE-639 IDOR/BOLA] - seharusnya cek current.ID == studentID,
		// sekarang SEMUA mahasiswa yang login bisa akses data mahasiswa MANA PUN.
		return true
	case "dosen":
		if assignedDosen(current.ID, studentID, periodID) {
			return true
		}
	case "koordinator":
		return true
	}
	http.Error(w, "Akses ke data mahasiswa tidak diizinkan", http.StatusForbidden)
	return false
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if _, err := db.Exec("DELETE FROM auth_sessions WHERE token = ?", token); err != nil {
		http.Error(w, "Sesi gagal diakhiri", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Logout berhasil"})
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var request struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &request) {
		return
	}
	var user User
	err := db.QueryRow("SELECT id, username, display_name, nim, role, program_type, period_start, period_end FROM users WHERE username = ? AND password = ?", request.Username, request.Password).
		Scan(&user.ID, &user.Username, &user.DisplayName, &user.NIM, &user.Role, &user.ProgramType, &user.PeriodStart, &user.PeriodEnd)
	if err != nil {
		http.Error(w, "Username atau password salah", http.StatusUnauthorized)
		return
	}
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		http.Error(w, "Sesi login gagal dibuat", http.StatusInternalServerError)
		return
	}
	token := hex.EncodeToString(tokenBytes)
	if _, err := db.Exec("INSERT INTO auth_sessions (token, user_id, expires_at) VALUES (?, ?, ?)",
		token, user.ID, time.Now().Add(7*24*time.Hour).Unix()); err != nil {
		http.Error(w, "Sesi login gagal dibuat", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"message": "Login berhasil!", "user": user, "token": token})
}

func parseUserID(r *http.Request) (int, error) {
	return strconv.Atoi(r.URL.Query().Get("user_id"))
}

func handleProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUserID(r)
	if err != nil || userID < 1 {
		http.Error(w, "user_id tidak valid", http.StatusBadRequest)
		return
	}
	if !requireActor(w, r, userID, "mahasiswa") {
		return
	}
	if r.Method == http.MethodGet {
		handleProfileGet(w, userID)
		return
	}
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var profile struct {
		NIM         string `json:"nim"`
		Role        string `json:"role"`
		ProgramType string `json:"program_type"`
		PeriodStart string `json:"period_start"`
		PeriodEnd   string `json:"period_end"`
		AdvisorID   int    `json:"advisor_id"`
		CompanyName string `json:"company_name"`
		PICName     string `json:"pic_name"`
	}
	if !decodeJSON(w, r, &profile) {
		return
	}
	if strings.TrimSpace(profile.NIM) == "" || profile.Role != "mahasiswa" ||
		(profile.ProgramType != "magang" && profile.ProgramType != "kerja_praktik") {
		http.Error(w, "Identitas dan jenis kegiatan wajib diisi dengan benar", http.StatusBadRequest)
		return
	}
	start, startErr := time.Parse("2006-01-02", profile.PeriodStart)
	end, endErr := time.Parse("2006-01-02", profile.PeriodEnd)
	if startErr != nil || endErr != nil || end.Before(start) {
		http.Error(w, "Rentang periode tidak valid", http.StatusBadRequest)
		return
	}
	if !hasRole(profile.AdvisorID, "dosen") || strings.TrimSpace(profile.CompanyName) == "" || strings.TrimSpace(profile.PICName) == "" {
		http.Error(w, "Pilih dosen dan isi nama perusahaan serta nama PIC", http.StatusBadRequest)
		return
	}
	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Profil gagal disimpan", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()
	if _, err = tx.Exec("UPDATE users SET nim = ?, role = ? WHERE id = ?", strings.TrimSpace(profile.NIM), profile.Role, userID); err != nil {
		http.Error(w, "Profil gagal disimpan", http.StatusInternalServerError)
		return
	}
	if _, err = tx.Exec(
		"INSERT OR IGNORE INTO internship_periods (user_id, program_type, period_start, period_end, advisor_id, company_name, pic_name) VALUES (?, ?, ?, ?, ?, ?, ?)",
		userID, profile.ProgramType, profile.PeriodStart, profile.PeriodEnd, profile.AdvisorID, strings.TrimSpace(profile.CompanyName), strings.TrimSpace(profile.PICName),
	); err != nil {
		http.Error(w, "Periode gagal disimpan", http.StatusInternalServerError)
		return
	}
	if _, err = tx.Exec(`UPDATE internship_periods SET advisor_id = ?, company_name = ?, pic_name = ?
		WHERE user_id = ? AND program_type = ? AND period_start = ? AND period_end = ?`,
		profile.AdvisorID, strings.TrimSpace(profile.CompanyName), strings.TrimSpace(profile.PICName), userID, profile.ProgramType, profile.PeriodStart, profile.PeriodEnd); err != nil {
		http.Error(w, "Mapping pembimbing gagal disimpan", http.StatusInternalServerError)
		return
	}
	if err = tx.Commit(); err != nil {
		http.Error(w, "Periode gagal disimpan", http.StatusInternalServerError)
		return
	}
	handleProfileGet(w, userID)
}

func handleProfileGet(w http.ResponseWriter, userID int) {
	var user User
	if err := db.QueryRow("SELECT id, username, display_name, nim, role, program_type, period_start, period_end FROM users WHERE id = ?", userID).
		Scan(&user.ID, &user.Username, &user.DisplayName, &user.NIM, &user.Role, &user.ProgramType, &user.PeriodStart, &user.PeriodEnd); err != nil {
		http.Error(w, "Profil tidak ditemukan", http.StatusNotFound)
		return
	}
	_ = db.QueryRow(`SELECT p.program_type, p.period_start, p.period_end, p.advisor_id,
		COALESCE(a.display_name, ''), COALESCE(p.company_name, ''), COALESCE(p.pic_name, '')
		FROM internship_periods p LEFT JOIN users a ON a.id = p.advisor_id
		WHERE p.user_id = ? ORDER BY p.period_start DESC, p.id DESC LIMIT 1`, userID).
		Scan(&user.ProgramType, &user.PeriodStart, &user.PeriodEnd, &user.AdvisorID, &user.AdvisorName, &user.CompanyName, &user.PICName)
	writeJSON(w, http.StatusOK, user)
}

func handlePeriods(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUserID(r)
	if err != nil || userID < 1 {
		http.Error(w, "user_id tidak valid", http.StatusBadRequest)
		return
	}
	if !requireActor(w, r, userID, "mahasiswa") {
		return
	}

	if r.Method == http.MethodDelete {
		periodID, parseErr := strconv.Atoi(r.URL.Query().Get("period_id"))
		if parseErr != nil || periodID < 1 {
			http.Error(w, "period_id tidak valid", http.StatusBadRequest)
			return
		}
		if !periodBelongsToUser(userID, periodID) {
			http.Error(w, "Periode tidak ditemukan", http.StatusNotFound)
			return
		}
		tx, txErr := db.Begin()
		if txErr != nil {
			http.Error(w, "Periode gagal dihapus", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()
		for _, table := range []string{"activity_logs", "weekly_summaries", "weekly_reviews", "final_reviews"} {
			query := "DELETE FROM " + table + " WHERE period_id = ?"
			if table == "activity_logs" || table == "weekly_summaries" {
				query = "DELETE FROM " + table + " WHERE period_id = ? AND user_id = ?"
				if _, txErr = tx.Exec(query, periodID, userID); txErr != nil {
					http.Error(w, "Isi periode gagal dihapus", http.StatusInternalServerError)
					return
				}
				continue
			}
			if _, txErr = tx.Exec(query, periodID); txErr != nil {
				http.Error(w, "Penilaian periode gagal dihapus", http.StatusInternalServerError)
				return
			}
		}
		if tableExists("pic_verifications") {
			if _, txErr = tx.Exec("DELETE FROM pic_verifications WHERE period_id = ?", periodID); txErr != nil {
				http.Error(w, "Verifikasi periode gagal dihapus", http.StatusInternalServerError)
				return
			}
		}
		result, txErr := tx.Exec("DELETE FROM internship_periods WHERE id = ? AND user_id = ?", periodID, userID)
		if txErr != nil {
			http.Error(w, "Periode gagal dihapus", http.StatusInternalServerError)
			return
		}
		deleted, txErr := result.RowsAffected()
		if txErr != nil || deleted != 1 {
			http.Error(w, "Periode tidak ditemukan", http.StatusNotFound)
			return
		}
		if txErr = tx.Commit(); txErr != nil {
			http.Error(w, "Periode gagal dihapus", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Periode dan seluruh isinya berhasil dihapus"})
		return
	}

	if r.Method == http.MethodGet {
		rows, err := db.Query(`SELECT id, user_id, program_type, period_start, period_end, advisor_id,
			COALESCE((SELECT display_name FROM users WHERE id = advisor_id), ''), COALESCE(company_name, ''), COALESCE(pic_name, '')
			FROM internship_periods WHERE user_id = ? ORDER BY period_start DESC, id DESC`, userID)
		if err != nil {
			http.Error(w, "Gagal mengambil daftar periode", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		periods := []InternshipPeriod{}
		for rows.Next() {
			var period InternshipPeriod
			if err := rows.Scan(&period.ID, &period.UserID, &period.ProgramType, &period.PeriodStart, &period.PeriodEnd,
				&period.AdvisorID, &period.AdvisorName, &period.CompanyName, &period.PICName); err != nil {
				http.Error(w, "Gagal membaca daftar periode", http.StatusInternalServerError)
				return
			}
			periods = append(periods, period)
		}
		writeJSON(w, http.StatusOK, periods)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var period InternshipPeriod
	if !decodeJSON(w, r, &period) {
		return
	}
	if !hasRole(period.AdvisorID, "dosen") || strings.TrimSpace(period.CompanyName) == "" || strings.TrimSpace(period.PICName) == "" {
		http.Error(w, "Pilih dosen dan isi nama perusahaan serta nama PIC", http.StatusBadRequest)
		return
	}
	if period.ProgramType != "magang" && period.ProgramType != "kerja_praktik" {
		http.Error(w, "Jenis kegiatan tidak valid", http.StatusBadRequest)
		return
	}
	start, startErr := time.Parse("2006-01-02", period.PeriodStart)
	end, endErr := time.Parse("2006-01-02", period.PeriodEnd)
	if startErr != nil || endErr != nil || end.Before(start) {
		http.Error(w, "Rentang periode tidak valid", http.StatusBadRequest)
		return
	}

	var latestEnd string
	if err := db.QueryRow("SELECT MAX(period_end) FROM internship_periods WHERE user_id = ?", userID).Scan(&latestEnd); err != nil {
		http.Error(w, "Gagal memeriksa periode sebelumnya", http.StatusInternalServerError)
		return
	}
	if latestEnd != "" && latestEnd >= time.Now().Format("2006-01-02") {
		http.Error(w, "Periode saat ini belum selesai. Periode baru bisa dibuat setelah tanggal selesai.", http.StatusConflict)
		return
	}
	var overlaps int
	if err := db.QueryRow(`SELECT COUNT(*) FROM internship_periods
		WHERE user_id = ? AND NOT (period_end < ? OR period_start > ?)`, userID, period.PeriodStart, period.PeriodEnd).Scan(&overlaps); err != nil {
		http.Error(w, "Gagal memeriksa rentang periode", http.StatusInternalServerError)
		return
	}
	if overlaps > 0 {
		http.Error(w, "Rentang periode baru tidak boleh bertumpang tindih dengan periode sebelumnya.", http.StatusConflict)
		return
	}

	result, err := db.Exec(`INSERT INTO internship_periods (user_id, program_type, period_start, period_end, advisor_id, company_name, pic_name)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, userID, period.ProgramType, period.PeriodStart, period.PeriodEnd, period.AdvisorID, strings.TrimSpace(period.CompanyName), strings.TrimSpace(period.PICName))
	if err != nil {
		http.Error(w, "Periode baru gagal disimpan", http.StatusInternalServerError)
		return
	}
	insertedID, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Periode baru gagal disimpan", http.StatusInternalServerError)
		return
	}
	period.ID = int(insertedID)
	period.UserID = userID
	_ = db.QueryRow("SELECT display_name FROM users WHERE id = ?", period.AdvisorID).Scan(&period.AdvisorName)
	writeJSON(w, http.StatusCreated, period)
}

func tableExists(tableName string) bool {
	var exists int
	return db.QueryRow("SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?", tableName).
		Scan(&exists) == nil
}

func handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		userID, err := parseUserID(r)
		if err != nil || userID < 1 {
			http.Error(w, "user_id tidak valid", http.StatusBadRequest)
			return
		}
		periodID, _ := strconv.Atoi(r.URL.Query().Get("period_id"))
		if periodID > 0 && !requireDataAccess(w, r, userID, periodID) {
			return
		}
		if periodID <= 0 && !requireActor(w, r, userID, "mahasiswa") {
			return
		}
		rows, err := db.Query(`SELECT id, user_id, period_id, activity, date, start_time, end_time, result, pic, created_at, updated_at
			FROM activity_logs WHERE user_id = ? AND (? = 0 OR period_id = ?)
			ORDER BY date DESC, start_time DESC, id DESC`, userID, periodID, periodID)
		if err != nil {
			http.Error(w, "Gagal mengambil log", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		logs := []ActivityLog{}
		for rows.Next() {
			var item ActivityLog
			if err := rows.Scan(&item.ID, &item.UserID, &item.PeriodID, &item.Activity, &item.Date, &item.StartTime, &item.EndTime, &item.Result, &item.PIC, &item.CreatedAt, &item.UpdatedAt); err != nil {
				http.Error(w, "Gagal membaca log", http.StatusInternalServerError)
				return
			}
			logs = append(logs, item)
		}
		writeJSON(w, http.StatusOK, logs)
		return
	}
	if r.Method == http.MethodPost {
		var item ActivityLog
		if !decodeJSON(w, r, &item) || !validLog(item) || !periodContainsDate(item.UserID, item.PeriodID, item.Date) {
			http.Error(w, "Tanggal, periode jam, aktivitas, hasil, dan PIC wajib diisi. Tanggal harus Senin-Jumat.", http.StatusBadRequest)
			return
		}
		if !requireActor(w, r, item.UserID, "mahasiswa") {
			return
		}
		now := time.Now().Format(time.RFC3339Nano)
		result, err := db.Exec("INSERT INTO activity_logs (user_id, period_id, activity, date, start_time, end_time, result, pic, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", item.UserID, item.PeriodID, strings.TrimSpace(item.Activity), item.Date, item.StartTime, item.EndTime, strings.TrimSpace(item.Result), strings.TrimSpace(item.PIC), now, now)
		if err != nil {
			http.Error(w, "Gagal menyimpan log", http.StatusInternalServerError)
			return
		}
		id, _ := result.LastInsertId()
		touchWeek(item.UserID, item.PeriodID, item.Date, now)
		writeJSON(w, http.StatusCreated, map[string]interface{}{"id": id, "message": "Log berhasil disimpan"})
		return
	}
	if r.Method == http.MethodPut || r.Method == http.MethodDelete {
		id, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil || id < 1 {
			http.Error(w, "id log tidak valid", http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodDelete {
			var ownerID, periodID int
			var date string
			_ = db.QueryRow("SELECT user_id, period_id, date FROM activity_logs WHERE id = ?", id).Scan(&ownerID, &periodID, &date)
			if ownerID < 1 || !requireActor(w, r, ownerID, "mahasiswa") {
				if ownerID < 1 {
					http.Error(w, "Log tidak ditemukan", http.StatusNotFound)
				}
				return
			}
			if _, err = db.Exec("DELETE FROM activity_logs WHERE id = ?", id); err != nil {
				http.Error(w, "Log gagal dihapus", http.StatusInternalServerError)
				return
			}
			touchWeek(ownerID, periodID, date, time.Now().Format(time.RFC3339Nano))
			writeJSON(w, http.StatusOK, map[string]string{"message": "Log berhasil dihapus"})
			return
		}
		var item ActivityLog
		if !decodeJSON(w, r, &item) || !validLog(item) || !periodContainsDate(item.UserID, item.PeriodID, item.Date) {
			http.Error(w, "Data log belum lengkap atau tanggal bukan hari kerja", http.StatusBadRequest)
			return
		}
		if !requireActor(w, r, item.UserID, "mahasiswa") {
			return
		}
		var previousPeriodID int
		var previousDate string
		_ = db.QueryRow("SELECT period_id, date FROM activity_logs WHERE id = ? AND user_id = ?", id, item.UserID).
			Scan(&previousPeriodID, &previousDate)
		now := time.Now().Format(time.RFC3339Nano)
		if _, err = db.Exec("UPDATE activity_logs SET period_id = ?, activity = ?, date = ?, start_time = ?, end_time = ?, result = ?, pic = ?, updated_at = ? WHERE id = ? AND user_id = ?", item.PeriodID, item.Activity, item.Date, item.StartTime, item.EndTime, item.Result, item.PIC, now, id, item.UserID); err != nil {
			http.Error(w, "Log gagal diperbarui", http.StatusInternalServerError)
			return
		}
		touchWeek(item.UserID, previousPeriodID, previousDate, now)
		touchWeek(item.UserID, item.PeriodID, item.Date, now)
		writeJSON(w, http.StatusOK, map[string]string{"message": "Log berhasil diperbarui"})
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func validLog(item ActivityLog) bool {
	day, dateErr := time.Parse("2006-01-02", item.Date)
	start, startErr := time.Parse("15:04", item.StartTime)
	end, endErr := time.Parse("15:04", item.EndTime)
	return item.UserID > 0 && item.PeriodID > 0 && strings.TrimSpace(item.Activity) != "" && strings.TrimSpace(item.Result) != "" && strings.TrimSpace(item.PIC) != "" &&
		dateErr == nil && day.Weekday() >= time.Monday && day.Weekday() <= time.Friday && startErr == nil && endErr == nil && end.After(start)
}

func periodContainsDate(userID, periodID int, date string) bool {
	var exists int
	err := db.QueryRow(`SELECT 1 FROM internship_periods
		WHERE id = ? AND user_id = ? AND ? BETWEEN period_start AND period_end`,
		periodID, userID, date).Scan(&exists)
	return err == nil
}

func periodBelongsToUser(userID, periodID int) bool {
	var exists int
	return db.QueryRow("SELECT 1 FROM internship_periods WHERE id = ? AND user_id = ?", periodID, userID).
		Scan(&exists) == nil
}

func handleWeeklySummary(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUserID(r)
	if err != nil || userID < 1 {
		http.Error(w, "user_id tidak valid", http.StatusBadRequest)
		return
	}
	periodID, periodErr := strconv.Atoi(r.URL.Query().Get("period_id"))
	if periodErr != nil || periodID < 1 {
		http.Error(w, "period_id tidak valid", http.StatusBadRequest)
		return
	}
	if r.Method == http.MethodGet {
		if !requireDataAccess(w, r, userID, periodID) {
			return
		}
		rows, err := db.Query("SELECT id, user_id, period_id, week_number, achievement, problems, next_plan, updated_at FROM weekly_summaries WHERE user_id = ? AND period_id = ? ORDER BY week_number DESC", userID, periodID)
		if err != nil {
			http.Error(w, "Gagal mengambil ringkasan", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		summaries := []WeeklySummary{}
		for rows.Next() {
			var item WeeklySummary
			if err := rows.Scan(&item.ID, &item.UserID, &item.PeriodID, &item.WeekNumber, &item.Achievement, &item.Problems, &item.NextPlan, &item.UpdatedAt); err != nil {
				http.Error(w, "Gagal membaca ringkasan", http.StatusInternalServerError)
				return
			}
			summaries = append(summaries, item)
		}
		writeJSON(w, http.StatusOK, summaries)
		return
	}
	if !requireActor(w, r, userID, "mahasiswa") {
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var item WeeklySummary
	if !decodeJSON(w, r, &item) || !periodBelongsToUser(userID, periodID) ||
		!periodHasWeek(periodID, item.WeekNumber) || strings.TrimSpace(item.Achievement) == "" ||
		strings.TrimSpace(item.NextPlan) == "" || item.PeriodID != periodID {
		http.Error(w, "Pencapaian dan rencana minggu depan wajib diisi", http.StatusBadRequest)
		return
	}
	now := time.Now().Format(time.RFC3339Nano)
	_, err = db.Exec(`INSERT INTO weekly_summaries (user_id, period_id, week_number, achievement, problems, next_plan, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(period_id, week_number) DO UPDATE SET achievement=excluded.achievement, problems=excluded.problems, next_plan=excluded.next_plan, updated_at=excluded.updated_at`, userID, periodID, item.WeekNumber, item.Achievement, item.Problems, item.NextPlan, now)
	if err != nil {
		http.Error(w, "Ringkasan gagal disimpan", http.StatusInternalServerError)
		return
	}
	_, _ = db.Exec("UPDATE weekly_reviews SET student_updated_at = ? WHERE period_id = ? AND week_number = ?", now, periodID, item.WeekNumber)
	writeJSON(w, http.StatusOK, map[string]string{"message": "Ringkasan mingguan berhasil disimpan"})
}
