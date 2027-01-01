package device

import (
	"context"
	"errors"
	"time"

	"github.com/jinzhu/copier"
	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/auth/rand"
	"github.com/philosowaffle/traggo/auth/token"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/user/password"
)

var (
	timeNow          = time.Now
	randToken        = rand.Token
	comparePassword  = password.ComparePassword
	errUserPassWrong = errors.New("username/password combination does not exist")

	errPasswordLoginDisabled = errors.New("password login is disabled, use single sign-on")
)

// Login creates a device.
func (r *ResolverForDevice) Login(ctx context.Context, username string, pass string, deviceName string, deviceType gqlmodel.DeviceType, cookie bool) (*gqlmodel.Login, error) {
	if r.PasswordLoginDisabled {
		return nil, errPasswordLoginDisabled
	}
	if err := r.LoginLimiter.Reserve(username); err != nil {
		return nil, err
	}

	user := new(model.User)
	find := r.DB.Where("name = ?", username).Find(user)

	if find.RecordNotFound() {
		return nil, errUserPassWrong
	}
	if find.Error != nil {
		return nil, find.Error
	}

	if !comparePassword(user.Pass, []byte(pass)) {
		return nil, errUserPassWrong
	}

	r.LoginLimiter.Reset(username)
	return r.createDeviceInternal(ctx, user, deviceName, deviceType, nil, cookie)
}

// CreateDevice creates a device, optionally with an absolute expiry in days.
func (r *ResolverForDevice) CreateDevice(ctx context.Context, deviceName string, deviceType gqlmodel.DeviceType, expiresInDays *int) (*gqlmodel.Login, error) {

	user := auth.GetUser(ctx)

	var expiresAt *time.Time
	if expiresInDays != nil {
		if *expiresInDays < 1 || *expiresInDays > 3650 {
			return nil, errors.New("expiresInDays must be between 1 and 3650")
		}
		expiry := timeNow().UTC().AddDate(0, 0, *expiresInDays)
		expiresAt = &expiry
	}

	return r.createDeviceInternal(ctx, user, deviceName, deviceType, expiresAt, false)
}

func (r *ResolverForDevice) createDeviceInternal(ctx context.Context, user *model.User, deviceName string, deviceType gqlmodel.DeviceType, expiresAt *time.Time, cookie bool) (*gqlmodel.Login, error) {
	device, rawToken, err := Create(r.DB, user, deviceName, model.DeviceType(deviceType), expiresAt)
	if err != nil {
		return nil, err
	}

	if cookie {
		auth.GetCreateSession(ctx)(rawToken, device.Type.Seconds())
	}

	gqlUser := &gqlmodel.User{}
	copier.Copy(gqlUser, user)
	gqlUser.LastProfileID = nil
	if user.LastProfileID != 0 {
		var count int
		if err := r.DB.Model(new(model.Profile)).
			Where("id = ? AND user_id = ?", user.LastProfileID, user.ID).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			id := user.LastProfileID
			gqlUser.LastProfileID = &id
		}
	}
	return &gqlmodel.Login{
		User:   gqlUser,
		Device: toGQLDevice(device),
		Token:  rawToken}, nil
}

// Create persists a new device for the user. It returns the device (Token holds the hash) and the raw token,
// which is the only value usable as a session cookie or Authorization header.
func Create(db *gorm.DB, user *model.User, deviceName string, deviceType model.DeviceType, expiresAt *time.Time) (*model.Device, string, error) {
	if err := deviceType.Valid(); err != nil {
		return nil, "", err
	}

	rawToken := randToken(20)
	hashedToken := token.Hash(rawToken)
	for {
		find := db.Where("token = ?", hashedToken).Find(new(model.Device))
		if find.RecordNotFound() {
			break
		}
		if find.Error != nil {
			return nil, "", find.Error
		}
		rawToken = randToken(20)
		hashedToken = token.Hash(rawToken)
	}

	now := timeNow()
	var absoluteExpiry *time.Time
	if expiresAt != nil {
		expiry := expiresAt.UTC()
		absoluteExpiry = &expiry
	}
	device := &model.Device{
		Token:     hashedToken,
		UserID:    user.ID,
		Name:      deviceName,
		Type:      deviceType,
		CreatedAt: now.UTC(),
		ActiveAt:  now.UTC(),
		ExpiresAt: absoluteExpiry,
	}

	if err := db.Create(device).Error; err != nil {
		return nil, "", err
	}
	return device, rawToken, nil
}
