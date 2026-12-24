package device

import (
	"context"

	"github.com/philosowaffle/traggo/auth"
)

// Logout revokes the current device token and clears the session cookie.
func (r *ResolverForDevice) Logout(ctx context.Context) (bool, error) {
	if device := auth.GetDevice(ctx); device != nil {
		if err := r.DB.Delete(device).Error; err != nil {
			return false, err
		}
	}
	auth.GetDestroySession(ctx)()
	return true, nil
}
