package users

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
)

type profile struct {
	ID    int    `json:"id"`
	Email string `json:"email"`
	Data  struct {
		Name      string   `json:"name"`
		Phone     *string  `json:"phone"`
		DOB       *string  `json:"dob"`
		Addresses []string `json:"addresses"`
		Orders    []string `json:"orders"`
	} `json:"data"`
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
func fail(w http.ResponseWriter, status int, msg string) {
	respond(w, status, map[string]string{"error": msg})
}
func decode(r *http.Request, v any) bool {
	d := json.NewDecoder(r.Body)
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func userID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id <= 0 {
		fail(w, 400, "Invalid id")
		return 0, false
	}
	return int(id), true
}
func sendProfile(w http.ResponseWriter, row *sql.Row) {
	var p profile
	var data []byte
	err := row.Scan(&p.ID, &p.Email, &data)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, 404, "Not found")
		return
	}
	if err != nil || json.Unmarshal(data, &p.Data) != nil {
		fail(w, 500, "Server error")
		return
	}
	if p.Data.Addresses == nil {
		p.Data.Addresses = []string{}
	}
	if p.Data.Orders == nil {
		p.Data.Orders = []string{}
	}
	respond(w, 200, p)
}
func Register(mux *http.ServeMux, db *sql.DB) {
	registerHistory(mux, db)
	registerManagement(mux, db)
	mux.HandleFunc("GET /api/user/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := userID(w, r)
		if !ok {
			return
		}
		sendProfile(w, db.QueryRowContext(r.Context(), `SELECT id,email,data FROM "User" WHERE id=$1`, id))
	})
	mux.HandleFunc("POST /api/user/resolve", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Email string `json:"email"`
		}
		if !decode(r, &body) {
			fail(w, 400, "Invalid body")
			return
		}
		email := strings.ToLower(strings.TrimSpace(body.Email))
		addr, err := mail.ParseAddress(email)
		if err != nil || addr.Address != email || len(email) > 254 {
			fail(w, 400, "Invalid email")
			return
		}
		sendProfile(w, db.QueryRowContext(r.Context(), `INSERT INTO "User" (email,data,"updatedAt")
 VALUES ($1,'{"name":""}',now()) ON CONFLICT (email) DO UPDATE SET email=EXCLUDED.email
 RETURNING id,email,data`, email))
	})
}
