# Log pemakaian, eval skill, dan pencarian web — middleware-skill-mcp-9router-ai

## Ringkas

- **Log pemakaian** (`t_usage_logs`): setiap chat mencatat model, skill yang disisipkan, token prompt/jawaban, durasi;
  ditulis di latar belakang (sisa log ditulis saat server berhenti).
- **Eval skill** (`t_eval_runs`): menjalankan soal `EVAL.yaml` sebuah skill dengan beberapa varian (isi penuh,
  `SHORT.md`, tanpa skill) memakai 9Router pemanggil, lalu model juri menilai; untuk mengukur apakah skill berguna.
- **Pencarian web**: tool `web_search` lewat SearXNG (`WEB_SEARCH_URL`); kosong = dimatikan.

## Untuk user

Halaman **Usage** (`/usage`): daftar log dan ringkasan pemakaian token per periode. Halaman **Evals** (`/evals`, detail
`/evals/{runId}`): mulai eval (**StartEvalDialog**: skill, model, model juri, varian, batas soal) dan lihat hasil per varian.
Admin melihat log semua user (filter `user_id`).

- "Pertanyaan uji belum ada": skill itu belum punya `EVAL.yaml`.
- "Key 9Router wajib": isi key 9Router di pengaturan sebelum menjalankan eval.

## Pemicu

| Aksi | API |
|---|---|
| Log (`page`, `limit`, `model`, `skill`, `user_id` admin) | `GET /api/usage-logs` |
| Ringkasan (`from`, `to`: `YYYY-MM-DD`/RFC3339, `to` tidak ikut) | `GET /api/usage-logs/summary` |
| Mulai eval (202, berjalan di latar belakang) | `POST /api/evals/runs` (`skill`, `model` wajib, `judge_model`, `variants`, `limit`; header `X-Router-URL`, `X-Router-Key`) |
| Daftar eval | `GET /api/evals/runs?skill=&limit=` |
| Hasil eval (`detail=true`: tiap jawaban) | `GET /api/evals/runs/{id}` |
| Uji pencarian web | `GET /api/web-search?q=` |

Sumber: `internal/services/usagelog/*`, `internal/services/eval/*`, `internal/services/websearch/*`.

## Validasi

| No | Kondisi | Pesan error persis | HTTP |
|---|---|---|---|
| 1 | Query/body salah | `Validasi gagal` / `Format request tidak valid` | 400 |
| 2 | Pencarian tanpa `q` | `Validasi gagal` + `q wajib diisi` | 400 |
| 3 | Eval tanpa key 9Router | `Key 9Router wajib` | 401 |
| 4 | Skill tidak ada / tanpa soal / tidak bisa disiapkan | `Skill tidak ditemukan` (404) / `Pertanyaan uji belum ada` / `Skill tidak bisa disiapkan` | 400/404 |
| 5 | Eval tidak ada | `Eval tidak ditemukan` | 404 |
| 6 | Gangguan | `Gagal mengambil log pemakaian` / `Gagal meringkas log pemakaian` / `Gagal mengambil daftar eval` / `Gagal mengambil hasil eval` / `Gagal membuat run_id` | 500 |

## Data yang dicek

`t_usage_logs` (`user_id`, `model`, `skill`, token, durasi, waktu), `t_eval_runs` (`skill`, `model`, `judge_model`, hasil
per varian).

```relasi
Usage | membuka | /usage
Evals | membuka | /evals
POST /v1/chat/completions | menghasilkan | Log pemakaian
Eval skill | membutuhkan | EVAL.yaml
Eval skill | memanggil | 9Router
POST /v1/chat/completions | memanggil | web_search
web_search | memanggil | SearXNG
```
