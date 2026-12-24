package httpapi

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"ecommerce-core/backend/internal/catalog"
	"ecommerce-core/backend/internal/db/gen"
	"ecommerce-core/backend/internal/order"
)

// WIB tidak punya DST, jadi zona tetap cukup dan tidak butuh tzdata.
var wib = time.FixedZone("WIB", 7*3600)

const (
	maxExportDays = 366
	maxExportRows = 10000
)

var csvStatus = map[string]string{"pending_payment": "Menunggu pembayaran", "paid": "Dibayar", "shipped": "Dikirim",
	"delivered": "Diterima", "cancelled": "Dibatalkan", "refunded": "Direfund"}

var csvColor = map[string]string{"blue": "Biru", "green": "Hijau", "red": "Merah", "yellow": "Kuning", "purple": "Ungu", "orange": "Oranye",
	"pink": "Merah muda", "brown": "Cokelat", "gray": "Abu-abu", "black": "Hitam", "white": "Putih"}

// csvText mencegah isi sel dibaca Excel sebagai rumus.
func csvText(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

// csvPhone memberi tanda pisah supaya Excel membacanya sebagai teks dan angka 0 di depan tidak hilang.
func csvPhone(s string) string {
	if len(s) < 9 {
		return csvText(s)
	}
	return csvText(s[:4] + "-" + s[4:8] + "-" + s[8:])
}

// exportRange membaca from dan to (tanggal WIB, keduanya ikut). Tanpa isian: 30 hari terakhir.
func exportRange(from, to string, now time.Time) (start, end time.Time, err error) {
	n := now.In(wib)
	end = time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, wib)
	if to != "" {
		if end, err = time.ParseInLocation(time.DateOnly, to, wib); err != nil {
			return start, end, ErrValidation("to", "tanggal harus berbentuk 2026-12-31")
		}
	}
	start = end.AddDate(0, 0, -29)
	if from != "" {
		if start, err = time.ParseInLocation(time.DateOnly, from, wib); err != nil {
			return start, end, ErrValidation("from", "tanggal harus berbentuk 2026-12-01")
		}
	}
	if start.After(end) {
		return start, end, ErrValidation("from", "tidak boleh sesudah to")
	}
	if end.Sub(start) >= maxExportDays*24*time.Hour {
		return start, end, ErrValidation("from", "rentang paling panjang 366 hari")
	}
	return start, end.AddDate(0, 0, 1), nil
}

func exportOrders(q *gen.Queries, clock func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start, end, err := exportRange(r.URL.Query().Get("from"), r.URL.Query().Get("to"), clock())
		if err != nil {
			WriteError(w, err)
			return
		}
		status := r.URL.Query().Get("status")
		if status != "" && !order.ValidStatus(status) {
			WriteError(w, ErrValidation("status", "tidak dikenal"))
			return
		}
		search, err := QueryText(r, "q")
		if err != nil {
			WriteError(w, err)
			return
		}
		search = strings.TrimSpace(search)
		id, _ := strconv.ParseInt(search, 10, 64)
		rows, err := q.ExportOrders(r.Context(), gen.ExportOrdersParams{FromAt: pgtype.Timestamptz{Time: start, Valid: true},
			ToAt: pgtype.Timestamptz{Time: end, Valid: true}, Status: status, QEmail: catalog.EscapeLike(search), QID: id, Lim: maxExportRows + 1})
		if err != nil {
			WriteError(w, err)
			return
		}
		if len(rows) > maxExportRows {
			WriteError(w, ErrBadRequest("too_many_rows", "Lebih dari 10.000 pesanan. Persingkat rentang tanggal."))
			return
		}
		ids := make([]int64, len(rows))
		for i, o := range rows {
			ids[i] = o.ID
		}
		items, err := q.ListItemsForExport(r.Context(), ids)
		if err != nil {
			WriteError(w, err)
			return
		}
		goods := map[int64][]string{}
		for _, it := range items {
			color := csvColor[it.Color]
			if color == "" {
				color = it.Color
			}
			goods[it.OrderID] = append(goods[it.OrderID], fmt.Sprintf("%s (%s, %s) x%d", it.ProductName, strings.ToUpper(it.Size), color, it.Quantity))
		}

		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="pesanan-%s-sampai-%s.csv"`, start.Format(time.DateOnly), end.AddDate(0, 0, -1).Format(time.DateOnly)))
		_, _ = w.Write([]byte("\ufeff")) // BOM supaya Excel membaca UTF-8
		out := csv.NewWriter(w)
		out.Comma = ';'
		n := func(v int64) string { return strconv.FormatInt(v, 10) }
		_ = out.Write([]string{"No. pesanan", "Tanggal", "Status", "Nama", "Email", "Telepon", "Alamat", "Kecamatan", "Kota", "Provinsi",
			"Kode pos", "Barang", "Subtotal", "Diskon", "Ongkir", "Total", "Direfund", "Voucher", "Kurir", "Resi"})
		for _, o := range rows {
			_ = out.Write([]string{n(o.ID), o.CreatedAt.Time.In(wib).Format("2006-01-02 15:04"), csvStatus[o.Status], csvText(o.RecipientName),
				csvText(o.CustomerEmail), csvPhone(o.Phone), csvText(o.Address), csvText(o.District), csvText(o.City), csvText(o.Province),
				csvText(o.PostalCode), csvText(strings.Join(goods[o.ID], " | ")), n(o.Subtotal), n(o.ItemDiscount + o.ShippingDiscount),
				n(o.ShippingCost), n(o.Total), n(o.RefundedAmount), csvText(o.VoucherCode.String), csvText(o.ShippingCourier + " " + o.ShippingService),
				csvText(o.TrackingNumber)})
		}
		out.Flush()
	}
}
