package device

import (
	"context"
	"errors"

	"github.com/jinzhu/copier"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// UpdateDevice updates a device.
func (r *ResolverForDevice) UpdateDevice(ctx context.Context, id int, name string, deviceType gqlmodel.DeviceType) (*gqlmodel.Device, error) {
	device := new(model.Device)
	find := r.DB.Where("user_id = ?", auth.GetUser(ctx).ID).Find(device, id)
	if find.RecordNotFound() {
		return nil, errors.New("device not found")
	}
	if find.Error != nil {
		return nil, find.Error
	}

	device.Name = name
	device.Type = model.DeviceType(deviceType)
	if err := device.Type.Valid(); err != nil {
		return nil, err
	}
	update := r.DB.Save(device)
	gqlDevice := &gqlmodel.Device{}
	copier.Copy(gqlDevice, device)
	return gqlDevice, update.Error
}
