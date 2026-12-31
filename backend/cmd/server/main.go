package main

import (
	"context"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/mi991203/SchoolManagement/backend/api"
	"github.com/mi991203/SchoolManagement/backend/conf"
	"github.com/mi991203/SchoolManagement/backend/logic"
	pb "github.com/mi991203/SchoolManagement/backend/pb/school/v1"
	"github.com/mi991203/SchoolManagement/libs/go/transport"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
)

func main() {
	cfg := conf.Load()
	logrus.SetFormatter(&logrus.JSONFormatter{})
	usecases, closeDB, e := logic.Open(cfg.DSN)
	if e != nil {
		logrus.Fatal("database initialization or migration check failed")
	}
	defer closeDB()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	s := &api.Server{Logic: usecases}
	g := grpc.NewServer(grpc.MaxRecvMsgSize(1048576), grpc.UnaryInterceptor(transport.UnaryLog))
	pb.RegisterSchoolManagementServiceServer(g, s)
	listener, e := net.Listen("tcp", cfg.GRPCAddr)
	if e != nil {
		logrus.Fatal("gRPC listen failed")
	}
	h, e := transport.HTTP(ctx, s)
	if e != nil {
		logrus.Fatal("gateway initialization failed")
	}
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if e := g.Serve(listener); e != nil {
			logrus.Error("gRPC server stopped")
			stop()
		}
	}()
	go func() {
		if e := server.ListenAndServe(); e != http.ErrServerClosed {
			logrus.Error("HTTP server stopped")
			stop()
		}
	}()
	logrus.Info("service started")
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
	done := make(chan struct{})
	go func() { g.GracefulStop(); close(done) }()
	select {
	case <-done:
	case <-shutdown.Done():
		g.Stop()
	}
}
