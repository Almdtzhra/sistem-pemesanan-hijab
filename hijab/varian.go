
package hijab

// Varian pertama: Hijab Instan
type HijabInstan struct {
    Produk
    ModelInstan string
    Bahan       string
}

// Varian kedua: Hijab Segi Empat
type HijabSegiEmpat struct {
    Produk     Produk
    JenisBahan string
    Motif      string
}
