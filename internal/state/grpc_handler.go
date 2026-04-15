package state

import (
	"context"
	"log/slog"

	pb "nearby-locations/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type StateGRPCHandler struct {
	pb.UnimplementedStateServiceServer
	svc StateService
	log *slog.Logger
}

func NewStateGRPCHandler(svc StateService, log *slog.Logger) *StateGRPCHandler {
	return &StateGRPCHandler{
		svc: svc,
		log: log.With(
			slog.String("layer", "grpc_handler"),
			slog.String("component", "state_grpc_handler"),
		),
	}
}

func (h *StateGRPCHandler) ListStates(ctx context.Context, req *pb.ListStatesRequest) (*pb.ListStatesResponse, error) {
	states, err := h.svc.List(ctx)
	if err != nil {
		h.log.Error("ListStates failed", slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "list states: %v", err)
	}

	pbStates := make([]*pb.State, 0, len(states))
	for _, s := range states {
		pbStates = append(pbStates, stateToProto(s))
	}
	return &pb.ListStatesResponse{States: pbStates}, nil
}

func (h *StateGRPCHandler) GetState(ctx context.Context, req *pb.GetStateRequest) (*pb.State, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	s, err := h.svc.GetByID(ctx, req.GetId())
	if err != nil {
		if err == ErrNotFound {
			return nil, status.Errorf(codes.NotFound, "state %q not found", req.GetId())
		}
		h.log.Error("GetState failed", slog.String("id", req.GetId()), slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "get state: %v", err)
	}
	return stateToProto(*s), nil
}

func (h *StateGRPCHandler) CreateState(ctx context.Context, req *pb.CreateStateRequest) (*pb.State, error) {
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	s, err := h.svc.Create(ctx, CreateStateInput{Name: req.GetName()})
	if err != nil {
		h.log.Error("CreateState failed", slog.String("name", req.GetName()), slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "create state: %v", err)
	}
	return stateToProto(*s), nil
}

func (h *StateGRPCHandler) UpdateState(ctx context.Context, req *pb.UpdateStateRequest) (*pb.State, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	input := UpdateStateInput{Name: req.Name}
	s, err := h.svc.Update(ctx, req.GetId(), input)
	if err != nil {
		if err == ErrNotFound {
			return nil, status.Errorf(codes.NotFound, "state %q not found", req.GetId())
		}
		h.log.Error("UpdateState failed", slog.String("id", req.GetId()), slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "update state: %v", err)
	}
	return stateToProto(*s), nil
}

func (h *StateGRPCHandler) DeleteState(ctx context.Context, req *pb.DeleteStateRequest) (*pb.DeleteStateResponse, error) {
	if req.GetId() == "" {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}

	if err := h.svc.Delete(ctx, req.GetId()); err != nil {
		if err == ErrNotFound {
			return nil, status.Errorf(codes.NotFound, "state %q not found", req.GetId())
		}
		h.log.Error("DeleteState failed", slog.String("id", req.GetId()), slog.String("error", err.Error()))
		return nil, status.Errorf(codes.Internal, "delete state: %v", err)
	}
	return &pb.DeleteStateResponse{}, nil
}

func stateToProto(s State) *pb.State {
	return &pb.State{
		Id:        s.ID,
		Name:      s.Name,
		CreatedAt: timestamppb.New(s.CreatedAt),
		UpdatedAt: timestamppb.New(s.UpdatedAt),
	}
}
