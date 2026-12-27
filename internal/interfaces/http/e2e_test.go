package interfacesHttp_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pr-management-system/internal/application"
	"pr-management-system/internal/domain"
	interfacesHttp "pr-management-system/internal/interfaces/http"
	"pr-management-system/internal/interfaces/http/dto"
	"pr-management-system/internal/interfaces/http/handler"

	_ "pr-management-system/docs"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fixture struct {
	api       http.Handler
	companies *memoryCompanyRepo
	users     *memoryUserRepo
	prs       *memoryPRRepo
	prDetails *memoryPRDetailRepo
}

func newFixture() *fixture {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	companies := &memoryCompanyRepo{byID: make(map[uuid.UUID]*domain.Company)}
	users := &memoryUserRepo{byID: make(map[uuid.UUID]*domain.User)}
	prs := &memoryPRRepo{companies: companies, users: users}
	prDetails := &memoryPRDetailRepo{}

	companySvc := application.NewServiceCompany(companies, logger)
	userSvc := application.NewUserService(logger, users)
	prDetailSvc := application.NewPRDetailService(logger, prDetails)
	prSvc := application.NewPRService(prs, companies, users, *prDetailSvc, prDetails, logger, nil)

	return &fixture{
		api: interfacesHttp.NewRouter(
			handler.NewCompanyHandler(*companySvc, logger),
			handler.NewPRDetailHandler(*prDetailSvc, logger),
			handler.NewPRHandler(prSvc, logger),
			handler.NewUserHandler(*userSvc, logger),
			logger,
		),
		companies: companies,
		users:     users,
		prs:       prs,
		prDetails: prDetails,
	}
}

type envelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code    string `json:"code"`
		Details any    `json:"details"`
	} `json:"error"`
}

func request(t *testing.T, api http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	switch v := body.(type) {
	case nil:
	case string:
		reader = strings.NewReader(v)
	default:
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	return rec
}

func unwrap(t *testing.T, rec *httptest.ResponseRecorder, status int) envelope {
	t.Helper()
	require.Equal(t, status, rec.Code, "body: %s", rec.Body.String())
	var env envelope
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &env))
	return env
}

func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	env := unwrap(t, rec, status)
	assert.False(t, env.Success)
	require.NotNil(t, env.Error)
	assert.Equal(t, code, env.Error.Code)
}

func decodeData[T any](t *testing.T, env envelope) T {
	t.Helper()
	var data T
	require.NoError(t, json.Unmarshal(env.Data, &data))
	return data
}

type companyPayload struct {
	CompanyID   string `json:"company_id"`
	CompanyName string `json:"company_name"`
}

type userPayload struct {
	UserID     string      `json:"user_id"`
	FullName   string      `json:"full_name"`
	Role       string      `json:"role"`
	RoleStatus domain.Role `json:"role_status"`
}

type prPayload struct {
	PRID        string `json:"pr_id"`
	CompanyID   string `json:"company_id"`
	RequesterID string `json:"requester_id"`
	ReviewerID  string `json:"reviewer_id"`
	ApproverID  string `json:"approver_id"`
	Description string `json:"description"`
	StatusPR    string `json:"status_pr"`
}

type prListItem struct {
	prPayload
	CompanyName   string `json:"company_name"`
	RequesterName string `json:"requester_name"`
	ApproverName  string `json:"approver_name"`
	ReviewerName  string `json:"reviewer_name"`
}

type prDetailPayload struct {
	PRDetailID  string `json:"pr_detail_id"`
	PRID        string `json:"pr_id"`
	ItemName    string `json:"item_name"`
	Quantity    int    `json:"quantity"`
	Description string `json:"description"`
	PriceItem   string `json:"price_item"`
	UserReq     string `json:"user_req"`
}

func (f *fixture) createCompany(t *testing.T, name string) companyPayload {
	t.Helper()
	env := unwrap(t, request(t, f.api, http.MethodPost, "/api/v1/company", map[string]string{
		"company_name": name,
	}), http.StatusCreated)
	return decodeData[companyPayload](t, env)
}

func (f *fixture) createUser(t *testing.T, fullName, role string) userPayload {
	t.Helper()
	env := unwrap(t, request(t, f.api, http.MethodPost, "/api/v1/user", map[string]string{
		"full_name": fullName,
		"role":      role,
	}), http.StatusCreated)
	return decodeData[userPayload](t, env)
}

