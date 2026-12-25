package data

import (
	"encoding/json"
	"slices"
)

// recipe is a data_query for something owners ask often. It comes with the list of cubes, so a model can query right
// away instead of first asking for the members of each cube: every round trip of a slow model costs up to a minute.
type recipe struct {
	Topic     string  `json:"topic"`
	Arguments queryIn `json:"arguments"`
}

const recipesNote = "data_query arguments that work as they are, no data_model needed first. Change date_range (a phrase such as " +
	"\"this month\", \"last month\", \"last 7 days\", or two dates) and limit to fit the question, and run every one the question needs together."

func inPeriod(dimension, granularity, period string) []timeIn {
	return []timeIn{{Dimension: dimension, Granularity: granularity, DateRange: period}}
}

func desc(member string) map[string]string { return map[string]string{member: "desc"} }

var ownerRecipes = []recipe{
	{"omzet, transactions, average, refunds; two dates over both months compare months", queryIn{
		Measures: []string{"transactions.omzet", "transactions.omzet_sebelum_ppn", "transactions.jumlah_lunas", "transactions.rata_rata",
			"transactions.jumlah_refund", "transactions.total_refund"},
		TimeDimensions: inPeriod("transactions.waktu", "month", "this month")}},
	{"laba kotor (untung), modal", queryIn{
		Measures:       []string{"transaction_items.laba_kotor", "transaction_items.penjualan", "transaction_items.modal"},
		TimeDimensions: inPeriod("transactions.waktu", "month", "this month")}},
	{"produk terlaris", queryIn{
		Measures:       []string{"transaction_items.jumlah_terjual", "transaction_items.penjualan", "transaction_items.laba_kotor"},
		Dimensions:     []string{"transaction_items.product_name"},
		TimeDimensions: inPeriod("transactions.waktu", "", "this month"), Order: desc("transaction_items.jumlah_terjual"), Limit: 10}},
	{"jam ramai", queryIn{
		Measures:       []string{"transactions.jumlah_lunas", "transactions.omzet"},
		Dimensions:     []string{"transactions.jam"},
		TimeDimensions: inPeriod("transactions.waktu", "", "last 30 days"), Order: desc("transactions.jumlah_lunas")}},
	{"metode pembayaran", queryIn{
		Measures:       []string{"transactions.jumlah_lunas", "transactions.omzet"},
		Dimensions:     []string{"transactions.payment_method"},
		TimeDimensions: inPeriod("transactions.waktu", "", "this month")}},
	{"omzet per hari, best day; granularity week or month for longer periods", queryIn{
		Measures:       []string{"transactions.omzet", "transactions.jumlah_lunas"},
		TimeDimensions: inPeriod("transactions.waktu", "day", "this month")}},
	{"per kasir", queryIn{
		Measures:       []string{"transactions.jumlah_lunas", "transactions.omzet"},
		Dimensions:     []string{"transactions.cashier_name"},
		TimeDimensions: inPeriod("transactions.waktu", "", "this month"), Order: desc("transactions.jumlah_lunas")}},
	{"per kanal: Kasir, Shopee, Shopee Food, TikTok Shop", queryIn{
		Measures:       []string{"transactions.omzet", "transactions.jumlah_lunas", "transactions.jumlah_refund"},
		Dimensions:     []string{"transactions.source_name"},
		TimeDimensions: inPeriod("transactions.waktu", "", "this month"), Order: desc("transactions.omzet")}},
	{"pajak yang terkumpul, potongan promo", queryIn{
		Measures:       []string{"transactions.total_ppn", "transactions.total_potongan"},
		TimeDimensions: inPeriod("transactions.waktu", "month", "this month")}},
	{"per cabang", queryIn{
		Measures:       []string{"transactions.omzet", "transactions.jumlah_lunas"},
		Dimensions:     []string{"companies.company_name"},
		TimeDimensions: inPeriod("transactions.waktu", "", "this month"), Order: desc("transactions.omzet")}},
	{"sering dibeli bersama (combo)", queryIn{
		Measures:   []string{"product_pairs.transaksi_bersama"},
		Dimensions: []string{"product_pairs.product", "product_pairs.other_product", "product_pairs.normal_price"},
		Order:      desc("product_pairs.transaksi_bersama"), Limit: 10}},
	{"total uang keluar (ingredients, rent, electricity and other costs together); always with the split below", queryIn{
		Measures:       []string{"purchases.total_selesai", "purchases.count"},
		Segments:       []string{"purchases.selesai"},
		TimeDimensions: inPeriod("purchases.purchase_date", "month", "this month")}},
	{"rincian uang keluar per barang: tells ingredients from rent, electricity and other costs", queryIn{
		Measures:       []string{"purchase_items.total_subtotal"},
		Dimensions:     []string{"purchase_items.item_name"},
		Segments:       []string{"purchases.selesai"},
		TimeDimensions: inPeriod("purchases.purchase_date", "", "this month"), Order: desc("purchase_items.total_subtotal"), Limit: 30}},
	{"stok produk jadi yang menipis (10 or less)", queryIn{
		Dimensions: []string{"products.name", "products.stock", "products.unit", "products.branch_name"},
		Segments:   []string{"products.stok_menipis"}, Limit: 20}},
	{"bahan baku yang menipis, most depleted first (no minimum is recorded, so persen_sisa ranks them)", queryIn{
		Measures:   []string{"inventories.persen_sisa", "inventories.total_remaining", "inventories.total_stock"},
		Dimensions: []string{"inventories.name", "inventories.unit_name"},
		Order:      map[string]string{"inventories.persen_sisa": "asc"}, Limit: 50}},
	{"harga jual dan modal produk", queryIn{
		Dimensions: []string{"products.name", "products.sell_price", "products.cost_price", "products.branch_name"},
		Segments:   []string{"products.aktif"}, Limit: 50}},
}

func (q queryIn) members() []string {
	names := slices.Concat(q.Measures, q.Dimensions, q.Segments)
	for _, t := range q.TimeDimensions {
		names = append(names, t.Dimension)
	}
	return names
}

// recipesFor gives the recipes whose members all exist in these cubes (uat and prod can be behind dev), each on one line.
func recipesFor(cubes []cubeMeta) ([]string, error) {
	var known []string
	for _, c := range cubes {
		for _, x := range slices.Concat(c.Measures, c.Dimensions, c.Segments) {
			known = append(known, x.Name)
		}
	}
	lines := []string{}
	for _, r := range ownerRecipes {
		if slices.ContainsFunc(r.Arguments.members(), func(name string) bool { return !slices.Contains(known, name) }) {
			continue
		}
		b, err := json.Marshal(r)
		if err != nil {
			return nil, err
		}
		lines = append(lines, string(b))
	}
	return lines, nil
}
