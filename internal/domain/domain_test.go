package domain_test

import (
	"errors"
	"testing"
	"time"

	"pr-management-system/internal/domain"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompanyDomain(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
		err  error
	}{
		{"plain name", "indoguna", "PT INDOGUNA", nil},
		{"prefix PT dot", "PT. ACME", "PT ACME", nil},
		{"prefix PT", "PT ACME", "PT ACME", nil},
		{"multiple spaces", "  beta   jaya ", "PT BETA JAYA", nil},
		{"blank", "   ", "", domain.ErrInvalidCompanyName},
		{"prefix only", "PT", "", domain.ErrInvalidCompanyName},
		{"dot prefix only", "PT.", "", domain.ErrInvalidCompanyName},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.NormalizeAndValidateCompanyName(tc.in)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}

	c, err := domain.NewCompany("indoguna")
	require.NoError(t, err)
	assert.Equal(t, "PT INDOGUNA", c.CompanyName)
	assert.Equal(t, uuid.Nil, c.CompanyID)
}

func TestUserDomain(t *testing.T) {
	u, err := domain.NewUser("Dimas Ananda", domain.RoleApprover)
	require.NoError(t, err)
	assert.Equal(t, "dimas ananda", u.FullName)
	assert.Equal(t, domain.RoleApprover, u.RoleStatus)

	for _, role := range []domain.Role{domain.RoleApprover, domain.RoleRequester, domain.RoleReviewer} {
		assert.NoError(t, domain.IsValidRole(role))
	}
	assert.ErrorIs(t, domain.IsValidRole("admin"), domain.ErrInvalidRole)
	assert.ErrorIs(t, domain.ValidateFullName("  "), domain.ErrInvalidFullName)
	assert.ErrorIs(t, domain.ValidateFullName("<script>"), domain.ErrInvalidFullName)
	assert.NoError(t, domain.ValidateFullName("Dimas Ananda 2"))

	_, err = domain.NewUser("<bad>", domain.RoleRequester)
	assert.ErrorIs(t, err, domain.ErrInvalidFullName)
	_, err = domain.NewUser("Dimas", "admin")
	assert.ErrorIs(t, err, domain.ErrInvalidRole)
}

func TestFilterDomain(t *testing.T) {
	f := domain.NewFilter("  hello world  ", 0, 0, "invalid")
	f.Normalize()
	assert.Equal(t, "hello world", f.Search)
	assert.Equal(t, 1, f.Page)
	assert.Equal(t, 10, f.Limit)
	assert.Equal(t, "asc", f.Order)
	assert.Equal(t, 0, f.Offset)

	f = domain.NewFilter("<bad>", 500, 3, "desc")
	f.Normalize()
	assert.Equal(t, "", f.Search)
	assert.Equal(t, 100, f.Limit)
	assert.Equal(t, 3, f.Page)
	assert.Equal(t, "desc", f.Order)
	assert.Equal(t, 200, f.Offset)
}

func TestPurchaseRequestDomain(t *testing.T) {
	companyID, requesterID, reviewerID, approverID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	before := time.Now()
	pr, err := domain.NewPurchaseRequest(companyID, requesterID, reviewerID, approverID, "Need <b>laptop</b>", domain.StatusDelivered)
	require.NoError(t, err)

	assert.Equal(t, companyID, pr.CompanyID)
	assert.Equal(t, requesterID, pr.RequesterID)
	assert.Equal(t, reviewerID, pr.ReviewerID)
	assert.Equal(t, approverID, pr.ApproverID)
	assert.Equal(t, "Need &lt;b&gt;laptop&lt;/b&gt;", pr.Description)
	assert.Equal(t, domain.StatusDelivered, pr.StatusPR)
	assert.False(t, pr.CreatedAt.Before(before))
	assert.False(t, pr.UpdatedAt.Before(before))

	for _, status := range []domain.StatusPR{domain.StatusRequested, domain.StatusDelivered, domain.StatusCanceled} {
		assert.NoError(t, domain.IsValidStatusPR(status))
	}
	assert.ErrorIs(t, domain.IsValidStatusPR("unknown"), domain.ErrInvalidStatusPR)
	_, err = domain.NewPurchaseRequest(companyID, requesterID, reviewerID, approverID, "desc", "unknown")
	assert.ErrorIs(t, err, domain.ErrInvalidStatusPR)

	filter, err := domain.NewPRFilter(domain.NewFilter("", 10, 1, "asc"), domain.StatusRequested)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusRequested, filter.StatusPR)
	_, err = domain.NewPRFilter(domain.NewFilter("", 10, 1, "asc"), "unknown")
	assert.ErrorIs(t, err, domain.ErrInvalidStatusPR)
}

func TestPurchaseRequestDetailDomain(t *testing.T) {
	prID := uuid.New()
	price := decimal.RequireFromString("15000.50")
	item, err := domain.NewPurchaseRequestDetail(prID, "For <admin>", "PC <Rakitan>", 2, &price, "Dimas")
	require.NoError(t, err)
	assert.Equal(t, prID, item.PRID)
	assert.Equal(t, "For &lt;admin&gt;", item.Description)
	assert.Equal(t, "PC &lt;Rakitan&gt;", item.ItemName)
	assert.Equal(t, 2, item.Quantity)
	assert.Equal(t, &price, item.PriceItem)
	assert.Equal(t, "Dimas", item.UserReq)

	assert.NoError(t, domain.ValidateQuantity(0))
	assert.ErrorIs(t, domain.ValidateQuantity(-1), domain.ErrInvalidQuantity)
	assert.NoError(t, domain.ValidatePrice(&price))
	zero := decimal.Zero
	negative := decimal.RequireFromString("-1")
	assert.ErrorIs(t, domain.ValidatePrice(nil), domain.ErrInvalidPrice)
	assert.ErrorIs(t, domain.ValidatePrice(&zero), domain.ErrInvalidPrice)
	assert.ErrorIs(t, domain.ValidatePrice(&negative), domain.ErrInvalidPrice)

	_, err = domain.NewPurchaseRequestDetail(prID, "d", "item", -1, &price, "user")
	assert.True(t, errors.Is(err, domain.ErrInvalidQuantity))
	_, err = domain.NewPurchaseRequestDetail(prID, "d", "item", 1, &zero, "user")
	assert.True(t, errors.Is(err, domain.ErrInvalidPrice))
}
