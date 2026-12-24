package device

import (
	"context"
	"errors"
	"time"

	"github.com/jinzhu/copier"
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
)

// Login creates a device.
func (r *ResolverForDevice) Login(ctx context.Context, username string, pass string, deviceName string, deviceType gqlmodel.DeviceType, cookie bool) (*gqlmodel.Login, error) {
	if err := r.LoginLimiter.Reserve(username); err != nil {
		return nil, err
	}

	user := new(model.User)
	find := r.DB.Where("name = ?", username).Find(user)

	if find.RecordNotFound() {
		return nil, errUserPassWrong
	}

	if !comparePassword(user.Pass, []byte(pass)) {
		return nil, errUserPassWrong
	}

	r.LoginLimiter.Reset(username)
	return r.createDeviceInternal(ctx, user, deviceName, deviceType, cookie)
}

// CreateDevice creates a device.
func (r *ResolverForDevice) CreateDevice(ctx context.Context, deviceName string, deviceType gqlmodel.DeviceType) (*gqlmodel.Login, error) {

	user := auth.GetUser(ctx)

	return r.createDeviceInternal(ctx, user, deviceName, deviceType, false)
}

func (r *ResolverForDevice) createDeviceInternal(ctx context.Context, user *model.User, deviceName string, deviceType gqlmodel.DeviceType, cookie bool) (*gqlmodel.Login, error) {

	rawToken := randToken(20)
	hashedToken := token.Hash(rawToken)
	for !r.DB.Where("token = ?", hashedToken).Find(new(model.Device)).RecordNotFound() {
		rawToken = randToken(20)
		hashedToken = token.Hash(rawToken)
	}

	now := timeNow()
	device := &model.Device{
		Token:     hashedToken,
		UserID:    user.ID,
		Name:      deviceName,
		Type:      model.DeviceType(deviceType),
		CreatedAt: now.UTC(),
		ActiveAt:  now.UTC(),
	}

	if err := device.Type.Valid(); err != nil {
		return nil, err
	}

	if cookie {
		auth.GetCreateSession(ctx)(rawToken, device.Type.Seconds())
	}

	create := r.DB.Create(device)

	gqlUser := &gqlmodel.User{}
	copier.Copy(gqlUser, user)
	gqlDevice := &gqlmodel.Device{}
	copier.Copy(gqlDevice, device)
	return &gqlmodel.Login{
		User:   gqlUser,
		Device: gqlDevice,
		Token:  rawToken}, create.Error
}