func TestHealthAndSwaggerEndpoints(t *testing.T) {
	f := newFixture()

	env := unwrap(t, request(t, f.api, http.MethodGet, "/health", nil), http.StatusOK)
	assert.True(t, env.Success)
	assert.JSONEq(t, `{"status":"UP"}`, string(env.Data))

	ui := request(t, f.api, http.MethodGet, "/swagger/index.html", nil)
	require.Equal(t, http.StatusOK, ui.Code)
	assert.Contains(t, ui.Body.String(), "SwaggerUIBundle")

	spec := request(t, f.api, http.MethodGet, "/swagger/doc.json", nil)
	require.Equal(t, http.StatusOK, spec.Code)
	var doc struct {
		Info struct {
			Title string `json:"title"`
		} `json:"info"`
		Paths       map[string]any `json:"paths"`
		Definitions map[string]any `json:"definitions"`
	}
	require.NoError(t, json.Unmarshal(spec.Body.Bytes(), &doc))
	assert.Equal(t, "Purchase Request Management API", doc.Info.Title)
	assert.Contains(t, doc.Paths, "/api/v1/company")
	assert.Contains(t, doc.Paths, "/api/v1/user")
	assert.Contains(t, doc.Paths, "/api/v1/purchase-request")
	assert.Contains(t, doc.Paths["/api/v1/purchase-request"], "get")
	assert.Contains(t, doc.Paths, "/api/v1/purchase-request/{pr_id}")
	assert.Contains(t, doc.Paths["/api/v1/purchase-request/{pr_id}"], "get")
	assert.Contains(t, doc.Definitions, "dto.PRWithDetail")
	assert.Contains(t, doc.Paths, "/api/v1/pr-detail/batch")
}

func TestCompanyEndUserFlow(t *testing.T) {
	f := newFixture()

	res := request(t, f.api, http.MethodPost, "/api/v1/company", `{"company_name":"indoguna"}`)
	created := decodeData[companyPayload](t, unwrap(t, res, http.StatusCreated))
	_, err := uuid.Parse(created.CompanyID)
	require.NoError(t, err)
	assert.Equal(t, "PT INDOGUNA", created.CompanyName)

	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/company", `{"company_name":"indoguna"}`),
		http.StatusConflict, "COMPANY_ALREADY_EXISTS")
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/company", `{"company_name":"   "}`),
		http.StatusBadRequest, "VALIDATION_FAILED")
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/company", `{"company_name":`),
		http.StatusBadRequest, "INVALID_JSON_BODY")

	found := decodeData[companyPayload](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/company/"+created.CompanyID, nil), http.StatusOK))
	assert.Equal(t, created, found)

	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/company/not-a-uuid", nil),
		http.StatusBadRequest, "INVALID_REQUEST_PATH")
	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/company/"+uuid.NewString(), nil),
		http.StatusNotFound, "COMPANY_NOT_FOUND")

	second := f.createCompany(t, "PT ALPHA")
	list := decodeData[[]companyPayload](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/company?page=1&limit=10&order=asc", nil), http.StatusOK))
	require.Len(t, list, 2)
	assert.Equal(t, second.CompanyName, list[0].CompanyName)

	desc := decodeData[[]companyPayload](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/company?page=1&limit=10&order=desc", nil), http.StatusOK))
	assert.Equal(t, created.CompanyName, desc[0].CompanyName)

	page2 := decodeData[[]companyPayload](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/company?page=2&limit=1", nil), http.StatusOK))
	require.Len(t, page2, 1)
	assert.Equal(t, created.CompanyName, page2[0].CompanyName)

	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/company?page=abc&limit=10", nil),
		http.StatusBadRequest, "INVALID_REQUEST_QUERY")
	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/company?page=1&limit=abc", nil),
		http.StatusBadRequest, "INVALID_REQUEST_QUERY")
}

