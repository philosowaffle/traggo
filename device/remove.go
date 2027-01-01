package device

import (
	"context"
	"fmt"

	"github.com/jinzhu/copier"
	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/generated/gqlmodel"
	"github.com/philosowaffle/traggo/model"
)

// RemoveDevice removes a device
func (r *ResolverForDevice) RemoveDevice(ctx context.Context, id int) (*gqlmodel.Device, error) {
	device := model.Device{ID: id}
	find := r.DB.Where(&model.Device{UserID: auth.GetUser(ctx).ID}).Find(&device)
	if find.RecordNotFound() {
		return nil, fmt.Errorf("device not found")
	}
	if find.Error != nil {
		return nil, find.Error
	}

	remove := r.DB.Delete(&device)
	gqlDevice := &gqlmodel.Device{}
	copier.Copy(gqlDevice, &device)
	return gqlDevice, remove.Error
}
