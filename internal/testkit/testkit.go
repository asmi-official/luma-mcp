// Package testkit writes a small knowledge base for tests into a temporary
// directory, so the repo keeps no fixture folders. Used only by *_test.go files.
package testkit

import (
	"os"
	"path/filepath"
	"testing"
)

// Knowledge writes the fixture knowledge base into t.TempDir() and returns its root.
//
// It has one service (service-sales-order: dev docs with relations and an error
// catalog, a different prod overview, not deployed to uat), two web apps (luma,
// ai), proxy routes in app luma for dev only (one group mapped to the service, one
// upstream without knowledge), a glossary and a contact document.
func Knowledge(t testing.TB) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

var files = map[string]string{
	"platform/05-glosarium.md": `# Glosarium

| Istilah | Sama dengan | Arti |
|---|---|---|
| CPO | Customer PO, PO customer | PO dari customer |
| SO | Sales Order, SO Generation | Sales order dari CPO |
`,
	"platform/kontak-bantuan.md": "# Kontak bantuan\n\nMaster konversi UoM diurus Tim IT.\n\n" +
		"```relasi\nMaster konversi UoM | ditangani oleh | Tim IT\n```\n",

	"proxy/dev/luma/service-sales-order.json": `{"source":{"repo":"service-proxy","file":"services.dev.yml","ref":"main","commit":"abc"},
 "groups":[
  {"group":"sales-order","upstreams":["service-sales-order"],"endpoints":[
    {"method":"POST","path":"/api/customer-purchase-orders","target":"/v1/cpo","scopes":["cpo:create"]},
    {"method":"PUT","path":"/api/sales-orders/{sales_order_id}/submit","target":"/v1/so/{id}/submit","scopes":[]}]},
  {"group":"matrix","upstreams":["service-matrix-kecil"],"endpoints":[
    {"method":"GET","path":"/api/matrix","target":"/v1/matrix","scopes":["matrix:list"]}]}]}
`,

	"services/service-sales-order/service.json": `{"title":"Sales order (CPO, SO)","app":"luma","repo":"https://example.invalid/service-sales-order.git",
 "environments":{"dev":{"branch":"master"},"uat":null,"prod":{"tag":"*"}},
 "schemas":["service_sales_order"],"upstreams":["service-sales-order"],
 "source_commits":{"dev":"d1","uat":null,"prod":"p1"}}
`,
	"services/service-sales-order/dev/01-ringkasan.md": `# Ringkasan service-sales-order

Mengelola Customer PO dan SO sampai di-submit. Versi DEV menambah cek konversi UoM saat submit.

## Usecase

- so-submit: tombol Submit di SO Generation
`,
	"services/service-sales-order/prod/01-ringkasan.md": `# Ringkasan service-sales-order

Mengelola Customer PO dan SO sampai di-submit.

## Usecase

- so-submit: tombol Submit di SO Generation
`,
	"services/service-sales-order/dev/04-katalog-error.md": "# Katalog error\n\n" +
		"| Pesan persis | Kode | HTTP | Usecase | Artinya | Yang bisa dilakukan user |\n|---|---|---|---|---|---|\n" +
		"| `failed to convert UOM for item %s: %v` | SO_UOM | 400 | so-submit | Satuan item tidak bisa dikonversi | Minta Tim IT melengkapi master konversi UoM |\n",
	"services/service-sales-order/dev/usecase/so-submit.md": "# SO submit\n\n" +
		"Endpoint `PUT /v1/so/:id/submit`, dipanggil tombol Submit.\n\n## Validasi\n\n" +
		"Setiap item harus punya konversi UoM, bila tidak: `failed to convert UOM for item %s: %v`.\n\n" +
		"```relasi\n" +
		"CPO | lalu | SO\n" +
		"SO Generation — tombol Submit | memanggil | PUT /api/sales-orders/{sales_order_id}/submit\n" +
		"failed to convert UOM for item %s: %v | ditolak bila | Aturan: konversi UoM item harus ada\n" +
		"Aturan: konversi UoM item harus ada | membutuhkan | Master konversi UoM\n" +
		"SO | bagian dari | SO Generation\n" +
		"```\n",

	"ui/luma/ui.json": `{"title":"Aplikasi web","repo":"https://example.invalid/service-proxy.git","path":"public/src",
 "areas":{"dev":["sales"],"uat":[],"prod":[]},"source_commits":{"dev":"abc","uat":null,"prod":null}}
`,
	"ui/luma/dev/00-menu.md": "# Peta menu\n\n" +
		"| Menu (label persis) | Induk | URL di browser | Area (file) | Permission | Ringkas |\n|---|---|---|---|---|---|\n" +
		"| `Sales Order Suites` | - | - | sales.md | `sales/menu`:list | Grup penjualan |\n" +
		"| `SO Generation` | `Sales Order Suites` | `/sales/sales-order-generations` | sales.md | `sog`:list | Tinjau dan submit SO |\n\n" +
		"Tombol Submit di SO Generation memanggil `PUT /api/sales-orders/{sales_order_id}/submit`.\n",
	"ui/ai/ui.json": `{"title":"Web AI","repo":"https://example.invalid/ai-fe.git","path":"src","areas":{"dev":[],"uat":[],"prod":[]},"source_commits":{"dev":"a1","uat":null,"prod":null}}
`,
	"ui/ai/dev/00-menu.md": "# Menu web AI\n\n" +
		"| Menu (label persis) | Induk | URL di browser | Area (file) | Permission | Ringkas |\n|---|---|---|---|---|---|\n" +
		"| `Chat` | - | `/chat` | chat.md | login | Chat dengan AI |\n",
}
