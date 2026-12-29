package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func useTestDatabase(t *testing.T) *sql.DB {
	t.Helper()

	previousDB := db
	testDB, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	db = testDB
	t.Cleanup(func() {
		db = previousDB
		_ = testDB.Close()
	})
	return testDB
}

func TestHandleProfileStoresSnakeCaseFieldsAndCreatesPeriod(t *testing.T) {
	testDB := useTestDatabase(t)
	if err := initDatabase(); err != nil {
		t.Fatal(err)
	}
	studentResult, err := testDB.Exec("INSERT INTO users (username, password, role) VALUES ('student', 'secret', 'mahasiswa')")
	if err != nil {
		t.Fatal(err)
	}
	studentID, err := studentResult.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	var advisorID int
	if err := testDB.QueryRow("SELECT id FROM users WHERE role = 'dosen' ORDER BY id LIMIT 1").Scan(&advisorID); err != nil {
		t.Fatal(err)
	}

	body := fmt.Sprintf(`{"nim":"12S24032","role":"mahasiswa","program_type":"kerja_praktik","period_start":"2026-01-05","period_end":"2026-02-27","advisor_id":%d,"company_name":"Perusahaan Test","pic_name":"PIC Test"}`, advisorID)
	request := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/profile?user_id=%d", studentID), strings.NewReader(body))
	response := httptest.NewRecorder()
	handleProfile(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("profile update returned %d: %s", response.Code, response.Body.String())
	}

	var nim, program, start, end, company, picName string
	if err := testDB.QueryRow(`SELECT u.nim, p.program_type, p.period_start, p.period_end, p.company_name, p.pic_name
		FROM users u JOIN internship_periods p ON p.user_id = u.id WHERE u.id = ?`, studentID).
		Scan(&nim, &program, &start, &end, &company, &picName); err != nil {
		t.Fatal(err)
	}
	if nim != "12S24032" || program != "kerja_praktik" || start != "2026-01-05" || end != "2026-02-27" {
		t.Fatalf("profile/period values were not persisted: %q %q %q %q", nim, program, start, end)
	}
	if company != "Perusahaan Test" || picName != "PIC Test" {
		t.Fatalf("company/PIC details were not persisted: %q %q", company, picName)
	}
	var dosenCount, picCount int
	if err := testDB.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'dosen'").Scan(&dosenCount); err != nil {
		t.Fatal(err)
	}
	if err := testDB.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'pic'").Scan(&picCount); err != nil {
		t.Fatal(err)
	}
	if dosenCount != 3 || picCount != 0 {
		t.Fatalf("expected 3 demo lecturers and no PIC accounts; got dosen=%d pic=%d", dosenCount, picCount)
	}
	for _, name := range []string{"Grace", "Nata", "Lia"} {
		var count int
		if err := testDB.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'dosen' AND display_name = ?", name).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("expected one seeded lecturer %q, got %d", name, count)
		}
	}
}

