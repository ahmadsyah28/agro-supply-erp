# PT AgroSupply ERP — Dokumentasi API

Dokumentasi ini disusun berdasarkan **implementasi aktual** backend Go (`net/http` + PostgreSQL) di repository ini tanpa mengubah business logic existing.

## Daftar File Dokumentasi & Pengujian

- [openapi.yaml](./openapi.yaml) — Spesifikasi **OpenAPI 3.0.3** lengkap (24 paths, 33 operations) untuk seluruh modul: Health, Auth & Users, Products, Suppliers, Purchase Requests, Purchase Orders, dan Inventory/Goods Receipts.
- [swagger.html](./swagger.html) — Viewer **Swagger UI** standalone yang langsung memuat `openapi.yaml` tanpa memodifikasi kode backend.
- [../bruno/](../bruno/) — Koleksi **Bruno API Testing** (positive & negative cases dengan Bearer JWT & chaining variabel).
- [../internal/product/service_test.go](../internal/product/service_test.go) & [../internal/product/handler_test.go](../internal/product/handler_test.go) — Automated unit test & HTTP handler test terisolasi (in-memory mock, aman dari database production).

---

## 1. Membuka Swagger UI secara Lokal

1. Jalankan backend AgroSupply:
   ```powershell
   go run ./cmd/api
   ```
2. Di terminal terpisah, jalankan static server untuk folder `docs/`:
   ```powershell
   python -m http.server 8081 -d docs
   ```
3. Buka di browser: `http://localhost:8081/swagger.html`
4. Untuk menguji endpoint terproteksi:
   - Jalankan `POST /api/v1/auth/login` (contoh akun demo: `admin` / `password123`).
   - Salin nilai `data.token`.
   - Klik tombol **Authorize** di kanan atas, tempel token, lalu klik **Authorize**.

---

## 2. Menjalankan Bruno API Collection

1. Buka folder `bruno/` melalui **Bruno Desktop App** (*Open Collection*) dan pilih environment **`local`**.
2. Jalankan **`00-Auth → Login Admin`** agar `{{jwtToken}}` terisi otomatis.
3. Jalankan folder **`02-Products`** untuk menguji seluruh alur CRUD (positive + negative cases).

Atau melalui CLI:
```powershell
cd bruno
npx @usebruno/cli run --env local
```

> **Keamanan**: Jangan pernah meng-commit nilai `jwtToken` yang terisi ke Git. Pastikan `jwtToken:` di `bruno/environments/local.bru` selalu kosong sebelum commit.

---

## 3. Menjalankan Automated Tests (Go)

Semua test pada modul `product` menggunakan in-memory mock sehingga **tidak menyentuh database production**:

```powershell
go test -v -count=1 -cover ./internal/product/...
```

---

## 4. Catatan Teknis (Read-Only Findings)

1. **Sinkronisasi Validasi vs Schema (`products`)**: Validasi aplikasi Go membatasi `sku` ≤ 100 karakter dan `unit` ≤ 50 karakter, sementara schema PostgreSQL menggunakan `VARCHAR(64)` (`sku`) dan `VARCHAR(32)` (`unit`).
2. **Soft Delete**: `DELETE /api/v1/products/{id}` dan `DELETE /api/v1/suppliers/{id}` mengubah `is_active = false` dan mengembalikan `200 OK` demi menjaga integritas referensial tabel transaksi.
3. **Pagination**: Helper pagination tersedia di `internal/response`, namun belum diaktifkan pada endpoint list saat ini.
