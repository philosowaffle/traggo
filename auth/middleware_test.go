package auth

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMiddleware_noAuthentication_noAuthentication(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	spy := &requestSpy{}

	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/test", nil))

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_query_notExistingToken_noAuthentication(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	spy := &requestSpy{}

	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/test?token=abc", nil))

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_query_validToken_authenticates(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	builder := db.User(1)
	user := builder.User
	device := builder.NewDevice(2, "abc", "test")
	spy := &requestSpy{}

	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/test?token=abc", nil))

	ctx := spy.req.Context()
	assert.Equal(t, &user, GetUser(ctx))

	device.ActiveAt = now
	assert.Equal(t, &device, GetDevice(ctx))
}

func TestMiddleware_header_notExistingToken_noAuthentication(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	spy := &requestSpy{}

	request := httptest.NewRequest("GET", "/test?token=abc", nil)
	request.Header["Authorization"] = []string{"traggo abc"}
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_header_validToken_authenticates(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	builder := db.User(1)
	user := builder.User
	device := builder.NewDevice(2, "abc", "test")
	spy := &requestSpy{}

	request := httptest.NewRequest("GET", "/test", nil)
	request.Header.Set("Authorization", "traggo abc")
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	assert.Equal(t, &user, GetUser(ctx))

	device.ActiveAt = now
	assert.Equal(t, &device, GetDevice(ctx))
}

func TestMiddleware_header_validToken_invalidAuthenticationType_noAuthentication(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(1).NewDevice(2, "abc", "test")
	spy := &requestSpy{}

	request := httptest.NewRequest("GET", "/test", nil)
	request.Header.Set("Authorization", "basic abc")

	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_cookie_notExistingToken_noAuthentication(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	spy := &requestSpy{}

	request := httptest.NewRequest("GET", "/test?token=abc", nil)
	request.AddCookie(&http.Cookie{
		Name:  "traggo",
		Value: "abc",
	})
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_cookie_validToken_authenticates(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	builder := db.User(1)
	user := builder.User
	device := builder.NewDevice(2, "abc", "test")
	spy := &requestSpy{}

	request := httptest.NewRequest("GET", "/test?token=abc", nil)
	request.AddCookie(&http.Cookie{
		Name:  "traggo",
		Value: "abc",
	})
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	assert.Equal(t, &user, GetUser(ctx))

	device.ActiveAt = now
	assert.Equal(t, &device, GetDevice(ctx))
}

func TestMiddleware_createSession_setsCookie(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	spy := &requestSpy{}
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("GET", "/test", nil)
	Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

	ctx := spy.req.Context()
	GetCreateSession(ctx)("new token", 60)

	cookieHeader := recorder.Header().Get("Set-Cookie")
	assert.Equal(t, `traggo="new token"; Path=/; Max-Age=60; HttpOnly; SameSite=Lax`, cookieHeader)
}

func TestMiddleware_noCallbackExecuted_noCookieSet(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	spy := &requestSpy{}
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("GET", "/test", nil)
	Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

	cookieHeader := recorder.Header().Get("Set-Cookie")
	assert.Equal(t, "", cookieHeader)
}

func TestMiddleware_destroySession_destroysCookie(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	spy := &requestSpy{}
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("GET", "/test", nil)
	Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

	ctx := spy.req.Context()
	GetDestroySession(ctx)()

	cookieHeader := recorder.Header().Get("Set-Cookie")
	assert.Equal(t, "traggo=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax", cookieHeader)
}

func TestMiddleware_impersonate_no_admin(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	builder := db.User(1)
	builder.NewDevice(2, "abc", "test")
	spy := &requestSpy{}
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("GET", "/test?token=abc", nil)
	request.Header.Set("X-Traggo-Impersonate", "empty")
	Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_impersonate_invalid_personate_header(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	builder := db.User(1)
	user := builder.User
	user.Admin = true
	db.Save(user)
	builder.NewDevice(2, "abc", "test")
	spy := &requestSpy{}
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("GET", "/test?token=abc", nil)
	request.Header.Set("X-Traggo-Impersonate", "invalid")
	Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_impersonate_non_existing_user(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	builder := db.User(1)
	user := builder.User
	user.Admin = true
	db.Save(user)
	builder.NewDevice(2, "abc", "test")
	spy := &requestSpy{}
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("GET", "/test?token=abc", nil)
	request.Header.Set("X-Traggo-Impersonate", "42")
	Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_impersonate_happy(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	admin_builder := db.User(1)
	admin_user := admin_builder.User
	admin_user.Admin = true
	db.Save(admin_user)
	admin_device := admin_builder.NewDevice(2, "abc", "test")

	builder := db.User(2)
	user := builder.User

	spy := &requestSpy{}
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("GET", "/test?token=abc", nil)
	request.Header.Set("X-Traggo-Impersonate", "2")
	Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, 200, response.StatusCode)

	ctx := spy.req.Context()
	assert.Equal(t, &user, GetUser(ctx))

	admin_device.ActiveAt = now
	assert.Equal(t, &admin_device, GetDevice(ctx))
}

func TestMiddleware_cookie_refresh_setsHardenedCookie(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")

	for name, tc := range map[string]struct {
		modify   func(*http.Request)
		expected string
	}{
		"http": {
			expected: `traggo=abc; Path=/; Max-Age=31536000; HttpOnly; SameSite=Lax`,
		},
		"https via forwarded proto": {
			modify:   func(r *http.Request) { r.Header.Set("X-Forwarded-Proto", "https") },
			expected: `traggo=abc; Path=/; Max-Age=31536000; HttpOnly; Secure; SameSite=Lax`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			timeDispose := fakeTime(now)
			defer timeDispose()

			db := test.InMemoryDB(t)
			defer db.Close()
			db.User(1).NewDevice(2, "abc", "test")
			spy := &requestSpy{}
			recorder := httptest.NewRecorder()

			request := httptest.NewRequest("GET", "/test", nil)
			request.AddCookie(&http.Cookie{
				Name:  "traggo",
				Value: "abc",
			})
			if tc.modify != nil {
				tc.modify(request)
			}
			Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

			ctx := spy.req.Context()
			assert.NotNil(t, GetUser(ctx))
			assert.Equal(t, tc.expected, recorder.Header().Get("Set-Cookie"))
		})
	}
}

func TestGetCreateSession_panicsWhenMiddlewareWasNotExecuted(t *testing.T) {
	assert.Panics(t, func() {
		GetCreateSession(context.Background())
	})
}

func TestGetDestroySession_panicsWhenMiddlewareWasNotExecuted(t *testing.T) {
	assert.Panics(t, func() {
		GetDestroySession(context.Background())
	})
}

type requestSpy struct {
	req *http.Request
}

func (s *requestSpy) ServeHTTP(_ http.ResponseWriter, req *http.Request) {
	s.req = req
}

func TestMiddleware_createSession_secureWhenHttps(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()

	for name, mod := range map[string]func(*http.Request){
		"forwarded proto": func(r *http.Request) { r.Header.Set("X-Forwarded-Proto", "https") },
		"tls":             func(r *http.Request) { r.TLS = &tls.ConnectionState{} },
	} {
		t.Run(name, func(t *testing.T) {
			spy := &requestSpy{}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest("GET", "/test", nil)
			mod(request)
			Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

			GetCreateSession(spy.req.Context())("token", 60)

			assert.Equal(t, `traggo=token; Path=/; Max-Age=60; HttpOnly; Secure; SameSite=Lax`, recorder.Header().Get("Set-Cookie"))
		})
	}
}

func TestMiddleware_createSession_respectsForceSecureCookie(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()

	for name, tc := range map[string]struct {
		force    bool
		expected string
	}{
		"force off on plain http": {
			force:    false,
			expected: `traggo=token; Path=/; Max-Age=60; HttpOnly; SameSite=Lax`,
		},
		"force on with plain http": {
			force:    true,
			expected: `traggo=token; Path=/; Max-Age=60; HttpOnly; Secure; SameSite=Lax`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			spy := &requestSpy{}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest("GET", "/test", nil)
			Middleware(db.DB, Options{ForceSecureCookie: tc.force})(spy).ServeHTTP(recorder, request)

			GetCreateSession(spy.req.Context())("token", 60)

			assert.Equal(t, tc.expected, recorder.Header().Get("Set-Cookie"))
		})
	}
}

func TestMiddleware_cookie_refresh_respectsForceSecureCookie(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")

	for name, tc := range map[string]struct {
		force    bool
		expected string
	}{
		"force off on plain http": {
			force:    false,
			expected: `traggo=abc; Path=/; Max-Age=31536000; HttpOnly; SameSite=Lax`,
		},
		"force on with plain http": {
			force:    true,
			expected: `traggo=abc; Path=/; Max-Age=31536000; HttpOnly; Secure; SameSite=Lax`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			timeDispose := fakeTime(now)
			defer timeDispose()

			db := test.InMemoryDB(t)
			defer db.Close()
			db.User(1).NewDevice(2, "abc", "test")
			spy := &requestSpy{}
			recorder := httptest.NewRecorder()

			request := httptest.NewRequest("GET", "/test", nil)
			request.AddCookie(&http.Cookie{Name: "traggo", Value: "abc"})
			Middleware(db.DB, Options{ForceSecureCookie: tc.force})(spy).ServeHTTP(recorder, request)

			ctx := spy.req.Context()
			assert.NotNil(t, GetUser(ctx))
			assert.Equal(t, tc.expected, recorder.Header().Get("Set-Cookie"))
		})
	}
}

func TestMiddleware_expiredDeviceCookie_noAuthClearsCookieAndDeletesDevice(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")

	for name, tc := range map[string]struct {
		type_    model.DeviceType
		activeAt time.Time
	}{
		"short expiry": {type_: model.TypeShortExpiry, activeAt: now.Add(-time.Hour - time.Second)},
		"long expiry":  {type_: model.TypeLongExpiry, activeAt: now.Add(-30*24*time.Hour - time.Second)},
	} {
		t.Run(name, func(t *testing.T) {
			timeDispose := fakeTime(now)
			defer timeDispose()

			db := test.InMemoryDB(t)
			defer db.Close()
			device := db.User(1).NewDevice(2, "abc", "test")
			device.Type = tc.type_
			device.ActiveAt = tc.activeAt
			db.Save(&device)

			spy := &requestSpy{}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest("GET", "/test", nil)
			request.AddCookie(&http.Cookie{Name: "traggo", Value: "abc"})
			Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

			ctx := spy.req.Context()
			assert.Nil(t, GetUser(ctx))
			assert.Nil(t, GetDevice(ctx))
			assert.Equal(t, "traggo=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax", recorder.Header().Get("Set-Cookie"))
			assertDeviceCount(t, db, 0)
		})
	}
}

func TestMiddleware_expiredDeviceHeader_noAuthNoCookieAndDeletesDevice(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	device := db.User(1).NewDevice(2, "abc", "test")
	device.Type = model.TypeShortExpiry
	device.ActiveAt = now.Add(-time.Hour - time.Second)
	db.Save(&device)

	spy := &requestSpy{}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/test", nil)
	request.Header.Set("Authorization", "traggo abc")
	Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
	assert.Equal(t, "", recorder.Header().Get("Set-Cookie"))
	assertDeviceCount(t, db, 0)
}

func TestMiddleware_notExpiredShortExpiryDevice_authenticates(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	device := db.User(1).NewDevice(2, "abc", "test")
	device.Type = model.TypeShortExpiry
	device.ActiveAt = now.Add(-30 * time.Minute)
	db.Save(&device)

	spy := &requestSpy{}
	request := httptest.NewRequest("GET", "/test", nil)
	request.Header.Set("Authorization", "traggo abc")
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	require.NotNil(t, GetUser(ctx))
	require.NotNil(t, GetDevice(ctx))
	assert.Equal(t, device.ID, GetDevice(ctx).ID)
}

func assertDeviceCount(t *testing.T, db *test.Database, expected int) {
	count := new(int)
	db.Model(new(model.Device)).Count(count)
	assert.Equal(t, expected, *count)
}

func TestMiddleware_plaintextTokenRow_doesNotAuthenticate(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(1)
	db.Create(&model.Device{
		ID:        2,
		Token:     "abc",
		UserID:    1,
		Name:      "test",
		Type:      model.TypeNoExpiry,
		CreatedAt: test.Time("2009-06-30T18:30:00Z"),
		ActiveAt:  test.Time("2009-06-30T18:30:00Z"),
	})
	spy := &requestSpy{}

	request := httptest.NewRequest("GET", "/test", nil)
	request.Header.Set("Authorization", "traggo abc")
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_dbError_returns500(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(1).NewDevice(2, "abc", "test")
	db.DropTable(db.NewScope(&model.Device{}).TableName())
	spy := &requestSpy{}
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest("GET", "/test", nil)
	request.AddCookie(&http.Cookie{Name: "traggo", Value: "abc"})
	Middleware(db.DB, Options{})(spy).ServeHTTP(recorder, request)

	response := recorder.Result()
	assert.Equal(t, http.StatusInternalServerError, response.StatusCode)
	assert.Nil(t, spy.req)
	assert.Equal(t, "", recorder.Header().Get("Set-Cookie"))
}

func TestMiddleware_authorizationSchemes(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	for name, header := range map[string]string{
		"traggo lowercase": "traggo abc",
		"traggo uppercase": "Traggo abc",
		"bearer":           "Bearer abc",
		"bearer lowercase": "bearer abc",
		"bearer uppercase": "BEARER abc",
		"extra spaces":     "Bearer  abc ",
	} {
		t.Run(name, func(t *testing.T) {
			timeDispose := fakeTime(now)
			defer timeDispose()

			db := test.InMemoryDB(t)
			defer db.Close()
			user := db.User(1)
			user.NewDevice(2, "abc", "test")
			spy := &requestSpy{}

			request := httptest.NewRequest("GET", "/test", nil)
			request.Header.Set("Authorization", header)
			Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

			ctx := spy.req.Context()
			require.NotNil(t, GetUser(ctx))
			assert.Equal(t, user.User.ID, GetUser(ctx).ID)
			require.NotNil(t, GetDevice(ctx))
		})
	}
}

func TestMiddleware_authorizationSchemeBasic_noAuthentication(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	db.User(1).NewDevice(2, "abc", "test")
	spy := &requestSpy{}

	request := httptest.NewRequest("GET", "/test", nil)
	request.Header.Set("Authorization", "Basic abc")
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_absoluteExpiredDevice_noAuthAndDeletesDevice(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	device := db.User(1).NewDevice(2, "abc", "script")
	expired := now.Add(-time.Second)
	device.Type = model.TypeNoExpiry
	device.ActiveAt = now
	device.ExpiresAt = &expired
	db.Save(&device)

	spy := &requestSpy{}
	request := httptest.NewRequest("GET", "/test", nil)
	request.Header.Set("Authorization", "Bearer abc")
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
	assertDeviceCount(t, db, 0)
}

func TestMiddleware_revokedDevice_noAuthentication(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	device := db.User(1).NewDevice(2, "abc", "script")
	require.NoError(t, db.Delete(&device).Error)

	spy := &requestSpy{}
	request := httptest.NewRequest("GET", "/test", nil)
	request.Header.Set("Authorization", "Bearer abc")
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	assert.Nil(t, GetUser(ctx))
	assert.Nil(t, GetDevice(ctx))
}

func TestMiddleware_futureAbsoluteExpiryDevice_authenticates(t *testing.T) {
	now := test.Time("2018-06-30T18:30:00Z")
	timeDispose := fakeTime(now)
	defer timeDispose()

	db := test.InMemoryDB(t)
	defer db.Close()
	device := db.User(1).NewDevice(2, "abc", "script")
	future := now.Add(24 * time.Hour)
	device.Type = model.TypeNoExpiry
	device.ActiveAt = now
	device.ExpiresAt = &future
	db.Save(&device)

	spy := &requestSpy{}
	request := httptest.NewRequest("GET", "/test", nil)
	request.Header.Set("Authorization", "Bearer abc")
	Middleware(db.DB, Options{})(spy).ServeHTTP(httptest.NewRecorder(), request)

	ctx := spy.req.Context()
	require.NotNil(t, GetUser(ctx))
	require.NotNil(t, GetDevice(ctx))
}
