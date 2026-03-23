package video

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"log"
	"net/http"
	"sync"
	"time"
)

// StreamServer provides HTTP-based video streaming using Motion JPEG
type StreamServer struct {
	addr        string
	width       int
	height      int
	scale       int
	currentJPEG []byte
	mu          sync.RWMutex
	clients     map[chan []byte]bool
	clientMu    sync.Mutex
	quality     int
	server      *http.Server
}

// NewStreamServer creates a new streaming server
func NewStreamServer(addr string, width, height int) *StreamServer {
	return &StreamServer{
		addr:    addr,
		width:   width,
		height:  height,
		scale:   2,
		clients: make(map[chan []byte]bool),
		quality: 75, // JPEG quality 0-100
	}
}

// SetScale changes the stream scale factor
func (s *StreamServer) SetScale(scale int) {
	s.scale = scale
}

// SetQuality changes JPEG quality (0-100)
func (s *StreamServer) SetQuality(quality int) {
	if quality < 1 {
		quality = 1
	}
	if quality > 100 {
		quality = 100
	}
	s.quality = quality
}

// UpdateFrame updates the streamed frame
func (s *StreamServer) UpdateFrame(pixels []byte) error {
	img := RGB565ToRGBA(pixels, s.width, s.height)

	// Scale if needed
	if s.scale > 1 {
		if s.scale == 2 {
			img = Scale2x(img)
		} else {
			img = ScaleNearest(img, s.scale)
		}
	}

	// Encode as JPEG
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: s.quality}); err != nil {
		return fmt.Errorf("failed to encode JPEG: %w", err)
	}

	jpegData := buf.Bytes()

	// Update current frame
	s.mu.Lock()
	s.currentJPEG = jpegData
	s.mu.Unlock()

	// Broadcast to all clients
	s.broadcastFrame(jpegData)

	return nil
}

// broadcastFrame sends frame to all connected clients
func (s *StreamServer) broadcastFrame(jpegData []byte) {
	s.clientMu.Lock()
	defer s.clientMu.Unlock()

	for client := range s.clients {
		select {
		case client <- jpegData:
		default:
			// Client buffer full, skip frame
		}
	}
}

// Start begins the HTTP server
func (s *StreamServer) Start() error {
	mux := http.NewServeMux()

	// Stream endpoint (MJPEG)
	mux.HandleFunc("/stream", s.handleStream)

	// Viewer endpoint (HTML page)
	mux.HandleFunc("/", s.handleViewer)

	// Info endpoint
	mux.HandleFunc("/info", s.handleInfo)

	s.server = &http.Server{
		Addr:    s.addr,
		Handler: mux,
	}

	log.Printf("Starting stream server at http://%s", s.addr)
	log.Printf("View stream at: http://%s/", s.addr)

	return s.server.ListenAndServe()
}

// Stop gracefully stops the server
func (s *StreamServer) Stop() error {
	if s.server != nil {
		return s.server.Close()
	}
	return nil
}

// handleStream serves Motion JPEG stream
func (s *StreamServer) handleStream(w http.ResponseWriter, r *http.Request) {
	log.Printf("New stream client: %s", r.RemoteAddr)

	// Create client channel
	clientChan := make(chan []byte, 10) // Buffer 10 frames

	s.clientMu.Lock()
	s.clients[clientChan] = true
	s.clientMu.Unlock()

	defer func() {
		s.clientMu.Lock()
		delete(s.clients, clientChan)
		s.clientMu.Unlock()
		close(clientChan)
		log.Printf("Stream client disconnected: %s", r.RemoteAddr)
	}()

	// Set MJPEG headers
	w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	// Send initial frame if available
	s.mu.RLock()
	if s.currentJPEG != nil {
		s.writeFrame(w, s.currentJPEG)
	}
	s.mu.RUnlock()

	// Stream frames as they arrive
	for {
		select {
		case jpegData := <-clientChan:
			if err := s.writeFrame(w, jpegData); err != nil {
				return
			}
		case <-r.Context().Done():
			return
		case <-time.After(5 * time.Second):
			// Send keepalive (re-send current frame)
			s.mu.RLock()
			if s.currentJPEG != nil {
				s.writeFrame(w, s.currentJPEG)
			}
			s.mu.RUnlock()
		}
	}
}

// writeFrame writes a JPEG frame in MJPEG format
func (s *StreamServer) writeFrame(w http.ResponseWriter, jpegData []byte) error {
	_, err := fmt.Fprintf(w, "\r\n--frame\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", len(jpegData))
	if err != nil {
		return err
	}

	_, err = w.Write(jpegData)
	if err != nil {
		return err
	}

	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	return nil
}

// handleViewer serves an HTML viewer page
func (s *StreamServer) handleViewer(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>GBA Stream Viewer</title>
    <style>
        body {
            background: #1a1a1a;
            color: #fff;
            font-family: monospace;
            display: flex;
            flex-direction: column;
            align-items: center;
            padding: 20px;
            margin: 0;
        }
        h1 {
            margin: 20px 0;
        }
        #stream {
            border: 2px solid #333;
            image-rendering: pixelated;
            image-rendering: crisp-edges;
        }
        .info {
            margin-top: 20px;
            padding: 10px;
            background: #333;
            border-radius: 5px;
        }
        .controls {
            margin-top: 10px;
        }
        button {
            background: #555;
            color: #fff;
            border: none;
            padding: 10px 20px;
            margin: 5px;
            cursor: pointer;
            border-radius: 3px;
        }
        button:hover {
            background: #777;
        }
    </style>
</head>
<body>
    <h1>GBA Emulator Stream</h1>
    <img id="stream" src="/stream" alt="Game stream">
    <div class="info">
        <div>Resolution: %dx%d (Scale: %dx)</div>
        <div>Connected clients: <span id="clients">1</span></div>
        <div>Stream URL: <code>http://%s/stream</code></div>
    </div>
    <div class="controls">
        <button onclick="location.reload()">Reconnect</button>
        <button onclick="toggleFullscreen()">Fullscreen</button>
    </div>
    <script>
        function toggleFullscreen() {
            const img = document.getElementById('stream');
            if (!document.fullscreenElement) {
                img.requestFullscreen();
            } else {
                document.exitFullscreen();
            }
        }

        // Monitor connection
        const img = document.getElementById('stream');
        img.onerror = function() {
            setTimeout(() => {
                console.log('Reconnecting...');
                img.src = '/stream?' + new Date().getTime();
            }, 1000);
        };
    </script>
</body>
</html>`

	scaledWidth := s.width * s.scale
	scaledHeight := s.height * s.scale
	html = fmt.Sprintf(html, scaledWidth, scaledHeight, s.scale, s.addr)

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// handleInfo serves JSON info about the stream
func (s *StreamServer) handleInfo(w http.ResponseWriter, r *http.Request) {
	s.clientMu.Lock()
	clientCount := len(s.clients)
	s.clientMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"width":%d,"height":%d,"scale":%d,"clients":%d,"quality":%d}`,
		s.width, s.height, s.scale, clientCount, s.quality)
}

// ClientCount returns the number of connected clients
func (s *StreamServer) ClientCount() int {
	s.clientMu.Lock()
	defer s.clientMu.Unlock()
	return len(s.clients)
}
