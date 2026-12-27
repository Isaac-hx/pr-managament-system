package interfacesHttp_test

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"pr-management-system/internal/domain"

	"github.com/google/uuid"
)

// In-memory implementations of the domain repository interfaces so the full
// HTTP stack (router -> handlers -> application services) can be exercised
// end-to-end without a running PostgreSQL instance.

type memoryCompanyRepo struct {
	mu   sync.Mutex
	byID map[uuid.UUID]*domain.Company
}

var _ domain.CompanyRepository = (*memoryCompanyRepo)(nil)

func (r *memoryCompanyRepo) Save(_ context.Context, company *domain.Company) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	company.CompanyID = uuid.New()
	r.byID[company.CompanyID] = company
	return nil
}

func (r *memoryCompanyRepo) FindAll(_ context.Context, filter *domain.CompanyFilter) ([]*domain.Company, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	items := make([]*domain.Company, 0, len(r.byID))
	for _, c := range r.byID {
		if filter != nil && filter.CompanyFilter.Search != "" &&
			!strings.Contains(strings.ToLower(c.CompanyName), strings.ToLower(filter.CompanyFilter.Search)) {
			continue
		}
		items = append(items, c)
	}
	sort.Slice(items, func(i, j int) bool {
		if filter != nil && strings.EqualFold(filter.CompanyFilter.Order, "desc") {
			return items[i].CompanyName > items[j].CompanyName
		}
		return items[i].CompanyName < items[j].CompanyName
	})
	if filter == nil {
		return items, nil
	}
	return pageSlice(items, filter.CompanyFilter.Limit, filter.CompanyFilter.Offset), nil
}

func (r *memoryCompanyRepo) FindByCompanyID(_ context.Context, id uuid.UUID) (*domain.Company, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrCompanyNotFound
	}
	return c, nil
}

func (r *memoryCompanyRepo) ExistsCompanyByID(_ context.Context, id uuid.UUID) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.byID[id]
	return ok, nil
}

func (r *memoryCompanyRepo) ExistsCompanyByName(_ context.Context, company *domain.Company) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.byID {
		if c.CompanyName == company.CompanyName {
			return true, nil
		}
	}
	return false, nil
}

type memoryUserRepo struct {
	mu   sync.Mutex
	byID map[uuid.UUID]*domain.User
}

var _ domain.UserRepository = (*memoryUserRepo)(nil)

func (r *memoryUserRepo) Save(_ context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	user.UserID = uuid.New()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	r.byID[user.UserID] = user
	return nil
}

func (r *memoryUserRepo) FindAll(_ context.Context, filter *domain.UserFilter) ([]*domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	items := make([]*domain.User, 0, len(r.byID))
	for _, u := range r.byID {
		if filter != nil {
			if filter.Role != "" && u.RoleStatus != filter.Role {
				continue
			}
			if filter.UserFilter.Search != "" &&
				!strings.Contains(strings.ToLower(u.FullName), strings.ToLower(filter.UserFilter.Search)) {
				continue
			}
		}
		items = append(items, u)
	}
	sort.Slice(items, func(i, j int) bool {
		if filter != nil && strings.EqualFold(filter.UserFilter.Order, "desc") {
			return items[i].FullName > items[j].FullName
		}
		return items[i].FullName < items[j].FullName
	})
	if filter == nil {
		return items, nil
	}
	return pageSlice(items, filter.UserFilter.Limit, filter.UserFilter.Offset), nil
}

func (r *memoryUserRepo) FindByUserID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *memoryUserRepo) ExistByUserID(_ context.Context, id uuid.UUID, role domain.Role) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byID[id]
	return ok && u.RoleStatus == role, nil
}

func (r *memoryUserRepo) ExistByFullName(_ context.Context, fullName string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.byID {
		if u.FullName == fullName {
			return true, nil
		}
	}
	return false, nil
}

type memoryPRRepo struct {
	mu        sync.Mutex
	items     []*domain.PurchaseRequests
	companies *memoryCompanyRepo
	users     *memoryUserRepo
}

var _ domain.PurchaseRequestRepository = (*memoryPRRepo)(nil)

func (r *memoryPRRepo) Save(_ context.Context, pr *domain.PurchaseRequests) (uuid.UUID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	pr.PRID = uuid.New()
	pr.CreatedAt = time.Now()
	pr.UpdatedAt = pr.CreatedAt
	r.items = append(r.items, pr)
	return pr.PRID, nil
}

