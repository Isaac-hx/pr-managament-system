package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// URLRepository mendefinisikan interface persistensi database untuk entitas URL.
// Di DDD, Repository Interface berada di layer Domain, sedangkan implementasinya (PostgreSQL)
// berada di layer Infrastructure. Ini adalah bentuk penerapan Dependency Inversion Principle (DIP).
type URLRepository interface {
	// Save menyimpan URL baru ke database.
	Save(ctx context.Context, url *URL) error

	// FindByShortCode mencari entitas URL berdasarkan short code.
	FindByShortCode(ctx context.Context, code string) (*URL, error)

	// ExistsByShortCode memeriksa keberadaan kode tertentu secara efisien.
	ExistsByShortCode(ctx context.Context, code string) (bool, error)

	// IncrementClickCount menambah jumlah klik untuk URL tertentu.
	IncrementClickCount(ctx context.Context, code string) error

	//DeleteByShortCode menghapus entri data di database berdasarkan shortcode
	DeleteByShortCode(ctx context.Context, code string) error
}

// CacheRepository mendefinisikan kontrak interface untuk in-memory caching (Redis).
// Berada di domain agar usecase tidak terikat langsung pada struct redis.Client.
type CacheRepository interface {
	// Get mengambil URL dari cache. Mengembalikan ("", nil) jika cache miss.
	Get(ctx context.Context, code string) (originalURL string, found bool, err error)

	// Set menyimpan mapping code -> originalURL dengan TTL tertentu.
	Set(ctx context.Context, code, originalURL string, ttl time.Duration) error

	// SetNotFound menyimpan penanda bahwa kode tidak ada (Cache Penetration protection).
	SetNotFound(ctx context.Context, code string, ttl time.Duration) error

	// Delete menghapus entri cache berdasarkan kode.
	Delete(ctx context.Context, code string) error
}

type CompanyRepository interface {
	Save(ctx context.Context, company *Company) error

	FindAll(ctx context.Context, filter *CompanyFilter) ([]*Company, error)

	FindByCompanyID(ctx context.Context, companyID uuid.UUID) (*Company, error)

	ExistsCompanyByID(ctx context.Context, companyID uuid.UUID) (bool, error)

	ExistsCompanyByName(ctx context.Context, company *Company) (bool, error)
}

type UserRepository interface {
	Save(ctx context.Context, user *User) error

	FindAll(ctx context.Context, filter *UserFilter) ([]*User, error)

	FindByUserID(ctx context.Context, UserID uuid.UUID) (*User, error)

	ExistByUserID(ctx context.Context, UserID uuid.UUID, RoleStatus Role) (bool, error)

	ExistByFullName(ctx context.Context, fullName string) (bool, error)
}

type PurchaseRequestDetailRepository interface {
	SaveBatch(ctx context.Context, prDetails []*PurchaseRequestDetail) error

	ExistPRDetailByID(ctx context.Context, prDetailID uuid.UUID) (bool, error)

	FindByPRID(ctx context.Context, prDetailID uuid.UUID) (*PurchaseRequestDetail, error)

	FindAllPRDetailsByPRID(ctx context.Context, prID uuid.UUID) ([]*PurchaseRequestDetail, error)
}

type PurchaseRequestRepository interface {
	Save(ctx context.Context, pr *PurchaseRequests) (uuid.UUID, error)

	FindAll(ctx context.Context, prFilter *PRFilter) ([]*PurchaseRequestListsItem, error)

	FindByPRID(ctx context.Context, prID uuid.UUID) (*PurchaseRequestListsItem, error)
}
