package grpctransport

import (
	"context"

	grpckit "github.com/go-kit/kit/transport/grpc"

	"example.com/order-service/order"
	"example.com/order-service/pb"
	"example.com/order-service/transport"
)

type grpcServer struct {
	pb.UnimplementedOrderServiceServer
	create       grpckit.Handler
	getByID      grpckit.Handler
	changeStatus grpckit.Handler
}

// NewService создаёт gRPC-сервер поверх эндпоинтов Go kit
func NewService(endpoints transport.Endpoints) pb.OrderServiceServer {
	return &grpcServer{
		create: grpckit.NewServer(
			endpoints.Create,
			decodeCreateRequest,
			encodeCreateResponse,
		),
		getByID: grpckit.NewServer(
			endpoints.GetByID,
			decodeGetByIDRequest,
			encodeGetByIDResponse,
		),
		changeStatus: grpckit.NewServer(
			endpoints.ChangeStatus,
			decodeChangeStatusRequest,
			encodeChangeStatusResponse,
		),
	}
}

func (s *grpcServer) Create(ctx context.Context, req *pb.CreateRequest) (*pb.CreateResponse, error) {
	_, resp, err := s.create.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp.(*pb.CreateResponse), nil
}

func (s *grpcServer) GetByID(ctx context.Context, req *pb.GetByIDRequest) (*pb.GetByIDResponse, error) {
	_, resp, err := s.getByID.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp.(*pb.GetByIDResponse), nil
}

func (s *grpcServer) ChangeStatus(ctx context.Context, req *pb.ChangeStatusRequest) (*pb.ChangeStatusResponse, error) {
	_, resp, err := s.changeStatus.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp.(*pb.ChangeStatusResponse), nil
}

func decodeCreateRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(*pb.CreateRequest)
	items := make([]order.OrderItem, 0, len(r.GetOrder().GetOrderItems()))
	for _, it := range r.GetOrder().GetOrderItems() {
		items = append(items, order.OrderItem{
			ProductCode: it.GetProductCode(),
			Name:        it.GetName(),
			UnitPrice:   it.GetUnitPrice(),
			Quantity:    it.GetQuantity(),
		})
	}

	return transport.CreateRequest{Order: order.Order{
		CustomerID:   r.GetOrder().GetCustomerId(),
		RestaurantID: r.GetOrder().GetRestaurantId(),
		OrderItems:   items,
	}}, nil
}

func encodeCreateResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(transport.CreateResponse)
	if r.Err != nil {
		return nil, r.Err
	}

	return &pb.CreateResponse{Id: r.ID}, nil
}

func decodeGetByIDRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(*pb.GetByIDRequest)
	return transport.GetByIDRequest{ID: r.GetId()}, nil
}

func encodeGetByIDResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(transport.GetByIDResponse)
	if r.Err != nil {
		return nil, r.Err
	}

	return &pb.GetByIDResponse{Order: toProtoOrder(r.Order)}, nil
}

func decodeChangeStatusRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(*pb.ChangeStatusRequest)
	return transport.ChangeStatusRequest{ID: r.GetId(), Status: r.GetStatus()}, nil
}

func encodeChangeStatusResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(transport.ChangeStatusResponse)
	if r.Err != nil {
		return nil, r.Err
	}

	return &pb.ChangeStatusResponse{}, nil
}

func toProtoOrder(o order.Order) *pb.Order {
	items := make([]*pb.OrderItem, 0, len(o.OrderItems))
	for _, it := range o.OrderItems {
		items = append(items, &pb.OrderItem{
			ProductCode: it.ProductCode,
			Name:        it.Name,
			UnitPrice:   it.UnitPrice,
			Quantity:    it.Quantity,
		})
	}

	return &pb.Order{
		Id:           o.ID,
		CustomerId:   o.CustomerID,
		Status:       o.Status,
		CreatedOn:    o.CreatedOn,
		RestaurantId: o.RestaurantID,
		OrderItems:   items,
	}
}
