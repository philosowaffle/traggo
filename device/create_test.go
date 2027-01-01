package device

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/auth/token"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
	"github.com/philosowaffle/traggo/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	existingPassword = []byte{1}
)

func TestGQL_Login_fails_userDoesNotExist(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	resolver := ResolverForDevice{DB: db.DB}
	login, err := resolver.Login(
		context.Background(),
		"jmattheis",
		"123",
		"test",
		gqlmodel.DeviceTypeLongExpiry,
		false)

	assert.Nil(t, login)
	assert.Equal(t, errUserPassWrong, err)
	assertDeviceCount(t, db, 0)
}

func TestGQL_Login_fails_wrongPass(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.Create(&model.User{
		Name: "jmattheis",
		ID:   1,
		Pass: existingPassword,
	})
	pwDispose := fakePassword()
	defer pwDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	resolver := ResolverForDevice{DB: db.DB}
	login, err := resolver.Login(
		context.Background(),
		"jmattheis",
		"123",
		"test",
		gqlmodel.DeviceTypeLongExpiry,
		false)

	assert.Nil(t, login)
	assert.Equal(t, errUserPassWrong, err)
	assertDeviceCount(t, db, 0)
}

func TestGQL_Login_succeeds(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.Create(&model.User{
		Name: "jmattheis",
		ID:   1,
		Pass: existingPassword,
	})
	pwDispose := fakePassword()
	defer pwDispose()

	tokenDispose := fakeToken("firstToken")
	defer tokenDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	resolver := ResolverForDevice{DB: db.DB}
	login, err := resolver.Login(
		context.Background(),
		"jmattheis",
		"unicorn",
		"test",
		gqlmodel.DeviceTypeLongExpiry,
		false)

	assert.Nil(t, err)

	expected := &gqlmodel.Login{
		Token: "firstToken",
		User:  &gqlmodel.User{Admin: false, ID: 1, Name: "jmattheis"},
		Device: &gqlmodel.Device{
			ID:        1,
			Name:      "test",
			Type:      gqlmodel.DeviceTypeLongExpiry,
			CreatedAt: model.Time(now.UTC()),
			ActiveAt:  model.Time(now.UTC()),
		},
	}
	assert.Equal(t, expected, login)
	assertDeviceCount(t, db, 1)
	var stored model.Device
	require.Nil(t, db.First(&stored).Error)
	require.Equal(t, token.Hash("firstToken"), stored.Token)
}

func TestGQL_CreateDevice_succeeds(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := &model.User{
		Name: "jmattheis",
		ID:   1,
		Pass: existingPassword,
	}
	db.Create(user)
	pwDispose := fakePassword()
	defer pwDispose()

	tokenDispose := fakeToken("firstToken")
	defer tokenDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	resolver := ResolverForDevice{DB: db.DB}
	login, err := resolver.CreateDevice(
		auth.WithUser(context.Background(), user),
		"test",
		gqlmodel.DeviceTypeLongExpiry,
		nil)

	assert.Nil(t, err)

	expected := &gqlmodel.Login{
		Token: "firstToken",
		User:  &gqlmodel.User{Admin: false, ID: 1, Name: "jmattheis"},
		Device: &gqlmodel.Device{
			ID:        1,
			Name:      "test",
			Type:      gqlmodel.DeviceTypeLongExpiry,
			CreatedAt: model.Time(now.UTC()),
			ActiveAt:  model.Time(now.UTC()),
		},
	}
	assert.Equal(t, expected, login)
	assertDeviceCount(t, db, 1)
	var stored model.Device
	require.Nil(t, db.First(&stored).Error)
	require.Equal(t, token.Hash("firstToken"), stored.Token)
}

func TestGQL_Login_setsCookie(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.Create(&model.User{
		Name: "jmattheis",
		ID:   1,
		Pass: existingPassword,
	})
	pwDispose := fakePassword()
	defer pwDispose()

	tokenDispose := fakeToken("firstToken")
	defer tokenDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	resolver := ResolverForDevice{DB: db.DB}

	createSessionToken := ""
	createSessionAge := 0

	_, err := resolver.Login(
		auth.WithCreateSession(context.Background(), func(token string, age int) {
			createSessionToken = token
			createSessionAge = age
		}),
		"jmattheis",
		"unicorn",
		"test",
		gqlmodel.DeviceTypeShortExpiry,
		true)

	assert.Nil(t, err)

	assert.Equal(t, "firstToken", createSessionToken)
	assert.Equal(t, 60*60, createSessionAge)
	assertDeviceCount(t, db, 1)
}

