package users

import (
	"database/sql"
	"net/http"
	"regexp"
)

var orderNumber = regexp.MustCompile("^[0-9]{6}$")

func registerHistory(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("PUT /api/user/{id}/orders/{orderID}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := userID(w, r)
		if !ok {
			return
		}
		number := r.PathValue("orderID")
		if !orderNumber.MatchString(number) {
			fail(w, 400, "Invalid order number")
			return
		}
		result, err := db.ExecContext(r.Context(), `
UPDATE "User" SET data=jsonb_set(data,'{orders}',
 CASE WHEN jsonb_typeof(data->'orders')='array' THEN
    CASE WHEN (data->'orders') ? $2::text THEN data->'orders'
         ELSE (data->'orders') || jsonb_build_array($2::text) END
 ELSE jsonb_build_array($2::text) END),
 "updatedAt"=now() WHERE id=$1`, id, number)
		if err != nil {
			fail(w, 500, "Server error")
			return
		}
		count, err := result.RowsAffected()
		if err != nil {
			fail(w, 500, "Server error")
			return
		}
		if count == 0 {
			fail(w, 404, "Not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
