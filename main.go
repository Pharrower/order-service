package main

import (
	"flag"
	"fmt"
	"net"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	grpctransport "example.com/order-service/grpc"
	kithttp "example.com/order-service/http"
	"example.com/order-service/implementation"
	"example.com/order-service/order"
	"example.com/order-service/pb"
	"example.com/order-service/repository"
	"example.com/order-service/transport"
)

func main() {
	httpAddr := flag.String("http.addr", ":8080", "HTTP listen address")
	grpcAddr := flag.String("grpc.addr", ":9090", "gRPC listen address")
	flag.Parse()

	var logger log.Logger
	{
		logger = log.NewLogfmtLogger(os.Stderr)
		logger = log.NewSyncLogger(logger)
		logger = level.NewFilter(logger, level.AllowDebug())
		logger = log.With(logger,
			"svc", "order",
			"ts", log.DefaultTimestampUTC,
			"caller", log.DefaultCaller,
		)
	}

	_ = level.Info(logger).Log("msg", "service started")
	defer func() { _ = level.Info(logger).Log("msg", "service ended") }()

	var repo order.Repository
	if os.Getenv("DB_HOST") != "" {
		pgRepo, err := repository.NewPostgresRepository()
		if err != nil {
			_ = level.Error(logger).Log("msg", "cannot connect to db", "err", err)
			os.Exit(1)
		}
		repo = pgRepo
		_ = level.Info(logger).Log("msg", "storage started", "driver", "postgres")
	} else {
		repo = repository.NewMemoryRepository()
		_ = level.Info(logger).Log("msg", "storage started", "driver", "memory")
	}

	svc := implementation.NewService(repo, logger)
	endpoints := transport.MakeEndpoints(svc)

	handler := kithttp.NewService(endpoints, logger)

	errs := make(chan error)
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errs <- fmt.Errorf("%s", <-c)
	}()

	go func() {
		_ = level.Info(logger).Log("transport", "HTTP", "addr", *httpAddr)
		server := &nethttp.Server{
			Addr:    *httpAddr,
			Handler: handler,
		}
		errs <- server.ListenAndServe()
	}()

	go func() {
		listener, err := net.Listen("tcp", *grpcAddr)
		if err != nil {
			errs <- err
			return
		}
		s := grpc.NewServer()
		pb.RegisterOrderServiceServer(s, grpctransport.NewService(endpoints))
		reflection.Register(s)
		_ = level.Info(logger).Log("transport", "gRPC", "addr", *grpcAddr)
		errs <- s.Serve(listener)
	}()

	_ = level.Error(logger).Log("exit", <-errs)
}
