# 🧕 Sistem Pemesanan Hijab

## 📌 Deskripsi
Sistem Pemesanan Hijab merupakan aplikasi sederhana berbasis bahasa pemrograman Go (Golang) yang dibuat untuk membantu proses pengelolaan produk hijab dan pemesanan oleh pelanggan.

Aplikasi ini dibuat sebagai proyek mata kuliah **Pemrograman Berorientasi Objek**.

## 🎯 Tujuan
- Mempermudah pengelolaan data produk hijab.
- Mengelola informasi pelanggan.
- Memproses transaksi pemesanan hijab.
- Menghitung total pembayaran.
- Mengelola stok produk secara otomatis.

## ⚙️ Fitur Aplikasi
1. **Manajemen Produk**
   - Menambahkan produk hijab.
   - Menampilkan informasi produk.
   - Mengelola stok produk.
   - Menghitung harga produk.

2. **Manajemen Pelanggan**
   - Menambahkan data pelanggan.
   - Menampilkan informasi pelanggan.

3. **Transaksi Pemesanan**
   - Membuat transaksi pemesanan.
   - Menghitung total harga berdasarkan jumlah pesanan.
   - Mengurangi stok produk secara otomatis.
   - Memproses pembayaran.

## 🛠️ Teknologi yang Digunakan
- Bahasa Pemrograman: Go (Golang)
- Code Editor: Visual Studio Code
- Version Control: Git
- Repository: GitHub

## 📂 Struktur Folder
```text
sistem-pemesanan-hijab/
│
├── hijab/
│   ├── hijab.go
│   ├── pelanggan.go
│   ├── produk.go
│   ├── transaksi.go
│   ├── hijab_test.go
│   └── varian.go
│
├── main.go
├── go.mod
├── compose.yaml
└── README.md
```

## 🚀 Cara Menjalankan Program

1. Pastikan Go sudah terinstal di komputer.
2. Buka folder proyek menggunakan Visual Studio Code.
3. Buka terminal pada folder proyek.
4. Jalankan perintah berikut:

```bash
go run .
```

## 🧪 Menjalankan Pengujian

Untuk menjalankan pengujian program, gunakan perintah:

```bash
go test ./...
```

## 📚 Tugas Pertemuan 2 – Embedding Struct

Pada tugas pertemuan 2, dilakukan pengembangan sistem dengan menerapkan embedding struct pada bahasa pemrograman Go.

### 1. Dua Varian Produk

**HijabInstan**
- Menggunakan embedding struct `Produk`.
- Memiliki field tambahan `ModelInstan` dan `Bahan`.

**HijabSegiEmpat**
- Awalnya menggunakan embedding struct `Produk`.
- Memiliki field tambahan `JenisBahan` dan `Motif`.

### 2. Mengubah Embedding Menjadi Field Biasa

Varian `HijabSegiEmpat` kemudian diubah dari embedding menjadi field biasa.

Sebelum diubah:

```go
type HijabSegiEmpat struct {
    Produk
    JenisBahan string
    Motif      string
}
```

Sesudah diubah:

```go
type HijabSegiEmpat struct {
    Produk     Produk
    JenisBahan string
    Motif      string
}
```

### 3. Perubahan Akses Field

Setelah menggunakan field biasa, field milik `Produk` harus diakses melalui nama field `Produk`.

Contoh:

Sebelum:
```go
hijabSegiEmpat.Nama
```

Sesudah:
```go
hijabSegiEmpat.Produk.Nama
```

Dengan demikian, embedding memungkinkan akses field dari struct utama secara langsung, sedangkan field biasa membutuhkan penulisan nama field secara eksplisit.

## 👩‍💻 Pengembang
**Nama:** Zahra Maida

**Mata Kuliah:** Pemrograman Berorientasi Objek

**Proyek:** Sistem Pemesanan Hijab

---


*Dibuat sebagai proyek pembelajaran Pemrograman Berorientasi Objek menggunakan bahasa Go (Golang).* 

