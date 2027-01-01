package auth

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth/token"
	"github.com/philosowaffle/traggo/model"
	"github.com/rs/zerolog/log"
)

type key string

var (
	traggoSession         = "traggo"
	createSessionKey  key = "createSession"
	destroySessionKey key = "destroySession"
	userKey           key = "user"
	deviceKey         key = "device"
	profileHeaderKey  key = "profileHeader"
)

// Options configures the auth middleware.
type Options struct {
	ForceSecureCookie bool
}

// Middleware is the auth middleware which sets user and device context parameters.
func Middleware(db *gorm.DB, opts Options) mux.MiddlewareFunc {
	return func(handler http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			request = request.WithContext(WithProfileHeader(request.Context(), request.Header.Get("X-Traggo-Profile")))
			req, err := reqisterUser(request, writer, db, opts)
			if err != nil {
				log.Error().Err(err).Msg("auth: database error")
				http.Error(writer, "internal server error", http.StatusInternalServerError)
				return
			}
			handler.ServeHTTP(writer, sessionCallbacks(req, writer, opts))
		})
	}
}

// sessionCookie builds the session cookie. It is not readable by scripts, only sent with same-site requests or
// top-level navigations and, if the request was made over https (also behind a proxy), only sent over https.
//
// X-Forwarded-Proto is trusted unconditionally: it can only add Secure, so spoofing it on plain HTTP at worst makes
// the sender's own browser drop the cookie. Gating it would break existing HTTPS reverse-proxy deployments.
func sessionCookie(request *http.Request, opts Options, token string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     traggoSession,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   opts.ForceSecureCookie || request.TLS != nil || request.Header.Get("X-Forwarded-Proto") == "https",
	}
}

func sessionCallbacks(request *http.Request, writer http.ResponseWriter, opts Options) *http.Request {
	createSession := func(token string, maxAge int) {
		http.SetCookie(writer, sessionCookie(request, opts, token, maxAge))
	}
	destroySession := func() {
		http.SetCookie(writer, sessionCookie(request, opts, "", -1))
	}
	return request.WithContext(WithDestroySession(WithCreateSession(request.Context(), createSession), destroySession))
}

func reqisterUser(request *http.Request, writer http.ResponseWriter, db *gorm.DB, opts Options) (*http.Request, error) {
	rawToken, err := getToken(request)
	if err != nil {
		return request, nil
	}

	device := &model.Device{}
	find := db.Where("token = ?", token.Hash(rawToken)).Find(device)
	if find.RecordNotFound() {
		log.Debug().Msg("No device with token found")
		return request, nil
	}
	if find.Error != nil {
		return nil, find.Error
	}

	if device.Expired(timeNow()) {
		if err := db.Delete(device).Error; err != nil {
			log.Warn().Err(err).Int("deviceID", device.ID).Msg("auth: unable to delete expired device")
		}
		if c, err := request.Cookie(traggoSession); err == nil && c.Value == rawToken {
			http.SetCookie(writer, sessionCookie(request, opts, "", -1))
		}
		return request, nil
	}

	user := &model.User{}
	find = db.Find(user, device.UserID)
	if find.RecordNotFound() {
		log.Panic().Int("userID", device.UserID).Int("deviceID", device.ID).Msg("User not found")
	}
	if find.Error != nil {
		return nil, find.Error
	}
	log.Debug().Int("userid", device.UserID).Str("username", user.Name).Msg("User found")

	impersonate := request.Header.Get("X-Traggo-Impersonate")
	if impersonate != "" {
		if !user.Admin {
			log.Info().Str("impersonate", impersonate).Msg("Trying to impersonate without being admin")
			return request, nil
		}
		userID, err := strconv.Atoi(impersonate)
		if err != nil {
			log.Info().Str("impersonate", impersonate).Msg("Unable to parse impersonation header")
			return request, nil
		}
		impersonateUser := &model.User{}
		find = db.Find(impersonateUser, userID)
		if find.RecordNotFound() {
			log.Info().Int("userid", userID).Msg("Impersonation user not found")
			return request, nil
		}
		if find.Error != nil {
			return nil, find.Error
		}
		user = impersonateUser
		log.Info().Str("username", user.Name).Msg("Impersonation user")
	}

	if device.ActiveAt.Before(timeNow().Add(5 * -time.Minute)) {
		log.Debug().Int("deviceId", device.ID).Str("deviceName", device.Name).Msg("update device activeAt")
		device.ActiveAt = timeNow()
		// Best-effort: sliding the activity timestamp must not fail the request.
		if err := db.Save(device).Error; err != nil {
			log.Warn().Err(err).Int("deviceID", device.ID).Msg("auth: unable to update device activeAt")
		}

		if cookie, err := request.Cookie(traggoSession); err == nil && cookie != nil {
			http.SetCookie(writer, sessionCookie(request, opts, cookie.Value, device.Type.Seconds()))
		}
	}

	return request.WithContext(WithUser(WithDevice(request.Context(), device), user)), nil
}

