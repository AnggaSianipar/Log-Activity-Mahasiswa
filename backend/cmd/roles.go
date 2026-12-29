package main

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type StudentPeriod struct {
	StudentID       int      `json:"student_id"`
	Username        string   `json:"username"`
	DisplayName     string   `json:"display_name"`
	NIM             string   `json:"nim"`
	PeriodID        int      `json:"period_id"`
	ProgramType     string   `json:"program_type"`
	PeriodStart     string   `json:"period_start"`
	PeriodEnd       string   `json:"period_end"`
	AdvisorID       int      `json:"advisor_id"`
	AdvisorName     string   `json:"advisor_name"`
	CompanyName     string   `json:"company_name"`
	PICName         string   `json:"pic_name"`
	LogCount        int      `json:"log_count"`
	SummaryCount    int      `json:"summary_count"`
	ReviewCount     int      `json:"review_count"`
	CurrentWeekLogs int      `json:"current_week_logs"`
	FinalGrade      *float64 `json:"final_grade"`
}

type WeeklyReview struct {
	ID               int     `json:"id"`
	StudentID        int     `json:"student_id"`
	PeriodID         int     `json:"period_id"`
	WeekNumber       int     `json:"week_number"`
	ReviewerID       int     `json:"reviewer_id"`
	Grade            float64 `json:"grade"`
	Feedback         string  `json:"feedback"`
	ReviewedAt       string  `json:"reviewed_at"`
	StudentUpdatedAt string  `json:"student_updated_at"`
}

type FinalReview struct {
	StudentID  int     `json:"student_id"`
	PeriodID   int     `json:"period_id"`
	ReviewerID int     `json:"reviewer_id"`
	Grade      float64 `json:"grade"`
	Comment    string  `json:"comment"`
	ReviewedAt string  `json:"reviewed_at"`
}

func ensureColumn(table, column, definition string) error {
	found, err := tableHasColumn(table, column)
	if err != nil || found {
		return err
	}
	_, err = db.Exec("ALTER TABLE " + table + " ADD COLUMN " + column + " " + definition)
	return err
}

func seedStaff() error {
	staff := []struct {
		username, password, role, name string
	}{
		{"grace", "dosen123", "dosen", "Grace"},
		{"nata", "dosen123", "dosen", "Nata"},
		{"lia", "dosen123", "dosen", "Lia"},
		{"koordinator", "koordinator123", "koordinator", "Koordinator Magang"},
	}
	legacyAdvisors := []struct{ oldName, newName, displayName string }{
		{"dosen-a", "grace", "Grace"},
		{"dosen-b", "nata", "Nata"},
		{"dosen-c", "lia", "Lia"},
	}
	for _, advisor := range legacyAdvisors {
		if _, err := db.Exec("UPDATE users SET username = ?, display_name = ? WHERE username = ? AND role = 'dosen'",
			advisor.newName, advisor.displayName, advisor.oldName); err != nil {
			return err
		}
	}
	if _, err := db.Exec("DELETE FROM auth_sessions WHERE user_id IN (SELECT id FROM users WHERE (username IN ('dosen-d', 'dosen-e') AND role = 'dosen') OR role = 'pic')"); err != nil {
		return err
	}
	if _, err := db.Exec("DELETE FROM users WHERE (username IN ('dosen-d', 'dosen-e') AND role = 'dosen') OR role = 'pic'"); err != nil {
		return err
	}
	for _, account := range staff {
		if _, err := db.Exec(`INSERT OR IGNORE INTO users (username, password, role, display_name)
			VALUES (?, ?, ?, ?)`, account.username, account.password, account.role, account.name); err != nil {
			return err
		}
	}
	return nil
}

