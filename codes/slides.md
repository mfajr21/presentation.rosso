# Membaca file besar: buffer, sync.Pool, dan server streaming

----

## Latar Belakang

Meskipun dalam suatu aplikasi biasanya ada fitur dashboard yang menyediakan akses atas data yang diingikan, dalam praktiknya sering kali pengguna perlu melihat atau mengelola banyak data sekaligus. Kalau dilakukan per halaman, proses ini jadi terasa kurang efisien dan cukup memakan waktu.

Dari kebutuhan itu, akhirnya dibuat endpoint download yang memungkinkan data dalam jumlah lebih banyak (atau seluruhnya) diambil dalam satu file melalui satu proses saja. Dengan cara ini, peninjauan data jadi lebih cepat dan praktis, pekerjaan terasa lebih ringan, dan pengguna bisa lebih fokus ke analisis tanpa harus bolak-balik antar halaman.

<!-- slide -->

## Disclaimer

Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat.

----


## DownloadNaive

<div class="mermaid">
flowchart TD
    A[Client Request] --> B[FTP.Read path]
    B --> C{Error?}
    C -->|Yes| D[Return error]
    C -->|No| E[Load full file into memory]
    E --> F[Return HttpBody text/csv]
</div>

**Implementation**:
```go[ftp.go]
func (h *Handle) DownloadNaive(ctx context.Context, req *pb.DownloadRequest) (*httpbody.HttpBody, error) {
	data, err := h.ftp.Read(req.Path)
	if err != nil { return nil, err }
	return &httpbody.HttpBody{
		ContentType: "text/csv",
		Data:        data,
	}, nil
}
```

**Tradeoff**: Simple but loads entire file into RAM. Bad for large files.

<!-- slide -->

## Code
```go
func (c *Client) Read(path string) ([]byte, error) {
	conn, err := c.getConn()
	if err != nil {
		return nil, err
	}

	np := filepath.Join(conn.workDir, path)
	file, err := conn.sftpClient.Open(np)
	if err != nil {
		return nil, fmt.Errorf("path %s: %w", np, err)
	}
	defer file.Close()

	return io.ReadAll(file)
}
```

----

## DownloadStream

<div class="mermaid">
flowchart TD
    A[Client Request] --> B[FTP.ReadStream path]
    B --> C{Error?}
    C -->|Yes| D[Return error]
    C -->|No| E[Create 32KB buffer]
    E --> F[Read chunk into buffer]
    F --> G{Bytes read?}
    G -->|n > 0| H[Send HttpBody chunk]
    H --> F
    G -->|EOF| I[Done]
    G -->|Other error| J[Return error]
</div>

**Implementation**:
```go
func (h *Handle) DownloadStream(req *pb.DownloadRequest, stream pb.Download_DownloadStreamServer) error {
	reader, err := h.ftp.ReadStream(req.Path)
	if err != nil { return err }
	defer reader.Close()

	buf := make([]byte, 32*1024)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			if sendErr := stream.Send(&httpbody.HttpBody{
				ContentType: "text/csv",
				Data:        buf[:n],
			}); sendErr != nil { return sendErr }
		}
		if err == io.EOF { break }
		if err != nil { return err }
	}
	return nil
}
```

**Tradeoff**: Memory efficient. New buffer per request (no reuse).

----

## DownloadPooled

<div class="mermaid">
flowchart TD
    A[Client Request] --> B{Concurrency < 10?}
    B -->|No| C[Wait / Block]
    C --> B
    B -->|Yes| D[Acquire slot]
    D --> E[FTP.ReadStream path]
    E --> F{Error?}
    F -->|Yes| G[Release slot + Return error]
    F -->|No| H[Get buffer from sync.Pool]
    H --> I[Read chunk into buffer]
    I --> J{Bytes read?}
    J -->|n > 0| K[Send HttpBody chunk]
    K --> I
    J -->|EOF| L[Return buffer to pool]
    J -->|Other error| M[Return buffer + Release slot]
    L --> N[Release concurrency slot]
</div>

**Implementation**:
```go
func (h *Handle) DownloadPooled(req *pb.DownloadRequest, stream pb.Download_DownloadPooledServer) error {
	limitDonwload <- struct{}{}
	defer func() { <-limitDonwload }()

	reader, err := h.ftp.ReadStream(req.Path)
	if err != nil { return err }
	defer reader.Close()

	buf := bufPool.Get().([]byte)
	defer bufPool.Put(buf)

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			if sendErr := stream.Send(&httpbody.HttpBody{
				ContentType: "text/csv",
				Data:        buf[:n],
			}); sendErr != nil { return sendErr }
		}
		if err == io.EOF { break }
		if err != nil { return err }
	}
	return nil
}
```

**Tradeoff**: Buffer reuse via `sync.Pool`. Max 10 concurrent downloads via buffered channel.

----

## Comparison

<div style="font-size: 0.7em;">

| Handler | Memory | Concurrency | Buffer Reuse |
|:--------|:-------|:------------|:-------------|
| Naive | Full file | Unlimited | No |
| Stream | 32KB/chunk | Unlimited | No |
| Pooled | 32KB/chunk | Max 10 | Yes (sync.Pool) |

</div>

----

## Thank You

Questions?
