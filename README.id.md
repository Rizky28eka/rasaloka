<div align="right">

[English](README.md) · **Bahasa Indonesia**

</div>

# Rasaloka: operasional katering dari penawaran sampai pengantaran

[![Flutter](https://img.shields.io/badge/Flutter-02569B?style=flat-square&logo=flutter&logoColor=white)](#tech-stack)
[![SQLite](https://img.shields.io/badge/SQLite-003B57?style=flat-square&logo=sqlite&logoColor=white)](#tech-stack)
[![SvelteKit](https://img.shields.io/badge/SvelteKit-FF3E00?style=flat-square&logo=svelte&logoColor=white)](#tech-stack)
[![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)](#tech-stack)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?style=flat-square&logo=postgresql&logoColor=white)](#tech-stack)

Rasaloka menjalankan usaha katering dari penawaran pertama sampai pembayaran terakhir. Pelanggan memilih paket dan waktu antar di halaman web yang ringan; katering mendapat penawaran, jadwal uang muka, rencana produksi yang sudah dicek kapasitasnya, daftar belanja gabungan, dan rute pengantaran. Staf dan kurir memakai aplikasi native yang tetap jalan saat sinyal buruk. Sistem merencanakan mundur dari jam antar, sehingga dapur tidak pernah dijanjikan lebih dari yang sanggup diproduksi.

**Bentuk produk:** API Go, aplikasi Flutter untuk staf dan kurir (dengan penyimpanan lokal), dan halaman SvelteKit untuk pelanggan, dibuka dari tautan WhatsApp.

## Daftar isi

- [Latar belakang](#latar-belakang)
- [Peran dan hak akses](#peran-dan-hak-akses)
- [Fitur](#fitur)
- [Manfaat](#manfaat)
- [Referensi desain](#referensi-desain)
- [Arsitektur](#arsitektur)
- [Tech stack](#tech-stack)
- [Model data](#model-data)
- [Alur utama](#alur-utama)
- [Keamanan dan keandalan](#keamanan-dan-keandalan)
- [Pengujian](#pengujian)
- [Fase pengembangan](#fase-pengembangan)
- [Penyesuaian](#penyesuaian)
- [Status](#status)
- [Memulai](#memulai)
- [Penulis](#penulis)

## Latar belakang

Pesanan katering besar dan terjadwal, tetapi dijalankan lewat chat. Kapasitas dapur tidak terlihat, sehingga Sabtu yang padat diterima tiga kali lipat. Uang muka dan pelunasan terlewat, bahan dibeli kelebihan atau kekurangan, dan kurir berkeliling tanpa rute yang efisien. Perubahan ("tambah 20 boks") disepakati lewat pesan lalu terlupa oleh dapur.

Pesanan acara bisa direncanakan mundur dari jam antar. Dengan kapasitas, produksi, belanja, dan rute dalam satu sistem, usaha kecil bisa menerima lebih banyak pesanan tanpa kewalahan dan dengan margin yang terukur.

## Peran dan hak akses

Satu pemesan per instalasi, bukan multi-tenant. Peran adalah kontrol akses di dalam satu usaha katering dan ditegakkan di server. Menyembunyikan menu di aplikasi tidak pernah menjadi kontrolnya.

| Peran | Siapa | Boleh | Tidak boleh |
| --- | --- | --- | --- |
| **Pemilik** | Pemilik usaha | Semuanya: harga, resep dan biaya, margin, aturan kapasitas, kebijakan pembatalan, pengguna, penghapusan piutang, refund di atas batas, laporan, cadangan, pengaturan | Menghapus log audit |
| **Admin** | Meja pesanan | Mengelola menu dan paket, menulis dan merevisi penawaran, menerima pesanan, menggeser kalender kapasitas dalam batas pemilik, menangani daftar tunggu, menugaskan kurir, berbicara dengan pelanggan | Melihat biaya bahan dan margin, mengubah kebijakan, menerbitkan refund, mengelola pengguna |
| **Keuangan** | Pembukuan atau mitra pemilik | Mencatat dan memverifikasi pembayaran, menerbitkan faktur, menjalankan penagihan, menyetujui refund sesuai kebijakan, melihat pendapatan dan umur piutang | Mengubah menu, resep, atau kapasitas, mengubah rencana produksi |
| **Juru masak** | Staf dapur | Melihat rencana produksi dan label untuk hari yang ditugaskan, menandai item siap dan terkemas, mencatat stok terpakai dan sisa buangan | Melihat harga, pembayaran, atau kontak pelanggan di luar yang dibutuhkan label |
| **Kurir** | Staf pengantaran | Melihat rute dan perhentian sendiri, mengubah status perhentian, mengambil bukti terima, melaporkan antar gagal | Melihat rute kurir lain, harga, pembayaran, atau riwayat lengkap pelanggan |
| **Pelanggan** (tanpa login, tautan dengan token bertanda tangan) | Pemesan | Melihat menu, menyusun pesanan, menerima penawaran, membayar, meminta perubahan, mengikuti status antar | Melihat pesanan pelanggan lain atau data internal apa pun |

Tindakan sensitif (penggantian harga, penggantian kapasitas, refund, penghapusan piutang, perubahan pesanan setelah produksi dimulai, pembatalan di luar kebijakan) memerlukan persetujuan pemilik dan masuk log audit dengan siapa, apa, mengapa, dan kapan.

## Fitur

**Katalog dan harga**
- Menu dengan varian, foto, label alergen dan halal, serta ketersediaan musiman; item bisa disembunyikan tanpa kehilangan riwayatnya.
- Paket modular: pelanggan memilih hidangan per kategori dengan jumlah minimum dan maksimum; harga paket mengikuti pilihan yang punya biaya tambahan.
- Harga bertingkat menurut jumlah porsi, biaya tambahan (peralatan saji, pelayan, sewa), dan pajak opsional; setiap baris harga ditampilkan terpisah di penawaran.
- Aturan harga khusus per jenis acara dan per pelanggan korporat; bila dua aturan cocok, yang paling spesifik menang dan penawaran menyebut aturan yang dipakai.
- Jumlah pesanan minimum per menu dan per paket, dengan pesan jelas saat pelanggan di bawahnya.

**Penawaran dan pesanan**
- Penawaran dengan masa berlaku dan revisi bernomor; penawaran yang diterima menjadi pesanan, dan penawaran kedaluwarsa tidak bisa diterima tanpa pengecekan ulang kapasitas dan harga.
- Kalender kapasitas per hari dan per jenis produksi (misalnya nasi kotak dan prasmanan punya kapasitas terpisah), dengan batas porsi harian dan batas jumlah hidangan panas yang berbeda.
- Waktu tunggu dinamis: makin besar jumlah porsi, makin panjang waktu tunggunya, sehingga pesanan 500 porsi untuk besok ditolak dengan tanggal paling awal yang mungkin ditampilkan.
- Kapasitas ditahan sebentar saat penawaran dikirim dan dikukuhkan saat uang muka masuk; tahanan yang tidak dibayar dilepas otomatis dan pesanan berikutnya di daftar tunggu ditawari slotnya.
- Daftar tunggu otomatis saat kapasitas penuh, berurutan menurut waktu permintaan, dengan batas waktu pada tiap tawaran.
- Perubahan pesanan sampai batas waktu sebelum acara, dengan selisih harga dan tagihan dihitung ulang; setelah batas hanya pemilik yang bisa menyetujui perubahan, dan perubahan yang melebihi kapasitas bebas ditolak.
- Pesanan berulang (misalnya katering kantor mingguan) yang membuat pesanan anak bertanggal dan menghormati kapasitas setiap kali, serta faktur bulanan untuk pelanggan korporat.
- Toleransi jumlah tamu: pelanggan boleh menurunkan jumlah akhir dengan persentase terbatas sampai batas waktu tanpa penalti.

**Pembayaran dan piutang**
- Uang muka berupa persentase per jenis acara dan jadwal cicilan; pesanan baru terkonfirmasi saat uang muka terverifikasi.
- Faktur PDF bernomor; rekonsiliasi dengan notifikasi pembayaran yang terverifikasi dan idempoten, serta bukti transfer manual yang dikonfirmasi keuangan.
- Pembayaran sebagian, kelebihan bayar disimpan sebagai saldo pelanggan, dan antrean pembayaran yang tidak cocok.
- Refund bertingkat menurut kebijakan pembatalan (misalnya penuh, separuh, atau tidak sama sekali tergantung jumlah hari sebelum acara), dihitung sistem dan disetujui keuangan.
- Umur piutang dan pengingat penagihan bertahap lewat adaptor WhatsApp, dengan manusia menyetujui pengingat pertama untuk pelanggan baru.

**Dapur dan bahan**
- Rencana produksi yang dijadwalkan mundur dari jam antar, dengan langkah persiapan, memasak, pendinginan, dan pengemasan beserta durasinya.
- Daftar belanja yang menggabungkan kebutuhan lintas pesanan dan hari, dengan konversi satuan dan hari beli yang menghormati waktu tunggu tiap pemasok.
- Resep dengan faktor hasil dan susut; estimasi biaya bahan dan margin per pesanan, hanya terlihat oleh pemilik.
- Stok, pemasok, dan pembelian dengan jumlah diterima dibandingkan jumlah dipesan; kekurangan menyorot pesanan yang terdampak.
- Label kemasan cetak (nama pesanan, hidangan, alergen, catatan pemanasan) dan daftar periksa pengemasan per pesanan.
- Catatan substitusi saat bahan diganti, agar label alergen tetap benar.

**Pengantaran**
- Pengelompokan pesanan per zona dan jendela waktu, dengan ongkos kirim per zona.
- Urutan rute efisien dari jarak jalan sebenarnya, dan perkiraan tiba per perhentian; perhentian yang akan tiba melewati jendelanya ditandai sebelum berangkat.
- Penugasan kurir, status per perhentian, dan bukti terima (foto, nama, dan tanda tangan).
- Alur antar gagal: telepon pelanggan, tunggu, jadwalkan ulang, atau bawa kembali makanan, dengan setiap hasil dicatat dan biayanya dibebankan.
- Aplikasi kurir mencatat bukti terima dan perubahan status tanpa sinyal, lalu menyinkronkan; konflik dengan status server yang lebih baru ditandai, bukan ditimpa.
- Halaman pelacakan pelanggan menampilkan status (disiapkan, dikemas, di jalan, terkirim) tanpa membuka nomor telepon kurir.

**Pelanggan dan laporan**
- Riwayat, preferensi, catatan diet, segmentasi, ulasan setelah pengantaran, dan kupon.
- Laporan: pendapatan, margin, menu terlaris, pemakaian kapasitas, umur piutang, pembatalan menurut alasan, dan perkiraan pesanan dari kalender dan pesanan berulang.

**Administrasi**
- Templat pesan dan catatan setiap pesan terkirim; templat tidak bisa dikirim dengan placeholder yang belum terisi.
- Log audit yang tidak bisa diubah, disaring per pengguna, tindakan, dan tanggal; cadangan harian terenkripsi dengan pemulihan yang terdokumentasi.

## Manfaat

**Bagi katering:** kapasitas terkendali, kas terpantau, belanja akurat, dan margin per pesanan terlihat.

**Bagi pelanggan:** harga dan tanggal pasti di depan, perubahan mudah dengan aturan jelas, dan status antar yang terang.

## Referensi desain

Acuan gaya, bukan salinan. Gambar ada di `../../refrensi-design/`.

- `web/dashboard/dashboard-flowpilot-shipment-tracking.png`: sidebar kiri berkelompok, tiga kartu angka di atas (satu angka merah "perlu tindakan"), daftar pengiriman dengan lencana status (In transit, Actions needed) dan garis kemajuan rute, serta peta di kanan dengan kartu detail per pengiriman. Aksen kuning dan hitam di latar abu hangat. Dipakai pada papan pengiriman dan pengantaran: daftar pesanan antar dengan status, kemajuan, dan tombol aksi.
- `mobile/mobile-barbershop-booking.png`: satu aksen oranye, kartu unggulan besar, ikon kategori bulat, kartu layanan dengan tombol tambah, dan layar detail dengan pemilih tanggal dan jam, tombol pemesanan lebar di bawah, serta bilah tab bawah lima menu. Dipakai di aplikasi pelanggan untuk memilih paket dan waktu antar lalu memesan.

## Arsitektur

```mermaid
flowchart LR
    A["Flutter<br/>staf, kurir"] --> C["API Go"]
    B["SvelteKit<br/>pelanggan"] --> C
    C --> D[("PostgreSQL")]
    C --> E["Job River"] --> F["Adaptor WhatsApp, pembayaran"]
    C --> G["MinIO<br/>foto"]
    C --> H["OSRM<br/>rute"]
```

## Tech stack

Staf dan kurir bekerja bergerak dengan sinyal tidak menentu, sehingga butuh aplikasi native yang bisa menyimpan data sementara. Pelanggan hanya sesekali memesan, jadi halaman web ringan sudah cukup. Backend butuh transaksi yang andal dan job terjadwal.

| Lapisan | Teknologi | Alasan |
| --- | --- | --- |
| Aplikasi staf dan kurir | Flutter (Android) dengan SQLite lokal | Kurir mencatat bukti terima tanpa sinyal, lalu sinkron. |
| Halaman pesan pelanggan | SvelteKit | Ringan dan cepat dibuka dari tautan WhatsApp di jaringan lambat. |
| Backend | Go (chi) sebagai monolit modular | Hemat di VPS kecil dan sederhana dioperasikan. |
| Database | PostgreSQL, satu database per pemesan | Kunci baris untuk kapasitas, transaksi, dan agregasi laporan. Bukan multi-tenant. |
| Job terjadwal | River (antrean berbasis PostgreSQL) | Pengingat, penagihan, dan kedaluwarsa tahanan kapasitas tanpa Redis. |
| Rute | OSRM (mesin rute sumber terbuka) di server sendiri | Jarak jalan sebenarnya tanpa biaya per permintaan. |
| Berkas | MinIO (kompatibel S3) | Foto menu dan bukti terima. |
| Integrasi | WhatsApp dan pembayaran lewat adaptor | Bisa dimatikan lewat konfigurasi. |

## Model data

Pelanggan, Menu, Varian, Paket, KategoriPaket, AturanHarga, Penawaran, RevisiPenawaran, Pesanan, ItemPesanan, PerubahanPesanan, Pembayaran, Cicilan, Faktur, Refund, SlotKapasitas, TahananKapasitas, AntrianTunggu, RencanaProduksi, LangkahProduksi, Resep, Bahan, Pemasok, Pembelian, Pengantaran, Rute, Perhentian, Kurir, BuktiTerima, TemplatPesan, LogPesan, OperasiSinkron, LogAudit.

## Alur utama

- **Pesanan:** penawaran, diterima, menunggu uang muka, terkonfirmasi, produksi, terkemas, terkirim, selesai, lunas. Setiap perubahan status masuk log audit.
- **Tahanan kapasitas:** penawaran terkirim, slot ditahan, uang muka terverifikasi (terkukuhkan) atau tahanan kedaluwarsa (dilepas, daftar tunggu ditawari slot).
- **Pembatalan:** diminta, kebijakan dihitung, refund disetujui keuangan, dibayar; slot dilepas.
- **Antar gagal:** perhentian gagal, kurir menelepon, lalu dijadwalkan ulang (perhentian baru) atau dikembalikan (biaya dicatat).
- **Sinkron kurir:** operasi lokal, antre, terkirim, diakui; unggahan ganda diabaikan lewat kunci idempotensinya.
- **Pesanan berulang:** jadwal membuat pesanan anak lebih awal; anak yang tidak mendapat kapasitas ditandai untuk admin, bukan dilewati diam-diam.

## Keamanan dan keandalan

- Hak akses per peran diperiksa di server untuk setiap permintaan; data pribadi pelanggan seminimal mungkin, dan tautan pelanggan membawa token bertanda tangan yang kedaluwarsa.
- Notifikasi pembayaran diverifikasi tanda tangannya dan idempoten; uang disimpan sebagai bilangan bulat rupiah.
- Kapasitas diklaim dengan kunci baris, sehingga dua permintaan untuk slot terakhir tidak bisa sama-sama berhasil.
- Pembatasan laju pada halaman publik dan endpoint token.
- Foto dan tanda tangan bukti terima disimpan di penyimpanan objek dengan akses privat dan URL berumur pendek.
- Cadangan harian PostgreSQL terenkripsi, dengan uji pemulihan berkala.

## Pengujian

- Tes unit perhitungan harga (tingkat, paket, aturan, pajak) serta aturan kapasitas dan waktu tunggu.
- Tes berbasis properti untuk penjadwalan mundur: setiap langkah rencana selesai sebelum langkah turunannya mulai dan sebelum jam antar.
- Tes konkurensi untuk slot kapasitas terakhir dan untuk dua kurir yang menyinkronkan perhentian yang sama.
- Alur dari penawaran sampai lunas, termasuk pembatalan di tiap tingkat refund dan tahanan kedaluwarsa dengan daftar tunggu.
- Tes webhook untuk notifikasi pembayaran ganda dan palsu.
- Sinkron luring aplikasi kurir, dengan status server yang berbenturan.
- Tes hak akses setiap peran terhadap setiap endpoint sensitif.

## Fase pengembangan

1. Katalog, pemesanan, dan uang muka.
2. Produksi dan daftar belanja.
3. Pengantaran, rute, dan aplikasi kurir.
4. Penawaran korporat, faktur bulanan, dan laporan lanjutan.

## Penyesuaian

Nama usaha, logo, warna, menu, paket, harga bertingkat, kapasitas, aturan waktu tunggu, zona dan ongkos, kebijakan pembatalan, persentase uang muka, dan templat pesan, lewat konfigurasi. Satu pemesan per instalasi, bukan multi-tenant.

## Status

Kerangka proyek sudah terpasang dan teruji: API Go (`backend/`, dengan router chi, endpoint kesehatan, dan konfigurasi), aplikasi Flutter (`app/`), dan halaman SvelteKit (`web/`), semuanya dengan tes awal yang lulus dan CI. River, skema database, sinkron SQLite, OSRM, dan MinIO belum disambungkan, dan belum ada satu pun fitur di atas yang diimplementasikan. APK Android belum dibangun karena Android SDK tidak tersedia saat kerangka dibuat.

## Memulai

### Prasyarat

- Go 1.27+
- Node.js 24+ dan npm
- Flutter 3.44+ (stable)
- PostgreSQL 17+ (belum dibutuhkan kerangka)

### 1. Backend (API)

```bash
cd backend
go vet ./...
go test ./...
go run ./cmd/server          # http://localhost:8080  (cek kesehatan: /healthz)
```

Konfigurasi dibaca dari variabel lingkungan; lihat `.env.example`.

### 2. Halaman pelanggan

```bash
cd web
npm install
npm run dev                  # http://localhost:5173
```

### 3. Aplikasi staf dan kurir

```bash
cd app
flutter pub get
flutter run                  # butuh perangkat Android atau emulator yang terhubung
```

### Tes

```bash
cd backend && go vet ./... && go test ./...
cd web && npm run check && npm test && npm run build
cd app && flutter analyze && flutter test
```

### Penerapan

Kontainerisasi dibuat manual di VPS dan bukan bagian repositori ini.

## Penulis

**Rizky Eka Haryadi**  
[GitHub](https://github.com/Rizky28eka) · [LinkedIn](https://www.linkedin.com/in/rizky28eka/) · [Portfolio](https://heyeka.io)
