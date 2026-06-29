# Perjalanan membaca file

### Rossso Squad

<p data-dynamic-date data-location="Jakarta">   </p>

---

### 1.1 Latar Belakang

<style>
  .dynamic-layout {
    display: flex;
    flex-direction: column;
    align-items: left;
    gap: 20px;
  }
  .dynamic-layout .dynamic-image {
    max-height: 500px;
    width: auto;
    transition: max-height 0.6s cubic-bezier(0.25, 1, 0.5, 1), max-width 0.6s cubic-bezier(0.25, 1, 0.5, 1);
  }
  /* When the text fragment becomes visible, shrink the image to 250px */
  .dynamic-layout:has(.text-fragment.visible) .dynamic-image {
    max-height: 240px;
    max-width: 50%;
  }
  /* Highlight style that remains visible initially, then bolds and colors on activation */
  .highlight-phrase {
    opacity: 1 !important;
    visibility: inherit !important;
    display: inline-block;
    font-weight: normal;
    margin: 0 5px; /* Base margin to prevent overlap */
    transition: all 0.4s ease;
  }
  .highlight-phrase.visible {
    font-weight: bold;
    color: #cc5a37; /* Clay accent color */
    transform: scale(1.1);
    padding: 0 .2em; /* Extra padding when grown to push adjacent text away */
    margin: 0 .2rem;
  }
</style>

<div class="dynamic-layout">
  <!-- Image on Top -->
  <img class="dynamic-image" src="assets/images/pagination.gif" alt="Pagination" />

  <!-- Text on Bottom -->
  <div class="fragment text-fragment" style="font-size: 0.8em; max-width: 800px; text-align: left; line-height: 1.6;">
    Meskipun dalam suatu aplikasi biasanya ada fitur Table yang menyediakan akses atas data yang diinginkan, dalam praktiknya sering kali pengguna perlu melihat atau meninjau banyak data sekaligus. Kalau dilakukan per halaman, proses ini jadi terasa <span class="fragment highlight-phrase">kurang efisien </span> dan <span class="fragment highlight-phrase">cukup memakan waktu</span>.
  </div>
</div>

--

### 1.2 Solusi

Dari kebutuhan itu, akhirnya dibuat <span class="fragment highlight-phrase">endpoint download</span> yang memungkinkan data dalam jumlah lebih banyak (atau seluruhnya) diambil dalam satu kali proses saja. Dengan cara ini, <span class="fragment highlight-phrase" >peninjauan data jadi lebih cepat dan praktis</span>, pekerjaan terasa lebih ringan, dan pengguna bisa <span class="fragment highlight-phrase">lebih fokus ke analisis</span> tanpa harus bolak-balik antar halaman.

--

### Tantangan
<div class="fragment text-fragment" style="font-size: 0.8em; max-width: 800px; text-align: left; line-height: 1.6;">
    Mendownload atau membaca file akan lebih sulit jika file yang dibaca memiliki <span class="fragment highlight-phrase">ukuran yang lebih besar dari memori yang dimiliki oleh aplikasi </span> dan juga faktor lain seperti <span class="fragment highlight-phrase">skalabilitas</span> atau intensitas penggunaan aplikasi juga dapat berkontribusi dalam meningkatkan kesulitan pengembangan suatu aplikasi.

</div>

---

### 2.1 _**Disclaimer**_ ⚠️