func (r *memoryPRRepo) buildItem(ctx context.Context, pr *domain.PurchaseRequests) *domain.PurchaseRequestListsItem {
	item := &domain.PurchaseRequestListsItem{PurchaseRequests: *pr}
	if r.companies != nil {
		if c, err := r.companies.FindByCompanyID(ctx, pr.CompanyID); err == nil {
			item.CompanyName = c.CompanyName
		}
	}
	if r.users != nil {
		if u, err := r.users.FindByUserID(ctx, pr.RequesterID); err == nil {
			item.RequesterName = u.FullName
		}
		if u, err := r.users.FindByUserID(ctx, pr.ApproverID); err == nil {
			item.ApproverName = u.FullName
		}
		if u, err := r.users.FindByUserID(ctx, pr.ReviewerID); err == nil {
			item.ReviewerName = u.FullName
		}
	}
	return item
}

func (r *memoryPRRepo) FindByPRID(ctx context.Context, prID uuid.UUID) (*domain.PurchaseRequestListsItem, error) {
	r.mu.Lock()
	var found *domain.PurchaseRequests
	for _, pr := range r.items {
		if pr.PRID == prID {
			found = pr
			break
		}
	}
	r.mu.Unlock()
	if found == nil {
		return nil, domain.ErrInvalidPRNotFound
	}
	return r.buildItem(ctx, found), nil
}

func (r *memoryPRRepo) FindAll(ctx context.Context, filter *domain.PRFilter) ([]*domain.PurchaseRequestListsItem, error) {
	r.mu.Lock()
	prs := append([]*domain.PurchaseRequests(nil), r.items...)
	r.mu.Unlock()

	items := make([]*domain.PurchaseRequestListsItem, 0, len(prs))
	for _, pr := range prs {
		items = append(items, r.buildItem(ctx, pr))
	}

	// Apply the same filtering/ordering/pagination as the PostgreSQL FindAll query.
	filtered := items[:0]
	for _, item := range items {
		if filter != nil {
			if search := strings.TrimSpace(filter.PRFilter.Search); search != "" {
				needle := strings.ToLower(search)
				if !strings.Contains(strings.ToLower(item.CompanyName), needle) &&
					!strings.Contains(strings.ToLower(item.RequesterName), needle) {
					continue
				}
			}
			if status := strings.TrimSpace(string(filter.StatusPR)); status != "" && string(item.StatusPR) != status {
				continue
			}
		}
		filtered = append(filtered, item)
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		if filter != nil && strings.EqualFold(strings.TrimSpace(string(filter.PRFilter.Order)), "desc") {
			return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
		}
		return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
	})
	if filter == nil {
		return filtered, nil
	}
	return pageSlice(filtered, filter.PRFilter.Limit, filter.PRFilter.Offset), nil
}

type memoryPRDetailRepo struct {
	mu    sync.Mutex
	items []*domain.PurchaseRequestDetail
}

var _ domain.PurchaseRequestDetailRepository = (*memoryPRDetailRepo)(nil)

func (r *memoryPRDetailRepo) SaveBatch(_ context.Context, details []*domain.PurchaseRequestDetail) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, d := range details {
		d.PRDetailID = uuid.New()
		d.CreatedAt = time.Now()
		r.items = append(r.items, d)
	}
	return nil
}

func (r *memoryPRDetailRepo) ExistPRDetailByID(_ context.Context, id uuid.UUID) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, d := range r.items {
		if d.PRDetailID == id {
			return true, nil
		}
	}
	return false, nil
}

func (r *memoryPRDetailRepo) FindByPRID(_ context.Context, prID uuid.UUID) (*domain.PurchaseRequestDetail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, d := range r.items {
		if d.PRID == prID {
			return d, nil
		}
	}
	return nil, errors.New("purchase request detail not found")
}

func (r *memoryPRDetailRepo) FindAllPRDetailsByPRID(_ context.Context, prID uuid.UUID) ([]*domain.PurchaseRequestDetail, error) {
	return r.detailsFor(prID), nil
}

func (r *memoryPRDetailRepo) detailsFor(prID uuid.UUID) []*domain.PurchaseRequestDetail {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domain.PurchaseRequestDetail, 0)
	for _, d := range r.items {
		if d.PRID == prID {
			out = append(out, d)
		}
	}
	return out
}

func pageSlice[T any](items []T, limit, offset int) []T {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []T{}
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end]
}
