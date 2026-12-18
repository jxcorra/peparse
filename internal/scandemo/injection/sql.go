package injection

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
)

// Store wraps the database used by the SQL cases.
type Store struct {
	DB *sql.DB
}

// CASE: INJ-SQL-1 | bad | query parameter concatenated into SQL
func (s *Store) SQLConcatBad(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	var id int
	done(w, s.DB.QueryRowContext(r.Context(), "SELECT id FROM users WHERE name = '"+name+"'").Scan(&id))
}

// CASE: INJ-SQL-2 | bad | query parameter formatted into ORDER BY
func (s *Store) SQLSprintfBad(w http.ResponseWriter, r *http.Request) {
	query := fmt.Sprintf("SELECT id FROM users ORDER BY %s LIMIT 1", r.URL.Query().Get("sort"))

	var id int
	done(w, s.DB.QueryRowContext(r.Context(), query).Scan(&id))
}

// CASE: INJ-SQL-3 | good | parameterised query
func (s *Store) SQLParamGood(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	var id int
	done(w, s.DB.QueryRowContext(r.Context(), "SELECT id FROM users WHERE name = ?", name).Scan(&id))
}

// CASE: INJ-SQL-4 | good | ORDER BY column picked from constants
func (s *Store) SQLAllowlistGood(w http.ResponseWriter, r *http.Request) {
	column := "id"

	switch r.URL.Query().Get("sort") {
	case "name":
		column = "name"
	case "created":
		column = "created_at"
	}

	var id int
	done(w, s.DB.QueryRowContext(r.Context(), "SELECT id FROM users ORDER BY "+column+" LIMIT 1").Scan(&id))
}

// CASE: INJ-SQL-5 | good | value parsed as an integer before formatting
func (s *Store) SQLNumericGood(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	query := fmt.Sprintf("SELECT id FROM users WHERE id = %d", userID)

	var id int
	done(w, s.DB.QueryRowContext(r.Context(), query).Scan(&id))
}
