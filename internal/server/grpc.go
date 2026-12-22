package server

import (
	v1 "go-boilerplate/api/item/v1"
	"go-boilerplate/internal/conf"
	"go-boilerplate/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer configures and returns the Kratos gRPC server.
// Kratos automatically registers grpc.health.v1 and server reflection (unless disabled).
func NewGRPCServer(c *conf.Server, item *service.ItemService, logger log.Logger) *grpc.Server {
	opts := []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Server(),
			metadata.Server(),
			logging.Server(logger),
			validate.Validator(),
		),
	}

	if c != nil && c.Grpc != nil {
		if c.Grpc.Network != "" {
			opts = append(opts, grpc.Network(c.Grpc.Network))
		}
		if c.Grpc.Addr != "" {
			opts = append(opts, grpc.Address(c.Grpc.Addr))
		}
		if c.Grpc.Timeout != nil {
			opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
		}
		if c.Grpc.DisableReflection {
			opts = append(opts, grpc.DisableReflection())
		}
	}

	srv := grpc.NewServer(opts...)
	v1.RegisterItemServiceServer(srv, item)
	return srv
}
