package profile

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jinzhu/gorm"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/model"
)

// ErrProfileNotFound is returned when the requested profile does not belong to the user.
var ErrProfileNotFound = errors.New("profile not found")

// Scope is the set of profiles a request operates on.
type Scope struct {
	IDs    []int
	Single *model.Profile
}

// RequireSingle returns the active profile, or an error for mutations that need one profile.
func (s Scope) RequireSingle() (*model.Profile, error) {
	if s.Single == nil {
		return nil, errors.New("select a profile; this action is not available in All profiles")
	}
	return s.Single, nil
}

// Resolve turns the X-Traggo-Profile request header into the scope for the current user.
func Resolve(ctx context.Context, db *gorm.DB) (Scope, error) {
	user := auth.GetUser(ctx)
	if user == nil {
		return Scope{}, errors.New("you need to login")
	}
	header := strings.TrimSpace(auth.GetProfileHeader(ctx))
	switch header {
	case "":
		profile, err := oldestOrCreate(db, user.ID)
		if err != nil {
			return Scope{}, err
		}
		return Scope{IDs: []int{profile.ID}, Single: &profile}, nil
	case "all":
		profiles, err := profilesForUser(db, user.ID)
		if err != nil {
			return Scope{}, err
		}
		if len(profiles) == 0 {
			profile, err := oldestOrCreate(db, user.ID)
			if err != nil {
				return Scope{}, err
			}
			profiles = []model.Profile{profile}
		}
		ids := make([]int, 0, len(profiles))
		for _, p := range profiles {
			ids = append(ids, p.ID)
		}
		return Scope{IDs: ids}, nil
	default:
		id, err := strconv.Atoi(header)
		if err != nil || id <= 0 {
			return Scope{}, ErrProfileNotFound
		}
		profile := model.Profile{}
		find := db.Where("id = ? AND user_id = ?", id, user.ID).Find(&profile)
		if find.RecordNotFound() {
			return Scope{}, ErrProfileNotFound
		}
		if find.Error != nil {
			return Scope{}, find.Error
		}
		return Scope{IDs: []int{profile.ID}, Single: &profile}, nil
	}
}

func profilesForUser(db *gorm.DB, userID int) ([]model.Profile, error) {
	var profiles []model.Profile
	if err := db.Where("user_id = ?", userID).Order("id asc").Find(&profiles).Error; err != nil {
		return nil, err
	}
	return profiles, nil
}

func oldestOrCreate(db *gorm.DB, userID int) (model.Profile, error) {
	profile := model.Profile{}
	find := db.Where("user_id = ?", userID).Order("id asc").First(&profile)
	if find.Error == nil {
		return profile, nil
	}
	if !gorm.IsRecordNotFoundError(find.Error) {
		return profile, find.Error
	}
	tx := db.Begin()
	if tx.Error != nil {
		return profile, tx.Error
	}
	// Re-check inside the transaction in case another request created it first.
	find = tx.Where("user_id = ?", userID).Order("id asc").First(&profile)
	if find.Error == nil {
		tx.Rollback()
		return profile, nil
	}
	if !gorm.IsRecordNotFoundError(find.Error) {
		tx.Rollback()
		return profile, find.Error
	}
	profile = model.Profile{UserID: userID, Name: "Default"}
	if err := tx.Create(&profile).Error; err != nil {
		tx.Rollback()
		return profile, err
	}
	if err := tx.Commit().Error; err != nil {
		return profile, err
	}
	return profile, nil
}

// ValidateName validates and normalizes a profile name for a user.
func ValidateName(db *gorm.DB, userID, excludeID int, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("name must not be empty")
	}
	if len([]rune(name)) > 50 {
		return "", fmt.Errorf("name must be at most 50 characters")
	}
	var existing []model.Profile
	if err := db.Where("user_id = ?", userID).Find(&existing).Error; err != nil {
		return "", err
	}
	for _, p := range existing {
		if p.ID == excludeID {
			continue
		}
		if strings.EqualFold(p.Name, name) {
			return "", fmt.Errorf("profile '%s' already exists", name)
		}
	}
	return name, nil
}
