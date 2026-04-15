package app

import (
	"log"
	"log/slog"
	"net"

	"nearby-locations/internal/city"
	"nearby-locations/internal/interceptor"
	"nearby-locations/internal/state"
	pb "nearby-locations/pb"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

func NewGRPCServer(c *Container) *grpc.Server {

	// 1. Define how you want to handle the panic
	customFunc := func(p any) (err error) {
		log.Printf("CRITICAL: panic triggered: %v", p)
		// Return a clean gRPC Internal Error to the client
		return status.Errorf(codes.Internal, "an internal server error occurred")
	}

	// 2. Create the recovery options

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			interceptor.Logger(c.Log),
			recovery.UnaryServerInterceptor(recovery.WithRecoveryHandler(customFunc)),
		),
	)

	stateRepo := state.NewStateRepository(c.PG, c.Log)
	stateSvc := state.NewStateService(stateRepo, c.Log)
	stateHandler := state.NewStateGRPCHandler(stateSvc, c.Log)

	cityRepo := city.NewCityRepository(c.PG, c.Log)
	citySvc := city.NewCityService(cityRepo, c.Log)
	cityHandler := city.NewCityGRPCHandler(citySvc, c.Log)

	pb.RegisterStateServiceServer(srv, stateHandler)
	pb.RegisterCityServiceServer(srv, cityHandler)

	reflection.Register(srv)

	return srv
}

func ServeGRPC(srv *grpc.Server, addr string, log *slog.Logger) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Info("grpc server listening", slog.String("addr", addr))
	return srv.Serve(lis)
}
