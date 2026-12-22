# Luma AI: AI Connect — Luma CRM

## AI Connect (`/luma-ai/ai-connect`) — Owner

"Hubungkan akun AI supaya Luma AI bisa menulis teks serta membuat gambar dan video promosi untuk bisnismu."

Bila server belum tersambung ke middleware: "Luma AI belum disambungkan" — "Server Luma belum tersambung ke layanan AI.
Hubungi admin Luma untuk menyalakannya."

**Cara menghubungkan akun AI (mis. Google Gemini)**
1. Buka AI Connect. Pertama kali dibuka, Luma otomatis menyiapkan akun Middleware AI untuk usaha ini.
2. Pada kartu layanan AI, klik hubungkan: jendela login layanan muncul (**AILoginDrawer**), login seperti biasa.
3. Tunggu sampai akun tersimpan: status **Terhubung**, kemampuan **Teks** / **Gambar** / **Video**.
4. Aksi akun: **Cek Sesi**, **Login Ulang**, aktif/nonaktif, **Putuskan** ("Putuskan Akun AI?").

**Memakai akun web Middleware AI sendiri** (opsi **Akun Middleware AI dipakai**): buat secret key di halaman Profil web
Middleware AI, tempel (`msk_...`), simpan: "Akun AI di Luma sekarang sama dengan di web Middleware AI". Tombol
**Kembali ke akun Luma** ("Kembali ke akun Luma?") memakai akun bawaan usaha lagi. Tombol "Buka Middleware AI" membuka
web middleware (`VITE_MIDDLEWARE_WEB_URL`).

Status akun: **Terhubung**, **Belum dicek**, **Perlu login ulang**, **Bermasalah**, **Nonaktif**, **Belum terhubung**.

| Tombol | API |
|---|---|
| Buka halaman | `GET /api/ai-connector` |
| Hubungkan / **Login Ulang** | `POST /api/ai-connector/login`, pantau `GET /api/ai-connector/login/{id}`, layar `/api/ai-connector/login/vnc` |
| Tutup jendela login | `DELETE /api/ai-connector/login/{id}` |
| **Cek Sesi** | `POST /api/ai-connector/accounts/{id}/check` |
| Aktif/nonaktif | `PATCH /api/ai-connector/accounts/{id}` |
| **Putuskan** | `DELETE /api/ai-connector/accounts/{id}` |
| Simpan secret key | `PUT /api/ai-connector/middleware-key` |
| **Kembali ke akun Luma** | `DELETE /api/ai-connector/middleware-key` |

Detail: `luma-backend-projek/usecase/ai-connect`.

```relasi
AI Connect — tombol Cek Sesi | memanggil | POST /api/ai-connector/accounts/{id}/check
AI Connect — tombol Login Ulang | memanggil | POST /api/ai-connector/login
AI Connect — tombol Kembali ke akun Luma | memanggil | DELETE /api/ai-connector/middleware-key
AI Connect | memanggil | PUT /api/ai-connector/middleware-key
Luma AI belum disambungkan | ditangani oleh | Tim IT
```
