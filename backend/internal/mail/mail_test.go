package mail

import (
	"bufio"
	"context"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestFormatRupiah(t *testing.T) {
	for in, want := range map[int64]string{0: "Rp0", 999: "Rp999", 1000: "Rp1.000", 1234567: "Rp1.234.567", -1500: "-Rp1.500"} {
		if got := formatRupiah(in); got != want {
			t.Errorf("formatRupiah(%d) = %q, want %q", in, got, want)
		}
	}
}

const xss = "<script>alert(1)</script>"

func TestTemplatesContent(t *testing.T) {
	o := OrderSummary{OrderID: 42, Items: []OrderItem{{Name: "Kaos", Size: "M", Color: "black", Quantity: 2, Price: 99000}},
		Subtotal: 198000, Discount: 19800, Shipping: 15000, Total: 193200}
	tests := []struct {
		name string
		m    Message
		want []string
	}{
		{"Welcome", Welcome("a@x.id", "Budi"), []string{"Budi"}},
		{"OrderPaid", OrderPaid("a@x.id", o), []string{"#42", "Rp193.200", "Rp198.000", "Kaos"}},
		{"RefundSucceeded", RefundSucceeded("a@x.id", 42, 50000, "barang rusak"), []string{"#42", "Rp50.000", "barang rusak"}},
		{"ReturnRequested", ReturnRequested("a@x.id", 7), []string{"#7"}},
		{"ReturnApproved", ReturnApproved("a@x.id", 7, "kirim hari ini"), []string{"#7", "kirim hari ini"}},
		{"ReturnRejected", ReturnRejected("a@x.id", 7, "di luar ketentuan"), []string{"#7", "di luar ketentuan"}},
		{"ReturnReceived", ReturnReceived("a@x.id", 7), []string{"#7"}},
		{"ReturnRefunded", ReturnRefunded("a@x.id", 7, 89100), []string{"#7", "Rp89.100"}},
	}
	for _, tt := range tests {
		if tt.m.To != "a@x.id" || tt.m.Subject == "" {
			t.Errorf("%s: To/Subject kosong: %+v", tt.name, tt.m)
		}
		for _, w := range tt.want {
			if !strings.Contains(tt.m.HTML, w) {
				t.Errorf("%s: HTML tidak memuat %q", tt.name, w)
			}
		}
	}
}

func TestTemplatesEscape(t *testing.T) {
	o := OrderSummary{OrderID: 1, Items: []OrderItem{{Name: xss, Size: xss, Color: xss, Quantity: 1, Price: 1000}}, Subtotal: 1000, Total: 1000}
	msgs := []Message{
		Welcome("a@x.id", xss), OrderPaid("a@x.id", o), RefundSucceeded("a@x.id", 1, 1000, xss),
		ReturnApproved("a@x.id", 1, xss), ReturnRejected("a@x.id", 1, xss),
	}
	for i, m := range msgs {
		if strings.Contains(m.HTML, "<script>") || !strings.Contains(m.HTML, "&lt;script&gt;") {
			t.Errorf("template %d tidak meng-escape input: %s", i, m.HTML)
		}
		if strings.Contains(m.Subject, "script") {
			t.Errorf("template %d: subject memuat data pengguna: %q", i, m.Subject)
		}
	}
}

func TestFakeConcurrent(t *testing.T) {
	f := &Fake{}
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = f.Send(context.Background(), Message{To: "a@x.id"})
			_ = f.Messages()
		}()
	}
	wg.Wait()
	got := f.Messages()
	if len(got) != 50 {
		t.Fatalf("terkirim %d", len(got))
	}
	got[0].To = "diubah"
	if f.Messages()[0].To == "diubah" {
		t.Fatal("Messages harus mengembalikan salinan")
	}
}

