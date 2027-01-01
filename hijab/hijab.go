
package hijab

import "fmt"

type SistemPemesanan struct {
	DaftarProduk    []Produk
	DaftarPelanggan []Pelanggan
	DaftarTransaksi []*Transaksi
}

func (s *SistemPemesanan) TambahProduk(produk Produk) {
	s.DaftarProduk = append(s.DaftarProduk, produk)
}

func (s *SistemPemesanan) TambahPelanggan(pelanggan Pelanggan) {
	s.DaftarPelanggan = append(s.DaftarPelanggan, pelanggan)
}

func (s *SistemPemesanan) PesanProduk(
	idTransaksi int,
	idPelanggan int,
	idProduk int,
	jumlah int,
) (*Transaksi, error) {

	var pelanggan *Pelanggan
	var produk *Produk

	for i := range s.DaftarPelanggan {
		if s.DaftarPelanggan[i].ID == idPelanggan {
			pelanggan = &s.DaftarPelanggan[i]
			break
		}
	}

	if pelanggan == nil {
		return nil, fmt.Errorf("pelanggan tidak ditemukan")
	}

	for i := range s.DaftarProduk {
		if s.DaftarProduk[i].ID == idProduk {
			produk = &s.DaftarProduk[i]
			break
		}
	}

	if produk == nil {
		return nil, fmt.Errorf("produk tidak ditemukan")
	}

	if jumlah <= 0 {
		return nil, fmt.Errorf("jumlah pesanan harus lebih dari 0")
	}

	if produk.Stok < jumlah {
		return nil, fmt.Errorf("stok produk tidak mencukupi")
	}

	transaksi := BuatTransaksi(
		idTransaksi,
		*pelanggan,
		produk,
		jumlah,
	)

	if transaksi == nil {
		return nil, fmt.Errorf("transaksi gagal dibuat")
	}

	s.DaftarTransaksi = append(s.DaftarTransaksi, transaksi)

	return transaksi, nil
}

func (s *SistemPemesanan) BayarTransaksi(idTransaksi int) bool {
	for _, transaksi := range s.DaftarTransaksi {
		if transaksi.ID == idTransaksi {
			transaksi.Bayar()
			return true
		}
	}

	return false
}
