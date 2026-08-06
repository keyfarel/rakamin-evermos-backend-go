package core

import (
	"time"
	"gorm.io/gorm"
)

// User, Alamat, dan autentikasi
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Nama         string    `json:"nama"`
	KataSandi    string    `json:"kata_sandi"`
	NoHp         string    `gorm:"unique;not null" json:"no_hp"`
	Email        string    `gorm:"unique;not null" json:"email"`
	TglLahir     time.Time `json:"tgl_lahir"`
	JenisKelamin string    `json:"jenis_kelamin"`
	Tentang      string    `json:"tentang"`
	Pekerjaan    string    `json:"pekerjaan"`
	IsAdmin      bool      `gorm:"default:false" json:"is_admin"`
	IDProvinsi   string    `json:"id_provinsi"`
	IDKota       string    `json:"id_kota"`

	Toko   Toko     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"toko"`
	Alamat []Alamat `gorm:"foreignKey:UserID" json:"alamat"`
	Trx    []Trx    `gorm:"foreignKey:UserID" json:"transaksi"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Alamat struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `json:"user_id"`
	JudulAlamat  string    `json:"judul_alamat"`
	Penerima     string    `json:"nama_penerima"`
	NoHp         string    `json:"no_hp"`
	DetailAlamat string    `json:"detail_alamat"`
	ProvinceID   string    `gorm:"size:10" json:"province_id"`
	CityID       string    `gorm:"size:10" json:"city_id"`
	DistrictID   string    `gorm:"size:10" json:"district_id"`
	VillageID    string    `gorm:"size:20" json:"village_id"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// Toko, kategori, dan produk
type Toko struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	UserID     uint   `json:"user_id"`
	NamaToko   string `json:"nama_toko"`
	UrlToko    string `json:"url_toko"`
	NoHp       string `json:"no_hp"`
	FotoProfil string `json:"url_foto"`

	Products  []Produk  `gorm:"foreignKey:TokoID" json:"products"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Category struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `json:"nama_category"`
	CreatedAt time.Time      `json:"-"`
	UpdatedAt time.Time      `json:"-"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type Produk struct {
	ID            uint         `gorm:"primaryKey" json:"id"`
	TokoID        uint         `json:"toko_id"`
	CategoryID    uint         `json:"category_id"`
	NamaProduk    string       `json:"nama_produk"`
	Slug          string       `json:"slug"`
	HargaReseller int          `json:"harga_reseller"`
	HargaKonsumen int          `json:"harga_konsumen"`
	Stok          int          `json:"stok"`
	Deskripsi     string       `json:"deskripsi"`
	FotoProduk    []FotoProduk `gorm:"foreignKey:ProdukID" json:"photos"`
	Category      Category     `gorm:"foreignKey:CategoryID" json:"category"`
	Toko          Toko         `gorm:"foreignKey:TokoID" json:"toko"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

type FotoProduk struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProdukID  uint      `json:"product_id"`
	Url       string    `json:"url"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Transaksi dan snapshot produk
type CartItem struct {
	ProdukID  uint `json:"product_id"`
	Kuantitas int  `json:"kuantitas"`
}

type Trx struct {
	ID          uint        `gorm:"primaryKey" json:"id"`
	UserID      uint        `json:"user_id"`
	AlamatID    uint        `json:"alamat_id"`
	HargaTotal  int         `json:"harga_total"`
	KodeInvoice string      `json:"kode_invoice"`
	MethodBayar string      `json:"method_bayar"`
	Status      string      `json:"status"`
	DetailTrx   []DetailTrx `gorm:"foreignKey:TrxID" json:"details"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type DetailTrx struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	TrxID       uint      `json:"trx_id"`
	LogProdukID uint      `json:"log_produk_id"`
	Kuantitas   int       `json:"kuantitas"`
	HargaTotal  int       `json:"harga_total"`
	LogProduk   LogProduk `gorm:"foreignKey:LogProdukID" json:"product_snapshot"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type LogProduk struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ProdukID      uint      `json:"product_id_asli"`
	TokoID        uint      `json:"toko_id"`
	CategoryID    uint      `json:"category_id"`
	NamaProduk    string    `json:"nama_produk"`
	Slug          string    `json:"slug"`
	HargaReseller int       `json:"harga_reseller"`
	HargaKonsumen int       `json:"harga_konsumen"`
	Stok          int       `json:"stok"`
	Deskripsi     string    `json:"deskripsi"`
	FotoProduk    string    `json:"url_foto_utama"`
	DataHash      string    `gorm:"unique;not null" json:"data_hash"`
	Toko          Toko      `gorm:"foreignKey:TokoID" json:"toko"`
	Category      Category  `gorm:"foreignKey:CategoryID" json:"category"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
