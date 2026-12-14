Software Requirements Specification (SRS)
IT Purchase Request Management System
Draft v1.0
For Review
9 Desember 2026

Dokumen ini merupakan rancangan awal kebutuhan sistem IT Purchase Request berdasarkan proses bisnis yang sudah kita sepakati.

Tujuan utamanya adalah mendigitalisasi proses pengajuan kebutuhan pengadaan perangkat IT, mulai dari identifikasi kebutuhan, pembuatan dokumen pengajuan, pencetakan, persetujuan manager, sampai dokumen diserahkan ke Purchasing.

Sistem ini tidak dimaksudkan untuk menggantikan sistem Purchasing perusahaan.

1. Project Overview
   1.1 Latar Belakang
   Proses pengajuan kebutuhan perangkat IT sering kali dilakukan secara manual menggunakan Microsoft Excel, kemudian dicetak untuk mendapatkan tanda tangan manager sebelum diserahkan kepada bagian Purchasing.

Proses tersebut memiliki beberapa potensi kendala:

- Data pengajuan tersebar di berbagai file Excel.
- Riwayat pengajuan sulit ditelusuri.
- Format dokumen bisa berbeda-beda.
- Sulit mengetahui status persetujuan pengajuan.
- Dokumentasi kebutuhan pengadaan kurang terpusat.
  Oleh karena itu, diperlukan aplikasi internal untuk mengelola seluruh pengajuan dalam satu tempat.
  1.2 Tujuan Sistem

1. Mempermudah pencatatan kebutuhan pengadaan perangkat IT.
2. Mengelola banyak item barang dalam satu dokumen PR.
3. Menghasilkan dokumen Excel yang siap dicetak.
4. Memudahkan dokumentasi persetujuan manager.
5. Menyediakan riwayat dan status setiap pengajuan.
6. Memudahkan pencarian dokumen PR sebelumnya.
   1.3 Scope Sistem
   In Scope

- Identifikasi kebutuhan perangkat IT.
- Pembuatan Purchase Request.
- Multiple items dalam satu PR.
- Pengisian spesifikasi barang.
- Pengisian informasi pengguna barang.
- Keterangan atau justifikasi pengadaan.
- Rincian harga opsional.
- Generate dokumen Excel.
- Print dokumen.
- Pencatatan persetujuan manager.
- Tracking status PR.
- Dokumentasi pengajuan.

  Out of Scope

- Vendor management.
- Purchase Order (PO).
- Pembayaran dan invoice.
- Penerimaan barang.
- Manajemen stok gudang.
- Pengelolaan anggaran perusahaan.
- Proses negosiasi Purchasing.

2. User Roles & Permissions
   Sistem memiliki tiga role utama.
   Role Tanggung jawab
   Administrator Mengelola akun, konfigurasi, dan data sistem
   IT Staff / Requester Mengidentifikasi kebutuhan dan membuat PR
   Manager / Approver Memeriksa dan menyetujui pengajuan

Purchasing merupakan pihak penerima dokumen, bukan pengguna wajib aplikasi pada versi pertama.
2.1 Permission Matrix
Fitur Admin IT Staff Manager
Dashboard ✓ ✓ ✓
Membuat PR ✓ ✓ -
Edit Draft ✓ ✓ -
Submit PR ✓ ✓ -
Melihat PR ✓ ✓ ✓
Export Excel ✓ ✓ ✓
Print PR ✓ ✓ ✓
Approval ✓\* - ✓
Mengelola User ✓ - -

Admin dapat melakukan approval hanya jika memang diberi kewenangan khusus. Secara default, approval dilakukan oleh Manager. 3. Functional Requirements
FR-001 — Authentication
Sistem harus menyediakan autentikasi pengguna.

Persyaratan:

- Login menggunakan email atau username dan password.
- Password disimpan dalam bentuk hash.
- Pengguna memiliki role.
- Pengguna dapat logout.
- Pengguna yang tidak terautentikasi tidak dapat mengakses halaman internal.
  FR-002 — Purchase Request Management
  Pengguna IT dapat membuat pengajuan baru.

Informasi dokumen:
Field Required
PR Number Otomatis
Request Date Ya
Requester Otomatis dari akun
Department Ya
General Notes Tidak
Status Otomatis

Format nomor PR yang disarankan:

PR-IT-2026-0001

Nomor PR harus unik dan tidak berubah ketika dokumen diedit.
FR-003 — Purchase Request Items
Satu PR dapat memiliki banyak item barang.