func getToken(request *http.Request) (string, error) {
	if value := strings.TrimSpace(request.Header.Get("Authorization")); value != "" {
		parts := strings.SplitN(value, " ", 2)
		if len(parts) == 2 {
			scheme := strings.ToLower(parts[0])
			if scheme == "traggo" || scheme == "bearer" {
				key := strings.TrimSpace(parts[1])
				if key != "" {
					log.Debug().Msg("Using authorization header for authentication")
					return key, nil
				}
			}
		}
	}

	if cookie, err := request.Cookie("traggo"); err == nil && cookie != nil && cookie.Value != "" {
		log.Debug().Msg("Using cookie for authentication")
		return cookie.Value, nil
	}

	if token := request.FormValue("token"); token != "" {
		log.Debug().Msg("Using query parameter for authentication")
		return token, nil
	}

	return "", errors.New("no token found")
}

// WithDevice adds the authenticated device to the context.
func WithDevice(ctx context.Context, device *model.Device) context.Context {
	return context.WithValue(
		ctx,
		deviceKey,
		device)
}

// WithUser adds the authenticated user to the context.
func WithUser(ctx context.Context, user *model.User) context.Context {
	return context.WithValue(
		ctx,
		userKey,
		user)
}

// WithCreateSession adds the create session method
func WithCreateSession(ctx context.Context, f func(token string, age int)) context.Context {
	return context.WithValue(ctx, createSessionKey, f)
}

// WithDestroySession adds the destroy session method
func WithDestroySession(ctx context.Context, f func()) context.Context {
	return context.WithValue(ctx, destroySessionKey, f)
}

// WithProfileHeader adds the raw X-Traggo-Profile header value to the context.
func WithProfileHeader(ctx context.Context, header string) context.Context {
	return context.WithValue(ctx, profileHeaderKey, header)
}

// GetProfileHeader returns the raw X-Traggo-Profile header value, or "" when absent.
func GetProfileHeader(ctx context.Context) string {
	if header, ok := ctx.Value(profileHeaderKey).(string); ok {
		return header
	}
	return ""
}

// GetUser returns the authenticated user or panics.
func GetUser(ctx context.Context) *model.User {
	if user, ok := ctx.Value(userKey).(*model.User); ok {
		return user
	}
	return nil
}

// GetDevice returns the authenticated device or nil.
func GetDevice(ctx context.Context) *model.Device {
	if device, ok := ctx.Value(deviceKey).(*model.Device); ok {
		return device
	}
	return nil
}

// GetCreateSession gets the create session callback
func GetCreateSession(ctx context.Context) func(token string, age int) {
	if f, ok := ctx.Value(createSessionKey).(func(string, int)); ok {
		return f
	}
	panic("create session must exist")
}

// GetDestroySession gets the destroy session callback
func GetDestroySession(ctx context.Context) func() {
	if f, ok := ctx.Value(destroySessionKey).(func()); ok {
		return f
	}
	panic("create session must exist")
}
