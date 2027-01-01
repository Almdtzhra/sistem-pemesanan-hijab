
package main

import (
    "fmt"
    "sistem-pemesanan-hijab/hijab"
)

func main() {
    sistem := hijab.SistemPemesanan{}

    // Menambahkan produk hijab
    produk1 := hijab.BuatProduk(1, "Hijab Pashmina", "Hitam", "All Size", 35000, 20)
    produk2 := hijab.BuatProduk(2, "Hijab Segi Empat", "Cream", "All Size", 25000, 15)
    produk3 := hijab.BuatProduk(3, "Hijab Bergo", "Mocca", "All Size", 40000, 10)

    sistem.TambahProduk(produk1)
    sistem.TambahProduk(produk2)
    sistem.TambahProduk(produk3)


    // Membuat varian hijab instan
    hijabInstan := hijab.HijabInstan{
        Produk: hijab.BuatProduk(4, "Hijab Instan", "Hitam", "All Size", 45000, 12),
        ModelInstan: "Bergo",
        Bahan: "Jersey",
    }

    // Membuat varian hijab segi empat
    hijabSegiEmpat := hijab.HijabSegiEmpat{
        Produk: hijab.BuatProduk(5, "Hijab Segi Empat Premium", "Cream", "All Size", 30000, 18),
        JenisBahan: "Voal",
        Motif: "Polos",
    }

    fmt.Println("\nVARIAN HIJAB")
    fmt.Println("Nama:", hijabInstan.Nama)
    fmt.Println("Model:", hijabInstan.ModelInstan)
    fmt.Println("Bahan:", hijabInstan.Bahan)

    fmt.Println("Nama:", hijabSegiEmpat.Produk.Nama)
    fmt.Println("Jenis Bahan:", hijabSegiEmpat.JenisBahan)
    fmt.Println("Motif:", hijabSegiEmpat.Motif)


    // Menambahkan pelanggan
    pelanggan := hijab.BuatPelanggan(1, "Zahra", "Bekasi", "08123456789")
    sistem.TambahPelanggan(pelanggan)

    fmt.Println("================================")
    fmt.Println("   SISTEM PEMESANAN HIJAB")
    fmt.Println("================================")

    fmt.Println("\nDAFTAR PRODUK HIJAB")

    for _, p := range sistem.DaftarProduk {
        fmt.Println("-------------------------------")
        fmt.Println("ID       :", p.ID)
        fmt.Println("Nama     :", p.Nama)
        fmt.Println("Warna    :", p.Warna)
        fmt.Println("Ukuran   :", p.Ukuran)
        fmt.Println("Harga    : Rp", p.Harga)
        fmt.Println("Stok     :", p.Stok)
    }

    fmt.Println("\nDATA PELANGGAN")
    fmt.Println(pelanggan.TampilkanInfo())

    // Melakukan pemesanan
    fmt.Println("\nPROSES PEMESANAN")

    transaksi, err := sistem.PesanProduk(1, 1, 1, 2)

    if err != nil {
        fmt.Println("Pemesanan gagal:", err)
        return
    }

    fmt.Println("Pemesanan berhasil!")
    fmt.Println(transaksi.TampilkanTransaksi())

    // Melakukan pembayaran
    fmt.Println("\nPROSES PEMBAYARAN")

    if sistem.BayarTransaksi(1) {
        fmt.Println("Pembayaran berhasil!")
        fmt.Println("Status: Lunas")
    }

    fmt.Println("\n================================")
    fmt.Println("   TERIMA KASIH TELAH MEMESAN")
    fmt.Println("================================")
}
