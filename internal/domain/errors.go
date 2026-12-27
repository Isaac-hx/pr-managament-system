package domain

import "errors"

// Definisi Sentinel Errors pada domain bisnis.
// Layer Domain TIDAK BOLEH bergantung pada HTTP status code atau framework eksternal.
// Error murni merepresentasikan pelanggaran aturan bisnis (business rule violations).
var (
	// ErrURLNotFound terjadi jika short code tidak ditemukan dalam sistem.
	ErrURLNotFound = errors.New("url with specified code not found")

	// ErrURLExpired terjadi jika tautan sudah melewati masa berlaku (TTL).
	ErrURLExpired = errors.New("url has expired")

	// ErrAliasAlreadyExists terjadi jika custom alias yang diminta sudah dipakai oleh URL lain.
	ErrAliasAlreadyExists = errors.New("custom alias is already in use")

	// ErrInvalidURL terjadi jika URL asli tidak valid formatnya (bukan http/https).
	ErrInvalidURL = errors.New("invalid url format; must start with http:// or https://")

	// ErrInvalidAlias terjadi jika custom alias melanggar ketentuan karakter/panjang.
	ErrInvalidAlias = errors.New("invalid alias; only alphanumeric, hyphens, and underscores allowed (min 3, max 30 chars)")

	// ErrCodeGenerationFailed terjadi jika terjadi bentrok kode berulang kali (collision).
	ErrCodeGenerationFailed = errors.New("failed to generate unique short code after maximum retries")

	//ErrInvalidCompanyName terjadi jika company name tidak valid nomernya
	ErrInvalidCompanyName = errors.New("invalid company name; only alphanumeric characters are allowed and it must not be blank")

	//ErrinvalidRole terjadi jika role tidak valid
	ErrInvalidRole = errors.New("invalid role; only approver,reviewer,and requester are allowed")

	//ErrInvalidFullName terjadi jika full name tidak valid
	ErrInvalidFullName = errors.New("invalid full name; only alphanumeric characters are allowed and it must not be blank")

	//ErrInvalidQuantity terjadi jika quantity tidak valid
	ErrInvalidQuantity = errors.New("invalid quantity; only positive integers are allowed")

	//ErrInvalidItemName terjadi jika item name tidak valid
	ErrInvalidItemName = errors.New("invalid item name; only alphanumeric characters are allowed and it must not be blank")
	ErrInvalidPrice    = errors.New("price must be greater than zero")

	ErrCompanyNotFound = errors.New("company data is not found")

	ErrCompanyAlreadyExists = errors.New("company name already exists")

	ErrInvalidCompanyFilter = errors.New("invalid company filter; limit and offset must be non-negative integers, and order must be either 'asc' or 'desc'")

	ErrUserNotFound = errors.New("user not found")

	ErrUserAlreadyExists = errors.New("user already exist")

	ErrInvalidStatusPR   = errors.New("invalid status PR; only requested, delivered, and canceled are allowed")
	ErrInvalidPRNotFound = errors.New("purchase request data is not found")

	ErrEmptyBatch = errors.New("cannot insert empty batch")
)
