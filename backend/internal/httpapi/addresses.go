package httpapi

import (
	"net/http"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/db/gen"
)

// listAddresses mengembalikan alamat dari pesanan sebelumnya milik pengguna, paling banyak 5.
func listAddresses(q *gen.Queries) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, _ := auth.FromContext(r.Context())
		rows, err := q.ListRecentAddresses(r.Context(), p.UserID)
		if err != nil {
			WriteError(w, err)
			return
		}
		items := make([]addressIn, len(rows))
		for i, a := range rows {
			items[i] = addressIn{RecipientName: a.RecipientName, Phone: a.Phone, Address: a.Address, District: a.District,
				City: a.City, Province: a.Province, PostalCode: a.PostalCode}
		}
		WriteJSON(w, http.StatusOK, NewPage(items, int64(len(items))))
	}
}