func TestUserEndUserFlow(t *testing.T) {
	f := newFixture()

	res := request(t, f.api, http.MethodPost, "/api/v1/user", `{"full_name":"Dimas Ananda","role":"requester"}`)
	created := decodeData[userPayload](t, unwrap(t, res, http.StatusCreated))
	_, err := uuid.Parse(created.UserID)
	require.NoError(t, err)
	assert.Equal(t, "dimas ananda", created.FullName)
	assert.Equal(t, "requester", created.Role)

	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/user",
		`{"full_name":"dimas ananda","role":"requester"}`), http.StatusConflict, "USER_ALREADY_EXISTS")
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/user",
		`{"full_name":"Jane Doe","role":"admin"}`), http.StatusBadRequest, "VALIDATION_FAILED")
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/user",
		`{"full_name":"<jane>","role":"approver"}`), http.StatusBadRequest, "VALIDATION_FAILED")
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/user", `{"full_name":`),
		http.StatusBadRequest, "INVALID_JSON_BODY")

	found := decodeData[userPayload](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/user/"+created.UserID, nil), http.StatusOK))
	assert.Equal(t, created.UserID, found.UserID)
	assert.Equal(t, domain.Role("requester"), found.RoleStatus)

	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/user/bad-id", nil),
		http.StatusBadRequest, "INVALID_REQUEST_PARAM")
	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/user/"+uuid.NewString(), nil),
		http.StatusNotFound, "USER_NOT_FOUND")

	approver := f.createUser(t, "Budi Santoso", "approver")
	all := decodeData[[]userPayload](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/user?page=1&limit=10&order=asc", nil), http.StatusOK))
	require.Len(t, all, 2)
	assert.Equal(t, approver.UserID, all[0].UserID)

	filtered := decodeData[[]userPayload](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/user?page=1&limit=10&role=approver", nil), http.StatusOK))
	require.Len(t, filtered, 1)
	assert.Equal(t, approver.UserID, filtered[0].UserID)

	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/user?page=x&limit=10", nil),
		http.StatusBadRequest, "INVALID_REQUEST_PARAM")
	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/user?page=1&limit=x", nil),
		http.StatusBadRequest, "INVALID_REQUEST_PARAM")
}

func TestPRDetailBatchEndUserFlow(t *testing.T) {
	f := newFixture()
	prID := uuid.NewString()

	body := []map[string]any{
		{
			"pr_id": prID, "item_name": "PC-Rakitan", "description": "Untuk admin",
			"quantity": 2, "price_item": "10000", "user_req": "DIMAS - IT",
		},
		{
			"pr_id": prID, "item_name": "Monitor", "description": "Untuk admin",
			"quantity": 1, "price_item": "2500000.50", "user_req": "DIMAS - IT",
		},
	}
	items := decodeData[[]prDetailPayload](t, unwrap(t,
		request(t, f.api, http.MethodPost, "/api/v1/pr-detail/batch", body), http.StatusCreated))
	require.Len(t, items, 2)
	for _, item := range items {
		_, err := uuid.Parse(item.PRDetailID)
		require.NoError(t, err)
		assert.Equal(t, prID, item.PRID)
	}
	assert.Equal(t, "PC-Rakitan", items[0].ItemName)
	assert.Equal(t, "10000", items[0].PriceItem)
	assert.Equal(t, "2500000.5", items[1].PriceItem)

	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/pr-detail/batch", []any{}),
		http.StatusBadRequest, "EMPTY_BATCH")
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/pr-detail/batch", `[{`),
		http.StatusBadRequest, "INVALID_JSON_BODY")

	invalid := map[string]any{
		"pr_id": prID, "item_name": "PC-Rakitan", "description": "Test",
		"quantity": 1, "price_item": "not-a-number", "user_req": "DIMAS",
	}
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/pr-detail/batch", []any{invalid}),
		http.StatusBadRequest, "VALIDATION_FAILED")

	invalid["price_item"] = "0"
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/pr-detail/batch", []any{invalid}),
		http.StatusBadRequest, "INVALID_PRICE")

	invalid["price_item"] = "10000"
	invalid["quantity"] = -1
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/pr-detail/batch", []any{invalid}),
		http.StatusBadRequest, "INVALID_QUANTITY")
}

