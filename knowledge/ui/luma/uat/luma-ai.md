# Luma AI: Chat AI, Luma MCP, AI Connect — Luma CRM

## Chat AI (`/luma-ai/chat`) — Owner

Tanya jawab dengan AI tentang data usaha, ide, atau isi lampiran.
1. Ketik di "Tanya apa saja…", atau lampirkan foto, PDF, Word, Excel, CSV, MD, TXT (total maks. 20 MB).
2. Minta hasilnya sebagai PDF, Word, Excel, CSV, atau MD bila perlu, lalu unduh dari jawabannya.
3. **Riwayat** membuka atau menghapus obrolan lama; **Chat baru** memulai yang baru.

"Chat AI bisa keliru. Periksa lagi angka yang penting."

Saat AI limit atau gangguan, tekan **Coba Lagi**. **Buka AI Connect** menghubungkan akun AI sendiri, yang dipakai lebih dulu daripada AI bawaan Luma, dan
**Baca Panduan** membuka cara pakai yang tidak membutuhkan AI.

| Tombol | API |
|---|---|
| Kirim | `POST /api/ai-analyst/chat`, lalu `GET /api/ai-analyst/answers/{id}` sampai selesai |
| **Riwayat** | `GET /api/ai-analyst/chats`, `GET /api/ai-analyst/chats/{id}` |
| Hapus obrolan | `DELETE /api/ai-analyst/chats/{id}` |
| Unduh file | `POST /api/ai-analyst/files` |

Detail: `luma-backend-projek/usecase/chat-ai`.

## Luma MCP (`/luma-ai/mcp`) — Owner

"Sambungkan AI yang biasa kamu pakai supaya bisa menjawab dari data usahamu di Luma, dan mengerjakan yang kamu izinkan."
1. Salin **Alamat Luma MCP** dan ikuti **Cara Menyambungkan** (Claude, ChatGPT, Gemini CLI, Claude Code).
2. Claude dan ChatGPT membuka halaman izin `/hubungkan-ai`: pilih data yang boleh diubah, lalu klik **Izinkan**.
3. Gemini CLI dan Claude Code memakai **Buat x-api-key**; key hanya tampil sekali.
4. **AI yang Tersambung** menampilkan yang aktif dan izinnya. **Atur Izin** memilih **Baca** atau **Baca & ubah** per data; **Putuskan** ("Putuskan AI Ini?") langsung berlaku.
5. **Buat Konten** (AI yang boleh mengubah Pemasaran): perintah chat `/agent-luma-konten`, dan **Fire URL** + **Token** supaya Luma
   memanggil Claude otomatis (**Simpan** / **Matikan**).

| Tombol | API |
|---|---|
| Buka halaman | `GET /api/mcp-connections` |
| **Buat x-api-key** | `POST /api/mcp-connections` |
| **Atur Izin** | `PUT /api/mcp-connections/{id}/access` |
| **Buat Konten** | `PUT /api/mcp-connections/{id}/callback` |
| **Putuskan** | `DELETE /api/mcp-connections/{id}` |
| **Izinkan** / tolak | `POST /api/mcp-connections/authorization` |

Detail: `luma-backend-projek/usecase/luma-mcp-sambungan`.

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
Chat AI | memanggil | POST /api/ai-analyst/chat
Luma MCP — tombol Buat x-api-key | memanggil | POST /api/mcp-connections
Luma MCP — tombol Atur Izin | memanggil | PUT /api/mcp-connections/{id}/access
Luma MCP — tombol Buat Konten | memanggil | PUT /api/mcp-connections/{id}/callback
Luma MCP — tombol Putuskan | memanggil | DELETE /api/mcp-connections/{id}
Luma AI belum disambungkan | ditangani oleh | Tim IT
```
