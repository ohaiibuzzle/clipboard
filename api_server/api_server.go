package apiserver

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"sync"

	config "github.com/ohaiibuzzle/clipboard/models"
)

var (
	mu         sync.RWMutex
	content    []byte
	filename   string
	hasContent bool
	serverCfg  *config.Config
	sizeLimit  int64
)

func parseSizeLimit(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" {
		return 0, nil
	}
	suffixes := map[byte]int64{'K': 1 << 10, 'M': 1 << 20, 'G': 1 << 30}
	last := s[len(s)-1]
	if mult, ok := suffixes[last]; ok {
		n, err := strconv.ParseInt(s[:len(s)-1], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid size limit %q", s)
		}
		return n * mult, nil
	}
	return strconv.ParseInt(s, 10, 64)
}

func handlePost(w http.ResponseWriter, r *http.Request) {
	if serverCfg.SecretKey != "" {
		if r.Header.Get("Authorization") != "Bearer "+serverCfg.SecretKey {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}
	if sizeLimit > 0 {
		r.Body = http.MaxBytesReader(w, r.Body, sizeLimit)
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "failed to read body", http.StatusInternalServerError)
		}
		return
	}
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(body); err != nil {
		http.Error(w, "failed to compress body", http.StatusInternalServerError)
		return
	}
	if err := gz.Close(); err != nil {
		http.Error(w, "failed to compress body", http.StatusInternalServerError)
		return
	}
	name := ""
	if cd := r.Header.Get("Content-Disposition"); cd != "" {
		if _, params, err := mime.ParseMediaType(cd); err == nil {
			name = params["filename"]
		}
	}
	mu.Lock()
	content = buf.Bytes()
	filename = name
	hasContent = true
	mu.Unlock()

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func handleGet(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()
	if !hasContent {
		http.NotFound(w, r)
		return
	}
	gz, err := gzip.NewReader(bytes.NewReader(content))
	if err != nil {
		http.Error(w, "failed to decompress content", http.StatusInternalServerError)
		return
	}
	defer gz.Close()
	if filename != "" {
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
	}
	if _, err := io.Copy(w, gz); err != nil {
		http.Error(w, "failed to write content", http.StatusInternalServerError)
	}
}

func handleDelete(w http.ResponseWriter, _ *http.Request) {
	mu.Lock()
	content = nil
	filename = ""
	hasContent = false
	mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func StartServer(cfg *config.Config) error {
	serverCfg = cfg
	var err error
	sizeLimit, err = parseSizeLimit(cfg.SizeLimit)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlePost(w, r)
		case http.MethodGet:
			handleGet(w, r)
		case http.MethodDelete:
			handleDelete(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	return http.ListenAndServe(":"+strconv.Itoa(serverCfg.ServerPort), mux)
}