func handleStaff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	role := r.URL.Query().Get("role")
	if role != "dosen" {
		http.Error(w, "Role tidak valid", http.StatusBadRequest)
		return
	}
	rows, err := db.Query(`SELECT id, username, display_name, nim, role, program_type, period_start, period_end
		FROM users WHERE role = ? ORDER BY display_name`, role)
	if err != nil {
		http.Error(w, "Gagal mengambil daftar akun", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.DisplayName, &user.NIM, &user.Role, &user.ProgramType, &user.PeriodStart, &user.PeriodEnd); err != nil {
			http.Error(w, "Gagal membaca daftar akun", http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}
	writeJSON(w, http.StatusOK, users)
}

func handleRoleData(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	userID, err := parseUserID(r)
	if err != nil || userID < 1 {
		http.Error(w, "user_id tidak valid", http.StatusBadRequest)
		return
	}
	var role string
	if err := db.QueryRow("SELECT role FROM users WHERE id = ?", userID).Scan(&role); err != nil {
		http.Error(w, "Akun tidak ditemukan", http.StatusNotFound)
		return
	}
	if !requireActor(w, r, userID, role) {
		return
	}
	filter := ""
	switch role {
	case "dosen":
		filter = "p.advisor_id = ?"
	case "koordinator":
		filter = "1 = 1"
	default:
		http.Error(w, "Role tidak memiliki dashboard ini", http.StatusForbidden)
		return
	}
	query := `SELECT u.id, u.username, u.display_name, u.nim, p.id, p.program_type, p.period_start, p.period_end,
		p.advisor_id, COALESCE(a.display_name, ''), COALESCE(p.company_name, ''), COALESCE(p.pic_name, ''),
		(SELECT COUNT(*) FROM activity_logs l WHERE l.period_id = p.id),
		(SELECT COUNT(*) FROM weekly_summaries s WHERE s.period_id = p.id),
		(SELECT COUNT(*) FROM weekly_reviews r WHERE r.period_id = p.id),
		(SELECT grade FROM final_reviews f WHERE f.period_id = p.id)
		FROM users u JOIN internship_periods p ON p.user_id = u.id
		LEFT JOIN users a ON a.id = p.advisor_id WHERE ` + filter + `
		ORDER BY u.display_name, p.period_start DESC`
	args := []interface{}{}
	if role != "koordinator" {
		args = append(args, userID)
	}
	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, "Gagal mengambil daftar mahasiswa", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	students := []StudentPeriod{}
	for rows.Next() {
		var item StudentPeriod
		var finalGrade sql.NullFloat64
		if err := rows.Scan(&item.StudentID, &item.Username, &item.DisplayName, &item.NIM, &item.PeriodID,
			&item.ProgramType, &item.PeriodStart, &item.PeriodEnd, &item.AdvisorID, &item.AdvisorName,
			&item.CompanyName, &item.PICName, &item.LogCount, &item.SummaryCount, &item.ReviewCount, &finalGrade); err != nil {
			http.Error(w, "Gagal membaca daftar mahasiswa", http.StatusInternalServerError)
			return
		}
		if finalGrade.Valid {
			item.FinalGrade = &finalGrade.Float64
		}
		if item.PeriodStart <= time.Now().Format("2006-01-02") && item.PeriodEnd >= time.Now().Format("2006-01-02") {
			today := time.Now()
			monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7)).Format("2006-01-02")
			friday := today.AddDate(0, 0, 4-((int(today.Weekday())+6)%7)).Format("2006-01-02")
			_ = db.QueryRow("SELECT COUNT(*) FROM activity_logs WHERE period_id = ? AND date BETWEEN ? AND ?",
				item.PeriodID, monday, friday).Scan(&item.CurrentWeekLogs)
		}
		students = append(students, item)
	}
	writeJSON(w, http.StatusOK, students)
}

