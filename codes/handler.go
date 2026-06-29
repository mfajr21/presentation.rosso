package main

import (
	"context"
	"io"
	"log"
	"presentation/pb"
	"sync"
	"sync/atomic"

	"google.golang.org/genproto/googleapis/api/httpbody"
)

var (
	buffersCreated int64

	bufPool = sync.Pool{
		New: func() interface{} {
			atomic.AddInt64(&buffersCreated, 1)
			return make([]byte, 32*1024)
		},
	}
)

type Handle struct {
	pb.UnimplementedDownloadServer
	ftp *Client
}

func (h *Handle) DownloadNaive(ctx context.Context, req *pb.DownloadRequest) (*httpbody.HttpBody, error) {
	data, err := h.ftp.Read(req.Path)
	if err != nil {
		return nil, err
	}
	return &httpbody.HttpBody{
		ContentType: "text/csv",
		Data:        data,
	}, nil
}

func (h *Handle) DownloadStream(req *pb.DownloadRequest, stream pb.Download_DownloadStreamServer) error {

	reader, err := h.ftp.ReadStream(req.Path)
	if err != nil {
		return err
	}
	defer reader.Close()

	// 32KB buffer for streaming the file chunk by chunk
	buf := make([]byte, 32*1024)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			sendErr := stream.Send(&httpbody.HttpBody{
				ContentType: "text/csv",
				Data:        buf[:n],
			})
			if sendErr != nil {
				return sendErr
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	return nil
}

var limitDonwload = make(chan struct{}, 10)

func (h *Handle) DownloadPooled(req *pb.DownloadRequest, stream pb.Download_DownloadPooledServer) error {
	log.Printf("[Pooled Stream] Request received for path: %s. Active pooled buffers: %d", req.Path, atomic.LoadInt64(&buffersCreated))

	limitDonwload <- struct{}{}
	defer func() { <-limitDonwload }()

	reader, err := h.ftp.ReadStream(req.Path)
	if err != nil {
		return err
	}
	defer reader.Close()

	// Get buffer from the pool and defer putting it back
	buf := bufPool.Get().([]byte)
	defer bufPool.Put(buf)

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			sendErr := stream.Send(&httpbody.HttpBody{
				ContentType: "text/csv",
				Data:        buf[:n],
			})
			if sendErr != nil {
				return sendErr
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	return nil
}
