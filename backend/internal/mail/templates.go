package mail

import (
	"bytes"
	"fmt"
	"html/template"
	"strconv"
	"strings"
)

// formatRupiah memformat 1234567 menjadi "Rp1.234.567".
func formatRupiah(n int64) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return sign + "Rp" + b.String()
}

type OrderItem struct {
	Name, Size, Color string
	Quantity          int
	Price             int64
}

type OrderSummary struct {
	OrderID                             int64
	Items                               []OrderItem
	Subtotal, Discount, Shipping, Total int64
}

var layout = template.Must(template.New("layout").Funcs(template.FuncMap{"rp": formatRupiah}).Parse(`<!doctype html>
<html lang="id"><body style="font-family:sans-serif">
<h2>{{.Title}}</h2>
{{range .Paragraphs}}<p>{{.}}</p>
{{end}}{{with .Order}}<table cellpadding="4" style="border-collapse:collapse">
{{range .Items}}<tr><td>{{.Name}} ({{.Size}}, {{.Color}}) x{{.Quantity}}</td><td align="right">{{rp .Price}}</td></tr>
{{end}}<tr><td>Subtotal</td><td align="right">{{rp .Subtotal}}</td></tr>
{{if .Discount}}<tr><td>Diskon</td><td align="right">-{{rp .Discount}}</td></tr>
{{end}}<tr><td>Ongkir</td><td align="right">{{rp .Shipping}}</td></tr>
<tr><td><b>Total</b></td><td align="right"><b>{{rp .Total}}</b></td></tr>
</table>{{end}}</body></html>`))

type page struct {
	Title      string
	Paragraphs []string
	Order      *OrderSummary
}

// render memakai html/template sehingga semua data pengguna di-escape.
func render(to, subject string, p page) Message {
	var b bytes.Buffer
	p.Title = subject
	if err := layout.Execute(&b, p); err != nil {
		// Template tetap dan data hanya string/angka; kegagalan berarti bug pemrograman.
		panic(fmt.Sprintf("mail: render template: %v", err))
	}
	return Message{To: to, Subject: subject, HTML: b.String()}
}

func Welcome(to, name string) Message {
	if name == "" {
		name = "Pelanggan"
	}
	return render(to, "Selamat datang di toko kami", page{Paragraphs: []string{
		"Halo " + name + ", akun Anda sudah aktif. Selamat berbelanja!"}})
}

func OrderPaid(to string, o OrderSummary) Message {
	id := strconv.FormatInt(o.OrderID, 10)
	return render(to, "Pembayaran order #"+id+" berhasil", page{
		Paragraphs: []string{"Terima kasih, pembayaran untuk order #" + id + " sudah kami terima. Total " + formatRupiah(o.Total) + "."},
		Order:      &o,
	})
}

func RefundSucceeded(to string, orderID, amount int64, reason string) Message {
	id := strconv.FormatInt(orderID, 10)
	return render(to, "Refund order #"+id+" berhasil", page{Paragraphs: []string{
		"Refund sebesar " + formatRupiah(amount) + " untuk order #" + id + " sudah diproses.",
		"Alasan: " + reason}})
}

func ReturnRequested(to string, returnID int64) Message {
	id := strconv.FormatInt(returnID, 10)
	return render(to, "Pengajuan retur #"+id+" diterima", page{Paragraphs: []string{
		"Pengajuan retur #" + id + " sudah kami terima dan sedang ditinjau."}})
}

func ReturnApproved(to string, returnID int64, note string) Message {
	id := strconv.FormatInt(returnID, 10)
	ps := []string{"Retur #" + id + " disetujui. Silakan kirim barang dan isi nomor resi di halaman order."}
	if note != "" {
		ps = append(ps, "Catatan: "+note)
	}
	return render(to, "Retur #"+id+" disetujui", page{Paragraphs: ps})
}

func ReturnRejected(to string, returnID int64, note string) Message {
	id := strconv.FormatInt(returnID, 10)
	ps := []string{"Mohon maaf, retur #" + id + " tidak dapat disetujui."}
	if note != "" {
		ps = append(ps, "Catatan: "+note)
	}
	return render(to, "Retur #"+id+" ditolak", page{Paragraphs: ps})
}

func ReturnReceived(to string, returnID int64) Message {
	id := strconv.FormatInt(returnID, 10)
	return render(to, "Barang retur #"+id+" sudah diterima", page{Paragraphs: []string{
		"Barang retur #" + id + " sudah kami terima. Refund akan segera diproses."}})
}

func ReturnRefunded(to string, returnID, amount int64) Message {
	id := strconv.FormatInt(returnID, 10)
	return render(to, "Refund retur #"+id+" berhasil", page{Paragraphs: []string{
		"Refund sebesar " + formatRupiah(amount) + " untuk retur #" + id + " sudah diproses."}})
}