func TestGQL_Login_succeeds_withExistingToken(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.Create(&model.User{
		Name: "jmattheis",
		ID:   1,
		Pass: existingPassword,
	})
	db.Create(&model.Device{
		Name:   "test",
		ID:     1,
		Token:  token.Hash("firstToken"),
		UserID: 1,
	})
	pwDispose := fakePassword()
	defer pwDispose()

	tokenDispose := fakeToken("firstToken", "secondToken")
	defer tokenDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	resolver := ResolverForDevice{DB: db.DB}
	login, err := resolver.Login(
		context.Background(),
		"jmattheis",
		"unicorn",
		"test",
		gqlmodel.DeviceTypeShortExpiry,
		false)

	assert.Nil(t, err)

	assert.Equal(t, "secondToken", login.Token)
	assertDeviceCount(t, db, 2)
}

func TestGQL_Login_throttlesAfterRepeatedFailures(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.Create(&model.User{
		Name: "jmattheis",
		ID:   1,
		Pass: existingPassword,
	})
	pwDispose := fakePassword()
	defer pwDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	limiter := NewLoginLimiter(3, 15*time.Minute)
	resolver := ResolverForDevice{DB: db.DB, LoginLimiter: limiter}

	for i := 0; i < 3; i++ {
		login, err := resolver.Login(
			context.Background(),
			"jmattheis",
			"wrong",
			"test",
			gqlmodel.DeviceTypeLongExpiry,
			false)
		assert.Nil(t, login)
		assert.Equal(t, errUserPassWrong, err)
	}

	login, err := resolver.Login(
		context.Background(),
		"jmattheis",
		"unicorn",
		"test",
		gqlmodel.DeviceTypeLongExpiry,
		false)
	assert.Nil(t, login)
	assert.Equal(t, errTooManyAttempts, err)
	assertDeviceCount(t, db, 0)
}

func TestGQL_Login_successResetsThrottleCounter(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.Create(&model.User{
		Name: "jmattheis",
		ID:   1,
		Pass: existingPassword,
	})
	pwDispose := fakePassword()
	defer pwDispose()

	tokenDispose := fakeToken("firstToken", "secondToken")
	defer tokenDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	limiter := NewLoginLimiter(3, 15*time.Minute)
	resolver := ResolverForDevice{DB: db.DB, LoginLimiter: limiter}

	_, err := resolver.Login(context.Background(), "jmattheis", "wrong", "test", gqlmodel.DeviceTypeLongExpiry, false)
	assert.Equal(t, errUserPassWrong, err)

	_, err = resolver.Login(context.Background(), "jmattheis", "unicorn", "test", gqlmodel.DeviceTypeLongExpiry, false)
	assert.Nil(t, err)

	_, err = resolver.Login(context.Background(), "jmattheis", "wrong", "test", gqlmodel.DeviceTypeLongExpiry, false)
	assert.Equal(t, errUserPassWrong, err)

	_, err = resolver.Login(context.Background(), "jmattheis", "unicorn", "test", gqlmodel.DeviceTypeLongExpiry, false)
	assert.Nil(t, err)
	assertDeviceCount(t, db, 2)
}

func TestGQL_Login_repeatedSuccessfulLoginsUnaffected(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.Create(&model.User{
		Name: "jmattheis",
		ID:   1,
		Pass: existingPassword,
	})
	pwDispose := fakePassword()
	defer pwDispose()

	tokenDispose := fakeToken("firstToken", "secondToken", "thirdToken")
	defer tokenDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	limiter := NewLoginLimiter(1, 15*time.Minute)
	resolver := ResolverForDevice{DB: db.DB, LoginLimiter: limiter}

	for i := 0; i < 3; i++ {
		_, err := resolver.Login(context.Background(), "jmattheis", "unicorn", "test", gqlmodel.DeviceTypeLongExpiry, false)
		assert.Nil(t, err)
	}
	assertDeviceCount(t, db, 3)
}

func TestGQL_CreateDevice_withExpiryDays(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := &model.User{Name: "jmattheis", ID: 1, Pass: existingPassword}
	db.Create(user)

	tokenDispose := fakeToken("firstToken")
	defer tokenDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	days := 30
	resolver := ResolverForDevice{DB: db.DB}
	login, err := resolver.CreateDevice(
		auth.WithUser(context.Background(), user),
		"script",
		gqlmodel.DeviceTypeNoExpiry,
		&days)
	require.NoError(t, err)

	expectedExpiry := now.UTC().AddDate(0, 0, 30)
	require.NotNil(t, login.Device.ExpiresAt)
	assert.Equal(t, model.Time(expectedExpiry), *login.Device.ExpiresAt)
	assert.Equal(t, gqlmodel.DeviceTypeNoExpiry, login.Device.Type)

	var stored model.Device
	require.NoError(t, db.First(&stored).Error)
	require.NotNil(t, stored.ExpiresAt)
	assert.Equal(t, expectedExpiry, stored.ExpiresAt.UTC())
}

