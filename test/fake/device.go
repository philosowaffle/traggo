package fake

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
	"github.com/philosowaffle/traggo/model"
)

// Device creates a context with a fake device.
func Device(device *model.Device) context.Context {
	return auth.WithDevice(context.Background(), device)
}
