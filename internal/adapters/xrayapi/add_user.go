package xrayapi

import (
	"context"

	"github.com/ffokildam/v-node/internal/models"

	"github.com/xtls/xray-core/app/proxyman/command"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/proxy/vless"
)

func (c *XrayClient) AddUser(
	ctx context.Context,
	inboundTag string,
	user models.User,
) error {

	req := &command.AlterInboundRequest{
		Tag: inboundTag,
		Operation: serial.ToTypedMessage(
			&command.AddUserOperation{
				User: &protocol.User{
					Email: user.Email,
					Account: serial.ToTypedMessage(
						&vless.Account{
							Id: user.UUID,
						},
					),
				},
			},
		),
	}

	_, err := c.handler.AlterInbound(ctx, req)

	return err
}
