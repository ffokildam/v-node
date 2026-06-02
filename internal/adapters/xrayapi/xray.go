package xrayapi

import (
	"context"

	zaplog "github.com/ffokildam/v-node/internal/infrastructure/log"
	"github.com/xtls/xray-core/app/proxyman/command"
	statscmd "github.com/xtls/xray-core/app/stats/command"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type XrayClient struct {
	handler command.HandlerServiceClient
	stats   statscmd.StatsServiceClient
	conn    *grpc.ClientConn
}

func NewXrayClient(ctx context.Context, addr string) (*XrayClient, error) {
	l := zaplog.FromContext(ctx)
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)
	if err != nil {
		return nil, err
	}

	l.Infof("connected to xray api on: %s", addr)
	return &XrayClient{
		handler: command.NewHandlerServiceClient(conn),
		stats:   statscmd.NewStatsServiceClient(conn),
		conn:    conn,
	}, nil
}

func (c *XrayClient) Close() error {
	return c.conn.Close()
}
