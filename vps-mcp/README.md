# vps-mcp

Server MCP supaya Claude bisa memantau dan mengendalikan VPS, tanpa shell bebas.

| Tool | Fungsi |
|---|---|
| `server_status` | uptime, beban, RAM, swap, disk, pemakaian Docker |
| `list_containers` | semua container: status, versi, RAM, dan aksi yang diizinkan |
| `container_logs` | log terakhir, dengan rahasia yang dikenali disamarkan |
| `list_versions` | versi yang berjalan dan versi yang bisa dipilih untuk rollback |
| `restart_container` | restart, lalu tunggu sehat |
| `rollback_container` | jalankan versi lain. Tidak sehat = kembali sendiri. Database tidak diubah |
| `action_status` | hasil restart atau rollback terakhir |

Terpisah dari luma-mcp dengan sengaja: luma-mcp melayani pengguna aplikasi dan hanya membaca.

## Cara kerja

```
Claude ──HTTPS + login──▶ Nginx Proxy Manager ──▶ container vps-mcp (tanpa akses Docker)
                                                        │ unix socket
                                                        ▼
                                              vps-mcp-agent (systemd, root)
                                              hanya aksi di atas, hanya container di containers.json
```

Rollback mengganti `IMAGE_TAG` di `.env` folder aplikasi, lalu `docker compose up`. Restart dan rollback memakai kunci yang
sama dengan `deploy.sh` Luma, jadi tidak bertabrakan dengan deploy yang memakai kunci itu.

## Pasang

Semua langkah bisa dikerjakan dari browser HP, tanpa SSH dan tanpa laptop.

1. **DNS**: buat record A, misalnya `vps-mcp.athenastudio.my.id`, ke IP VPS.
2. **Kata sandi**: buat di pengelola kata sandi, 24 sampai 128 karakter (huruf, angka, `-`, `_`). Simpan juga sebagai
   secret `VPS_MCP_PASSWORD` di GitHub → Settings → Secrets and variables → Actions. Jangan kirim ke chat.
3. **Pasang**: GitHub → Actions → **VPS MCP** → **Run workflow**, isi alamatnya (`https://vps-mcp.athenastudio.my.id`).
   Workflow memakai secret SSH yang sudah ada di repo ini. User SSH harus root atau punya sudo tanpa kata sandi.
4. **Nginx Proxy Manager** → Add Proxy Host:
   - Domain: `vps-mcp.athenastudio.my.id`, Scheme `http`, Forward Hostname `vps-mcp`, Port `8091`
   - Tab SSL: Request a new certificate, Force SSL
   - Cek: `https://vps-mcp.athenastudio.my.id/health` menjawab `ok`
5. **Sambungkan**: buka [claude.ai → Customize → Connectors](https://claude.ai/customize/connectors) di browser → Add
   custom connector → URL `https://vps-mcp.athenastudio.my.id/mcp` → Connect → isi kata sandi. Setelah itu konektornya
   ikut akun Claude, jadi bisa dipakai di aplikasi HP.

Di Claude, biarkan `restart_container` dan `rollback_container` meminta persetujuan setiap kali.

## Mengatur

- Container dan aksinya: `/etc/vps-mcp/containers.json` di VPS, langsung berlaku. Contoh hanya boleh membaca log:
  `{"luma-prod-backend": ["logs"]}`.
- Riwayat permintaan: `journalctl -u vps-mcp-agent`.
- Ganti kata sandi: ubah secret `VPS_MCP_PASSWORD` di GitHub, lalu jalankan workflow **VPS MCP** lagi.
- Putuskan semua akses: ganti juga `VPS_MCP_SECRET`, lalu `docker compose down -v && docker compose up -d`.
- Hapus: `cd /opt/vps-mcp && docker compose down -v`, `systemctl disable --now vps-mcp-agent`, lalu hapus
  `/opt/vps-mcp`, `/etc/vps-mcp`, `/var/lib/vps-mcp`, `/usr/local/bin/vps-mcp`, dan file service-nya.

Penyamaran rahasia di log mengenali pola umum (password=, token, JWT, key API). Jangan mengandalkannya untuk data pribadi
pelanggan: kalau sebuah container mencatatnya, cabut izin `logs`-nya.