- `SFTP` server berjalan di local
- Download dalam endpoint ini dilakukan dengan mengambil file dari `SFTP` Server.
-  File yang digunakan adalah file yang **sudah diunggah** ke `SFTP` server sebelumnya.
- File tersebut adalah file data riwayat nilai bitcoin yang dapat diunduh dengan melalui link [ini]([{{base_url}}/download/](https://www.kaggle.com/datasets/mczielinski/bitcoin-historical-data?resource=download))

--

### 2.2 File di _**local SFTP server**_

```sh
tree -h
.
├── [367M]  btc_l.csv # original file
├── [3.4K]  btc_s.csv # sampling 500 value pertama dari btc_l.csv
└── [1.9G]  btc_xl.csv # oversampling btc_l.csv dengan random value

> ~/works/bri/qlola/qcash/ftp
```


---

### 3.1 Implementasi

```mermaid
timeline
    title Garis waktu implementasi
    phase 1 : buffer
    phase 2 : buffer : + server streaming
    phase 3 : sync.Pool : + server streaming
    phase 4 : sync.Pool : + server streaming : + semaphore

```

--

### 3.2 Phase 1 Pendekatan _**Naive**_
```mermaid
flowchart TD
    A["Client Request"] --> B["FTP.Read path"]
    B --> C{"Error?"}
    C -->|Yes| D["Return error"]
    C -->|No| E["Load full file<br/>into memory"]
    E --> F["Return HttpBody<br/>text/csv"]
```

--

#### Kode

ftp.go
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

--

handler.go
```go
func (h *Handle) DownloadNaive(ctx context.Context, req *pb.DownloadRequest) (*httpbody.HttpBody, error) {
	data, err := h.ftp.Read(req.Path)
	if err != nil { return nil, err }
	return &httpbody.HttpBody{
		ContentType: "text/csv",
		Data:        data,
	}, nil
}
```

--

#### Jalankan server

Menggunakan `docker`  untuk membuat container agar dapat mensimulasikan kapasitas memori `100MB`

```sh [|4-5]
docker run \
		--name <CONTAINER_NAME> \
		-p <PORT>:<PORT> \
		-m 100m \
		--memory-swap 100m \
		--restart no \
		-e SFTP_ADDR=<SFTP_ADDR> \
		-e SFTP_USER=<SFTP_USER> \
		-e SFTP_PASSWORD=<SFTP_PASSWORD> \
		-e SFTP_WORKDIR=<SFTP_WORKDIR> \
		-e APP_PORT=<APP_PORT> \
		<IMAGE_NAME>
```

--

#### Test

Download file btc_s (3.4KB)

```sh
curl "http://127.0.0.1:9000/download/naive?path=btc_s.csv"
% Total    % Received % Xferd  Average Speed   Time    Time     Time  Current
                               Dload  Upload   Total   Spent    Left  Speed
100  3503    0  3503    0     0   758k      0 --:--:-- --:--:-- --:--:--  855k
```

--

#### Bagaimana jika file besar?

--

Download file btc_l (`+300MB` lebih besar dari memori)


```sh
curl "http://127.0.0.1:9009/api/download/naive?path=btc_l.csv" -o test.csv
  % Total    % Received % Xferd  Average Speed   Time    Time     Time  Current
                                 Dload  Upload   Total   Spent    Left  Speed
  0     0    0     0    0     0      0      0 --:--:-- --:--:-- --:--:--     0
curl: (52) Empty reply from server
```

--

### Debug Container

 ```sh
docker inspect --format='killed: {{.State.OOMKilled}} Status: {{.State.Status}} ExitCode: {{.State.ExitCode}}' <CONTAINER_NAME>
killed: true Status: exited ExitCode: 137
 ```

 Menurut WantInDev dalam tulisannya yang berujudl [Docker Exit Code 137: Understanding and Resolving](https://medium.com/javarevisited/understanding-and-resolving-docker-exit-code-73ff617230cf) container yang mati dengan exit code `137` dan  status `OOMKilled` nya `true` disebabkan karena container yang dijalankan tidak memiliki kapasitas memori yang cukup untuk menjalankan aplikasi.


--

### 3.3 Phase 2 Server Streaming

```mermaid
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
```

--

#### Kode

ftp.go
```go [|13|18]
func (c *Client) Read(path string) ([]byte, error) {
	// ...
}

// ReadStream retrieves a file read stream from the SFTP server.
func (c *Client) ReadStream(path string) (io.ReadCloser, error) {
	conn, err := c.getConn()
	if err != nil {
		return nil, err
	}

	np := filepath.Join(conn.workDir, path)
	file, err := conn.sftpClient.Open(np)
	if err != nil {
		return nil, fmt.Errorf("path %s: %w", np, err)
	}

	return file, nil
}
```

--

handler.go
```go [|2|7|10-13]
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

--

#### Test
 
<p style="text-align: left">
    1. <code>btc_l.csv</code> (367MB)
</p>

```sh
curl "http://127.0.0.1:9009/api/download/stream?path=btc_l.csv" -o test.csv
  % Total    % Received % Xferd  Average Speed   Time    Time     Time  Current
                                 Dload  Upload   Total   Spent    Left  Speed
100  367M    0  367M    0     0   124M      0 --:--:--  0:00:02 --:--:--  124M
```
<br>

<p style="text-align: left">
    2. <code>btc_xl.csv</code> (1.9GB)
</p>

```sh
❯ curl "http://127.0.0.1:9009/api/download/stream?path=btc_xl.csv" -o test.csv
  % Total    % Received % Xferd  Average Speed   Time    Time     Time  Current
                                 Dload  Upload   Total   Spent    Left  Speed
100 1910M    0 1910M    0     0   146M      0 --:--:--  0:00:13 --:--:--  148M
```

</div>

--

#### 3.4 Phase 3 Sync.Pool


##### Kode

```go [|1-10|21-23]
var (
	buffersCreated int64

	bufPool = sync.Pool{
		New: func() interface{} {
			atomic.AddInt64(&buffersCreated, 1)
			return make([]byte, 32*1024)
		},
	}
)

func (h *Handle) DownloadPooled(req *pb.DownloadRequest, stream pb.Download_DownloadPooledServer) error {
	log.Printf("[Pooled Stream] Request received for path: %s. Active pooled buffers: %d", req.Path, atomic.LoadInt64(&buffersCreated))

	reader, err := h.ftp.ReadStream(req.Path)
	if err != nil {
		return err
	}
	defer reader.Close()

	// Get buffer from the pool and defer putting it back
	buf := bufPool.Get().([]byte)
	defer bufPool.Put(buf)

	for {
		// same logic as before
	}
}
```

--

#### Test

Test dengan 3 request secara bersamaan

```sh
seq 1 3 | xargs -P 3 -I {} curl -s -o /dev/null -w "Request: {} | Status: %{http_code} | Time: %{time_total}s\n" "http://127.0.0.1:9009/api/download/pooled?path=btc_l.csv"

Request: 3 | Status: 200 | Time: 4.543523s
Request: 2 | Status: 200 | Time: 4.548540s
Request: 1 | Status: 200 | Time: 4.548539s
```

--

Jika kita cek log containernya

```sh [|14-16]
docker run \
		--name creadapp \
		-p 9009:9009 \
		-m 100m \
		--memory-swap 100m \
		--restart no \
		-e SFTP_ADDR=READACTED \
		-e SFTP_USER=READACTED \
		-e SFTP_PASSWORD=READACTED \
		-e SFTP_WORKDIR=READACTED \
		-e APP_PORT=9009 \
		readapp
2026/06/28 06:12:05 Starting HTTP Gateway server on :9009
2026/06/28 06:12:06 [Pooled Stream] Request received for path: btc_l.csv. Active pooled buffers: 1
2026/06/28 06:12:06 [Pooled Stream] Request received for path: btc_l.csv. Active pooled buffers: 1
2026/06/28 06:12:06 [Pooled Stream] Request received for path: btc_l.csv. Active pooled buffers: 1
```

Berdasarkan log yang tercatat, dari 3 request yang dilakukan secara bersamaan, semua request tersebut menggunakan buffer pool yang sama (`Active pooled buffers: 1`).


--

#### Realita

Aplikasi lebih sering digunakan secara bersamaan dalam banyak waktu sekaligus.


--

#### Test concurrent

test_concurrent.sh
```sh [|17-18]
#!/bin/bash

# Configuration
ADDR="http://127.0.0.1:9009"
URL="$ADDR/api/download/pooled?path=btc_xl.csv"
STATS_URL="$ADDR/api/memstats"
CONCURRENT_USERS=15
TOTAL_REQUESTS=75

echo "=== 1. Baseline Memory Stats ==="
curl -s "$STATS_URL" -w ""
echo ""

echo "=== 2. Starting $TOTAL_REQUESTS requests with concurrency of $CONCURRENT_USERS ==="

# Run curl requests in parallel using xargs -P
seq $TOTAL_REQUESTS | xargs -I {} -P $CONCURRENT_USERS bash -c '
  res=$(curl -s -o /dev/null -w "%{http_code} %{size_download} %{time_total}" "$1")
  read -r code bytes time <<< "$res"
  mb=$(awk -v b="$bytes" "BEGIN {printf \"%.2f\", b/1024/1024}")
  echo "Request $2 completed: HTTP $code | Size: ${mb} MB | Time: ${time}s"
' _ "$URL" {}


# Wait for background sampler to finish
# wait $SAMPLER_PID 2>/dev/null
sleep 0.5
echo ""

echo "=== 3. Post-Test Memory Stats ==="
curl -s "$STATS_URL"
```

--

### Test

```sh [|6-20]
./test_concurrent.sh
=== 1. Baseline Memory Stats ===
{"alloc_mb": 0.82, "total_alloc_mb": 0.82, "sys_mb": 12.21, "num_gc": 0}

=== 2. Starting 75 requests with concurrency of 15 ===
Request 14 completed: HTTP 200 | Size: 136.69 MB | Time: 5.681925s
Request 3 completed: HTTP 200 | Size: 138.29 MB | Time: 5.703409s
Request 10 completed: HTTP 200 | Size: 138.13 MB | Time: 5.692089s
Request 12 completed: HTTP 200 | Size: 138.19 MB | Time: 5.688399s
Request 7 completed: HTTP 200 | Size: 138.13 MB | Time: 5.703961s
Request 6 completed: HTTP 200 | Size: 138.32 MB | Time: 5.703128s
Request 13 completed: HTTP 200 | Size: 137.47 MB | Time: 5.684087s
Request 8 completed: HTTP 200 | Size: 137.22 MB | Time: 5.695740s
Request 1 completed: HTTP 200 | Size: 137.69 MB | Time: 5.708611s
Request 11 completed: HTTP 200 | Size: 138.13 MB | Time: 5.690181s
Request 5 completed: HTTP 200 | Size: 137.00 MB | Time: 5.702718s
Request 2 completed: HTTP 200 | Size: 138.04 MB | Time: 5.708126s
Request 15 completed: HTTP 200 | Size: 136.41 MB | Time: 5.681527s
Request 9 completed: HTTP 200 | Size: 137.19 MB | Time: 5.697979s
Request 4 completed: HTTP 200 | Size: 137.35 MB | Time: 5.707799s
Request 16 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000742s
Request 17 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000567s
Request 19 completed: HTTP 000 | Size: 0.00 MB | Time: 0.001413s
Request 21 completed: HTTP 000 | Size: 0.00 MB | Time: 0.001352s
Request 18 completed: HTTP 000 | Size: 0.00 MB | Time: 0.001818s
Request 22 completed: HTTP 000 | Size: 0.00 MB | Time: 0.001081s
Request 23 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000695s
Request 20 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000896s
Request 24 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000823s
Request 25 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000810s
Request 26 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000740s
Request 27 completed: HTTP 000 | Size: 0.00 MB | Time: 0.001011s
Request 28 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000732s
Request 30 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000933s
Request 29 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000911s
Request 31 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000860s
Request 32 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000401s
Request 33 completed: HTTP 000 | Size: 0.00 MB | Time: 0.001333s
Request 35 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000649s
Request 34 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000729s
Request 36 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000647s
Request 37 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000445s
Request 38 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000870s
Request 39 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000953s
Request 40 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000818s
Request 42 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000696s
Request 41 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000853s
Request 47 completed: HTTP 000 | Size: 0.00 MB | Time: 6.101122s
Request 43 completed: HTTP 000 | Size: 0.00 MB | Time: 6.109105s
Request 45 completed: HTTP 000 | Size: 0.00 MB | Time: 6.098878s
Request 48 completed: HTTP 000 | Size: 0.00 MB | Time: 6.093506s
Request 46 completed: HTTP 000 | Size: 0.00 MB | Time: 6.099095s
Request 44 completed: HTTP 000 | Size: 0.00 MB | Time: 6.106543s
Request 61 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000214s
Request 62 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000142s
Request 59 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000179s
Request 58 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000155s
Request 60 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000183s
Request 63 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000138s
Request 64 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000160s
Request 65 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000097s
Request 66 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000252s
Request 67 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000161s
Request 68 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000121s
Request 69 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000124s
Request 71 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000170s
Request 70 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000197s
Request 72 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000183s
Request 73 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000187s
Request 74 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000148s
Request 75 completed: HTTP 000 | Size: 0.00 MB | Time: 0.000188s
Request 52 completed: HTTP 000 | Size: 0.00 MB | Time: 10.058056s
Request 50 completed: HTTP 000 | Size: 0.00 MB | Time: 10.058045s
Request 49 completed: HTTP 000 | Size: 0.00 MB | Time: 10.052140s
Request 51 completed: HTTP 000 | Size: 0.00 MB | Time: 15.000643s
Request 55 completed: HTTP 000 | Size: 0.00 MB | Time: 15.000743s
Request 54 completed: HTTP 000 | Size: 0.00 MB | Time: 15.000484s
Request 56 completed: HTTP 000 | Size: 0.00 MB | Time: 15.000895s
Request 53 completed: HTTP 000 | Size: 0.00 MB | Time: 15.000838s
Request 57 completed: HTTP 000 | Size: 0.00 MB | Time: 15.001236s

=== 3. Post-Test Memory Stats ===
```
Jika dilihat dari output di atas, hanya 15 request yang berhasil (HTTP 200) dan 60 sisanya gagal.

--

#### Log Container

```sh
docker inspect --format='killed: {{.State.OOMKilled}} Status: {{.State.Status}} ExitCode: {{.State.ExitCode}}' creadapp
killed: true Status: exited ExitCode: 137
```
Mati karena OOM

--

### 3.3 Phase 4 (locking)

```mermaid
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
```

--

#### Kode
```go [|1|4-5]
var limitDonwload = make(chan struct{}, 10)

func (h *Handle) DownloadPooled(req *pb.DownloadRequest, stream pb.Download_DownloadPooledServer) error {
	limitDonwload <- struct{}{} // new line
	defer func() { <-limitDonwload }()

	reader, err := h.ftp.ReadStream(req.Path)
	if err != nil { return err }
	defer reader.Close()

	// same logic as before
}
```

--

#### Test

```sh [|6-80]
./test_concurrent.sh
=== 1. Baseline Memory Stats ===
{"alloc_mb": 0.82, "total_alloc_mb": 0.82, "sys_mb": 12.53, "num_gc": 0}

=== 2. Starting 75 requests with concurrency of 15 ===
Request 6 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.140372s
Request 9 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.129434s
Request 3 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.142524s
Request 1 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.144701s
Request 7 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.153850s
Request 13 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.149342s
Request 8 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.152770s
Request 5 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.165292s
Request 2 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.180722s
Request 4 completed: HTTP 200 | Size: 1910.14 MB | Time: 56.182296s
Request 18 completed: HTTP 200 | Size: 1910.14 MB | Time: 61.338733s
Request 12 completed: HTTP 200 | Size: 1910.14 MB | Time: 117.526628s
Request 10 completed: HTTP 200 | Size: 1910.14 MB | Time: 117.532567s
Request 15 completed: HTTP 200 | Size: 1910.14 MB | Time: 117.528875s
Request 11 completed: HTTP 200 | Size: 1910.14 MB | Time: 117.535774s
Request 16 completed: HTTP 200 | Size: 1910.14 MB | Time: 61.354102s
Request 17 completed: HTTP 200 | Size: 1910.14 MB | Time: 61.354090s
Request 19 completed: HTTP 200 | Size: 1910.14 MB | Time: 61.358086s
Request 20 completed: HTTP 200 | Size: 1910.14 MB | Time: 61.358472s
Request 14 completed: HTTP 200 | Size: 1910.14 MB | Time: 117.569572s
Request 25 completed: HTTP 200 | Size: 1910.14 MB | Time: 129.792481s
Request 21 completed: HTTP 200 | Size: 1910.14 MB | Time: 129.804564s
Request 22 completed: HTTP 200 | Size: 1910.14 MB | Time: 129.799540s
Request 32 completed: HTTP 200 | Size: 1910.14 MB | Time: 68.397091s
Request 26 completed: HTTP 200 | Size: 1910.14 MB | Time: 68.423400s
Request 24 completed: HTTP 200 | Size: 1910.14 MB | Time: 129.805830s
Request 28 completed: HTTP 200 | Size: 1910.14 MB | Time: 68.416856s
Request 27 completed: HTTP 200 | Size: 1910.14 MB | Time: 68.428255s
Request 30 completed: HTTP 200 | Size: 1910.14 MB | Time: 68.406779s
Request 23 completed: HTTP 200 | Size: 1910.14 MB | Time: 129.844386s
Request 39 completed: HTTP 200 | Size: 1910.14 MB | Time: 75.083205s
Request 38 completed: HTTP 200 | Size: 1910.14 MB | Time: 75.087818s
Request 34 completed: HTTP 200 | Size: 1910.14 MB | Time: 143.521584s
Request 40 completed: HTTP 200 | Size: 1910.14 MB | Time: 75.087430s
Request 37 completed: HTTP 200 | Size: 1910.14 MB | Time: 75.091972s
Request 31 completed: HTTP 200 | Size: 1910.14 MB | Time: 143.516336s
Request 35 completed: HTTP 200 | Size: 1910.14 MB | Time: 143.528640s
Request 33 completed: HTTP 200 | Size: 1910.14 MB | Time: 143.536365s
Request 29 completed: HTTP 200 | Size: 1910.14 MB | Time: 143.548617s
Request 36 completed: HTTP 200 | Size: 1910.14 MB | Time: 75.171952s
Request 42 completed: HTTP 200 | Size: 1910.14 MB | Time: 151.535914s
Request 49 completed: HTTP 200 | Size: 1910.14 MB | Time: 76.400884s
Request 44 completed: HTTP 200 | Size: 1910.14 MB | Time: 151.530462s
Request 47 completed: HTTP 200 | Size: 1910.14 MB | Time: 76.407064s
Request 46 completed: HTTP 200 | Size: 1910.14 MB | Time: 76.420003s
Request 48 completed: HTTP 200 | Size: 1910.14 MB | Time: 76.423254s
Request 41 completed: HTTP 200 | Size: 1910.14 MB | Time: 151.567711s
Request 51 completed: HTTP 200 | Size: 1910.14 MB | Time: 76.427910s
Request 43 completed: HTTP 200 | Size: 1910.14 MB | Time: 151.563583s
Request 45 completed: HTTP 200 | Size: 1910.14 MB | Time: 151.556193s
Request 58 completed: HTTP 200 | Size: 1910.14 MB | Time: 77.671649s
Request 54 completed: HTTP 200 | Size: 1910.14 MB | Time: 154.110306s
Request 56 completed: HTTP 200 | Size: 1910.14 MB | Time: 77.686474s
Request 53 completed: HTTP 200 | Size: 1910.14 MB | Time: 154.118163s
Request 60 completed: HTTP 200 | Size: 1910.14 MB | Time: 77.662504s
Request 59 completed: HTTP 200 | Size: 1910.14 MB | Time: 77.678962s
Request 52 completed: HTTP 200 | Size: 1910.14 MB | Time: 154.127147s
Request 55 completed: HTTP 200 | Size: 1910.14 MB | Time: 154.091167s
Request 50 completed: HTTP 200 | Size: 1910.14 MB | Time: 154.133231s
Request 57 completed: HTTP 200 | Size: 1910.14 MB | Time: 77.698905s
Request 63 completed: HTTP 200 | Size: 1910.14 MB | Time: 156.511895s
Request 61 completed: HTTP 200 | Size: 1910.14 MB | Time: 156.526334s
Request 65 completed: HTTP 200 | Size: 1910.14 MB | Time: 156.518474s
Request 64 completed: HTTP 200 | Size: 1910.14 MB | Time: 156.525546s
Request 70 completed: HTTP 200 | Size: 1910.14 MB | Time: 78.817987s
Request 68 completed: HTTP 200 | Size: 1910.14 MB | Time: 78.821015s
Request 69 completed: HTTP 200 | Size: 1910.14 MB | Time: 78.821268s
Request 66 completed: HTTP 200 | Size: 1910.14 MB | Time: 78.833881s
Request 67 completed: HTTP 200 | Size: 1910.14 MB | Time: 78.836185s
Request 62 completed: HTTP 200 | Size: 1910.14 MB | Time: 156.571124s
Request 74 completed: HTTP 200 | Size: 1910.14 MB | Time: 124.312042s
Request 72 completed: HTTP 200 | Size: 1910.14 MB | Time: 124.319174s
Request 75 completed: HTTP 200 | Size: 1910.14 MB | Time: 124.311847s
Request 73 completed: HTTP 200 | Size: 1910.14 MB | Time: 124.317986s
Request 71 completed: HTTP 200 | Size: 1910.14 MB | Time: 124.318643s

=== 3. Post-Test Memory Stats ===
{"alloc_mb": 19.77, "total_alloc_mb": 659723.87, "sys_mb": 94.55, "num_gc": 40220}
```

Sukses handle download file untuk 75 request (1.9GB tiap requestnya), 15 request secara bersamaan tiap waktunya

--

#### Log Container

```sh
2026/06/29 03:32:31 Starting HTTP Gateway server on :9009
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 1
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 2
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 3
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 4
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 5
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 6
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 7
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 8
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 9
2026/06/29 03:32:47 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 10
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 10
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 10
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 10
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 11
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 11
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 12
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 13
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 14
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 15
2026/06/29 03:33:43 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 16
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 16
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 17
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 17
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 17
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 17
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 18
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 19
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 20
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 21
2026/06/29 03:34:44 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 22
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 22
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 22
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 22
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 22
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 23
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 24
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 25
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 26
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 27
2026/06/29 03:35:53 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 28
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 28
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 28
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 28
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 28
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 28
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 28
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 28
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 29
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 30
2026/06/29 03:37:08 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 31
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 31
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 31
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 31
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 31
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 32
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 32
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 32
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 32
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 32
2026/06/29 03:38:24 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 33
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 33
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 33
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 33
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 33
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 33
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 34
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 35
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 36
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 37
2026/06/29 03:39:42 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 38
2026/06/29 03:41:01 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 39
2026/06/29 03:41:01 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 40
2026/06/29 03:41:01 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 40
2026/06/29 03:41:01 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 40
2026/06/29 03:41:01 [Pooled Stream] Request received for path: btc_xl.csv. Active pooled buffers: 40
```
Dari 75 request, hanya 40 buffer yang dibuat.

---

## Terimakasih 
<!-- .element: style="text-align: center;" -->

#### Ada pertanyaan?
<!-- .element: style="text-align: center;" -->

---
