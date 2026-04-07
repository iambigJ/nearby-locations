package app

// import (
// 	"nearby-locations/internal/city"
// 	"nearby-locations/internal/grpcapi"
// 	"nearby-locations/internal/state"

// 	"google.golang.org/grpc"
// )

// func NewGRPCServer(c *Container) *grpc.Server {
// 	stateRepo := state.NewStateRepository(c.PG)
// 	stateSvc := state.NewStateService(stateRepo, c.Log)

// 	cityRepo := city.NewCityRepository(c.PG, c.Log)
// 	citySvc := city.NewCityService(cityRepo, c.Log)

// 	grpcServer := grpc.NewServer()
// 	grpcapi.RegisterNearbyServiceServer(grpcServer, grpcapi.NewServer(stateSvc, citySvc, c.Log))

// 	return grpcServer
// }
