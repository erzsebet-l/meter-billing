package bootstrap

import (
	"context"
	"fmt"
	"net"

	"google.golang.org/grpc"
)

func RunGRPC(ctx context.Context, address string, register func(*grpc.Server)) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("не удалось открыть порт %s: %w", address, err)
	}
	server := grpc.NewServer()
	register(server)
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	select {
	case err := <-serveErr:
		if err != nil {
			return fmt.Errorf("ошибка gRPC-сервера на порту %s: %w", address, err)
		}
		return nil
	case <-ctx.Done():
		server.GracefulStop()
		return nil
	}
}