// smtpServer adalah server SMTP palsu: menyimpan data pesan pertama yang diterima. replies mengganti
// jawaban untuk perintah tertentu, misalnya {"RCPT": "550 ditolak"}.
func smtpServer(t *testing.T, replies map[string]string) (port string, data <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	out := make(chan string, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		rd := bufio.NewReader(c)
		say := func(s string) { io.WriteString(c, s+"\r\n") }
		say("220 fake")
		for {
			line, err := rd.ReadString('\n')
			if err != nil {
				return
			}
			cmd := strings.ToUpper(line)
			if r, ok := replies[strings.Fields(cmd + " -")[0]]; ok {
				say(r)
				continue
			}
			switch {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				say("250 fake")
			case strings.HasPrefix(cmd, "DATA"):
				say("354 go")
				var b strings.Builder
				for {
					l, err := rd.ReadString('\n')
					if err != nil || l == ".\r\n" {
						break
					}
					b.WriteString(l)
				}
				out <- b.String()
				say("250 ok")
			case strings.HasPrefix(cmd, "QUIT"):
				say("221 bye")
				return
			default:
				say("250 ok")
			}
		}
	}()
	_, port, _ = net.SplitHostPort(ln.Addr().String())
	return port, out
}

func TestSMTPSendHeaders(t *testing.T) {
	port, data := smtpServer(t, nil)
	m := NewSMTP("127.0.0.1", port, "", "", "Toko <no-reply@toko.local>")
	err := m.Send(context.Background(), Message{To: "budi@x.id", Subject: "Pembayaran berhasil — terima kasih", HTML: "<p>Halo é</p>"})
	if err != nil {
		t.Fatal(err)
	}
	raw := <-data
	head, body, _ := strings.Cut(raw, "\r\n\r\n")
	if !strings.Contains(head, "Content-Type: text/html; charset=UTF-8") || !strings.Contains(head, "MIME-Version: 1.0") ||
		!strings.Contains(head, "To: <budi@x.id>") || !strings.Contains(head, "no-reply@toko.local") {
		t.Errorf("header: %q", head)
	}
	var subj string
	for _, l := range strings.Split(head, "\r\n") {
		if v, ok := strings.CutPrefix(l, "Subject: "); ok {
			subj = v
		}
	}
	if !strings.HasPrefix(subj, "=?utf-8?q?") {
		t.Errorf("subject tidak terkode: %q", subj)
	}
	if dec, err := new(mime.WordDecoder).DecodeHeader(subj); err != nil || dec != "Pembayaran berhasil — terima kasih" {
		t.Errorf("subject terdekode %q %v", dec, err)
	}
	if b, _ := io.ReadAll(quotedprintable.NewReader(strings.NewReader(body))); strings.TrimSpace(string(b)) != "<p>Halo é</p>" {
		t.Errorf("body %q", b)
	}
}

func TestSMTPRejectsBadAddressAndHonorsContext(t *testing.T) {
	m := NewSMTP("127.0.0.1", "1", "", "", "Toko <no-reply@toko.local>")
	if err := m.Send(context.Background(), Message{To: "a@x.id\r\nBcc: z@x.id", Subject: "s", HTML: "x"}); err == nil {
		t.Error("alamat dengan CRLF harus ditolak")
	}
	if err := NewSMTP("127.0.0.1", "1", "", "", "bukan alamat").Send(context.Background(), Message{To: "a@x.id"}); err == nil {
		t.Error("pengirim tidak valid harus ditolak")
	}

	// Server yang menerima koneksi tetapi tidak pernah menjawab.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		if c, err := ln.Accept(); err == nil {
			defer c.Close()
			time.Sleep(2 * time.Second)
		}
	}()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = NewSMTP("127.0.0.1", port, "", "", "Toko <no-reply@toko.local>").Send(ctx, Message{To: "a@x.id", Subject: "s", HTML: "x"})
	if err == nil || time.Since(start) > time.Second {
		t.Errorf("ctx harus membatalkan Send: %v setelah %v", err, time.Since(start))
	}
}

func TestSMTPSilentServerTimesOutWithoutLeak(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	closed := make(chan struct{})
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		_, _ = io.Copy(io.Discard, c) // tidak pernah membalas; selesai saat klien menutup koneksi
		close(closed)
	}()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	start := time.Now()
	err = NewSMTP("127.0.0.1", port, "", "", "Toko <no-reply@toko.local>").Send(context.Background(), Message{To: "a@x.id", Subject: "s", HTML: "x"})
	if d := time.Since(start); err == nil || d > 4*time.Second {
		t.Fatalf("Send harus gagal sekitar 3 detik: %v setelah %v", err, d)
	}
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("koneksi tidak ditutup setelah timeout")
	}
}

