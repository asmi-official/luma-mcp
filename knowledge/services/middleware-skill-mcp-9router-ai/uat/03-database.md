# Database — middleware-skill-mcp-9router-ai

PostgreSQL `middleware_skill_ai` (13+ untuk `gen_random_uuid()`). Tabel dibuat/diperbarui otomatis saat start (GORM
AutoMigrate + migrasi kecil di repository). Awalan `m_` = master, `t_` = transaksi. Skill **tidak** di database: folder
`skills/`. Semua data per user memakai kolom `user_id` (id `m_users`).

| Tabel | Isi | Kolom penting |
|---|---|---|
| `m_users` | Akun | `id`, `email` (unik, huruf kecil), `password` (bcrypt), `role` (`user`/`admin`) |
| `m_api_keys` | Secret key `msk_` | `user_id`, `name`, `prefix`, hash SHA-256, `last_used_at` (maks. 10 per user) |
| `m_context_packs` | Context pack | `user_id`, `name` (unik per user), `content`, `active` |
| `t_memory_notes` | Catatan memori | `user_id`, `topic`, `tried`, `result`, `result_source` (`user`/`data`), `lesson`, `status`, kolom pencarian teks (generated) |
| `t_usage_logs` | Log pemakaian chat | `user_id`, `model`, `skill`, token prompt/jawaban, durasi, waktu |
| `t_eval_runs` | Hasil eval skill | `skill`, `model`, `judge_model`, varian, hasil |
| `m_mcp_servers` | Server MCP tambahan | `user_id`, `name`, `url`, `keywords`, `global`, `shared_login` |
| `m_mcp_credentials` | Login/token MCP per user per server | terenkripsi `MCP_TOKEN_KEY` |
| `m_mcp_installs` | MCP dari GitHub | repo, commit, perintah install/start, transport, `status`, `error`, `shared`, pemilik |
| `m_mcp_install_instances` | Container per user (tidak sharing) | install, user, container, status |
| `t_generated_images` | Galeri Gambar | `user_id`, `url`, `file_name`, `prompt`, `revised_prompt`, `alt`, `model`, `mime`, `size_bytes`, `latency_ms` |
| `m_ai_providers` | Layanan AI | `driver`, `name`, `enabled`, `priority`, `login_url`, `base_url`, `chat_model`, `image_model` |
| `m_ai_accounts` | Akun AI user | `user_id`, `provider_id`, `name` (unik per user+provider), rahasia terenkripsi, `cookie_count`, `enabled`, `priority`, `status`, `last_error`, `chat/image/video/music_cooldown_until`, `chats`, `images`, `videos`, `musics`, `last_used_at`, `last_checked_at` |
| `t_generated_videos` | Galeri Video | `user_id`, `url`, `file_name`, `prompt`, `provider`, `account`, `size_bytes`, `latency_ms` |

Penyimpanan lain: folder `skills/` (dan `skills/.trash/`), `images/` (gambar), folder video, `open_source_mcp/` (clone
repo MCP), Redis (cache seleksi skill, skill aktif percakapan, state login OAuth MCP), `mcp.json` (server bawaan).

```relasi
middleware-skill-mcp-9router-ai | menyimpan data di | middleware_skill_ai
Akun AI user | menyimpan data di | m_ai_accounts
Catatan memori | menyimpan data di | t_memory_notes
```