func TestGQL_CreateDevice_withoutExpiryDays(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := &model.User{Name: "jmattheis", ID: 1, Pass: existingPassword}
	db.Create(user)

	tokenDispose := fakeToken("firstToken")
	defer tokenDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	resolver := ResolverForDevice{DB: db.DB}
	login, err := resolver.CreateDevice(
		auth.WithUser(context.Background(), user),
		"script",
		gqlmodel.DeviceTypeNoExpiry,
		nil)
	require.NoError(t, err)
	require.Nil(t, login.Device.ExpiresAt)

	var stored model.Device
	require.NoError(t, db.First(&stored).Error)
	require.Nil(t, stored.ExpiresAt)
}

func TestGQL_CreateDevice_rejectsInvalidExpiryDays(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := &model.User{Name: "jmattheis", ID: 1, Pass: existingPassword}
	db.Create(user)

	resolver := ResolverForDevice{DB: db.DB}
	for _, days := range []int{0, -1, 3651} {
		value := days
		login, err := resolver.CreateDevice(
			auth.WithUser(context.Background(), user),
			"script",
			gqlmodel.DeviceTypeNoExpiry,
			&value)
		require.Nil(t, login)
		require.EqualError(t, err, "expiresInDays must be between 1 and 3650")
	}
	assertDeviceCount(t, db, 0)
}

func fakePassword() func() {
	old := comparePassword
	comparePassword = func(hashedPassword, password []byte) bool {
		return bytes.Equal(password, []byte("unicorn")) && bytes.Equal(hashedPassword, existingPassword)
	}
	return func() {
		comparePassword = old
	}
}

func fakeTime(t time.Time) func() {
	old := timeNow
	timeNow = func() time.Time {
		return t
	}
	return func() {
		timeNow = old
	}
}

func fakeToken(token ...string) func() {
	old := randToken
	remaining := token
	randToken = func(n int) string {
		if len(remaining) > 0 {
			used := remaining[0]
			remaining = remaining[1:]
			return used
		}
		panic("oops no token specified")
	}
	return func() {
		randToken = old
	}
}

func TestGQL_Login_fails_passwordLoginDisabled(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.Create(&model.User{Name: "jmattheis", ID: 1, Pass: existingPassword})
	pwDispose := fakePassword()
	defer pwDispose()

	resolver := ResolverForDevice{DB: db.DB, PasswordLoginDisabled: true}
	login, err := resolver.Login(context.Background(), "jmattheis", "123", "test", gqlmodel.DeviceTypeLongExpiry, false)

	assert.Nil(t, login)
	assert.Equal(t, errPasswordLoginDisabled, err)
	assertDeviceCount(t, db, 0)
}

func TestGQL_Login_passwordLoginDisabledDoesNotUseLimiter(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	db.Create(&model.User{Name: "jmattheis", ID: 1, Pass: existingPassword})
	pwDispose := fakePassword()
	defer pwDispose()

	limiter := NewLoginLimiter(1, 15*time.Minute)
	resolver := ResolverForDevice{DB: db.DB, LoginLimiter: limiter, PasswordLoginDisabled: true}
	for i := 0; i < 2; i++ {
		login, err := resolver.Login(context.Background(), "jmattheis", "unicorn", "test", gqlmodel.DeviceTypeLongExpiry, false)
		assert.Nil(t, login)
		assert.Equal(t, errPasswordLoginDisabled, err)
	}
	assertDeviceCount(t, db, 0)
}

func TestCreate_returnsRawTokenAndStoresHash(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := &model.User{Name: "jmattheis", ID: 1, Pass: existingPassword}
	db.Create(user)

	tokenDispose := fakeToken("rawToken")
	defer tokenDispose()

	now := test.Time("2018-06-30T18:30:00+02:00")
	timeDispose := fakeTime(now)
	defer timeDispose()

	created, rawToken, err := Create(db.DB, user, "test", model.TypeLongExpiry, nil)
	require.NoError(t, err)
	assert.Equal(t, "rawToken", rawToken)
	assert.Equal(t, token.Hash(rawToken), created.Token)
	assert.NotEqual(t, rawToken, created.Token)
	var stored model.Device
	require.Nil(t, db.First(&stored).Error)
	assert.Equal(t, token.Hash(rawToken), stored.Token)
	assert.Equal(t, now.UTC(), stored.CreatedAt)
	assert.Equal(t, now.UTC(), stored.ActiveAt)
}

func TestCreate_tokenLookupError(t *testing.T) {
	db := test.InMemoryDB(t)
	defer db.Close()
	user := db.User(1).User
	db.DropTable(db.NewScope(&model.Device{}).TableName())

	tokenDispose := fakeToken("firstToken")
	defer tokenDispose()

	created, rawToken, err := Create(db.DB, &user, "test", model.TypeLongExpiry, nil)
	require.Nil(t, created)
	require.Equal(t, "", rawToken)
	require.Error(t, err)
}