func TestSMTPAuth(t *testing.T) {
	msg := Message{To: "budi@x.id", Subject: "Halo", HTML: "<p>Halo</p>"}
	ehlo := "250-fake\r\n250 AUTH PLAIN"
	port, data := smtpServer(t, map[string]string{"EHLO": ehlo, "AUTH": "235 ok"})
	if err := NewSMTP("127.0.0.1", port, "toko", "rahasia", "no-reply@toko.local").Send(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(<-data, "Halo") {
		t.Error("pesan tidak sampai")
	}
	port, _ = smtpServer(t, map[string]string{"EHLO": ehlo, "AUTH": "535 kata sandi salah"})
	if err := NewSMTP("127.0.0.1", port, "toko", "salah", "no-reply@toko.local").Send(context.Background(), msg); err == nil {
		t.Error("login SMTP ditolak harus menghasilkan error")
	}
}

// Penolakan pada tahap mana pun harus sampai ke pemanggil; webhook Clerk memakainya untuk mencoba ulang.
func TestSMTPRejectedAtEachStep(t *testing.T) {
	for name, replies := range map[string]map[string]string{
		"salam":    {"EHLO": "500 tidak", "HELO": "500 tidak"},
		"starttls": {"EHLO": "250-fake\r\n250 STARTTLS", "STARTTLS": "454 tidak tersedia"},
		"pengirim": {"MAIL": "550 pengirim ditolak"},
		"penerima": {"RCPT": "550 penerima ditolak"},
		"isi":      {"DATA": "554 ditolak"},
	} {
		port, data := smtpServer(t, replies)
		err := NewSMTP("127.0.0.1", port, "", "", "no-reply@toko.local").Send(context.Background(), Message{To: "budi@x.id", HTML: "x"})
		if err == nil {
			t.Errorf("%s: harus error", name)
		}
		select {
		case <-data:
			t.Errorf("%s: pesan tidak boleh terkirim", name)
		default:
		}
	}
	if err := NewSMTP("127.0.0.1", "1", "", "", "no-reply@toko.local").Send(context.Background(), Message{To: "budi@x.id"}); err == nil {
		t.Error("server mati harus error")
	}
}

func TestWelcomeWithoutName(t *testing.T) {
	if m := Welcome("a@x.id", ""); !strings.Contains(m.HTML, "Halo Pelanggan") {
		t.Errorf("sapaan bawaan tidak ada: %s", m.HTML)
	}
}

func TestOrderShipped(t *testing.T) {
	m := OrderShipped("rani@x.id", "Rani", 7, "JNE REG", "JP123", "Rani <b>Putri</b>, Bandung", []Item{{"Kaos", "L", ""}}, "http://toko.test/orders/7")
	if m.To != "rani@x.id" || m.Subject != "Pesanan #7 sedang dikirim" {
		t.Errorf("%q %q", m.To, m.Subject)
	}
	for _, want := range []string{"Pesanan Anda sedang dikirim, Rani", "JNE REG", ">JP123<", "Rani &lt;b&gt;Putri&lt;/b&gt;, Bandung", "Kaos", `href="http://toko.test/orders/7"`} {
		if !strings.Contains(m.HTML, want) {
			t.Errorf("tidak ada %q", want)
		}
	}
	if h := ReviewInvite("a@x.id", "", 7, nil, "http://toko.test").HTML; strings.Contains(h, "Nomor resi") {
		t.Error("ajakan ulasan tidak punya resi")
	}
}

func TestReviewInvite(t *testing.T) {
	m := ReviewInvite("rani@x.id", "Rani", 7, []Item{{"Kaos <b>Polos</b>", "L", "https://img.test/a.jpg"}, {"Topi", "ALL", ""}}, "http://toko.test/orders/7/review")
	if m.To != "rani@x.id" || !strings.Contains(m.Subject, "#7") {
		t.Errorf("%q %q", m.To, m.Subject)
	}
	for _, want := range []string{"Bagaimana barangnya, Rani?", `href="http://toko.test/orders/7/review"`, `src="https://img.test/a.jpg"`, "Kaos &lt;b&gt;Polos", "Topi"} {
		if !strings.Contains(m.HTML, want) {
			t.Errorf("tidak ada %q", want)
		}
	}
	if h := ReviewInvite("a@x.id", "", 7, nil, "http://toko.test").HTML; !strings.Contains(h, "Bagaimana barangnya?") {
		t.Error("tanpa nama, sapaannya harus tetap wajar")
	}
}
