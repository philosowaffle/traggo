package device

import (
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// toGQLDevice converts a model.Device to its GraphQL representation, including the optional absolute expiry.
func toGQLDevice(device *model.Device) *gqlmodel.Device {
	if device == nil {
		return nil
	}
	result := &gqlmodel.Device{
		ID:        device.ID,
		Name:      device.Name,
		Type:      gqlmodel.DeviceType(device.Type),
		CreatedAt: model.Time(device.CreatedAt.UTC()),
		ActiveAt:  model.Time(device.ActiveAt.UTC()),
	}
	if device.ExpiresAt != nil {
		expiresAt := model.Time(device.ExpiresAt.UTC())
		result.ExpiresAt = &expiresAt
	}
	return result
}
