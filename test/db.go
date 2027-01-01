package test

import (
	"fmt"
	"strings"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth/token"
	"github.com/philosowaffle/traggo/database"
	"github.com/philosowaffle/traggo/model"
	"github.com/stretchr/testify/assert"
)

// InMemoryDB create a in memory database for testing.
func InMemoryDB(t assert.TestingT) *Database {
	db, err := database.New("sqlite3", "file::memory:?mode=memory&cache=shared")
	assert.Nil(t, err)
	return &Database{DB: db, t: t}
}

// Database wraps the gorm.DB and provides helper methods
type Database struct {
	*gorm.DB
	t assert.TestingT
}

// FailWrites installs a SQLite trigger that aborts every op ("INSERT"|"UPDATE"|"DELETE") on table.
func (d *Database) FailWrites(table, op string) {
	assert.Nil(d.t, d.Exec(fmt.Sprintf(
		"CREATE TRIGGER fail_%s_%s BEFORE %s ON %s BEGIN SELECT RAISE(ABORT, 'forced failure'); END;",
		strings.ToLower(op), table, op, table)).Error)
}

// DropTable makes every read of table fail with "no such table".
func (d *Database) DropTable(table string) {
	assert.Nil(d.t, d.Exec("DROP TABLE "+table).Error)
}

// User creates a user
func (d *Database) User(id int) *UserWithDatabase {
	user := d.NewUser(id, fmt.Sprint("test", id), false)
	profile, err := database.EnsureDefaultProfile(d.DB, user.ID)
	assert.Nil(d.t, err)
	return &UserWithDatabase{
		User:    user,
		Profile: profile,
		DB:      d.DB,
		t:       d.t,
	}
}

// UserWithDatabase wraps gorm.DB and provides helper methods
type UserWithDatabase struct {
	User    model.User
	Profile model.Profile
	*gorm.DB
	t assert.TestingT
}

// InProfile returns a helper for another profile of the same user.
func (d *UserWithDatabase) InProfile(name string) *UserWithDatabase {
	profile := model.Profile{UserID: d.User.ID, Name: name}
	assert.Nil(d.t, d.DB.Create(&profile).Error)
	return &UserWithDatabase{
		User:    d.User,
		Profile: profile,
		DB:      d.DB,
		t:       d.t,
	}
}

// NewDevice creates a device.
func (d *UserWithDatabase) NewDevice(id int, rawToken string, name string) model.Device {
	device := model.Device{
		ID:        id,
		Token:     token.Hash(rawToken),
		UserID:    d.User.ID,
		Name:      name,
		Type:      model.TypeNoExpiry,
		ActiveAt:  Time("2009-06-30T18:30:00Z"),
		CreatedAt: Time("2009-06-30T18:30:00Z"),
	}
	d.Create(&device)
	return device
}

// NewTagDefinition creates a tag definition.
func (d *UserWithDatabase) NewTagDefinition(key string) model.TagDefinition {
	profileID := d.Profile.ID
	tagDefinition := model.TagDefinition{
		UserID:    d.User.ID,
		ProfileID: &profileID,
		Key:       key,
	}
	d.Create(&tagDefinition)
	return tagDefinition
}

