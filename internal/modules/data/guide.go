package data

// ownerGuide comes with the list of cubes for users: an owner asks in their own words ("berapa untungku, cukup buat buka
// cabang?"), which no single cube answers. It is in the result, not only in the instructions, because Middleware AI does
// not pass the instructions of an MCP server on to its model.
var ownerGuide = []string{
	"Match the question to cubes by meaning, not by name: topics are the words owners use. A broad question needs several cubes.",
	"Fetch first, then answer. Never say data is missing or ask the owner for a number before querying the cube that may hold it. " +
		"Figures from earlier in the conversation may be old: query them again.",
	"Money, always for a stated period and compared with the one before: omzet = transactions.omzet; laba kotor = " +
		"transaction_items.laba_kotor; uang keluar = purchases.total_selesai.",
	"The Dashboard's figures: Estimasi Laba = transaction_items.laba_kotor; Jam Tersibuk and Jam Sepi = transactions.jumlah_lunas by " +
		"transactions.jam; Produk Berkembang = transaction_items.jumlah_terjual by product_name, this period against the one before; " +
		"Potensi Bundling = product_pairs, when it is in the list.",
	"Laba bersih = laba kotor - operating costs (salaries, rent, electricity, ads). Buying ingredients is already in the cost of " +
		"goods sold: do not subtract those from laba kotor again. For operating costs not in purchases, give " +
		"what is known, say which are missing, and show the result with an estimate clearly labelled as one.",
	"purchases (menu Pengeluaran) mixes ingredients with rent, electricity, equipment and other costs. Before you explain a total, name " +
		"it or advise on it, split it by purchase_items.item_name: never call the whole of it buying ingredients, and never say rent or " +
		"electricity is not recorded without that split.",
	"Kas (cash view) = omzet - uang keluar in the same period; say it differs from profit.",
	"Strategy (expansion, saving, splitting money, pricing, combos, events): base it on the queried numbers, give 2 or 3 concrete " +
		"options with amounts and the risk of each, recommend one, and separate facts from assumptions.",
	"Ideas and general business advice need no data, but use the owner's own products and best sellers when they help.",
	"If part of the data is not available, answer the rest and name that part in one sentence.",
}
