package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ffokildam/v-node/internal/adapters/xrayapi"
	"github.com/ffokildam/v-node/internal/infrastructure/config"
	zaplog "github.com/ffokildam/v-node/internal/infrastructure/log"
	"github.com/ffokildam/v-node/internal/infrastructure/supervisor"
	"github.com/ffokildam/v-node/internal/models"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

const (
	appName = "v-node"

	xrayConfigPath = "/app/data/xray.json"
	xrayBinaryPath = "/app/xray/xray"
)

var defaultLevel = zap.NewAtomicLevelAt(zap.InfoLevel)

func Run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(
		ctx,
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	logger := zaplog.New(defaultLevel, os.Stdout)
	ctx = zaplog.WithLogger(ctx, logger)

	logger.Info("starting node")

	if err := config.EnsureXrayConfig(xrayConfigPath); err != nil {
		return err
	}

	logger.Info(
		"xray config ready",
		zap.String("path", xrayConfigPath),
	)

	xraySupervisor := supervisor.New(
		xrayBinaryPath,
		xrayConfigPath,
	)

	if err := xraySupervisor.Start(ctx); err != nil {
		return err
	}

	logger.Info("xray started")

	if err := waitForXray(ctx); err != nil {
		return err
	}

	logger.Info("xray api ready")

	client, err := xrayapi.NewXrayClient(
		ctx,
		"127.0.0.1:10085",
	)
	if err != nil {
		return err
	}
	defer client.Close()

	userUUID := uuid.NewString()

	err = client.AddUser(
		ctx,
		"vless-main",
		models.User{
			UUID:  userUUID,
			Email: "test-user",
		},
	)

	logger.Info(
		"user created",
		zap.String("uuid", userUUID),
	)
	if err != nil {
		logger.Error("failed to add user", zap.Error(err))
		return err
	}

	<-ctx.Done()

	logger.Info("shutdown")

	return nil
}