Setiap item memiliki atribut berikut:
Field Required Keterangan
Item Name Ya Nama barang
Type / Specification Ya Detail spesifikasi barang
User Ya Pengguna atau penerima barang
Description Ya Alasan atau kebutuhan pengadaan
Price Details Tidak Rincian harga jika tersedia

Contoh data:
Nama Barang Spesifikasi User
Laptop Intel i5, RAM 16GB, SSD 512GB Staff Finance
RAM DDR4 16GB 3200MHz Staff Accounting
Access Point Wi-Fi 6, Dual Band IT Department

Ketentuan:

- Minimal satu item dalam satu PR.
- Pengguna dapat menambahkan item.
- Pengguna dapat menghapus item selama masih Draft.
- Setiap item menjadi bagian dari satu dokumen PR.
- Rincian harga bersifat opsional.
- Tidak ada kewajiban menghitung total harga.
  FR-004 — Document Generator
  Sistem harus mampu menghasilkan dokumen Excel berdasarkan data PR.

Dokumen setidaknya memuat:

1. Nama perusahaan.
2. Judul Purchase Request.
3. Nomor PR.
4. Tanggal pengajuan.
5. Nama pengaju.
6. Departemen.
7. Tabel daftar barang.
8. Rincian harga apabila tersedia.
9. Keterangan pengajuan.
10. Kolom tanda tangan pengaju dan manager.
    Ketentuan:

- Format Excel harus konsisten.
- Dokumen dapat dicetak pada ukuran kertas A4.
- Data harus mengikuti informasi PR yang tersimpan.
- Pengguna dapat mengunduh dokumen Excel.
- Pengguna dapat mencetak dokumen.
  FR-005 — Manager Approval
  Manager dapat melihat daftar PR yang menunggu persetujuan.

Manager memiliki tindakan:

- Approve.
- Reject.
  Jika Reject, manager wajib memberikan alasan.

Sistem menyimpan:

- ID Manager.
- Status approval.
- Tanggal keputusan.
- Catatan approval atau rejection.
  Persetujuan dalam aplikasi merupakan pencatatan keputusan, bukan pengganti tanda tangan fisik.
  FR-006 — PR Tracking
  Setiap pengajuan memiliki status yang dapat dipantau.
  Status Lifecycle

1. Draft

   PR sedang dibuat atau diedit.

2. Submitted

   PR telah diajukan oleh IT Staff.

3. Waiting Manager Approval

   Menunggu pemeriksaan dan tanda tangan manager.

4. Approved

   Manager menyetujui pengajuan.

5. Submitted to Purchasing

   Dokumen yang sudah disetujui telah diserahkan ke Purchasing.

Rejected
Status alternatif jika manager menolak pengajuan.

Catatan: status Submitted to Purchasing dicatat oleh IT Staff sebagai konfirmasi bahwa dokumen sudah diserahkan. Sistem tidak perlu terintegrasi dengan Purchasing.
FR-007 — History & Audit Trail
Sistem harus mencatat aktivitas penting:

- Pembuatan PR.
- Perubahan data PR.
- Submit PR.
- Approval.
- Rejection.
- Pengunduhan dokumen.
- Konfirmasi penyerahan ke Purchasing.
  Riwayat approval dan perubahan status tidak boleh hilang ketika data PR diperbarui.

4. Business Rules
   ID Business Rule
   BR-001 Setiap PR memiliki nomor unik
   BR-002 Satu PR dapat memiliki banyak item
   BR-003 Satu PR minimal memiliki satu item
   BR-004 Rincian harga tidak wajib
   BR-005 PR hanya dapat diedit ketika Draft
   BR-006 PR yang sudah disubmit tidak dapat diedit langsung
   BR-007 Manager wajib memberikan alasan ketika menolak
   BR-008 PR yang sudah Approved dapat dikonfirmasi penyerahannya ke Purchasing
   BR-009 Setiap perubahan status harus dicatat
   BR-010 PR yang sudah diserahkan ke Purchasing tidak dapat diubah

5. Non-Functional Requirements
   Kategori Requirement
   Security Password hashing dan role-based access
   Performance Halaman utama responsif dan ringan
   Availability Aplikasi dapat diakses melalui jaringan perusahaan
   Data Integrity Relasi dan konsistensi data terjaga
   Usability Form mudah digunakan oleh IT Staff
   Maintainability Backend menggunakan struktur modular
   Backup Database memiliki mekanisme backup
   Export Excel memiliki format konsisten dan siap cetak
