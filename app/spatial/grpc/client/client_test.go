package client

import (
	"context"
	"net"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/spatial/grpc/spatial"
	"google.golang.org/grpc"
)

type recordingServer struct {
	spatial.UnimplementedSpatialServer
	requests chan *spatial.PointInPolygonRequest
}

func (s *recordingServer) PointInPolygon(ctx context.Context, req *spatial.PointInPolygonRequest) (*spatial.StandardPlacesResults, error) {
	s.requests <- req
	return &spatial.StandardPlacesResults{}, nil
}

func TestRunWithOptions(t *testing.T) {

	l, err := net.Listen("tcp", "127.0.0.1:0")

	if err != nil {
		t.Fatalf("Failed to listen, %v", err)
	}

	srv := &recordingServer{
		requests: make(chan *spatial.PointInPolygonRequest, 1),
	}

	grpc_server := grpc.NewServer()
	spatial.RegisterSpatialServer(grpc_server, srv)

	go grpc_server.Serve(l)
	defer grpc_server.Stop()

	opts := &RunOptions{
		Host:      "127.0.0.1",
		Port:      l.Addr().(*net.TCPAddr).Port,
		Latitude:  37.5,
		Longitude: -122.25,
		Null:      true,
	}

	err = RunWithOptions(context.Background(), opts)

	if err != nil {
		t.Fatalf("Failed to run client, %v", err)
	}

	req := <-srv.requests

	if req.Latitude != 37.5 || req.Longitude != -122.25 {
		t.Fatalf("Unexpected coordinates, %f %f", req.Latitude, req.Longitude)
	}
}
