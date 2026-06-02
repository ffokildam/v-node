package xrayapi

import (
	"context"

	"github.com/xtls/xray-core/app/proxyman/command"
	"github.com/xtls/xray-core/common/serial"
)

func (c *XrayClient) RemoveUser(
	ctx context.Context,
	inboundTag string,
	email string,
) error {

	req := &command.AlterInboundRequest{
		Tag: inboundTag,
		Operation: serial.ToTypedMessage(
			&command.RemoveUserOperation{
				Email: email,
			},
		),
	}

	_, err := c.handler.AlterInbound(ctx, req)

	return err
}
