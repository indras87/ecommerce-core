package order_test

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ecommerce-core/backend/internal/order"
	"ecommerce-core/backend/internal/shipping"
	"ecommerce-core/backend/internal/testutil"
	"ecommerce-core/backend/internal/voucher"
)

const shipPrice = 15000

var addr = shipping.Address{
	RecipientName: "Budi Santoso", Phone: "081234567890", Address: "Jl. Melati No. 5", District: "Coblong",
	City: "Bandung", Province: "Jawa Barat", PostalCode: "40132",
}

func checkoutSvc(pool *pgxpool.Pool, now time.Time) *order.Service {
	svc := order.NewService(pool, func() time.Time { return now }, 30*time.Minute)
	svc.Shipping = &shipping.Fake{RatesOut: []shipping.Rate{
		{Courier: "FAKE", Service: "REG", Price: shipPrice}, {Courier: "FAKE", Service: "EXP", Price: 40000},
	}}
	return svc
}

func input(user string, voucherCode string, items ...order.Item) order.CheckoutInput {
	return order.CheckoutInput{
		UserID: user, Email: user + "@x.id", Name: "Budi", Items: items, Address: addr,
		Courier: "FAKE", Service: "REG", VoucherCode: voucherCode, PaymentProvider: "fake",
	}
}

func count(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	return scan[int](t, pool, sql, args...)
}

