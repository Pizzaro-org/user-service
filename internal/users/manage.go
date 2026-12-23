package users

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var managementPhone = regexp.MustCompile(`^[+0-9][0-9\s\-()]{4,}$`)

func managementDate(value string) bool {
	if _, err := time.Parse("2006-01-02", value); err == nil {
		return true
	}
	_, err := time.Parse(time.RFC3339Nano, value)
	return err == nil
}

func registerManagement(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("PATCH /api/user/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := userID(w, r)
		if !ok {
			return
		}
		var body map[string]any
		if !decode(r, &body) || body == nil {
			fail(w, 400, "Invalid body")
			return
		}
		details := map[string]string{}
		update := map[string]any{}
		if value, exists := body["name"]; exists {
			name, ok := value.(string)
			if !ok || strings.TrimSpace(name) == "" {
				details["name"] = "Name is required and must be a non-empty string"
			} else {
				update["name"] = strings.TrimSpace(name)
			}
		}
		if value, exists := body["phone"]; exists {
			if value == nil || value == "" {
				update["phone"] = nil
			} else if phone, ok := value.(string); !ok || !managementPhone.MatchString(phone) {
				details["phone"] = "Invalid phone format"
			} else {
				update["phone"] = phone
			}
		}
		if value, exists := body["dob"]; exists {
			if value == nil || value == "" {
				update["dob"] = nil
			} else if date, ok := value.(string); !ok || !managementDate(date) {
				details["dob"] = "Invalid date format"
			} else {
				update["dob"] = date
			}
		}
		if value, exists := body["addresses"]; exists {
			if value == nil {
				update["addresses"] = []string{}
			} else if addresses, ok := value.([]any); ok {
				normalized := make([]string, 0, len(addresses))
				valid := true
				for _, address := range addresses {
					text, ok := address.(string)
					if !ok {
						valid = false
						break
					}
					normalized = append(normalized, text)
				}
				if valid {
					update["addresses"] = normalized
				} else {
					details["addresses"] = "Addresses must be an array of strings"
				}
			} else {
				details["addresses"] = "Addresses must be an array of strings"
			}
		}
		if len(details) != 0 {
			respond(w, 400, map[string]any{"error": "Validation failed", "details": details})
			return
		}
		patch, err := json.Marshal(update)
		if err != nil {
			fail(w, 500, "Server error")
			return
		}
		sendProfile(w, db.QueryRowContext(r.Context(), `
            UPDATE "User" SET data = (CASE WHEN jsonb_typeof(data) = 'object' THEN data ELSE '{}'::jsonb END) || $1::jsonb,
                "updatedAt" = NOW()
            WHERE id = $2 RETURNING id, email, data`, string(patch), id))
	})
	mux.HandleFunc("DELETE /api/user/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := userID(w, r)
		if !ok {
			return
		}
		var deleted int
		err := db.QueryRowContext(r.Context(), `DELETE FROM "User" WHERE id = $1 RETURNING id`, id).Scan(&deleted)
		if errors.Is(err, sql.ErrNoRows) {
			fail(w, 404, "Not found")
			return
		}
		if err != nil {
			fail(w, 500, "Server error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
