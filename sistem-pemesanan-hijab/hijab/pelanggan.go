
package hijab

type Pelanggan struct {
    ID      int
    Nama    string
    Alamat  string
    NoHP    string
}

func BuatPelanggan(id int, nama string, alamat string, noHP string) Pelanggan {
    return Pelanggan{
        ID:     id,
        Nama:   nama,
        Alamat: alamat,
        NoHP:   noHP,
    }
}

func (p Pelanggan) TampilkanInfo() string {
    return "Nama: " + p.Nama +
        "\nAlamat: " + p.Alamat +
        "\nNo HP: " + p.NoHP
}