func TestStudentLogEditMarksReviewedWeekAsUpdated(t *testing.T) {
	testDB := useTestDatabase(t)
	if err := initDatabase(); err != nil {
		t.Fatal(err)
	}
	result, err := testDB.Exec("INSERT INTO users (username, password, role, nim) VALUES ('student', 'secret', 'mahasiswa', '12S24032')")
	if err != nil {
		t.Fatal(err)
	}
	studentID64, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	studentID := int(studentID64)
	var advisorID int
	if err := testDB.QueryRow("SELECT id FROM users WHERE role = 'dosen' ORDER BY id LIMIT 1").Scan(&advisorID); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.Exec(`INSERT INTO internship_periods
		(user_id, program_type, period_start, period_end, advisor_id, company_name, pic_name)
		VALUES (?, 'magang', '2026-01-05', '2026-01-09', ?, 'Perusahaan Test', 'PIC Perusahaan')`,
		studentID, advisorID); err != nil {
		t.Fatal(err)
	}
	var periodID int
	if err := testDB.QueryRow("SELECT id FROM internship_periods WHERE user_id = ?", studentID).Scan(&periodID); err != nil {
		t.Fatal(err)
	}

	reviewRequest := httptest.NewRequest(http.MethodPost, "/api/reviews", strings.NewReader(
		fmt.Sprintf(`{"reviewer_id":%d,"student_id":%d,"period_id":%d,"week_number":1,"grade":85,"feedback":"Bagus"}`, advisorID, studentID, periodID),
	))
	reviewResponse := httptest.NewRecorder()
	handleReviews(reviewResponse, reviewRequest)
	if reviewResponse.Code != http.StatusOK {
		t.Fatalf("weekly review returned %d: %s", reviewResponse.Code, reviewResponse.Body.String())
	}

	logRequest := httptest.NewRequest(http.MethodPost, "/api/logs", strings.NewReader(
		fmt.Sprintf(`{"user_id":%d,"period_id":%d,"activity":"Implementasi fitur","date":"2026-01-05","start_time":"09:00","end_time":"10:00","result":"Selesai","pic":"PIC Perusahaan"}`, studentID, periodID),
	))
	logResponse := httptest.NewRecorder()
	handleLogs(logResponse, logRequest)
	if logResponse.Code != http.StatusCreated {
		t.Fatalf("activity log returned %d: %s", logResponse.Code, logResponse.Body.String())
	}

	getRequest := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/reviews?student_id=%d&period_id=%d", studentID, periodID), nil)
	getResponse := httptest.NewRecorder()
	handleReviews(getResponse, getRequest)
	var reviews []WeeklyReview
	if err := json.Unmarshal(getResponse.Body.Bytes(), &reviews); err != nil {
		t.Fatal(err)
	}
	if len(reviews) != 1 {
		t.Fatalf("expected one review, got %d", len(reviews))
	}
	reviewedAt, err := time.Parse(time.RFC3339Nano, reviews[0].ReviewedAt)
	if err != nil {
		t.Fatal(err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, reviews[0].StudentUpdatedAt)
	if err != nil {
		t.Fatal(err)
	}
	if !updatedAt.After(reviewedAt) {
		t.Fatalf("student edit timestamp %s should follow review timestamp %s", updatedAt, reviewedAt)
	}

	dashboardRequest := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/role-data?user_id=%d", advisorID), nil)
	dashboardResponse := httptest.NewRecorder()
	handleRoleData(dashboardResponse, dashboardRequest)
	var assignedStudents []StudentPeriod
	if err := json.Unmarshal(dashboardResponse.Body.Bytes(), &assignedStudents); err != nil {
		t.Fatal(err)
	}
	if len(assignedStudents) != 1 || assignedStudents[0].StudentID != studentID {
		t.Fatalf("dosen dashboard returned unexpected students: %+v", assignedStudents)
	}

	if _, err := testDB.Exec("INSERT INTO auth_sessions (token, user_id, expires_at) VALUES ('advisor-token', ?, ?)",
		advisorID, time.Now().Add(time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/logs", handleLogs)
	mux.HandleFunc("/api/weekly-summary", handleWeeklySummary)
	protectedAPI := authMiddleware(mux)
	for _, path := range []string{
		fmt.Sprintf("/api/logs?user_id=%d&period_id=%d", studentID, periodID),
		fmt.Sprintf("/api/weekly-summary?user_id=%d&period_id=%d", studentID, periodID),
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer advisor-token")
		response := httptest.NewRecorder()
		protectedAPI.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("assigned advisor GET %s returned %d: %s", path, response.Code, response.Body.String())
		}
	}
}

func TestAuthenticatedAPIRequiresSessionAndRestrictsStudentProfile(t *testing.T) {
	testDB := useTestDatabase(t)
	if err := initDatabase(); err != nil {
		t.Fatal(err)
	}
	result, err := testDB.Exec("INSERT INTO users (username, password, role) VALUES ('student-one', 'secret', 'mahasiswa')")
	if err != nil {
		t.Fatal(err)
	}
	studentOne, _ := result.LastInsertId()
	result, err = testDB.Exec("INSERT INTO users (username, password, role) VALUES ('student-two', 'secret', 'mahasiswa')")
	if err != nil {
		t.Fatal(err)
	}
	studentTwo, _ := result.LastInsertId()
	if _, err := testDB.Exec("INSERT INTO auth_sessions (token, user_id, expires_at) VALUES ('valid-token', ?, ?)",
		studentOne, time.Now().Add(time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/profile", handleProfile)
	handler := authMiddleware(mux)

	unauthenticated := httptest.NewRecorder()
	handler.ServeHTTP(unauthenticated, httptest.NewRequest(http.MethodGet,
		fmt.Sprintf("/api/profile?user_id=%d", studentOne), nil))
	if unauthenticated.Code != http.StatusUnauthorized {
		t.Fatalf("profile without a session returned %d", unauthenticated.Code)
	}

	foreignProfile := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/profile?user_id=%d", studentTwo), nil)
	foreignProfile.Header.Set("Authorization", "Bearer valid-token")
	forbidden := httptest.NewRecorder()
	handler.ServeHTTP(forbidden, foreignProfile)
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("foreign profile request returned %d: %s", forbidden.Code, forbidden.Body.String())
	}

	ownProfile := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/profile?user_id=%d", studentOne), nil)
	ownProfile.Header.Set("Authorization", "Bearer valid-token")
	ownResponse := httptest.NewRecorder()
	handler.ServeHTTP(ownResponse, ownProfile)
	if ownResponse.Code != http.StatusOK {
		t.Fatalf("own profile should pass auth, got %d: %s", ownResponse.Code, ownResponse.Body.String())
	}
}

func TestInitDatabaseMigratesLegacyLogsAndWeeklySummary(t *testing.T) {
	testDB := useTestDatabase(t)
	legacySchema := []string{
		`CREATE TABLE users (id INTEGER PRIMARY KEY, username TEXT, password TEXT, nim TEXT, role TEXT, program_type TEXT, period_start TEXT, period_end TEXT)`,
		`CREATE TABLE activity_logs (id INTEGER PRIMARY KEY, user_id INTEGER, activity TEXT, date TEXT, time TEXT, created_at TEXT)`,
		`CREATE TABLE weekly_summaries (id INTEGER PRIMARY KEY, user_id INTEGER, week_number INTEGER, achievement TEXT, problems TEXT, next_plan TEXT, UNIQUE(user_id, week_number))`,
		`INSERT INTO users VALUES (1, 'student', 'secret', '12S24032', 'mahasiswa', 'magang', '2026-01-05', '2026-02-27')`,
		`INSERT INTO activity_logs VALUES (1, 1, 'Legacy activity', '2026-01-05', '09:00:00', '2026-01-05T09:00:00Z')`,
		`INSERT INTO weekly_summaries VALUES (1, 1, 1, 'Legacy achievement', '', 'Next week')`,
	}
	for _, statement := range legacySchema {
		if _, err := testDB.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	if err := initDatabase(); err != nil {
		t.Fatal(err)
	}

	var periodID, logPeriodID, summaryPeriodID int
	if err := testDB.QueryRow("SELECT id FROM internship_periods WHERE user_id = 1").Scan(&periodID); err != nil {
		t.Fatal(err)
	}
	if err := testDB.QueryRow("SELECT period_id FROM activity_logs WHERE id = 1").Scan(&logPeriodID); err != nil {
		t.Fatal(err)
	}
	if err := testDB.QueryRow("SELECT period_id FROM weekly_summaries WHERE id = 1").Scan(&summaryPeriodID); err != nil {
		t.Fatal(err)
	}
	if logPeriodID != periodID || summaryPeriodID != periodID {
		t.Fatalf("legacy data was not linked to its period: period=%d log=%d summary=%d", periodID, logPeriodID, summaryPeriodID)
	}

	result, err := testDB.Exec(`INSERT INTO internship_periods (user_id, program_type, period_start, period_end)
		VALUES (1, 'kerja_praktik', '2026-03-02', '2026-04-24')`)
	if err != nil {
		t.Fatal(err)
	}
	newPeriodID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.Exec(`INSERT INTO weekly_summaries (user_id, period_id, week_number, achievement, problems, next_plan)
		VALUES (1, ?, 1, 'New period achievement', '', 'Next week')`, newPeriodID); err != nil {
		t.Fatal(fmt.Errorf("week 1 in a second period should be independent: %w", err))
	}
}

func TestInitDatabaseAddsCompanyAndPICFieldsToLegacyPeriods(t *testing.T) {
	testDB := useTestDatabase(t)
	if _, err := testDB.Exec(`CREATE TABLE users (
		id INTEGER PRIMARY KEY, username TEXT, password TEXT, nim TEXT, role TEXT,
		program_type TEXT, period_start TEXT, period_end TEXT
	)`); err != nil {
		t.Fatal(err)
	}

	if _, err := testDB.Exec(`CREATE TABLE internship_periods (
		id INTEGER PRIMARY KEY, user_id INTEGER, program_type TEXT,
		period_start TEXT, period_end TEXT
	)`); err != nil {
		t.Fatal(err)
	}
	if err := initDatabase(); err != nil {
		t.Fatal(err)
	}
	for _, column := range []string{"advisor_id", "company_name", "pic_name"} {
		hasColumn, err := tableHasColumn("internship_periods", column)
		if err != nil {
			t.Fatal(err)
		}
		if !hasColumn {
			t.Fatalf("legacy periods table is missing migrated column %q", column)
		}
	}

}

func TestDeletePeriodRemovesOnlySelectedPeriodAndItsRecords(t *testing.T) {
	testDB := useTestDatabase(t)
	if err := initDatabase(); err != nil {
		t.Fatal(err)
	}
	result, err := testDB.Exec("INSERT INTO users (username, password, role) VALUES ('period-owner', 'secret', 'mahasiswa')")
	if err != nil {
		t.Fatal(err)
	}
	studentID, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	for _, period := range []struct {
		program string
		start   string
		end     string
	}{
		{"magang", "2026-01-05", "2026-01-09"},
		{"kerja_praktik", "2026-02-02", "2026-02-06"},
	} {
		if _, err := testDB.Exec(`INSERT INTO internship_periods
				(user_id, program_type, period_start, period_end, company_name, pic_name)
				VALUES (?, ?, ?, ?, 'Company', 'PIC')`, studentID, period.program, period.start, period.end); err != nil {
			t.Fatal(err)
		}
	}
	var deletePeriodID, keepPeriodID int
	if err := testDB.QueryRow("SELECT id FROM internship_periods WHERE user_id = ? AND program_type = 'magang'", studentID).Scan(&deletePeriodID); err != nil {
		t.Fatal(err)
	}
	if err := testDB.QueryRow("SELECT id FROM internship_periods WHERE user_id = ? AND program_type = 'kerja_praktik'", studentID).Scan(&keepPeriodID); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.Exec(`INSERT INTO activity_logs
			(user_id, period_id, activity, date, created_at) VALUES (?, ?, 'Activity', '2026-01-05', ?)`,
		studentID, deletePeriodID, time.Now().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.Exec(`INSERT INTO weekly_summaries
			(user_id, period_id, week_number, achievement, next_plan) VALUES (?, ?, 1, 'Done', 'Next')`,
		studentID, deletePeriodID); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.Exec(`INSERT INTO weekly_reviews
			(student_id, period_id, week_number, reviewer_id, grade, reviewed_at) VALUES (?, ?, 1, 1, 90, ?)`,
		studentID, deletePeriodID, time.Now().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.Exec(`INSERT INTO final_reviews
			(student_id, period_id, reviewer_id, grade, reviewed_at) VALUES (?, ?, 1, 90, ?)`,
		studentID, deletePeriodID, time.Now().Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodDelete,
		fmt.Sprintf("/api/periods?user_id=%d&period_id=%d", studentID, deletePeriodID), nil)
	response := httptest.NewRecorder()
	handlePeriods(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("period deletion returned %d: %s", response.Code, response.Body.String())
	}
	for _, table := range []string{"activity_logs", "weekly_summaries", "weekly_reviews", "final_reviews"} {
		var count int
		if err := testDB.QueryRow("SELECT COUNT(*) FROM "+table+" WHERE period_id = ?", deletePeriodID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("expected %s to be removed for deleted period, got %d rows", table, count)
		}
	}
	if !periodBelongsToUser(int(studentID), keepPeriodID) {
		t.Fatal("unselected period was unexpectedly deleted")
	}
}
