# Chat AI untuk Owner — luma-backend-projek

## Ringkas

Owner bertanya apa saja ke AI: data usahanya, ide, tulisan, atau isi lampiran. Backend mengirim pertanyaan ke **Middleware AI**
bersama konteks usaha yang ditandatangani (`X-Luma-Context`); middleware mengambil data lewat **luma-mcp**. Obrolan disimpan
di Luma, dan jawaban bisa berupa file (PDF, Word, Excel, CSV, MD) yang diunduh.

## Untuk user

Menu **Luma AI → Chat AI** (`/luma-ai/chat`), khusus **Owner**. Ketik di "Tanya apa saja…" atau lampirkan file. **Riwayat**
membuka obrolan lama, **Chat baru** memulai yang baru. Contoh:
- "Berapa omzet hari ini?" (penjualan yang tercatat di **Kasir**);
- "Barang apa yang paling sering dibeli bulan ini?";
- "Buatkan ide combo untuk akhir pekan";
- "Rekap pengeluaran bulan ini jadi Excel".

Lampiran: foto, PDF, Word, Excel (.xlsx), CSV, MD, TXT; total maksimal 20 MB. Isi lampiran tidak disimpan, hanya namanya.

- "Chat AI bisa keliru. Periksa lagi angka yang penting."
- Pertanyaan yang butuh banyak data bisa dijawab dalam beberapa menit; tulisan "Sedang berpikir…" tampil sampai selesai. Bila halaman
  ditutup sebelum itu, jawabannya ada di **Riwayat**.
- AI hanya membaca data; tidak bisa mengubah atau menghapus apa pun.
- "Chat AI hanya untuk Owner": karyawan belum bisa memakainya, karena jawabannya mencakup seluruh usaha.
- **AI sedang limit** (batas pemakaian AI habis), **AI belum merespons**, atau **AI sedang gangguan**: pertanyaannya tidak hilang,
  tekan **Coba Lagi** beberapa saat lagi. Akun AI sendiri di **AI Connect** membuat Chat AI tidak bergantung pada AI bawaan Luma.
- **Jatah coba AI sudah habis**: AI bawaan Luma hanya untuk mencoba, 20 jawaban Chat AI per usaha (tidak terisi lagi). Klik
  **Sambungkan AI** untuk menghubungkan akun AI sendiri di **AI Connect**. Bila akun sendiri sudah terhubung, akun itu dipakai
  lebih dulu dan jawabannya tidak mengurangi jatah. Kasir dan menu lain tidak terpengaruh.
- "AI belum terhubung" atau jawaban gagal terus: buka **AI Connect** dan pastikan akun AI-nya **Terhubung**.

## Pemicu

| Aksi | API | Sumber |
|---|---|---|
| Bertanya (JSON, atau multipart dengan `files`) | `POST /api/ai-analyst/chat` | `ai-analyst/service.ts` `analystChatService` |
| Mengambil jawaban (ditanyakan tiap 2 detik) | `GET /api/ai-analyst/answers/{id}` | `ai-analyst/answers.ts` `readAnswer` |
| Riwayat (`search`, paginasi) | `GET /api/ai-analyst/chats` | `listChatsService` |
| Isi obrolan (30 pesan per halaman, `before`) | `GET /api/ai-analyst/chats/{id}` | `getChatService` |
| Hapus obrolan | `DELETE /api/ai-analyst/chats/{id}` | `deleteChatService` |
| Unduh file buatan AI (`name`, `content`) | `POST /api/ai-analyst/files` | `analystFileService` |

## Input (bertanya)

| Field | Wajib | Aturan |
|---|---|---|
| `content` | Ya, kecuali ada lampiran | maks. 12.000 karakter |
| `chat_id` | Tidak | kosong = obrolan baru |
| `files` | Tidak | total maks. 20 MB |
| `file_message_ids` | Tidak | pesan asal tiap lampiran; kosong = lampiran pesan ini |

## Alur

1. Cek Owner, pertanyaan, lampiran, dan pengaturan server.
2. Ambil percakapan terakhir; bagian yang lama diganti ringkasannya. Balas 202 dengan `answer_id`; langkah berikutnya berjalan di
   latar belakang, paling lama 4 menit 40 detik.
