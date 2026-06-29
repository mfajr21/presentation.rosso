package main

import (
	"context"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"os/signal"
	"presentation/pb"
	"runtime"
	"syscall"

	gwruntime "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	mime.AddExtensionType(".mjs", "application/javascript")

	cfg := GetConfig()

	if cfg.Address == "" {
		panic("server address is required")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ftp := NewFTPClient(cfg.FTPUsername, cfg.FTPPassword, cfg.FTPAddress, cfg.FTPWorkingDirectory)
	handler := &Handle{ftp: ftp}

	// Start internal gRPC server on a local loopback port (supports streaming)
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("failed to listen on loopback for gRPC: %v", err)
	}
	grpcAddr := lis.Addr().String()

	grpcServer := grpc.NewServer()
	pb.RegisterDownloadServer(grpcServer, handler)

	go func() {
		if err := grpcServer.Serve(lis); err != nil && err != grpc.ErrServerStopped {
			log.Fatalf("failed to serve internal gRPC: %v", err)
		}
	}()
	defer grpcServer.GracefulStop()

	// Dial the internal gRPC server
	conn, err := grpc.Dial(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to dial internal gRPC server: %v", err)
	}
	defer conn.Close()

	gwmux := gwruntime.NewServeMux()
	// Register via the dial connection to correctly support both unary and streaming calls
	err = pb.RegisterDownloadHandler(ctx, gwmux, conn)
	if err != nil {
		log.Fatalf("failed to register handler client: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", gwmux)

	// Serve the index.html presentation
	mux.HandleFunc("/presentation", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./index.html")
	})

	// Serve presentation markdown files
	mux.HandleFunc("/slides.md", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./slides.md")
	})
	mux.HandleFunc("/presentation_en.md", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./presentation_en.md")
	})
	mux.HandleFunc("/presentation_id.md", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./presentation_id.md")
	})

	// Serve the local revealjs assets
	mux.Handle("/revealjs/", http.StripPrefix("/revealjs/", http.FileServer(http.Dir("revealjs"))))

	mux.HandleFunc("/api/memstats", func(w http.ResponseWriter, r *http.Request) {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"alloc_mb": %.2f, "total_alloc_mb": %.2f, "sys_mb": %.2f, "num_gc": %d}`+"\n",
			float64(m.Alloc)/(1024*1024),
			float64(m.TotalAlloc)/(1024*1024),
			float64(m.Sys)/(1024*1024),
			m.NumGC,
		)
	})

	server := &http.Server{
		Addr:    cfg.Address,
		Handler: mux,
	}

	var errChan = make(chan error, 1)
	var sigChan = make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Starting HTTP Gateway server on %s", cfg.Address)
		errChan <- server.ListenAndServe()
	}()

	select {
	case err := <-errChan:
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	case <-sigChan:
		log.Println("shutting down server...")
		cancel()
		server.Shutdown(context.Background())
	}
}
