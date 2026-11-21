package admin

import (
	"context"

	api "xygo/api/admin"
	"xygo/internal/service"
)

func (c *ControllerV1) SessionKick(ctx context.Context, req *api.SessionKickReq) (res *api.SessionKickRes, err error) {
	return service.Session().Kick(ctx, req.UserId, req.UserType, req.DeviceId)
}