func TestPurchaseRequestEndUserFlow(t *testing.T) {
	f := newFixture()
	company := f.createCompany(t, "indoguna")
	requester := f.createUser(t, "Dimas Ananda", "requester")
	reviewer := f.createUser(t, "Rina Wati", "reviewer")
	approver := f.createUser(t, "Budi Santoso", "approver")

	valid := map[string]any{
		"company_id":   company.CompanyID,
		"requester_id": requester.UserID,
		"reviewer_id":  reviewer.UserID,
		"approver_id":  approver.UserID,
		"description":  "Purchase of office equipment",
		"status_pr":    "requested",
		"details": []map[string]any{
			{
				"item_name": "PC-Rakitan", "description": "Untuk admin",
				"quantity": 2, "price_item": "10000", "user_req": "DIMAS - IT",
			},
			{
				"item_name": "Monitor", "description": "Untuk admin",
				"quantity": 1, "price_item": "2500000", "user_req": "DIMAS - IT",
			},
		},
	}

	created := decodeData[prPayload](t, unwrap(t,
		request(t, f.api, http.MethodPost, "/api/v1/purchase-request", valid), http.StatusCreated))
	_, err := uuid.Parse(created.PRID)
	require.NoError(t, err)
	assert.Equal(t, company.CompanyID, created.CompanyID)
	assert.Equal(t, requester.UserID, created.RequesterID)
	assert.Equal(t, reviewer.UserID, created.ReviewerID)
	assert.Equal(t, approver.UserID, created.ApproverID)
	assert.Equal(t, "Purchase of office equipment", created.Description)
	assert.Equal(t, "requested", created.StatusPR)

	savedDetails := f.prDetails.detailsFor(uuid.MustParse(created.PRID))
	require.Len(t, savedDetails, 2)
	assert.Equal(t, "PC-Rakitan", savedDetails[0].ItemName)
	assert.Equal(t, "Monitor", savedDetails[1].ItemName)
	require.NotNil(t, savedDetails[0].PriceItem)
	assert.Equal(t, "10000", savedDetails[0].PriceItem.String())

	// Missing company / users.
	missingCompany := clonePayload(valid)
	missingCompany["company_id"] = uuid.NewString()
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", missingCompany),
		http.StatusNotFound, "COMPANY_NOT_FOUND")

	missingRequester := clonePayload(valid)
	missingRequester["requester_id"] = uuid.NewString()
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", missingRequester),
		http.StatusNotFound, "USER_NOT_FOUND")

	missingReviewer := clonePayload(valid)
	missingReviewer["reviewer_id"] = uuid.NewString()
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", missingReviewer),
		http.StatusNotFound, "USER_NOT_FOUND")

	missingApprover := clonePayload(valid)
	missingApprover["approver_id"] = uuid.NewString()
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", missingApprover),
		http.StatusNotFound, "USER_NOT_FOUND")

	// Role verification: each slot requires its matching role_status.
	wrongRequesterRole := clonePayload(valid)
	wrongRequesterRole["requester_id"] = approver.UserID
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", wrongRequesterRole),
		http.StatusNotFound, "USER_NOT_FOUND")

	wrongReviewerRole := clonePayload(valid)
	wrongReviewerRole["reviewer_id"] = requester.UserID
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", wrongReviewerRole),
		http.StatusNotFound, "USER_NOT_FOUND")

	wrongApproverRole := clonePayload(valid)
	wrongApproverRole["approver_id"] = reviewer.UserID
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", wrongApproverRole),
		http.StatusNotFound, "USER_NOT_FOUND")

	// Invalid details / malformed JSON.
	emptyDetails := clonePayload(valid)
	emptyDetails["details"] = []any{}
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", emptyDetails),
		http.StatusBadRequest, "EMPTY_BATCH")

	badPrice := clonePayload(valid)
	badPrice["details"] = []map[string]any{{
		"item_name": "PC-Rakitan", "description": "Test",
		"quantity": 1, "price_item": "abc", "user_req": "DIMAS",
	}}
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", badPrice),
		http.StatusBadRequest, "VALIDATION_FAILED")

	zeroPrice := clonePayload(valid)
	zeroPrice["details"] = []map[string]any{{
		"item_name": "PC-Rakitan", "description": "Test",
		"quantity": 1, "price_item": "0", "user_req": "DIMAS",
	}}
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", zeroPrice),
		http.StatusBadRequest, "INVALID_PRICE")

	invalidStatus := clonePayload(valid)
	invalidStatus["status_pr"] = "unknown"
	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", invalidStatus),
		http.StatusBadRequest, "INVALID_STATUS_PR")

	assertError(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", `{"company_id":`),
		http.StatusBadRequest, "INVALID_JSON_BODY")
}

