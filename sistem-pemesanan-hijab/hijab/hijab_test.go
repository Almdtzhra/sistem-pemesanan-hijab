
package hijab

import "testing"

func TestBuatProduk(t *testing.T) {
    produk := BuatProduk(1, "Hijab Pashmina", "Hitam", "All Size", 35000, 10)

    if produk.Nama != "Hijab Pashmina" {
        t.Errorf("Nama produk tidak sesuai")
    }

    if produk.Harga != 35000 {
        t.Errorf("Harga produk tidak sesuai")
    }
}

func TestKurangiStok(t *testing.T) {
    produk := BuatProduk(1, "Hijab Segi Empat", "Cream", "All Size", 25000, 10)

    berhasil := produk.KurangiStok(2)

    if !berhasil {
        t.Errorf("Pengurangan stok gagal")
    }

    if produk.Stok != 8 {
        t.Errorf("Stok seharusnya 8")
    }
}

func TestPesanProduk(t *testing.T) {
    sistem := SistemPemesanan{}

    pelanggan := BuatPelanggan(1, "Zahra", "Bekasi", "08123456789")
    produk := BuatProduk(1, "Hijab Pashmina", "Hitam", "All Size", 35000, 10)

    sistem.TambahPelanggan(pelanggan)
    sistem.TambahProduk(produk)

    transaksi, err := sistem.PesanProduk(1, 1, 1, 2)

    if err != nil {
        t.Fatalf("Transaksi gagal: %v", err)
    }

    if transaksi.TotalHarga != 70000 {
        t.Errorf("Total harga seharusnya 70000")
    }

    if sistem.DaftarProduk[0].Stok != 8 {
        t.Errorf("Stok produk seharusnya 8")
    }
}

func TestBayarTransaksi(t *testing.T) {
    sistem := SistemPemesanan{}

    pelanggan := BuatPelanggan(1, "Zahra", "Bekasi", "08123456789")
    produk := BuatProduk(1, "Hijab Pashmina", "Hitam", "All Size", 35000, 10)

    sistem.TambahPelanggan(pelanggan)
    sistem.TambahProduk(produk)

    _, err := sistem.PesanProduk(1, 1, 1, 1)

    if err != nil {
        t.Fatal(err)
    }

    berhasil := sistem.BayarTransaksi(1)

    if !berhasil {
        t.Errorf("Pembayaran gagal")
    }

    if sistem.DaftarTransaksi[0].Status != "Lunas" {
        t.Errorf("Status transaksi seharusnya Lunas")
    }
}
s