// AssertHasTagDefinition asserts if a tag definition exists.
func (d *UserWithDatabase) AssertHasTagDefinition(key string, exist bool) *UserWithDatabase {
	existActual := !d.DB.
		Where(&model.TagDefinition{Key: key, UserID: d.User.ID}).
		Find(new(model.TagDefinition)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// AssertHasDevice asserts if a device exists.
func (d *UserWithDatabase) AssertHasDevice(name string, exist bool) *UserWithDatabase {
	existActual := !d.DB.
		Where(&model.Device{Name: name, UserID: d.User.ID}).
		Find(new(model.Device)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// NewUser creates a user
func (d *Database) NewUser(id int, name string, admin bool) model.User {
	return d.NewUserPass(id, name, []byte{1, 2, 3}, admin)
}

// NewUserPass creates a user
func (d *Database) NewUserPass(id int, name string, pass []byte, admin bool) model.User {
	user := model.User{
		ID:    id,
		Name:  name,
		Pass:  pass,
		Admin: admin,
	}
	d.Create(&user)
	_, err := database.EnsureDefaultProfile(d.DB, user.ID)
	assert.Nil(d.t, err)
	return user
}

// AssertExists asserts if the tag exists or not.
func (d *UserWithDatabase) AssertExists(exist bool) *UserWithDatabase {
	existActual := !d.DB.
		Where(&model.User{ID: d.User.ID}).
		Find(new(model.User)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// RunningTimeSpan adds a time span without end.
func (d *UserWithDatabase) RunningTimeSpan(from string) *TimeSpanWithDatabase {
	timeSpan := model.TimeSpan{
		UserID:        d.User.ID,
		ProfileID:     d.Profile.ID,
		StartUserTime: ModelTime(from).OmitTimeZone(),
		StartUTC:      ModelTime(from).UTC(),
	}

	d.DB.Create(&timeSpan)

	return &TimeSpanWithDatabase{
		User:     d.User,
		TimeSpan: timeSpan,
		DB:       d.DB,
		t:        d.t,
	}
}

// Dashboard adds a dashboard.
func (d *UserWithDatabase) Dashboard(name string) *DashboardWithDatabase {
	profileID := d.Profile.ID
	dashboard := model.Dashboard{
		UserID:    d.User.ID,
		ProfileID: &profileID,
		Name:      name,
	}

	d.DB.Create(&dashboard)

	return &DashboardWithDatabase{
		User:      d.User,
		Dashboard: dashboard,
		DB:        d.DB,
		t:         d.t,
	}
}

// QuickAddTagSet adds a quick-add tag set.
func (d *UserWithDatabase) QuickAddTagSet(name string, tags ...model.QuickAddTagSetTag) *QuickAddTagSetWithDatabase {
	set := model.QuickAddTagSet{
		UserID:    d.User.ID,
		ProfileID: d.Profile.ID,
		Name:      name,
	}
	d.DB.Create(&set)
	for i := range tags {
		tags[i].QuickAddTagSetID = set.ID
		d.DB.Create(&tags[i])
		set.Tags = append(set.Tags, tags[i])
	}
	return &QuickAddTagSetWithDatabase{
		User:           d.User,
		QuickAddTagSet: set,
		DB:             d.DB,
		t:              d.t,
	}
}

// QuickStartPin adds a profile-scoped pinned quick start.
func (d *UserWithDatabase) QuickStartPin(tags ...model.QuickStartPinTag) model.QuickStartPin {
	profileID := d.Profile.ID
	pin := model.QuickStartPin{
		UserID:    d.User.ID,
		ProfileID: &profileID,
	}
	d.DB.Create(&pin)
	for i := range tags {
		tags[i].QuickStartPinID = pin.ID
		d.DB.Create(&tags[i])
		pin.Tags = append(pin.Tags, tags[i])
	}
	return pin
}

// GlobalQuickStartPin adds a global pinned quick start.
func (d *UserWithDatabase) GlobalQuickStartPin(tags ...model.QuickStartPinTag) model.QuickStartPin {
	pin := model.QuickStartPin{
		UserID:       d.User.ID,
		CreateGlobal: true,
	}
	d.DB.Create(&pin)
	for i := range tags {
		tags[i].QuickStartPinID = pin.ID
		d.DB.Create(&tags[i])
		pin.Tags = append(pin.Tags, tags[i])
	}
	return pin
}

// QuickAddTagSetWithDatabase wraps gorm.DB and provides helper methods
type QuickAddTagSetWithDatabase struct {
	User           model.User
	QuickAddTagSet model.QuickAddTagSet
	t              assert.TestingT
	*gorm.DB
}

// AssertExists asserts if the quick-add tag set exists or not.
func (d *QuickAddTagSetWithDatabase) AssertExists(exist bool) *QuickAddTagSetWithDatabase {
	existActual := !d.DB.
		Where(&model.QuickAddTagSet{ID: d.QuickAddTagSet.ID}).
		Find(new(model.QuickAddTagSet)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// AssertHasTag asserts if the tag exists on the item or not.
func (d *QuickAddTagSetWithDatabase) AssertHasTag(key, value string, exist bool) *QuickAddTagSetWithDatabase {
	existActual := !d.DB.
		Where(&model.QuickAddTagSetTag{QuickAddTagSetID: d.QuickAddTagSet.ID, Key: key, StringValue: value}).
		Find(new(model.QuickAddTagSetTag)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// Range adds a range to the dashboard.
func (d *DashboardWithDatabase) Range(name string) *DashboardWithDatabase {
	dbRange := model.DashboardRange{
		DashboardID: d.Dashboard.ID,
		Name:        name,
		From:        "now-1d",
		To:          "now",
	}
	d.Dashboard.Ranges = append(d.Dashboard.Ranges, dbRange)
	d.DB.Save(&dbRange)
	return d
}

// Entry adds an entry to the dashboard.
func (d *DashboardWithDatabase) Entry(name string) *DashboardWithDatabase {
	entry := model.DashboardEntry{
		DashboardID: d.Dashboard.ID,
		Title:       name,
	}
	d.Dashboard.Entries = append(d.Dashboard.Entries, entry)
	d.DB.Save(&entry)
	return d
}

// AssertExists asserts if the dashboard exists or not.
func (d *DashboardWithDatabase) AssertExists(exist bool) *DashboardWithDatabase {
	existActual := !d.DB.
		Where(&model.Dashboard{ID: d.Dashboard.ID}).
		Find(new(model.Dashboard)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// AssertHasEntry asserts if the entry exists or not.
func (d *DashboardWithDatabase) AssertHasEntry(name string, exist bool) *DashboardWithDatabase {
	existActual := !d.DB.
		Where(&model.DashboardEntry{DashboardID: d.Dashboard.ID, Title: name}).
		Find(new(model.DashboardEntry)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// AssertHasRange asserts if the range exists or not.
func (d *DashboardWithDatabase) AssertHasRange(name string, exist bool) *DashboardWithDatabase {
	existActual := !d.DB.
		Where(&model.DashboardRange{DashboardID: d.Dashboard.ID, Name: name}).
		Find(new(model.DashboardRange)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// TimeSpan adds a time span.
func (d *UserWithDatabase) TimeSpan(from string, to string) *TimeSpanWithDatabase {
	wrapper := d.RunningTimeSpan(from)
	userTime := ModelTime(to).OmitTimeZone()
	wrapper.TimeSpan.EndUserTime = &userTime
	utc := ModelTime(to).UTC()
	wrapper.TimeSpan.EndUTC = &utc
	d.DB.Save(&wrapper.TimeSpan)
	return wrapper
}

// TimeSpanWithDatabase wraps gorm.DB and provides helper methods
type TimeSpanWithDatabase struct {
	User     model.User
	TimeSpan model.TimeSpan
	t        assert.TestingT
	*gorm.DB
}

// AssertHasTag asserts if the tag exists or not.
func (d *TimeSpanWithDatabase) AssertHasTag(key, value string, exist bool) *TimeSpanWithDatabase {
	existActual := !d.DB.
		Where(&model.TimeSpanTag{Key: key, StringValue: value, TimeSpanID: d.TimeSpan.ID}).
		Find(new(model.TimeSpanTag)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// AssertHasTagIgnoreValue asserts if the tag exists or not.
func (d *TimeSpanWithDatabase) AssertHasTagIgnoreValue(key string, exist bool) *TimeSpanWithDatabase {
	existActual := !d.DB.
		Where(&model.TimeSpanTag{Key: key, TimeSpanID: d.TimeSpan.ID}).
		Find(new(model.TimeSpanTag)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// AssertExists asserts if the tag exists or not.
func (d *TimeSpanWithDatabase) AssertExists(exist bool) *TimeSpanWithDatabase {
	existActual := !d.DB.
		Where(&model.TimeSpan{ID: d.TimeSpan.ID}).
		Find(new(model.TimeSpan)).
		RecordNotFound()
	assert.True(d.t, exist == existActual)
	return d
}

// Tag adds a tag to the time span.
func (d *TimeSpanWithDatabase) Tag(key string, stringValue string) *TimeSpanWithDatabase {
	tag := model.TimeSpanTag{
		TimeSpanID:  d.TimeSpan.ID,
		Key:         key,
		StringValue: stringValue,
	}
	d.TimeSpan.Tags = append(d.TimeSpan.Tags, tag)
	d.DB.Save(tag)
	return d
}

// DashboardWithDatabase wraps gorm.DB and provides helper methods
type DashboardWithDatabase struct {
	User      model.User
	Dashboard model.Dashboard
	t         assert.TestingT
	*gorm.DB
}

// IntPtr returns a pointer to v.
func IntPtr(v int) *int {
	return &v
}
