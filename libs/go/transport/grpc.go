package transport

import (
	"context"
	"strconv"
	"time"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// UnaryLog records transport metadata only; request bodies may contain student data.
func UnaryLog(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	id := strconv.FormatInt(start.UnixNano(), 36) + "-" + strconv.FormatUint(requestSequence.Add(1), 36)
	response, err := handler(ctx, req)
	logrus.WithFields(logrus.Fields{"request_id": id, "method": info.FullMethod, "code": status.Code(err).String(), "duration_ms": time.Since(start).Milliseconds()}).Info("RPC completed")
	return response, err
}
