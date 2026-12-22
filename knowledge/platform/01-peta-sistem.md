# Peta sistem Luma

Luma terdiri dari dua aplikasi web dan dua backend:

```
 Owner & karyawan usaha                         Pengguna / admin Middleware AI
          │                                                  │
          ▼                                                  ▼
 Web Luma CRM (luma-frondend-projek)          Web Middleware AI (middleware-skill-mcp-9router-ai-fe)
          │ /api                                             │ /api, /v1
          ▼                                                  ▼
 luma-backend-projek ── X-API-Key (secret key usaha) ──▶ middleware-skill-mcp-9router-ai ──▶ 9Router milik user
   │  PostgreSQL "luma"                                     │  PostgreSQL "middleware_skill_ai", Redis
   ├─▶ Midtrans (uji credential)                            ├─▶ akun AI user (Gemini Veo/Lyria, ChatGPT, API OpenAI)
   └─▶ Instagram, Facebook, TikTok (posting)                ├─▶ server MCP (Canva, ...), container MCP dari GitHub
                                                            └─▶ SearXNG (pencarian web)
```

| Bagian | Repo | Peran |
|---|---|---|
| Web Luma CRM | `luma-frondend-projek` | Aplikasi usaha: produk, promo, inventori, pengeluaran, karyawan, cabang, pemasaran AI |
| Backend Luma | `luma-backend-projek` | REST API Luma, worker promo/pemasaran, integrasi Midtrans dan sosial media |
| Middleware AI | `middleware-skill-mcp-9router-ai` | Proxy 9Router yang menambah skill, memori, MCP, gambar/video/musik |
| Web Middleware AI | `middleware-skill-mcp-9router-ai-fe` | Chat dan pengelolaan middleware (skill, memori, MCP, akun AI, monitoring) |

## Alur lintas sistem

**1. Usaha mulai memakai Luma**: Register (Owner + company pusat) → Role Pengguna → Cabang → Karyawan → Kategori →
Produk → Event Promo → Midtrans → Metode Pembayaran.

**2. Menyambungkan AI**: Owner membuka **AI Connect** di Luma → Luma mendaftarkan akun Middleware AI otomatis untuk usaha
(email Owner) dan menyimpan secret key `msk_` → Owner menghubungkan akun AI (Gemini) lewat layar login yang diteruskan dari
Middleware AI. Alternatif: Owner yang sudah punya akun web Middleware AI menempel secret key dari halaman Profil.

**3. Konten pemasaran**: Brief (warna brand wajib) + Akun Sosial Media + Kategori Konten → **Konten** (atau **Jadwal
Tayang** yang membuat konten otomatis menjelang jam tayang) → worker Luma memanggil Middleware AI (`/v1/chat/completions`,
`/v1/images/edits`, `/v1/videos/generations`) dengan secret key usaha → konten jadi → **Tayang**: Luma memposting ke
Instagram/Facebook/TikTok, atau menandai **Unggah Manual** untuk akun manual.

**4. Chat di web Middleware AI**: user mengisi alamat/key/model 9Router miliknya → middleware menyisipkan skill, context
pack, catatan memori, tool → 9Router menjawab → log pemakaian dan catatan memori usulan.

## Environment

Keempat repo memakai branch `main` untuk dev, uat, dan prod (belum ada pipeline atau tag rilis), jadi dokumen ketiga
environment sama.

```relasi
Web Luma CRM | memanggil | luma-backend-projek
luma-backend-projek | memanggil | middleware-skill-mcp-9router-ai
Web Middleware AI | memanggil | middleware-skill-mcp-9router-ai
middleware-skill-mcp-9router-ai | diteruskan ke | 9Router
Register | lalu | Role Pengguna
Role Pengguna | lalu | Cabang
Karyawan | lalu | Produk
Metode Pembayaran | membutuhkan | Midtrans
AI Connect | menghasilkan | Secret key user
Secret key user | membutuhkan | Akun Middleware AI
Konten pemasaran | memanggil | middleware-skill-mcp-9router-ai
Web Luma CRM | sama dengan | luma-frondend-projek
Web Middleware AI | sama dengan | middleware-skill-mcp-9router-ai-fe
```
