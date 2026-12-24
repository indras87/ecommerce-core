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

// Item adalah satu barang di email pesanan.
type Item struct{ Name, Size, Image string }

// orderPage adalah isi email pesanan bergaya toko. Bagian yang kosong tidak ditampilkan.
type orderPage struct {
	Heading, Intro   string
	Tracking, SentTo string
	Items            []Item
	Button, Link     string
	Note             string
}

// Gaya ditulis langsung di elemen karena banyak aplikasi email membuang <style>.
var orderLayout = template.Must(template.New("order").Parse(`<!doctype html>
<html lang="id"><body style="margin:0;background:#f4f5f8;font-family:Figtree,Helvetica,Arial,sans-serif;color:#161a2f">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0"><tr><td align="center">
<table role="presentation" width="600" cellpadding="0" cellspacing="0" style="width:100%;max-width:600px;background:#ffffff">
<tr><td style="background:#141c46;padding:24px 32px;color:#ffffff;font-size:28px;font-weight:800">Toko<span style="color:#ffc93c">.</span></td></tr>
<tr><td style="padding:36px 32px">
<h1 style="margin:0 0 16px;font-size:30px;line-height:1.1;color:#141c46">{{.Heading}}</h1>
<p style="margin:0 0 16px;font-size:17px;line-height:1.5">{{.Intro}}</p>
{{with .Tracking}}<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="margin:0 0 16px"><tr><td style="background:#ffc93c;padding:18px 20px">
<span style="font-size:14px">Nomor resi</span><br><b style="font-size:24px;word-break:break-all">{{.}}</b>{{with $.SentTo}}<br><span style="font-size:14px">Dikirim ke {{.}}</span>{{end}}</td></tr></table>
{{end}}<table role="presentation" width="100%" cellpadding="0" cellspacing="0">
{{range .Items}}<tr><td width="80" style="padding:14px 0;border-bottom:1px solid #e0e2ec">{{with .Image}}<img src="{{.}}" width="64" height="80" alt="" style="display:block;object-fit:cover">{{end}}</td>
<td style="padding:14px 0;border-bottom:1px solid #e0e2ec"><b style="font-size:18px;color:#141c46">{{.Name}}</b><br><span style="color:#5d6071">Ukuran {{.Size}}</span></td></tr>
{{end}}</table>
<p style="margin:24px 0"><a href="{{.Link}}" style="display:inline-block;background:#ffc93c;color:#161a2f;padding:15px 24px;border-radius:6px;font-weight:600;text-decoration:none">{{.Button}}</a></p>
{{with .Note}}<p style="margin:0;font-size:14px;color:#5d6071">{{.}}</p>
{{end}}</td></tr></table></td></tr></table></body></html>`))

func renderOrder(to, subject string, p orderPage) Message {
	var b bytes.Buffer
	if err := orderLayout.Execute(&b, p); err != nil {
		panic(fmt.Sprintf("mail: render template: %v", err)) // sama dengan render: hanya mungkin karena bug
	}
	return Message{To: to, Subject: subject, HTML: b.String()}
}

// greet menyisipkan nama depan: "Pesanan Anda dikirim, Rani". Tanpa nama, kalimatnya tetap wajar.
func greet(text, name string) string {
	if name == "" {
		return text
	}
	return text + ", " + name
}

// OrderShipped memberi tahu pembeli bahwa pesanannya dikirim. sentTo berisi nama dan kota saja; alamat lengkap
// dan nomor telepon tidak ikut di email.
func OrderShipped(to, name string, orderID int64, courier, tracking, sentTo string, items []Item, link string) Message {
	id := strconv.FormatInt(orderID, 10)
	return renderOrder(to, "Pesanan #"+id+" sedang dikirim", orderPage{
		Heading:  greet("Pesanan Anda sedang dikirim", name),
		Intro:    "Pesanan #" + id + " dikirim dengan " + courier + ". Pakai nomor resi ini untuk melacaknya di situs kurir.",
		Tracking: tracking, SentTo: sentTo, Items: items, Button: "Lihat pesanan", Link: link,
	})
}

func BackInStock(to, name, product, size, image, link string) Message {
	return renderOrder(to, "Sudah tersedia lagi: "+product, orderPage{
		Heading: greet("Sudah tersedia lagi", name),
		Intro:   product + " yang Anda tunggu sudah ada stoknya lagi. Stok bisa cepat habis.",
		Items:   []Item{{Name: product, Size: size, Image: image}}, Button: "Lihat produk", Link: link,
		Note: "Anda menerima email ini karena meminta dikabari. Email ini hanya dikirim sekali.",
	})
}

func ReviewInvite(to, name string, orderID int64, items []Item, link string) Message {
	id := strconv.FormatInt(orderID, 10)
	return renderOrder(to, "Bagaimana barang dari pesanan #"+id+"?", orderPage{
		Heading: greet("Bagaimana barangnya", name) + "?",
		Intro:   "Pesanan #" + id + " sudah Anda terima. Beri bintang untuk tiap barang, cukup satu menit.",
		Items:   items, Button: "Beri ulasan", Link: link, Note: "Email ini hanya dikirim satu kali untuk setiap pesanan.",
	})
}
