package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	"github.com/gorilla/mux"

	"example.com/order-service/order"
	"example.com/order-service/transport"
)

// NewService связывает эндпоинты Go kit с HTTP-транспортом
func NewService(endpoints transport.Endpoints, logger log.Logger) nethttp.Handler {
	r := mux.NewRouter()
	options := []kithttp.ServerOption{
		kithttp.ServerErrorLogger(logger),
		kithttp.ServerErrorEncoder(encodeError),
	}

	r.Methods("POST").Path("/orders").Handler(kithttp.NewServer(
		endpoints.Create, decodeCreateRequest, encodeResponse, options...,
	))

	r.Methods("GET").Path("/orders/{id}").Handler(kithttp.NewServer(
		endpoints.GetByID, decodeGetByIDRequest, encodeResponse, options...,
	))

	r.Methods("PATCH").Path("/orders/{id}/status").Handler(kithttp.NewServer(
		endpoints.ChangeStatus, decodeChangeStatusRequest, encodeResponse, options...,
	))

	// /health используется в HEALTHCHECK Docker-образа и в docker compose
	r.Methods("GET").Path("/health").HandlerFunc(func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		w.WriteHeader(nethttp.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	return r
}

func decodeCreateRequest(_ context.Context, r *nethttp.Request) (interface{}, error) {
	var req transport.CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req.Order); err != nil {
		return nil, err
	}

	return req, nil
}

func decodeGetByIDRequest(_ context.Context, r *nethttp.Request) (interface{}, error) {
	vars := mux.Vars(r)
	return transport.GetByIDRequest{ID: vars["id"]}, nil
}

func decodeChangeStatusRequest(_ context.Context, r *nethttp.Request) (interface{}, error) {
	vars := mux.Vars(r)
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}

	return transport.ChangeStatusRequest{ID: vars["id"], Status: body.Status}, nil
}

func encodeResponse(_ context.Context, w nethttp.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(response)
}

func encodeError(_ context.Context, err error, w nethttp.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch err {
	case nil:
		w.WriteHeader(nethttp.StatusOK)
	case order.ErrOrderNotFound:
		w.WriteHeader(nethttp.StatusNotFound)
	default:
		w.WriteHeader(nethttp.StatusInternalServerError)
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
}
