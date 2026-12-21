
package hijab

type Produk struct {
    ID       int
    Nama     string
    Warna    string
    Ukuran   string
    Harga    float64
    Stok     int
}

func BuatProduk(id int, nama string, warna string, ukuran string, harga float64, stok int) Produk {
    return Produk{
        ID:     id,
        Nama:   nama,
        Warna:  warna,
        Ukuran: ukuran,
        Harga:  harga,
        Stok:   stok,
    }
}

func (p *Produk) KurangiStok(jumlah int) bool {
    if jumlah <= 0 || p.Stok < jumlah {
        return false
    }

    p.Stok -= jumlah
    return true
}

func (p Produk) HitungTotal(jumlah int) float64 {
    return p.Harga * float64(jumlah)
}
