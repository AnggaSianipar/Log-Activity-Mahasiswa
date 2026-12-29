# Log Magang Mahasiswa

Aplikasi web untuk mencatat aktivitas Magang/Kerja Praktik (KP), mengelola bimbingan, dan menilai perkembangan mahasiswa per minggu.

## Isi README

- [Persyaratan dan menjalankan aplikasi](#persyaratan-dan-menjalankan-aplikasi)
- [Akun demo](#akun-demo)
- [Alur mahasiswa](#alur-mahasiswa)
- [Fitur berdasarkan role](#fitur-berdasarkan-role)
- [Ekspor PDF](#ekspor-pdf)
- [Struktur data](#struktur-data)
- [API backend](#api-backend)
- [Pengujian dan build](#pengujian-dan-build)
- [Catatan keamanan dan batasan](#catatan-keamanan-dan-batasan)

## Persyaratan dan menjalankan aplikasi

Persyaratan:

- Go sesuai versi pada [`backend/go.mod`](../backend/go.mod).
- Node.js dan npm yang kompatibel dengan Next.js pada [`package.json`](./package.json).

Jalankan backend dan frontend pada **dua terminal terpisah**. Semua perintah berikut dimulai dari root repository.

Terminal pertama — backend:

```powershell
Set-Location backend
go run .\cmd
```

Server backend berjalan di `http://localhost:8080`. Jalankan `go run .\cmd`, bukan `go run .\cmd\main.go`, agar seluruh file dalam paket `cmd` ikut dikompilasi.

Terminal kedua — frontend:

```powershell
Set-Location frontend
npm install
npm run dev
```

Buka `http://localhost:3000`.

Frontend menggunakan `http://localhost:8080` sebagai alamat API bawaan. Untuk menggantinya, buat `frontend/.env.local`:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

Restart server Next.js setelah mengubah environment variable tersebut.

Backend menyimpan SQLite di `backend/magang.db` relatif terhadap folder kerja backend. Saat dijalankan, backend membuat tabel dan menambahkan kolom baru yang diperlukan tanpa menghapus data lama. Untuk menerapkan perubahan backend atau migrasi baru, hentikan server dengan `Ctrl+C`, lalu jalankan kembali `go run .\cmd`.

## Akun demo

| Role | Username | Password |
| --- | --- | --- |
| Dosen Grace | `grace` | `dosen123` |
| Dosen Nata | `nata` | `dosen123` |
| Dosen Lia | `lia` | `dosen123` |
| Koordinator | `koordinator` | `koordinator123` |

Akun mahasiswa dibuat melalui formulir **Daftar**. Akun demo staf dibuat oleh backend saat database diinisialisasi.

## Alur mahasiswa

1. Daftar atau login sebagai mahasiswa.
2. Pada konfigurasi periode, isi NIM, jenis kegiatan, tanggal mulai/selesai, pilih dosen pembimbing, lalu isi nama perusahaan/instansi dan nama PIC lapangan.
3. Pilih minggu untuk melihat atau mengisi log. Setiap aktivitas memuat tanggal, waktu mulai/selesai, nama PIC, uraian kegiatan, dan hasil pengerjaan. Tanggal aktivitas harus hari kerja dan berada dalam rentang periode.
4. Isi kesimpulan mingguan: pencapaian, masalah, dan rencana minggu berikutnya.
5. Log dan kesimpulan dapat diedit kembali, termasuk untuk minggu yang telah dinilai. Edit tidak menghapus nilai atau feedback dosen; aplikasi mencatat pembaruan setelah penilaian dan menampilkan penandanya.
6. Untuk mengulang periode, tombol **Hapus periode ini** menghapus periode yang dipilih beserta log, kesimpulan, penilaian mingguan, dan nilai akhirnya. Akun mahasiswa tetap tersimpan. Aplikasi meminta konfirmasi sebelum penghapusan.

## Fitur berdasarkan role

### Mahasiswa (`mahasiswa`)

- Mengelola beberapa periode Magang/KP yang terpisah.
- Mengisi serta memperbarui log aktivitas harian dan kesimpulan mingguan kapan saja.
- Melihat nilai, feedback mingguan, penanda revisi setelah dinilai, dan nilai akhir sesi.
- Menghapus periode yang sedang dipilih tanpa menghapus akun mahasiswa atau periode lain.
- Mengekspor laporan satu minggu atau seluruh periode.

### Dosen pembimbing (`dosen`)

- Melihat mahasiswa yang dipetakan kepadanya.
- Mencari mahasiswa berdasarkan nama/NIM serta memfilter jenis kegiatan dan status penilaian.
- Melihat aktivitas dan kesimpulan mingguan, waktu pembaruan, serta feedback/nilai sebelumnya.
- Memberikan atau memperbarui nilai mingguan (0–100) dan feedback.
- Memberikan nilai akhir sesi (0–100) serta komentar penutup. Rata-rata nilai mingguan ditampilkan sebagai referensi.
- Mengekspor detail mahasiswa dan rekap semua mahasiswa bimbingan.

### Koordinator (`koordinator`)

- Memantau seluruh mahasiswa lintas dosen, jumlah log, progres penilaian, dan mahasiswa aktif yang belum mengisi minggu berjalan.
- Memfilter daftar menurut dosen, jenis kegiatan, dan status penilaian.
- Melihat aktivitas, kesimpulan, feedback, dan nilai seluruh mahasiswa.
- Memindahkan mapping mahasiswa ke dosen lain.
- Mengekspor rekap nilai akhir yang dikelompokkan per dosen.

### Perusahaan/Pembimbing Lapangan (PIC)

Nama perusahaan/instansi dan nama PIC dicatat sebagai informasi pada periode mahasiswa. PIC **tidak memiliki akun login atau dashboard**. Karena itu, aplikasi saat ini tidak menyediakan verifikasi/approval log oleh PIC.

## Ekspor PDF

Ekspor memakai dialog cetak browser, tanpa dependency PDF tambahan. Pilih **Save as PDF / Simpan sebagai PDF** pada dialog cetak untuk menyimpan berkas.

- Mahasiswa: ekspor minggu terpilih atau seluruh periode, termasuk aktivitas, kesimpulan, feedback, nilai mingguan, dan nilai akhir.
- Dosen: ekspor detail satu mahasiswa atau ringkasan seluruh mahasiswa bimbingan.
- Koordinator: ekspor rekap nilai akhir seluruh mahasiswa yang dikelompokkan per dosen.

## Struktur data

Database SQLite diinisialisasi dan dimigrasikan oleh [`backend/cmd/main.go`](../backend/cmd/main.go).

| Tabel | Isi |
| --- | --- |
| `users` | Akun mahasiswa, dosen, dan koordinator serta role dan identitas dasar. |
| `internship_periods` | Jenis kegiatan, rentang periode, dosen, perusahaan, dan nama PIC untuk setiap periode mahasiswa. |
| `activity_logs` | Aktivitas harian, waktu, PIC aktivitas, hasil, dan timestamp pembaruan. |
| `weekly_summaries` | Pencapaian, masalah, rencana berikutnya, dan timestamp pembaruan per minggu. |
| `weekly_reviews` | Nilai, feedback dosen, waktu penilaian, dan waktu revisi mahasiswa setelah dinilai. |
| `final_reviews` | Nilai akhir sesi, komentar penutup, dan dosen penilai. |
| `auth_sessions` | Token sesi login dan waktu kedaluwarsanya. |

Relasi periode menggunakan `user_id`; log, kesimpulan, dan penilaian terkait menggunakan `period_id`. Penghapusan periode dilakukan dalam satu transaksi agar data turunannya tidak tertinggal.

## API backend

Backend Go menyediakan endpoint berikut. Endpoint selain login dan pendaftaran memerlukan header sesi `Authorization: Bearer <token>`.

| Endpoint | Method | Kegunaan |
| --- | --- | --- |
| `/api/register` | `POST` | Membuat akun mahasiswa. |
| `/api/login` | `POST` | Login dan memperoleh token sesi. |
| `/api/logout` | `POST` | Mengakhiri sesi aktif. |
| `/api/profile` | `GET`, `PUT` | Membaca atau menyimpan profil/periode awal mahasiswa. |
| `/api/periods` | `GET`, `POST`, `DELETE` | Mengelola periode mahasiswa; `DELETE` membutuhkan `user_id` dan `period_id`. |
| `/api/logs` | `GET`, `POST`, `PUT`, `DELETE` | Membaca dan mengelola aktivitas harian. |
| `/api/weekly-summary` | `GET`, `POST`, `PUT` | Membaca atau menyimpan kesimpulan mingguan. |
| `/api/staff?role=dosen` | `GET` | Mengambil pilihan dosen pembimbing. |
| `/api/role-data` | `GET` | Mengambil daftar mahasiswa sesuai role dan mapping akun. |
| `/api/reviews` | `GET`, `POST` | Membaca atau menyimpan penilaian mingguan. |
| `/api/final-review` | `GET`, `POST` | Membaca atau menyimpan nilai akhir sesi. |
| `/api/mapping` | `PUT` | Memperbarui mapping dosen oleh koordinator. |

Backend memeriksa role dan mapping untuk membatasi data mahasiswa yang dapat dibaca/diubah oleh mahasiswa, dosen, dan koordinator.

## Pengujian dan build

Dari root repository:

```powershell
Set-Location backend
go test ./...
```

Di terminal lain:

```powershell
Set-Location frontend
npm run lint
npm run build
```

Untuk menjalankan frontend hasil build:

```powershell
Set-Location frontend
npm run start
```

## Catatan keamanan dan batasan

- Akun dosen dan koordinator pada tabel di atas adalah kredensial demo lokal. Jangan gunakan password tersebut untuk deployment.
- Implementasi login saat ini menyimpan password langsung di SQLite dan token sesi di browser. Sebelum aplikasi digunakan di lingkungan nyata, tambahkan hashing password, pengelolaan rahasia, HTTPS, kebijakan sesi yang sesuai, dan peninjauan keamanan.
- CORS backend saat ini mengizinkan `http://localhost:3000`; sesuaikan konfigurasi untuk domain deployment.
- PIC belum mempunyai akun dan proses verifikasi/approval. Perusahaan dan nama PIC hanya menjadi data identitas periode/log.