func TestCheckoutPriceComesFromDatabase(t *testing.T) {
	pool := testutil.NewDB(t)
	now := time.Now().UTC().Truncate(time.Second)
	p := testutil.MakeProduct(t, pool, 0)
	if _, err := pool.Exec(ctx, `UPDATE products SET images = '{"black":"https://res.cloudinary.com/demo/a.jpg"}' WHERE id=$1`, p); err != nil {
		t.Fatal(err)
	}
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{ProductID: p, Price: 100000, Stock: 5, Color: "black"})
	if _, err := pool.Exec(ctx, `UPDATE product_variants SET price = 125000 WHERE id=$1`, v); err != nil {
		t.Fatal(err)
	}

	res, err := checkoutSvc(pool, now).Checkout(ctx, input("u1", "", order.Item{VariantID: v, Quantity: 2}))
	if err != nil {
		t.Fatal(err)
	}
	wantTotal := int64(125000*2 + shipPrice)
	if res.Total != wantTotal || !strings.HasPrefix(res.Reference, "PAY-") || len(res.Reference) != 20 ||
		!res.ExpiresAt.Equal(now.Add(30*time.Minute)) || len(res.Items) != 1 {
		t.Fatalf("hasil: %+v", res)
	}
	type orderRow struct {
		Status        string
		Subtotal, Tot int64
		Ship          int64
	}
	var o orderRow
	if err := pool.QueryRow(ctx, `SELECT status, subtotal, total, shipping_cost FROM orders WHERE id=$1`, res.OrderID).Scan(&o.Status, &o.Subtotal, &o.Tot, &o.Ship); err != nil {
		t.Fatal(err)
	}
	if o != (orderRow{"pending_payment", 250000, wantTotal, shipPrice}) {
		t.Errorf("order: %+v", o)
	}
	var price int64
	var qty int32
	var img, name string
	if err := pool.QueryRow(ctx, `SELECT unit_price, quantity, image_url, product_name FROM order_items WHERE order_id=$1`, res.OrderID).Scan(&price, &qty, &img, &name); err != nil {
		t.Fatal(err)
	}
	if price != 125000 || qty != 2 || img != "https://res.cloudinary.com/demo/a.jpg" || name == "" {
		t.Errorf("item: %d %d %q %q", price, qty, img, name)
	}
	var pstatus, pref, pprov string
	var pamount int64
	var pexp time.Time
	var redirect *string
	if err := pool.QueryRow(ctx, `SELECT status, reference, provider, amount, expires_at, redirect_url FROM payments WHERE order_id=$1`, res.OrderID).
		Scan(&pstatus, &pref, &pprov, &pamount, &pexp, &redirect); err != nil {
		t.Fatal(err)
	}
	if pstatus != "pending" || pref != res.Reference || pprov != "fake" || pamount != wantTotal || !pexp.Equal(res.ExpiresAt) || redirect != nil {
		t.Errorf("payment: %s %s %s %d %v %v", pstatus, pref, pprov, pamount, pexp, redirect)
	}
	if got := stockOf(t, pool, v); got != 3 {
		t.Errorf("stok %d, want 3", got)
	}
	if n := count(t, pool, `SELECT count(*) FROM inventory_movements WHERE variant_id=$1 AND order_id=$2 AND reason='order_reserved' AND delta=-2 AND stock_after=3`, v, res.OrderID); n != 1 {
		t.Errorf("movement order_reserved: %d", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM order_events WHERE order_id=$1 AND event_type='order_created'`, res.OrderID); n != 1 {
		t.Errorf("event order_created: %d", n)
	}
}

func TestCheckoutVoucherTotals(t *testing.T) {
	cases := []struct {
		name               string
		opts               testutil.VoucherOpts
		itemDisc, shipDisc int64
	}{
		{"persen", testutil.VoucherOpts{Type: "percentage", Value: 10}, 20000, 0},
		{"persen dibatasi max", testutil.VoucherOpts{Type: "percentage", Value: 50, MaxDiscount: 30000}, 30000, 0},
		{"nominal", testutil.VoucherOpts{Type: "fixed", Value: 25000}, 25000, 0},
		{"nominal tak melebihi subtotal", testutil.VoucherOpts{Type: "fixed", Value: 900000}, 200000, 0},
		{"gratis ongkir", testutil.VoucherOpts{Type: "free_shipping"}, 0, shipPrice},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool := testutil.NewDB(t)
			v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Price: 100000, Stock: 5})
			tc.opts.Code = "PROMO"
			testutil.MakeVoucher(t, pool, tc.opts)

			// kode diketik huruf kecil dengan spasi: dinormalkan server
			res, err := checkoutSvc(pool, time.Now()).Checkout(ctx, input("u1", " promo ", order.Item{VariantID: v, Quantity: 2}))
			if err != nil {
				t.Fatal(err)
			}
			want := 200000 - tc.itemDisc + shipPrice - tc.shipDisc
			if res.Total != want {
				t.Errorf("total %d, want %d", res.Total, want)
			}
			var id, sd int64
			var code string
			if err := pool.QueryRow(ctx, `SELECT item_discount, shipping_discount, voucher_code FROM orders WHERE id=$1`, res.OrderID).Scan(&id, &sd, &code); err != nil {
				t.Fatal(err)
			}
			if id != tc.itemDisc || sd != tc.shipDisc || code != "PROMO" {
				t.Errorf("order diskon %d %d %q", id, sd, code)
			}
			if n := count(t, pool, `SELECT count(*) FROM voucher_redemptions WHERE order_id=$1 AND released_at IS NULL AND discount_amount=$2`, res.OrderID, tc.itemDisc+tc.shipDisc); n != 1 {
				t.Errorf("redemption: %d", n)
			}
		})
	}
}

func TestCheckoutOutOfStockListsAllAndRollsBack(t *testing.T) {
	pool := testutil.NewDB(t)
	ok := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 10})
	low1 := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 1})
	low2 := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 0})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "PROMO", UsageLimit: 5})

	_, err := checkoutSvc(pool, time.Now()).Checkout(ctx, input("u1", "PROMO",
		order.Item{VariantID: low2, Quantity: 3}, order.Item{VariantID: ok, Quantity: 2}, order.Item{VariantID: low1, Quantity: 4}))
	var oos *order.OutOfStockError
	if !errors.As(err, &oos) {
		t.Fatalf("want OutOfStockError, got %v", err)
	}
	want := []order.OutOfStockItem{{VariantID: low1, Requested: 4, Available: 1}, {VariantID: low2, Requested: 3, Available: 0}}
	if fmt.Sprint(oos.Items) != fmt.Sprint(want) {
		t.Errorf("items %+v, want %+v", oos.Items, want)
	}
	if stockOf(t, pool, ok) != 10 || stockOf(t, pool, low1) != 1 || stockOf(t, pool, low2) != 0 {
		t.Error("stok berubah padahal rollback")
	}
	for _, table := range []string{"orders", "order_items", "payments", "voucher_redemptions", "inventory_movements", "order_events"} {
		if n := count(t, pool, `SELECT count(*) FROM `+table); n != 0 {
			t.Errorf("%s berisi %d baris setelah rollback", table, n)
		}
	}
}

// Voucher ditolak setelah stok sebenarnya sudah dicek: seluruh transaksi harus rollback.
func TestCheckoutVoucherFailureRollsBackEverything(t *testing.T) {
	pool := testutil.NewDB(t)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Price: 100000, Stock: 5})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "BESAR", MinSubtotal: 1000000})

	_, err := checkoutSvc(pool, time.Now()).Checkout(ctx, input("u1", "BESAR", order.Item{VariantID: v, Quantity: 1}))
	var ve *voucher.Error
	if !errors.As(err, &ve) || ve.Code != "voucher_min_subtotal" {
		t.Fatalf("want voucher_min_subtotal, got %v", err)
	}
	if _, err := checkoutSvc(pool, time.Now()).Checkout(ctx, input("u1", "TIDAKADA", order.Item{VariantID: v, Quantity: 1})); !errors.As(err, &ve) || ve.Code != "voucher_not_found" {
		t.Fatalf("want voucher_not_found, got %v", err)
	}
	if stockOf(t, pool, v) != 5 || count(t, pool, `SELECT count(*) FROM orders`) != 0 || count(t, pool, `SELECT count(*) FROM inventory_movements`) != 0 {
		t.Error("ada efek samping setelah voucher ditolak")
	}
}

func TestCheckoutInputValidation(t *testing.T) {
	pool := testutil.NewDB(t)
	svc := checkoutSvc(pool, time.Now())
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	many := make([]order.Item, 51)
	for i := range many {
		many[i] = order.Item{VariantID: int64(i + 1), Quantity: 1}
	}
	badAddr := input("u1", "", order.Item{VariantID: v, Quantity: 1})
	badAddr.Address.Phone = "123"
	noEmail := input("u1", "", order.Item{VariantID: v, Quantity: 1})
	noEmail.Email = " "
	noRate := input("u1", "", order.Item{VariantID: v, Quantity: 1})
	noRate.Service = "TIDAK-ADA"

	nulName := input("u1", "", order.Item{VariantID: v, Quantity: 1})
	nulName.Address.RecipientName = "Bu\x00di"
	nulVoucher := input("u1", "PRO\x00MO", order.Item{VariantID: v, Quantity: 1})
	nulCourier := input("u1", "", order.Item{VariantID: v, Quantity: 1})
	nulCourier.Courier = "FA\x00KE"
	nulService := input("u1", "", order.Item{VariantID: v, Quantity: 1})
	nulService.Service = "RE\x00G"

	cases := []struct {
		name string
		in   order.CheckoutInput
		code string
	}{
		{"NUL di nama penerima", nulName, "validation_error"},
		{"NUL di kode voucher", nulVoucher, "validation_error"},
		{"NUL di kurir", nulCourier, "validation_error"},
		{"NUL di layanan", nulService, "validation_error"},
		{"varian ganda", input("u1", "", order.Item{VariantID: v, Quantity: 1}, order.Item{VariantID: v, Quantity: 2}), "duplicate_variant"},
		{"tanpa email", noEmail, "email_required"},
		{"tanpa item", input("u1", ""), "validation_error"},
		{"51 item", input("u1", "", many...), "validation_error"},
		{"quantity 0", input("u1", "", order.Item{VariantID: v, Quantity: 0}), "validation_error"},
		{"quantity 21", input("u1", "", order.Item{VariantID: v, Quantity: 21}), "validation_error"},
		{"alamat salah", badAddr, "validation_error"},
		{"tarif tidak ada", noRate, "shipping_rate_not_found"},
		{"varian tidak ada", input("u1", "", order.Item{VariantID: 999999, Quantity: 1}), "variant_not_found"},
	}
	for _, tc := range cases {
		_, err := svc.Checkout(ctx, tc.in)
		var ie *order.InputError
		if !errors.As(err, &ie) || ie.Code != tc.code {
			t.Errorf("%s: want %s, got %v", tc.name, tc.code, err)
		}
	}
	if count(t, pool, `SELECT count(*) FROM orders`) != 0 || stockOf(t, pool, v) != 5 {
		t.Error("input tidak valid tidak boleh mengubah data")
	}

	svc.Shipping = &shipping.Fake{Err: errors.New("boom")}
	if _, err := svc.Checkout(ctx, input("u1", "", order.Item{VariantID: v, Quantity: 1})); !errors.Is(err, order.ErrShippingProvider) {
		t.Errorf("provider gagal: %v", err)
	}
}

// Satu stok tersisa, sepuluh pembeli bersamaan: tepat satu menang, sisanya OutOfStockError.
// Uji mutasi: hapus "FOR UPDATE" di LockVariantsForCheckout, test ini harus gagal.
func TestCheckoutConcurrentLastStock(t *testing.T) {
	pool := testutil.NewDB(t)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 1})
	svc := checkoutSvc(pool, time.Now())

	const n = 10
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = svc.Checkout(ctx, input(fmt.Sprintf("user%d", i), "", order.Item{VariantID: v, Quantity: 1}))
		}()
	}
	close(start)
	wg.Wait()

	ok, oos := 0, 0
	for _, err := range errs {
		var e *order.OutOfStockError
		switch {
		case err == nil:
			ok++
		case errors.As(err, &e):
			oos++
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if ok != 1 || oos != n-1 {
		t.Fatalf("sukses=%d outOfStock=%d, want 1 dan %d", ok, oos, n-1)
	}
	if stockOf(t, pool, v) != 0 || count(t, pool, `SELECT count(*) FROM orders`) != 1 ||
		count(t, pool, `SELECT count(*) FROM inventory_movements WHERE reason='order_reserved'`) != 1 {
		t.Error("stok atau order tidak konsisten")
	}
}

// Tiap pembeli memakai varian sendiri sehingga lock varian TIDAK menyerialkan mereka; hanya lock
// voucher yang menjaga kuota. Uji mutasi: hapus "FOR UPDATE" di GetVoucherByCodeForUpdate, test ini harus gagal.
func TestCheckoutConcurrentVoucherQuota(t *testing.T) {
	pool := testutil.NewDB(t)
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "TERBATAS", UsageLimit: 2})
	svc := checkoutSvc(pool, time.Now())

	const n = 10
	variants := make([]int64, n)
	for i := range variants {
		variants[i] = testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	}
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = svc.Checkout(ctx, input(fmt.Sprintf("user%d", i), "TERBATAS", order.Item{VariantID: variants[i], Quantity: 1}))
		}()
	}
	close(start)
	wg.Wait()

	ok, limited := 0, 0
	for i, err := range errs {
		var ve *voucher.Error
		switch {
		case err == nil:
			ok++
			if stockOf(t, pool, variants[i]) != 4 {
				t.Errorf("varian %d sukses tapi stok %d", i, stockOf(t, pool, variants[i]))
			}
		case errors.As(err, &ve) && ve.Code == "voucher_usage_limit":
			limited++
			if stockOf(t, pool, variants[i]) != 5 {
				t.Errorf("varian %d gagal tapi stok terpotong: %d", i, stockOf(t, pool, variants[i]))
			}
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if ok != 2 || limited != n-2 {
		t.Fatalf("sukses=%d dibatasi=%d, want 2 dan %d", ok, limited, n-2)
	}
	if count(t, pool, `SELECT count(*) FROM voucher_redemptions WHERE released_at IS NULL`) != 2 ||
		count(t, pool, `SELECT count(*) FROM orders`) != 2 ||
		count(t, pool, `SELECT count(*) FROM inventory_movements WHERE reason='order_reserved'`) != 2 {
		t.Error("jumlah order, redemption atau movement tidak sesuai kuota")
	}
}

// Checkout [a,b] dan [b,a] bersamaan dengan pembatalan order lain yang memuat kedua varian: lock varian
// harus selalu berurutan id naik, kalau tidak PostgreSQL membatalkan salah satu transaksi (deadlock).
// Uji mutasi: ubah "ORDER BY v.id" menjadi "ORDER BY v.id DESC" di LockVariantsForCheckout, test ini harus gagal.
func TestCheckoutAndCancelLockOrderNoDeadlock(t *testing.T) {
	pool := testutil.NewDB(t)
	a := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 10000})
	b := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 10000})
	svc := checkoutSvc(pool, time.Now())

	const n = 20
	pending := make([]int64, n)
	for i := range pending {
		pending[i] = testutil.MakeOrderWithItems(t, pool, testutil.OrderOpts{
			Items: []testutil.ItemOpts{{VariantID: b, Quantity: 1}, {VariantID: a, Quantity: 1}},
		})
	}
	before := map[int64]int32{a: stockOf(t, pool, a), b: stockOf(t, pool, b)}

	errs := make(chan error, 2*n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		items := []order.Item{{VariantID: a, Quantity: 1}, {VariantID: b, Quantity: 1}}
		if i%2 == 1 {
			items[0], items[1] = items[1], items[0]
		}
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_, err := svc.Checkout(ctx, input(fmt.Sprintf("user%d", i), "", items...))
			errs <- err
		}()
		go func() {
			defer wg.Done()
			<-start
			ok, err := svc.CancelUnpaid(ctx, pending[i], "expired", "kedaluwarsa")
			if err == nil && !ok {
				err = errors.New("order tidak dibatalkan")
			}
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("error tak terduga (deadlock?): %v", err)
		}
	}

	// n checkout memotong n unit per varian, n pembatalan mengembalikan n unit; stok akhir = stok awal + jumlah movement.
	for _, v := range []int64{a, b} {
		moved := scan[int64](t, pool, `SELECT coalesce(sum(delta),0) FROM inventory_movements WHERE variant_id=$1`, v)
		if got := stockOf(t, pool, v); int64(got) != int64(before[v])+moved || moved != 0 {
			t.Errorf("varian %d: stok akhir %d, awal %d, jumlah movement %d", v, got, before[v], moved)
		}
	}
	if c := count(t, pool, `SELECT count(*) FROM orders WHERE status='pending_payment'`); c != n {
		t.Errorf("order pending %d, want %d", c, n)
	}
}

func TestCheckoutInputErrorCodes(t *testing.T) {
	pool := testutil.NewDB(t)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5})
	svc := checkoutSvc(pool, time.Now())
	item := order.Item{VariantID: v, Quantity: 1}
	for name, c := range map[string]struct {
		change func(*order.CheckoutInput)
		code   string
	}{
		"tanpa email":         {func(in *order.CheckoutInput) { in.Email = " " }, "email_required"},
		"tanpa item":          {func(in *order.CheckoutInput) { in.Items = nil }, "validation_error"},
		"lebih dari 50 item":  {func(in *order.CheckoutInput) { in.Items = make([]order.Item, 51) }, "validation_error"},
		"varian nol":          {func(in *order.CheckoutInput) { in.Items = []order.Item{{VariantID: 0, Quantity: 1}} }, "validation_error"},
		"jumlah nol":          {func(in *order.CheckoutInput) { in.Items = []order.Item{{VariantID: v}} }, "validation_error"},
		"jumlah 21":           {func(in *order.CheckoutInput) { in.Items = []order.Item{{VariantID: v, Quantity: 21}} }, "validation_error"},
		"varian dua kali":     {func(in *order.CheckoutInput) { in.Items = []order.Item{item, item} }, "duplicate_variant"},
		"varian tidak ada":    {func(in *order.CheckoutInput) { in.Items = []order.Item{{VariantID: 9999, Quantity: 1}} }, "variant_not_found"},
		"tanpa kurir":         {func(in *order.CheckoutInput) { in.Courier = "" }, "validation_error"},
		"tanpa layanan":       {func(in *order.CheckoutInput) { in.Service = "" }, "validation_error"},
		"kode pos salah":      {func(in *order.CheckoutInput) { in.Address.PostalCode = "12" }, "validation_error"},
		"telepon terlalu dek": {func(in *order.CheckoutInput) { in.Address.Phone = "08" }, "validation_error"},
	} {
		in := input("u1", "", item)
		c.change(&in)
		_, err := svc.Checkout(ctx, in)
		var ie *order.InputError
		if !errors.As(err, &ie) || ie.Code != c.code || !strings.Contains(ie.Error(), c.code) {
			t.Errorf("%s: %v, want %s", name, err, c.code)
		}
	}
	in := input("u1", "", item)
	in.PaymentProvider = ""
	if _, err := svc.Checkout(ctx, in); err == nil {
		t.Error("provider pembayaran kosong harus error")
	}
	if n := count(t, pool, `SELECT count(*) FROM orders`); n != 0 {
		t.Errorf("order tersimpan: %d", n)
	}
}

// Total nol tidak bisa dibayar lewat provider, jadi order tidak dibuat dan voucher tidak terpakai.
func TestCheckoutTotalZeroRejected(t *testing.T) {
	pool := testutil.NewDB(t)
	v := testutil.MakeVariant(t, pool, testutil.VariantOpts{Stock: 5, Price: 10000})
	testutil.MakeVoucher(t, pool, testutil.VoucherOpts{Code: "GRATIS", Type: "fixed", Value: 10000})
	svc := checkoutSvc(pool, time.Now())
	svc.Shipping = &shipping.Fake{RatesOut: []shipping.Rate{{Courier: "FAKE", Service: "REG", Price: 0}}}
	_, err := svc.Checkout(ctx, input("u1", "GRATIS", order.Item{VariantID: v, Quantity: 1}))
	var ie *order.InputError
	if !errors.As(err, &ie) || ie.Code != "total_not_payable" {
		t.Fatalf("%v", err)
	}
	if n := count(t, pool, `SELECT count(*) FROM voucher_redemptions`); n != 0 {
		t.Errorf("voucher terpakai: %d", n)
	}
}
