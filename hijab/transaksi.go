
package hijab

import "time"

type Transaksi struct {
    ID         int
    Pelanggan  Pelanggan
    Produk     Produk
    Jumlah     int
    TotalHarga float64
    Tanggal    time.Time
    Status     string
}

func BuatTransaksi(id int, pelanggan Pelanggan, produk *Produk, jumlah int) *Transaksi {
    if jumlah <= 0 || produk.Stok < jumlah {
        return nil
    }

    produk.KurangiStok(jumlah)

    return &Transaksi{
        ID:         id,
        Pelanggan:  pelanggan,
        Produk:     produk,
        Jumlah:     jumlah,
        TotalHarga: produk.HitungTotal(jumlah),
        Tanggal:    time.Now(),
        Status:     "Menunggu Pembayaran",
    }
}

func (t *Transaksi) Bayar() {
    t.Status = "Lunas"
}

func (t Transaksi) TampilkanTransaksi() string {
    return "ID Transaksi: " + formatAngka(t.ID) +
        "\nNama Pelanggan: " + t.Pelanggan.Nama +
        "\nProduk: " + t.Produk.Nama +
        "\nJumlah: " + formatAngka(t.Jumlah) +
        "\nTotal Harga: Rp" + formatAngka(int(t.TotalHarga)) +
        "\nStatus: " + t.Status
}

func formatAngka(angka int) string {
    return fmt.Sprintf("%d", angka)
}