func handleReviews(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		studentID, _ := strconv.Atoi(r.URL.Query().Get("student_id"))
		periodID, _ := strconv.Atoi(r.URL.Query().Get("period_id"))
		if !requireDataAccess(w, r, studentID, periodID) {
			return
		}
		rows, err := db.Query(`SELECT id, student_id, period_id, week_number, reviewer_id, grade, feedback, reviewed_at, student_updated_at
			FROM weekly_reviews WHERE student_id = ? AND period_id = ? ORDER BY week_number`,
			studentID, periodID)
		if err != nil {
			http.Error(w, "Gagal mengambil penilaian mingguan", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		reviews := []WeeklyReview{}
		for rows.Next() {
			var item WeeklyReview
			if err := rows.Scan(&item.ID, &item.StudentID, &item.PeriodID, &item.WeekNumber, &item.ReviewerID,
				&item.Grade, &item.Feedback, &item.ReviewedAt, &item.StudentUpdatedAt); err != nil {
				http.Error(w, "Gagal membaca penilaian mingguan", http.StatusInternalServerError)
				return
			}
			reviews = append(reviews, item)
		}
		writeJSON(w, http.StatusOK, reviews)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var input struct {
		ReviewerID int     `json:"reviewer_id"`
		StudentID  int     `json:"student_id"`
		PeriodID   int     `json:"period_id"`
		WeekNumber int     `json:"week_number"`
		Grade      float64 `json:"grade"`
		Feedback   string  `json:"feedback"`
	}
	if !decodeJSON(w, r, &input) || !validGrade(input.Grade) || !periodHasWeek(input.PeriodID, input.WeekNumber) || !assignedDosen(input.ReviewerID, input.StudentID, input.PeriodID) {
		http.Error(w, "Penilaian tidak valid atau mahasiswa bukan bimbingan dosen ini", http.StatusBadRequest)
		return
	}
	if !requireActor(w, r, input.ReviewerID, "dosen") {
		return
	}
	now := time.Now().Format(time.RFC3339Nano)
	_, err := db.Exec(`INSERT INTO weekly_reviews (student_id, period_id, week_number, reviewer_id, grade, feedback, reviewed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT(period_id, week_number) DO UPDATE SET
		reviewer_id=excluded.reviewer_id, grade=excluded.grade, feedback=excluded.feedback, reviewed_at=excluded.reviewed_at`,
		input.StudentID, input.PeriodID, input.WeekNumber, input.ReviewerID, input.Grade, strings.TrimSpace(input.Feedback), now)
	if err != nil {
		http.Error(w, "Penilaian mingguan gagal disimpan", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Penilaian mingguan tersimpan", "reviewed_at": now})
}

func handleFinalReview(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		studentID, _ := strconv.Atoi(r.URL.Query().Get("student_id"))
		periodID, _ := strconv.Atoi(r.URL.Query().Get("period_id"))
		if !requireDataAccess(w, r, studentID, periodID) {
			return
		}
		var review FinalReview
		err := db.QueryRow(`SELECT student_id, period_id, reviewer_id, grade, comment, reviewed_at
			FROM final_reviews WHERE student_id = ? AND period_id = ?`, studentID, periodID).
			Scan(&review.StudentID, &review.PeriodID, &review.ReviewerID, &review.Grade, &review.Comment, &review.ReviewedAt)
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusOK, nil)
			return
		}
		if err != nil {
			http.Error(w, "Gagal mengambil nilai akhir", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, review)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var input FinalReview
	if !decodeJSON(w, r, &input) || !validGrade(input.Grade) || !assignedDosen(input.ReviewerID, input.StudentID, input.PeriodID) {
		http.Error(w, "Nilai akhir tidak valid atau mahasiswa bukan bimbingan dosen ini", http.StatusBadRequest)
		return
	}
	if !requireActor(w, r, input.ReviewerID, "dosen") {
		return
	}
	input.Comment = strings.TrimSpace(input.Comment)
	input.ReviewedAt = time.Now().Format(time.RFC3339Nano)
	_, err := db.Exec(`INSERT INTO final_reviews (student_id, period_id, reviewer_id, grade, comment, reviewed_at)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT(period_id) DO UPDATE SET reviewer_id=excluded.reviewer_id,
		grade=excluded.grade, comment=excluded.comment, reviewed_at=excluded.reviewed_at`,
		input.StudentID, input.PeriodID, input.ReviewerID, input.Grade, input.Comment, input.ReviewedAt)
	if err != nil {
		http.Error(w, "Nilai akhir gagal disimpan", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, input)
}

func handleMapping(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var input struct {
		CoordinatorID int `json:"coordinator_id"`
		StudentID     int `json:"student_id"`
		PeriodID      int `json:"period_id"`
		AdvisorID     int `json:"advisor_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	var role string
	if db.QueryRow("SELECT role FROM users WHERE id = ?", input.CoordinatorID).Scan(&role) != nil || role != "koordinator" {
		http.Error(w, "Hanya koordinator yang dapat mengubah mapping", http.StatusForbidden)
		return
	}
	if !requireActor(w, r, input.CoordinatorID, "koordinator") {
		return
	}
	if !hasRole(input.AdvisorID, "dosen") {
		http.Error(w, "Akun dosen tidak valid", http.StatusBadRequest)
		return
	}
	result, err := db.Exec("UPDATE internship_periods SET advisor_id = ? WHERE id = ? AND user_id = ?",
		input.AdvisorID, input.PeriodID, input.StudentID)
	if err != nil {
		http.Error(w, "Mapping gagal diperbarui", http.StatusInternalServerError)
		return
	}
	count, err := result.RowsAffected()
	if err != nil || count == 0 {
		http.Error(w, "Periode mahasiswa tidak ditemukan", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Mapping pembimbing berhasil diperbarui"})
}

func assignedDosen(reviewerID, studentID, periodID int) bool {
	return assignmentExists(reviewerID, studentID, periodID, "dosen")
}

func assignmentExists(userID, studentID, periodID int, role string) bool {
	var exists int
	column := "advisor_id"
	err := db.QueryRow(`SELECT 1 FROM internship_periods p
		JOIN users assigned_user ON assigned_user.id = p.`+column+`
		WHERE assigned_user.id = ? AND assigned_user.role = ? AND p.user_id = ? AND p.id = ?`,
		userID, role, studentID, periodID).Scan(&exists)
	return err == nil
}

func hasRole(userID int, role string) bool {
	var exists int
	return db.QueryRow("SELECT 1 FROM users WHERE id = ? AND role = ?", userID, role).Scan(&exists) == nil
}

func validGrade(grade float64) bool {
	return grade >= 0 && grade <= 100
}

func periodHasWeek(periodID, weekNumber int) bool {
	if periodID < 1 || weekNumber < 1 {
		return false
	}
	var startValue, endValue string
	if db.QueryRow("SELECT period_start, period_end FROM internship_periods WHERE id = ?", periodID).
		Scan(&startValue, &endValue) != nil {
		return false
	}
	start, startErr := time.Parse("2006-01-02", startValue)
	end, endErr := time.Parse("2006-01-02", endValue)
	if startErr != nil || endErr != nil || end.Before(start) {
		return false
	}
	monday := start.AddDate(0, 0, -((int(start.Weekday()) + 6) % 7))
	maxWeeks := int(end.Sub(monday).Hours()/24/7) + 1
	return weekNumber <= maxWeeks
}

func touchWeek(userID, periodID int, date, timestamp string) {
	var periodStart string
	if db.QueryRow("SELECT period_start FROM internship_periods WHERE id = ? AND user_id = ?", periodID, userID).Scan(&periodStart) != nil {
		return
	}
	start, startErr := time.Parse("2006-01-02", periodStart)
	activityDate, dateErr := time.Parse("2006-01-02", date)
	if startErr != nil || dateErr != nil {
		return
	}
	start = start.AddDate(0, 0, -((int(start.Weekday()) + 6) % 7))
	weekNumber := int(activityDate.Sub(start).Hours()/24/7) + 1
	_, _ = db.Exec("UPDATE weekly_summaries SET updated_at = ? WHERE period_id = ? AND week_number = ?", timestamp, periodID, weekNumber)
	_, _ = db.Exec("UPDATE weekly_reviews SET student_updated_at = ? WHERE period_id = ? AND week_number = ?", timestamp, periodID, weekNumber)
}
