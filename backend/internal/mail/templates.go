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

// ReviewItem adalah satu barang di email ajakan ulasan.
type ReviewItem struct{ Name, Size, Image string }

// Gaya ditulis langsung di elemen karena banyak aplikasi email membuang <style>.
var invite = template.Must(template.New("invite").Parse(`<!doctype html>
<html lang="id"><body style="margin:0;background:#f4f5f8;font-family:Figtree,Helvetica,Arial,sans-serif;color:#161a2f">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr><td align="center">
<table role="presentation" width="600" cellpadding="0" cellspacing="0" style="width:100%;max-width:600px;background:#ffffff">
<tr><td style="background:#141c46;padding:24px 32px;color:#ffffff;font-size:28px;font-weight:800">Toko<span style="color:#ffc93c">.</span></td></tr>
<tr><td style="padding:36px 32px">
<h1 style="margin:0 0 16px;font-size:30px;line-height:1.1;color:#141c46">Bagaimana barangnya{{with .Name}}, {{.}}{{end}}?</h1>
<p style="margin:0 0 16px;font-size:17px;line-height:1.5">Pesanan #{{.OrderID}} sudah Anda terima. Beri bintang untuk tiap barang, cukup satu menit.</p>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0">
{{range .Items}}<tr><td width="80" style="padding:14px 0;border-bottom:1px solid #e0e2ec">{{with .Image}}<img src="{{.}}" width="64" height="80" alt="" style="display:block;object-fit:cover">{{end}}</td>
<td style="padding:14px 0;border-bottom:1px solid #e0e2ec"><b style="font-size:18px;color:#141c46">{{.Name}}</b><br><span style="color:#5d6071">Ukuran {{.Size}}</span></td></tr>
{{end}}</table>
<p style="margin:24px 0"><a href="{{.Link}}" style="display:inline-block;background:#ffc93c;color:#161a2f;padding:15px 24px;border-radius:6px;font-weight:600;text-decoration:none">Beri ulasan</a></p>
<p style="margin:0;font-size:14px;color:#5d6071">Email ini hanya dikirim satu kali untuk setiap pesanan.</p>
</td></tr></table></td></tr></table></body></html>`))

func ReviewInvite(to, name string, orderID int64, items []ReviewItem, link string) Message {
	var b bytes.Buffer
	if err := invite.Execute(&b, map[string]any{"Name": name, "OrderID": orderID, "Items": items, "Link": link}); err != nil {
		panic(fmt.Sprintf("mail: render template: %v", err)) // sama dengan render: hanya mungkin karena bug
	}
	return Message{To: to, Subject: "Bagaimana barang dari pesanan #" + strconv.FormatInt(orderID, 10) + "?", HTML: b.String()}
}