func TestCompleteEndUserJourney(t *testing.T) {
	f := newFixture()

	company := f.createCompany(t, "PT MAJU JAYA")
	requester := f.createUser(t, "Andi Pratama", "requester")
	reviewer := f.createUser(t, "Rina Wati", "reviewer")
	approver := f.createUser(t, "Siti Rahma", "approver")

	pr := decodeData[prPayload](t, unwrap(t,
		request(t, f.api, http.MethodPost, "/api/v1/purchase-request", map[string]any{
			"company_id":   company.CompanyID,
			"requester_id": requester.UserID,
			"reviewer_id":  reviewer.UserID,
			"approver_id":  approver.UserID,
			"description":  "Laptop for new hire",
			"status_pr":    "delivered",
			"details": []map[string]any{{
				"item_name": "Laptop", "description": "New hire",
				"quantity": 1, "price_item": "15000000", "user_req": "Andi",
			}},
		}), http.StatusCreated))

	batch := decodeData[[]prDetailPayload](t, unwrap(t,
		request(t, f.api, http.MethodPost, "/api/v1/pr-detail/batch", []map[string]any{{
			"pr_id": pr.PRID, "item_name": "Mouse", "description": "New hire",
			"quantity": 2, "price_item": "150000", "user_req": "Andi",
		}}), http.StatusCreated))
	require.Len(t, batch, 1)
	assert.Equal(t, pr.PRID, batch[0].PRID)

	foundCompany := decodeData[companyPayload](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/company/"+company.CompanyID, nil), http.StatusOK))
	assert.Equal(t, company, foundCompany)

	foundUser := decodeData[userPayload](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/user/"+approver.UserID, nil), http.StatusOK))
	assert.Equal(t, approver.UserID, foundUser.UserID)
	assert.Equal(t, approver.FullName, foundUser.FullName)
	assert.Equal(t, domain.Role("approver"), foundUser.RoleStatus)

	allDetails := f.prDetails.detailsFor(uuid.MustParse(pr.PRID))
	require.Len(t, allDetails, 2)
	assert.Equal(t, "Laptop", allDetails[0].ItemName)
	assert.Equal(t, "Mouse", allDetails[1].ItemName)
}

func (f *fixture) createPR(t *testing.T, companyID, requesterID, reviewerID, approverID, status string) prPayload {
	t.Helper()
	env := unwrap(t, request(t, f.api, http.MethodPost, "/api/v1/purchase-request", map[string]any{
		"company_id":   companyID,
		"requester_id": requesterID,
		"reviewer_id":  reviewerID,
		"approver_id":  approverID,
		"description":  "PR " + status,
		"status_pr":    status,
		"details": []map[string]any{{
			"item_name": "Item", "description": "Desc",
			"quantity": 1, "price_item": "1000", "user_req": "User",
		}},
	}), http.StatusCreated)
	return decodeData[prPayload](t, env)
}

func TestFetchAllPREndUserFlow(t *testing.T) {
	f := newFixture()

	empty := decodeData[[]prListItem](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/purchase-request", nil), http.StatusOK))
	assert.Empty(t, empty)

	indoguna := f.createCompany(t, "indoguna")
	alpha := f.createCompany(t, "PT ALPHA")
	dimas := f.createUser(t, "Dimas Ananda", "requester")
	budi := f.createUser(t, "Budi Santoso", "requester")
	reviewer := f.createUser(t, "Rina Wati", "reviewer")
	approver := f.createUser(t, "Siti Rahma", "approver")

	pr1 := f.createPR(t, indoguna.CompanyID, dimas.UserID, reviewer.UserID, approver.UserID, "requested")
	pr2 := f.createPR(t, alpha.CompanyID, budi.UserID, reviewer.UserID, approver.UserID, "cancelled")
	pr3 := f.createPR(t, indoguna.CompanyID, dimas.UserID, reviewer.UserID, approver.UserID, "delivered")

	all := decodeData[[]prListItem](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/purchase-request", nil), http.StatusOK))
	require.Len(t, all, 3)
	assert.Equal(t, pr1.PRID, all[0].PRID)
	assert.Equal(t, "PT INDOGUNA", all[0].CompanyName)
	assert.Equal(t, "dimas ananda", all[0].RequesterName)
	assert.Equal(t, "rina wati", all[0].ReviewerName)
	assert.Equal(t, "siti rahma", all[0].ApproverName)
	assert.Equal(t, "requested", all[0].StatusPR)
	assert.Equal(t, "PR requested", all[0].Description)

	byStatus := decodeData[[]prListItem](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/purchase-request?status_pr=cancelled", nil), http.StatusOK))
	require.Len(t, byStatus, 1)
	assert.Equal(t, pr2.PRID, byStatus[0].PRID)
	assert.Equal(t, "PT ALPHA", byStatus[0].CompanyName)

	byCompanySearch := decodeData[[]prListItem](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/purchase-request?search=indoguna", nil), http.StatusOK))
	require.Len(t, byCompanySearch, 2)
	assert.Equal(t, pr1.PRID, byCompanySearch[0].PRID)
	assert.Equal(t, pr3.PRID, byCompanySearch[1].PRID)

	byRequesterSearch := decodeData[[]prListItem](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/purchase-request?search=budi", nil), http.StatusOK))
	require.Len(t, byRequesterSearch, 1)
	assert.Equal(t, pr2.PRID, byRequesterSearch[0].PRID)

	desc := decodeData[[]prListItem](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/purchase-request?order=desc&limit=1&page=1", nil), http.StatusOK))
	require.Len(t, desc, 1)
	assert.Equal(t, pr3.PRID, desc[0].PRID)

	page2 := decodeData[[]prListItem](t, unwrap(t,
		request(t, f.api, http.MethodGet, "/api/v1/purchase-request?order=desc&limit=1&page=2", nil), http.StatusOK))
	require.Len(t, page2, 1)
	assert.Equal(t, pr2.PRID, page2[0].PRID)

	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/purchase-request?page=abc", nil),
		http.StatusBadRequest, "INVALID_REQUEST_QUERY")
	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/purchase-request?limit=abc", nil),
		http.StatusBadRequest, "INVALID_REQUEST_QUERY")
	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/purchase-request?status_pr=unknown", nil),
		http.StatusBadRequest, "INVALID_REQUEST_QUERY")
}

func TestFetchPurchaseRequestWithDetailsEndUserFlow(t *testing.T) {
	f := newFixture()

	company := f.createCompany(t, "indoguna")
	requester := f.createUser(t, "Dimas Ananda", "requester")
	reviewer := f.createUser(t, "Rina Wati", "reviewer")
	approver := f.createUser(t, "Siti Rahma", "approver")
	pr := f.createPR(t, company.CompanyID, requester.UserID, reviewer.UserID, approver.UserID, "requested")

	env := unwrap(t, request(t, f.api, http.MethodGet, "/api/v1/purchase-request/"+pr.PRID, nil), http.StatusOK)
	assert.Contains(t, string(env.Data), `"purchase_request_data"`)
	assert.Contains(t, string(env.Data), `"purchase_request_details_data"`)

	var got dto.PRWithDetail
	require.NoError(t, json.Unmarshal(env.Data, &got))
	assert.Equal(t, uuid.MustParse(pr.PRID), got.PRResponse.PRID)
	assert.Equal(t, uuid.MustParse(company.CompanyID), got.PRResponse.CompanyID)
	assert.Equal(t, uuid.MustParse(requester.UserID), got.PRResponse.RequesterID)
	assert.Equal(t, uuid.MustParse(reviewer.UserID), got.PRResponse.ReviewerID)
	assert.Equal(t, uuid.MustParse(approver.UserID), got.PRResponse.ApproverID)
	assert.Equal(t, "PR requested", got.PRResponse.Description)
	assert.Equal(t, "requested", got.PRResponse.StatusPR)

	require.Len(t, got.PRDetailsResponse, 1)
	_, err := uuid.Parse(got.PRDetailsResponse[0].PRDetailID.String())
	require.NoError(t, err)
	assert.Equal(t, uuid.MustParse(pr.PRID), got.PRDetailsResponse[0].PRID)
	assert.Equal(t, "Item", got.PRDetailsResponse[0].ItemName)
	assert.Equal(t, "Desc", got.PRDetailsResponse[0].Description)
	assert.Equal(t, 1, got.PRDetailsResponse[0].Quantity)
	assert.Equal(t, "User", got.PRDetailsResponse[0].UserReq)
	require.NotNil(t, got.PRDetailsResponse[0].PriceItem)
	assert.Equal(t, "1000", got.PRDetailsResponse[0].PriceItem.String())

	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/purchase-request/not-a-uuid", nil),
		http.StatusBadRequest, "INVALID_PATH_VALUE")
	assertError(t, request(t, f.api, http.MethodGet, "/api/v1/purchase-request/"+uuid.NewString(), nil),
		http.StatusNotFound, "PR_NOT_FOUND")
}

func clonePayload(src map[string]any) map[string]any {
	out := make(map[string]any, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}
