package service

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync/atomic"

	"github.com/Julia-git25/balancer/proto"
)

type Server struct {
	proto.UnimplementedServiceServer
	counter atomic.Int64
	cdnHost string
}

func NewServer(cdnHost string) *Server {
	return &Server{
		cdnHost: cdnHost,
	}
}

/*func (UnimplementedServiceServer) Method(context.Context, *VideoRequest) (*VideoResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Method not implemented")
}*/

func (s *Server) Method(ctx context.Context, req *proto.VideoRequest) (*proto.VideoResponse, error) {

	count := s.counter.Add(1)

	if count%10 == 0 {
		return &proto.VideoResponse{Url: req.Video}, nil
	}

	pars, err := url.Parse(req.Video)
	if err != nil {
		return nil, fmt.Errorf("Нерверный URL видео %w", err)
	}

	server := strings.Split(pars.Hostname(), ".")[0]

	cdnURL := fmt.Sprintf("http://%s/%s%s", s.cdnHost, server, pars.Path)

	return &proto.VideoResponse{Url: cdnURL}, nil
}
