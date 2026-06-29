# Perjalanan membaca file

### Rossso Squad

Created by Andizza, Fajri, Darryl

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

Dari kebutuhan itu, akhirnya dibuat endpoint download yang memungkinkan data dalam jumlah lebih banyak (atau seluruhnya) diambil dalam satu kali proses saja. Dengan cara ini, peninjauan data jadi lebih cepat dan praktis, pekerjaan terasa lebih ringan, dan pengguna bisa lebih fokus ke analisis tanpa harus bolak-balik antar halaman.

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

```sh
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
```go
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

```go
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

kalo kita lihat log containernya
```sh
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
2026/06/28 06:12:06 [Pooled Stream] Request received for path: btc_l.csv. Active pooled buffers: 0
2026/06/28 06:12:06 [Pooled Stream] Request received for path: btc_l.csv. Active pooled buffers: 0
2026/06/28 06:12:06 [Pooled Stream] Request received for path: btc_l.csv. Active pooled buffers: 0
```


---

## Scholarly Tables

The theme formats tables with a book-style aesthetic:

| Concept | Approach | Key Characteristic |
| :--- | :--- | :--- |
| **Traditional Tech** | Bright Blue & Gradients | Loud, high-saturated |
| **Claude Style** | Warm Cream & Clay | Restrained, editorial, soft |
| **Typography** | Sans-Serif Default | Newsreader Serif Headings |

---

## Syntax Highlighting

Code blocks are set in `'Space Mono'` with a custom background:

```javascript
import Reveal from 'reveal.js';
import Markdown from 'reveal.js/plugin/markdown';

const deck = new Reveal({
  plugins: [ Markdown ]
});
deck.initialize();
```

---

## Interactive Elements

Links use the signature Clay accent: [Go to reveal.js Website](https://revealjs.com).
Buttons and control components also inherit the same clay styling.

---

## Mermaid Diagrams

Embed mermaid diagrams that match the Claude color theme:

```mermaid
graph LR
    A["📁 Read<br/>File"] -->|"Buffer"| B["⚙️ Process<br/>Data"]
    B -->|"Stream"| C["📊 Analyze<br/>Results"]
    C -->|"Output"| D["✅ Complete"]
```

---

### Using Mermaid in Your Slides

Use markdown code blocks with \`\`\`mermaid:

- **Flowcharts**: `graph TD` (top-down), `graph LR` (left-right)
- **Sequences**: `sequenceDiagram`
- **Class diagrams**: `classDiagram`
- **State diagrams**: `stateDiagram-v2`
- **ER diagrams**: `erDiagram`
- **Pie charts**: `pie`

**Colors**: The theme is auto-configured with Claude colors:
- Primary: `#f1ede2` (kraft light)
- Text: `#2a201c` (dark)

---

## Speaker Notes

Press the **S** key on your keyboard to open the speaker notes panel.

Note:
These are speaker notes. You can write details here.
