# Pengetahuan: Skills, Context Packs, Memory Notes — web Middleware AI

## Skills (`/skills`)

Daftar skill (global). **SkillUploadDialog**: unggah zip berisi `SKILL.md` (opsi timpa untuk skill milik sendiri).
**SkillPreviewDialog**: isi skill seperti yang disisipkan ke model. **SkillMatchTester**: ketik pesan → skill yang
terpilih dan skornya. Hapus skill milik sendiri (admin: semua).

API: `GET /api/skills`, `POST /api/skills/upload`, `DELETE /api/skills/{name}`, `GET /api/skills/preview/{name}`,
`GET /api/skills/match`, `GET /api/skills/export`.

## Context Packs (`/context-packs`)

Fakta tetap yang selalu disisipkan (profil bisnis, istilah, aturan). **ContextPackDialog**: nama (maks. 100, unik),
isi (maks. 20.000 karakter), aktif. API: `/api/context-packs`.

## Memory Notes (`/memory-notes`)

Catatan pengalaman per status (usulan, aktif, dikoreksi, ditolak). Setujui / tolak / perbaiki / hapus; tambah catatan
manual (**MemoryNoteDialog**: topik, yang dicoba, hasil, sumber hasil, pelajaran). **MemoryMatchTester**: pesan → catatan
yang akan disisipkan. API: `/api/memory-notes`, `/api/memory-notes/match`, `/{id}/confirm`, `/{id}/reject`.

Detail: `middleware-skill-mcp-9router-ai/usecase/skill-kelola`, `.../usecase/memori-context-pack-dan-catatan`.

```relasi
Skills | memanggil | GET /api/skills/match
Context Packs | memanggil | POST /api/context-packs
Memory Notes | memanggil | POST /api/memory-notes/{id}/confirm
Memory Notes | memanggil | POST /api/memory-notes/{id}/reject
```
