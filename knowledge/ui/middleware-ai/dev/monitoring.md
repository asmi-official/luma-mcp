# Monitoring: Usage dan Evals — web Middleware AI

## Usage (`/usage`)

Ringkasan periode (**Dari**, **Sampai (tidak termasuk)**): **Request**, **Dengan skill**, **Rata-rata token prompt**,
**Rata-rata latensi**, cache (**Cache seleksi skill**, **Cache sesi percakapan**), **Memori**, **Metode seleksi**,
per **Model**. Admin bisa memilih **Semua user** atau user tertentu. Daftar log (**UsageLogDialog** untuk detail).
"Log muncul setelah ada request ke /v1/chat/completions."

API: `GET /api/usage-logs`, `GET /api/usage-logs/summary`.

## Evals (`/evals`, detail `/evals/{runId}`)

"Tulis soal di skills/<nama>/EVAL.yaml lalu mulai eval." **StartEvalDialog**: skill, model, model juri, varian, batas
soal (memakai alamat/key 9Router dari pengaturan chat). **Filter skill**; detail hasil per varian dan tiap jawaban.

API: `POST /api/evals/runs`, `GET /api/evals/runs`, `GET /api/evals/runs/{id}`.

Detail: `middleware-skill-mcp-9router-ai/usecase/log-eval-dan-pencarian-web`.

```relasi
Usage | memanggil | GET /api/usage-logs/summary
Evals | memanggil | POST /api/evals/runs
Evals | membuka | /evals/{runId}
```
