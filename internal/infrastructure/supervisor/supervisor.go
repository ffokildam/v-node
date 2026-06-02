package supervisor

import (
	"context"
	"os"
	"os/exec"
	"sync"
)

type XraySupervisor struct {
	binaryPath string
	configPath string

	mu  sync.Mutex
	cmd *exec.Cmd
}

func New(
	binaryPath string,
	configPath string,
) *XraySupervisor {

	return &XraySupervisor{
		binaryPath: binaryPath,
		configPath: configPath,
	}
}

func (s *XraySupervisor) Start(
	ctx context.Context,
) error {

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cmd != nil {
		return nil
	}

	cmd := exec.CommandContext(
		ctx,
		s.binaryPath,
		"run",
		"-config",
		s.configPath,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return err
	}

	s.cmd = cmd

	go func() {
		_ = cmd.Wait()

		s.mu.Lock()
		defer s.mu.Unlock()

		s.cmd = nil
	}()

	return nil
}

func (s *XraySupervisor) Stop(
	ctx context.Context,
) error {

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cmd == nil {
		return nil
	}

	err := s.cmd.Process.Kill()

	s.cmd = nil

	return err
}

func (s *XraySupervisor) Restart(
	ctx context.Context,
) error {

	if err := s.Stop(ctx); err != nil {
		return err
	}

	return s.Start(ctx)
}

func (s *XraySupervisor) IsRunning() bool {
	return s.cmd != nil
}
