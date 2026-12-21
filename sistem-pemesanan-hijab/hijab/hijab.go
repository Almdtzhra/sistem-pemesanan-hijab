
package hijab

import "fmt"

type SistemPemesanan struct {
    DaftarProduk    []Produk
    DaftarPelanggan []Pelanggan
    DaftarTransaksi []*Transaksi
}

func (s *SistemPemesanan) TambahProduk(p Produk) {
    s.DaftarProduk = append(s.DaftarProduk, p)
}

func (s *SistemPemesanan) TambahPelanggan(p Pelanggan) {
    s.DaftarPelanggan = append(s.DaftarPelanggan, p)
}

func (s *SistemPemesanan) PesanProduk(idTransaksi, idPelanggan, idProduk, jumlah int) (*Transaksi, error) {
    var pelanggan *Pelanggan
    var produk *Produk

    for i := range s.DaftarPelanggan {
        if s.DaftarPelanggan[i].ID == idPelanggan {
            pelanggan = &s.DaftarPelanggan[i]
            break
        }
    }

    for i := range s.DaftarProduk {
        if s.DaftarProduk[i].ID == idProduk {
            produk = &s.DaftarProduk[i]
            break
        }
    }

    if pelanggan == nil {
        return nil, fmt.Errorf("pelanggan tidak ditemukan")
    }

    if produk == nil {
        return nil, fmt.Errorf("produk tidak ditemukan")
    }

    transaksi := BuatTransaksi(idTransaksi, *pelanggan, produk, jumlah)

    if transaksi == nil {
        return nil, fmt.Errorf("stok tidak mencukupi atau jumlah tidak valid")
    }

    s.DaftarTransaksi = append(s.DaftarTransaksi, transaksi)

    return transaksi, nil
}

func (s *SistemPemesanan) BayarTransaksi(id int) bool {
    for _, t := range s.DaftarTransaksi {
        if t.ID == id {
            t.Bayar()
            return true
        }
    }

    return false
}
