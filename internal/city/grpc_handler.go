package city

import (
	"context"
	"log/slog"

	pb "nearby-locations/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type CityGRPCHandler struct {
	pb.UnimplementedCityServiceServer
	svc CityService
	log *slog.Logger
}

func NewCityGRPCHandler(svc CityService, log *slog.Logger) *CityGRPCHandler {
	return &CityGRPCHandler{
		svc: svc,
		log: log.With(
			slog.String("layer", "grpc_handler"),
			slog.String("component", "city_grpc_handler"),
		),
	}
}

func (h *CityGRPCHandler) ListCities(ctx context.Context, req *pb.ListCitiesRequest) (*pb.ListCitiesResponse, error) {
	filter := ListFilter{}
	if req.StateId != nil {
		filter.StateID = req.StateId
	}
	if req.GetLimit() > 0 {
		filter.limit = int(req.GetLimit())
	}
	if req.GetPage() > 0 {
		filter.offset = (int(req.GetPage()) - 1) * filter.limit
	}

	cities, err := h.svc.List(ctx, filter)
	if err != nil {
		h.log.Error("ListCities failed", slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "list cities: %v", err)
	}

	pbCities := make([]*pb.City, 0, len(cities))
	for _, c := range cities {
		pbCities = append(pbCities, cityToProto(c))
	}
	return &pb.ListCitiesResponse{Cities: pbCities}, nil
}

func (h *CityGRPCHandler) GetCity(ctx context.Context, req *pb.GetCityRequest) (*pb.City, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	c, err := h.svc.GetByID(ctx, req.GetId())
	if err != nil {
		if err == ErrNotFound {
			return nil, status.Errorf(codes.NotFound, "city %q not found", req.GetId())
		}
		h.log.Error("GetCity failed", slog.String("id", req.GetId()), slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "get city: %v", err)
	}
	return cityToProto(*c), nil
}

func (h *CityGRPCHandler) CreateCity(ctx context.Context, req *pb.CreateCityRequest) (*pb.City, error) {
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetStateId() == "" {
		return nil, status.Error(codes.InvalidArgument, "state_id is required")
	}

	input := CreateCityInput{
		Name:      req.GetName(),
		LocalName: req.LocalName,
		StateID:   req.GetStateId(),
		PointWKT:  req.PointWkt,
	}

	c, err := h.svc.Create(ctx, input)
	if err != nil {
		h.log.Error("CreateCity failed", slog.String("name", req.GetName()), slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "create city: %v", err)
	}
	return cityToProto(*c), nil
}

func (h *CityGRPCHandler) UpdateCity(ctx context.Context, req *pb.UpdateCityRequest) (*pb.City, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	input := UpdateCityInput{
		Name:      req.Name,
		LocalName: req.LocalName,
		StateID:   req.StateId,
		PointWKT:  req.PointWkt,
	}

	c, err := h.svc.Update(ctx, req.GetId(), input)
	if err != nil {
		if err == ErrNotFound {
			return nil, status.Errorf(codes.NotFound, "city %q not found", req.GetId())
		}
		h.log.Error("UpdateCity failed", slog.String("id", req.GetId()), slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "update city: %v", err)
	}
	return cityToProto(*c), nil
}

func (h *CityGRPCHandler) DeleteCity(ctx context.Context, req *pb.DeleteCityRequest) (*pb.DeleteCityResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	if err := h.svc.Delete(ctx, req.GetId()); err != nil {
		if err == ErrNotFound {
			return nil, status.Errorf(codes.NotFound, "city %q not found", req.GetId())
		}
		h.log.Error("DeleteCity failed", slog.String("id", req.GetId()), slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "delete city: %v", err)
	}
	return &pb.DeleteCityResponse{}, nil
}

func (h *CityGRPCHandler) GetClosestCities(ctx context.Context, req *pb.GetClosestCitiesRequest) (*pb.GetClosestCitiesResponse, error) {
	if req.GetLat() == 0 && req.GetLong() == 0 {
		return nil, status.Error(codes.InvalidArgument, "lat and long are required")
	}

	result, err := h.svc.GetClosestCities(ctx, req.GetLat(), req.GetLong())
	if err != nil {
		h.log.Error("GetClosestCities failed",
			slog.Float64("lat", req.GetLat()),
			slog.Float64("long", req.GetLong()),
			slog.String("error", err.Error()),
		)
		return nil, status.Errorf(codes.Internal, "get closest cities: %v", err)
	}

	pbItems := make([]*pb.ClosestCity, 0, len(result.Items))
	for _, item := range result.Items {
		pbItems = append(pbItems, closestCityToProto(item))
	}
	return &pb.GetClosestCitiesResponse{
		RadiusKm: result.RadiusKm,
		Items:    pbItems,
	}, nil
}

func cityToProto(c City) *pb.City {
	pbCity := &pb.City{
		Id:        c.ID,
		Name:      c.Name,
		LocalName: c.LocalName,
		StateId:   c.StateID,
		PointWkt:  c.PointWKT,
	}
	if c.CreatedAt.Valid {
		pbCity.CreatedAt = timestamppb.New(c.CreatedAt.Time)
	}
	return pbCity
}

func closestCityToProto(c ClosestCity) *pb.ClosestCity {
	return &pb.ClosestCity{
		Id:        c.ID,
		Name:      c.Name,
		LocalName: c.LocalName,
		State: &pb.ClosestStateInfo{
			Id:   c.State.ID,
			Name: c.State.Name,
		},
		DistanceKm: c.DistanceKm,
		IsInside:   c.IsInside,
	}
}