3. Kirim ke Middleware AI dengan secret key usaha dan `X-Luma-Context`. Usaha dan environment ditentukan backend. Akun AI milik
   usaha dipakai dulu; 9Router bawaan Luma menjawab bila akun itu tidak ada, gagal, atau pertanyaannya berisi foto, selama jatah
   coba masih ada (`ai-connector/trial.ts`). Hanya jawaban dari 9Router yang mengurangi jatah.
4. Simpan tanya jawab hanya bila berhasil. Obrolan baru diberi judul dari pertanyaan pertama (60 karakter).
5. Layar mengambil hasilnya dari `answers/{id}`: `processing`, atau `done` dengan `chat_id` dan `message`. Error AI juga keluar di
   sini. Hasilnya disimpan di memori server 10 menit.
6. Obrolan panjang diringkas di latar belakang.

## Validasi

| No | Kondisi | Pesan error persis | HTTP | Sumber |
|---|---|---|---|---|
| 1 | Bukan Owner | `Chat AI hanya untuk Owner` | 403 | `ai-analyst/attachments.ts` |
| 2 | Pertanyaan kosong | `Pertanyaan wajib diisi` | 400 | `ai-analyst/service.ts` |
| 3 | Lebih dari 12.000 karakter | `Pesan terlalu panjang` | 400 | idem |
| 4 | Lampiran ditolak | `Lampiran tidak bisa dikirim` + `Total lampiran maksimal 20 MB` / `<nama> bukan foto yang bisa dibaca` / `<nama> memakai format Excel lama, simpan ulang sebagai .xlsx` / `<nama> tidak didukung. Gunakan foto, PDF, Word, Excel, CSV, MD, atau TXT` | 400 | `ai-analyst/attachments.ts` |
| 5 | Lampiran tidak cocok dengan pesannya | `Lampiran tidak lengkap` + `Lampiran tidak lengkap, silakan kirim ulang` | 400 | `ai-analyst/service.ts` |
| 6 | Obrolan tidak ada | `Obrolan tidak ditemukan` | 404 | idem |
| 7 | Obrolan dihapus saat AI menjawab | `Obrolan ini sudah dihapus` | 404 | idem |
| 8 | File unduhan kosong / terlalu besar | `File tidak valid` / `File terlalu besar` | 400 | idem |
| 9 | Server belum diatur | `Chat AI belum dikonfigurasi: isi LUMA_CONTEXT_SECRET dan LUMA_APP_ENV di server` | 500 | idem |
| 10 | AI terlalu lama (`code: ai_timeout`) | `AI terlalu lama menjawab. Silakan coba beberapa saat lagi.` | 504 | `clients/ai-error.ts` |
| 11 | Server dimulai ulang saat AI menjawab, atau jawabannya sudah lewat 10 menit | `Jawaban tidak ditemukan. Cek di Riwayat, atau kirim ulang pertanyaannya` | 404 | `ai-analyst/answers.ts` |
| 12 | AI limit (`code: ai_limit`) | `Batas pemakaian AI sedang habis. Silakan coba beberapa saat lagi.` | 429 | `clients/ai-error.ts` |
| 13 | AI gangguan (`code: ai_unavailable`) | `AI sedang tidak bisa dipakai. Silakan coba beberapa saat lagi.` / `AI tidak mengembalikan jawaban` | 502 | `clients/ai-error.ts`, `clients/middleware-ai.ts` |
| 14 | Jatah coba habis dan belum ada akun AI sendiri (`code: ai_trial_used`) | `Jatah coba AI gratis sudah habis. Sambungkan akun AI Anda untuk melanjutkan.` | 402 | `clients/ai-error.ts` |

## Respons

`Pertanyaan sedang dijawab`, `Berhasil mendapat jawaban Chat AI`, `Riwayat chat berhasil diambil`, `Obrolan berhasil diambil`, `Obrolan berhasil dihapus`.

## Data yang dicek

`ai_chats` (`title`, `summary`, `summarized_until`), `ai_chat_messages` (`question`, `attachments`, `answer`),
`ai_connector_credentials` (`trial_chats`).

```relasi
Chat AI | membuka | /luma-ai/chat
Chat AI | memanggil | POST /api/ai-analyst/chat
Chat AI | memanggil | GET /api/ai-analyst/answers/{id}
POST /api/ai-analyst/chat | diteruskan ke | middleware-skill-mcp-9router-ai
Chat AI | membutuhkan | AI Connect
Chat AI hanya untuk Owner | ditolak bila | Aturan: Chat AI hanya untuk Owner
Chat AI | dibedakan dengan | Luma MCP
```
